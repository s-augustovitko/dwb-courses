package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"unicode"

	"github.com/pressly/goose/v3"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

const (
	searchTextVersion = 13
	backfillBatchSize = 500
)

// The migration owns its SQL and its copy of the search text rules, frozen as
// they were in 0013, so later schema or code changes never alter it.
const (
	listSearchFieldsSQL = `SELECT id, first_name, last_name, document_number,
	email FROM submissions WHERE id > ? ORDER BY id LIMIT ?`
	setSearchTextSQL = `UPDATE submissions SET search_text = ? WHERE id = ?`
)

type searchFields struct {
	id                                   []byte
	firstName, lastName, document, email string
}

// searchTextMigration fills submissions.search_text, added empty by 0012, for
// the rows stored before it. Down has nothing to undo: 0012's drops the column.
func searchTextMigration() *goose.Migration {
	migration := goose.NewGoMigration(
		searchTextVersion,
		&goose.GoFunc{RunTx: backfillSearchText, RunDB: nil, Mode: 0},
		nil,
	)
	migration.Source = "0013_submission_search_text.go"

	return migration
}

func backfillSearchText(ctx context.Context, tx *sql.Tx) error {
	afterID := []byte{}

	for {
		batch, err := listSearchFields(ctx, tx, afterID)
		if err != nil {
			return err
		}

		for _, row := range batch {
			if _, err := tx.ExecContext(
				ctx,
				setSearchTextSQL,
				searchText(row),
				row.id,
			); err != nil {
				return fmt.Errorf("set search text of %x: %w", row.id, err)
			}
		}

		if len(batch) < backfillBatchSize {
			return nil
		}

		afterID = batch[len(batch)-1].id
	}
}

func listSearchFields(
	ctx context.Context,
	tx *sql.Tx,
	afterID []byte,
) ([]searchFields, error) {
	rows, err := tx.QueryContext(
		ctx,
		listSearchFieldsSQL,
		afterID,
		backfillBatchSize,
	)
	if err != nil {
		return nil, fmt.Errorf("list submissions after %x: %w", afterID, err)
	}

	defer func() { _ = rows.Close() }()

	var batch []searchFields

	for rows.Next() {
		var row searchFields
		if err := rows.Scan(
			&row.id,
			&row.firstName,
			&row.lastName,
			&row.document,
			&row.email,
		); err != nil {
			return nil, fmt.Errorf("scan submission: %w", err)
		}

		batch = append(batch, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read submissions after %x: %w", afterID, err)
	}

	return batch, nil
}

// searchText is the full name, the document and the email, one per line,
// each case folded, without accents and with single spaces.
func searchText(row searchFields) string {
	return strings.Join([]string{
		foldSearch(row.firstName + " " + row.lastName),
		foldSearch(row.document),
		foldSearch(row.email),
	}, "\n")
}

func foldSearch(text string) string {
	var out strings.Builder

	for _, r := range norm.NFD.String(cases.Fold().String(text)) {
		if !unicode.Is(unicode.Mn, r) {
			out.WriteRune(r)
		}
	}

	return strings.Join(strings.Fields(out.String()), " ")
}
