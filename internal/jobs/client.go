package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riversqlite"

	"dwb-courses/internal/api"
)

// Client runs the workers and the periodic jobs inside the API process.
type Client struct {
	river *river.Client[*sql.Tx]
}

// New builds the River client; River logs warnings and errors through
// deps.BaseLogger.
func New(deps Deps) (*Client, error) {
	client := &Client{river: nil}

	workers, err := newWorkers(deps, client)
	if err != nil {
		return nil, err
	}

	cfg := deps.Cfg().Jobs

	//exhaustruct:ignore // large external struct; River defaults wanted
	riverClient, err := river.NewClient(
		riversqlite.New(deps.DB()),
		&river.Config{
			Logger: riverLogger(deps.BaseLogger()),
			// Only the email jobs use it: the periodic jobs run once.
			MaxAttempts:     cfg.MaxEmailAttempts,
			JobTimeout:      cfg.Timeout,
			SoftStopTimeout: cfg.SoftStopTimeout,
			// SQLite has no LISTEN/NOTIFY; River polls for new jobs.
			PollOnly: true,
			Queues: map[string]river.QueueConfig{
				river.QueueDefault: {
					FetchCooldown:     0,
					FetchPollInterval: 0,
					MaxWorkers:        queueWorkers,
				},
				emailQueue: {
					FetchCooldown:     0,
					FetchPollInterval: 0,
					MaxWorkers:        queueWorkers,
				},
			},
			Workers:      workers,
			PeriodicJobs: periodicJobs(cfg.ScanInterval),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create river client: %w", err)
	}

	client.river = riverClient

	return client, nil
}

func newWorkers(deps Deps, client *Client) (*river.Workers, error) {
	workers := river.NewWorkers()

	err := errors.Join(
		river.AddWorkerSafely(workers, newConfirmationWorker(deps)),
		river.AddWorkerSafely(workers, newDraftReminderWorker(deps)),
		river.AddWorkerSafely(workers, newPaymentReminderWorker(deps)),
		river.AddWorkerSafely(
			workers,
			newDraftReminderScanWorker(deps, client),
		),
		river.AddWorkerSafely(
			workers,
			newPaymentReminderScanWorker(deps, client),
		),
		river.AddWorkerSafely(workers, newExpiredDraftCleanupWorker(deps)),
	)
	if err != nil {
		return nil, fmt.Errorf("register workers: %w", err)
	}

	return workers, nil
}

// periodicJobs runs the scans and the cleanup every interval, the first time
// when River starts.
func periodicJobs(interval time.Duration) []*river.PeriodicJob {
	periodic := []river.JobArgs{
		DraftReminderScanArgs{},
		PaymentReminderScanArgs{},
		ExpiredDraftCleanupArgs{},
	}

	jobs := make([]*river.PeriodicJob, 0, len(periodic))
	for _, args := range periodic {
		jobs = append(jobs, river.NewPeriodicJob(
			river.PeriodicInterval(interval),
			func() (river.JobArgs, *river.InsertOpts) { return args, nil },
			&river.PeriodicJobOpts{ID: args.Kind(), RunOnStart: true},
		))
	}

	return jobs
}

// Start begins fetching and running jobs.
func (c *Client) Start(ctx context.Context) error {
	if err := c.river.Start(ctx); err != nil {
		return fmt.Errorf("start river: %w", err)
	}

	return nil
}

// Stop waits for the running jobs and shuts the client down.
func (c *Client) Stop(ctx context.Context) error {
	if err := c.river.Stop(ctx); err != nil {
		return fmt.Errorf("stop river: %w", err)
	}

	return nil
}

// InsertConfirmationTx queues the order's confirmation email in tx.
func (c *Client) InsertConfirmationTx(
	ctx context.Context,
	tx *sql.Tx,
	orderID uuid.UUID,
	kind api.ConfirmationKind,
) error {
	args := ConfirmationArgs{OrderID: orderID, Confirmation: kind}
	if _, err := c.river.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("insert %s job: %w", args.Kind(), err)
	}

	return nil
}

func (c *Client) insertPerOrder(
	ctx context.Context,
	orderIDs [][]byte,
	newArgs func(orderID uuid.UUID) river.JobArgs,
) error {
	if len(orderIDs) == 0 {
		return nil
	}

	params := make([]river.InsertManyParams, 0, len(orderIDs))
	for _, raw := range orderIDs {
		id, err := api.UUIDFromBytes(raw)
		if err != nil {
			return fmt.Errorf("read order id: %w", err)
		}

		params = append(params, river.InsertManyParams{
			Args:       newArgs(id),
			InsertOpts: nil,
		})
	}

	if _, err := c.river.InsertMany(ctx, params); err != nil {
		return fmt.Errorf("insert %d jobs: %w", len(params), err)
	}

	return nil
}
