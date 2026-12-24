package jobs_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/registration"
)

var errRollback = errors.New("roll back")

func TestInsertConfirmationTxJoinsTheCallersTransaction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fnErr    error
		wantJobs int
	}{
		{"transaction commits", nil, 1},
		{"transaction rolls back", errRollback, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, _ := newDeps(t, nil)
			client := newClient(t, deps)

			err := api.WithSQLTx(
				t.Context(),
				deps,
				deps.BaseLogger(),
				func(tx *sql.Tx) error {
					if err := client.InsertConfirmationTx(
						t.Context(),
						tx,
						uuid.Must(uuid.NewV7()),
						registration.ConfirmationRegistered,
					); err != nil {
						return err
					}

					return tt.fnErr
				},
			)
			if !errors.Is(err, tt.fnErr) {
				t.Fatalf("WithSQLTx() error = %v, want %v", err, tt.fnErr)
			}

			got := countJobs(t, deps, "registration_confirmation")
			if got != tt.wantJobs {
				t.Errorf("confirmation jobs = %d, want %d", got, tt.wantJobs)
			}

			var wrongAttempts int
			if err := deps.DB().QueryRowContext(
				t.Context(),
				"SELECT COUNT(*) FROM river_job WHERE max_attempts != ?",
				maxTestAttempts,
			).Scan(&wrongAttempts); err != nil || wrongAttempts != 0 {
				t.Errorf(
					"jobs without max_attempts %d = %d, %v; want 0",
					maxTestAttempts,
					wrongAttempts,
					err,
				)
			}
		})
	}
}
