package jobs_test

import (
	"bytes"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/database"
	"dwb-courses/internal/jobs"
	"dwb-courses/internal/registration"
)

const (
	statusDraft     = "DRAFT"
	statusPending   = "PENDING"
	statusPaid      = "PAID"
	statusCancelled = "CANCELLED"

	kindDraftReminder   = "draft_reminder"
	kindPaymentReminder = "payment_reminder"
	emailQueue          = "email"

	testLink        = "https://app.example.test"
	testEmail       = "ana@example.com"
	day             = 86400
	maxTestAttempts = 3
	testTimeout     = 5 * time.Second
)

var (
	testTokenKey = bytes.Repeat([]byte{42}, 32)
	errProvider  = errors.New("provider down")
	linkToken    = regexp.MustCompile(`/registrations/([A-Za-z0-9_-]{43})`)
)

// newDeps opens a migrated database and a mailer whose sends fail with
// sendErr when it is set.
func newDeps(t *testing.T, sendErr error) (apitest.Server, *apitest.Sender) {
	t.Helper()

	app := apitest.New(t, func(fiber.Router, api.Server) {})

	cfg := app.Server.Cfg()
	cfg.Email.Link = testLink
	cfg.Jobs.MaxFetch = 10
	cfg.Jobs.MaxEmailAttempts = maxTestAttempts
	cfg.Jobs.ScanInterval = testTimeout
	cfg.Jobs.Timeout = testTimeout
	cfg.Registration.TokenKey = testTokenKey

	if sendErr != nil {
		app.Mail.Fail(sendErr)
	}

	return app.Server, app.Mail
}

func newClient(t *testing.T, deps apitest.Server) *jobs.Client {
	t.Helper()

	client, err := jobs.New(deps)
	if err != nil {
		t.Fatalf("jobs.New() error = %v", err)
	}

	return client
}

// order describes the order a test starts from; times are seconds ago.
type order struct {
	status        string
	publicPage    bool
	idle          int64
	draftEmailed  sql.NullInt64
	lastReminder  sql.NullInt64
	emailFailures int64
	donationCents int64
}

// insertOrder stores a form, a submission and the order, and returns its id
// and, with a public page, its token.
func insertOrder(
	t *testing.T,
	deps apitest.Server,
	o order,
) (uuid.UUID, string) {
	t.Helper()

	formID, submissionID, orderID := uuid.Must(
		uuid.NewV7(),
	), uuid.Must(
		uuid.NewV7(),
	), uuid.Must(
		uuid.NewV7(),
	)
	document := strings.ToUpper(submissionID.String()[:8])
	now := api.Now().Unix()

	statements := []struct {
		query string
		args  []any
	}{
		{"INSERT INTO forms (id, title) VALUES (?, 'Curso')", []any{formID[:]}},
		{
			"INSERT INTO submissions (id, form_id, audience, id_type_id, " +
				"document_number, first_name, last_name, country_code, " +
				"phone_number, email) SELECT ?, ?, 'LOCAL', id, ?, 'Ana', " +
				"'Pérez', 'PE', '999999999', ? FROM id_types WHERE label = 'DNI'",
			[]any{submissionID[:], formID[:], document, testEmail},
		},
		{
			"INSERT INTO orders (id, submission_id, currency_code, status, " +
				"email_failures, draft_email_sent_at, last_reminder_at, " +
				"updated_at) VALUES (?, ?, 'PEN', ?, ?, ?, ?, ?)",
			[]any{
				orderID[:], submissionID[:], o.status, o.emailFailures,
				before(now, o.draftEmailed), before(now, o.lastReminder),
				now - o.idle,
			},
		},
	}

	if o.donationCents > 0 {
		donationID := uuid.Must(uuid.NewV7())
		statements = append(statements, struct {
			query string
			args  []any
		}{
			"INSERT INTO order_donation_items (id, order_id, amount_cents) " +
				"VALUES (?, ?, ?)",
			[]any{donationID[:], orderID[:], o.donationCents},
		})
	}

	for _, s := range statements {
		if _, err := deps.DB().ExecContext(
			t.Context(),
			s.query,
			s.args...); err != nil {
			t.Fatalf("insert fixture: %v", err)
		}
	}

	if !o.publicPage {
		return orderID, ""
	}

	token, err := registration.IssueToken(
		t.Context(),
		database.New(deps.DB()),
		testTokenKey,
		orderID[:],
	)
	if err != nil {
		t.Fatalf("IssueToken() error = %v", err)
	}

	return orderID, token
}

func loadOrder(
	t *testing.T,
	deps apitest.Server,
	orderID uuid.UUID,
) database.GetOrderByIdRow {
	t.Helper()

	row, err := database.New(deps.DB()).GetOrderById(t.Context(), orderID[:])
	if err != nil {
		t.Fatalf("GetOrderById() error = %v", err)
	}

	return row
}

func countJobs(t *testing.T, deps apitest.Server, kind string) int {
	t.Helper()

	var count int
	if err := deps.DB().QueryRowContext(
		t.Context(),
		"SELECT COUNT(*) FROM river_job WHERE kind = ?",
		kind,
	).Scan(&count); err != nil {
		t.Fatalf("count %s jobs: %v", kind, err)
	}

	return count
}

func countJobsIn(
	t *testing.T,
	deps apitest.Server,
	kind, state string,
) int {
	t.Helper()

	var count int
	if err := deps.DB().QueryRowContext(
		t.Context(),
		"SELECT COUNT(*) FROM river_job WHERE kind = ? AND state = ?",
		kind,
		state,
	).Scan(&count); err != nil {
		t.Fatalf("count %s %s jobs: %v", state, kind, err)
	}

	return count
}

func ago(seconds int64) sql.NullInt64 {
	return sql.NullInt64{Int64: seconds, Valid: true}
}

var never = sql.NullInt64{Int64: 0, Valid: false}

// before is the time secondsAgo before now; never stays NULL.
func before(now int64, secondsAgo sql.NullInt64) sql.NullInt64 {
	if !secondsAgo.Valid {
		return never
	}

	return sql.NullInt64{Int64: now - secondsAgo.Int64, Valid: true}
}

// failJobs records a failed attempt on every job of kind, as River does: a
// job that used its last attempt is discarded, any other waits to retry.
func failJobs(t *testing.T, deps apitest.Server, kind string) {
	t.Helper()

	if _, err := deps.DB().ExecContext(
		t.Context(),
		"UPDATE river_job SET attempt = attempt + 1, "+
			"state = CASE WHEN attempt + 1 >= max_attempts "+
			"THEN 'discarded' ELSE 'retryable' END, "+
			"finalized_at = CASE WHEN attempt + 1 >= max_attempts "+
			"THEN datetime('now') END WHERE kind = ?",
		kind,
	); err != nil {
		t.Fatalf("fail %s jobs: %v", kind, err)
	}
}

// assertStampedDuring checks that SQLite stamped column with its own clock
// (unixepoch()) within window, from its start to its end.
func assertStampedDuring(
	t *testing.T,
	column string,
	got sql.NullInt64,
	window [2]int64,
) {
	t.Helper()

	if !got.Valid || got.Int64 < window[0] || got.Int64 > window[1] {
		t.Errorf("%s = %v, want within %v", column, got, window)
	}
}
