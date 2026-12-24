package idtypes_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/apitest"
)

const (
	successMessage = "Success"
	idTypePath     = "/api/v1/id-type"

	dni      = "DNI"
	ce       = "CE"
	passport = "Pasaporte"
	carne    = "Carné"

	caseNotStored = "an id type not stored"
	caseInvalidID = "an invalid id"
)

// idTypeJSON is an id type as the API answers it.
type idTypeJSON struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	SortOrder    int64  `json:"sortOrder"`
	AllowLetters bool   `json:"allowLetters"`
	MaxLen       int64  `json:"maxLen"`
}

// fieldsBody is the body of create and update.
type fieldsBody struct {
	Label        string `json:"label"`
	MaxLen       int64  `json:"maxLen"`
	AllowLetters bool   `json:"allowLetters"`
}

// newInactiveCarne stores the inactive id type Carné and returns its id.
func newInactiveCarne(t *testing.T, app *apitest.App) uuid.UUID {
	t.Helper()

	id := uuid.New()
	if _, err := app.Server.DB().ExecContext(
		t.Context(),
		"INSERT INTO id_types "+
			"(id, label, sort_order, allow_letters, max_len, is_active) "+
			"VALUES (?, ?, 1, TRUE, 10, FALSE)",
		id[:], carne,
	); err != nil {
		t.Fatalf("insert id type %s: %v", carne, err)
	}

	return id
}

// listIDTypes returns the id types GET answers for query.
func listIDTypes(
	t *testing.T,
	app *apitest.App,
	cookie *http.Cookie,
	query string,
) []idTypeJSON {
	t.Helper()

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   idTypePath + query,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"GET /id-type%s = %d %s, want 200",
			query,
			res.Status,
			res.Message,
		)
	}

	var idTypes []idTypeJSON
	if err := json.Unmarshal(res.Data, &idTypes); err != nil {
		t.Fatalf("decode id types %s: %v", res.Data, err)
	}

	return idTypes
}

// activeIDs returns the ids of the active id types by label.
func activeIDs(
	t *testing.T,
	app *apitest.App,
	cookie *http.Cookie,
) map[string]string {
	t.Helper()

	ids := map[string]string{}
	for _, idType := range listIDTypes(t, app, cookie, "") {
		ids[idType.Label] = idType.ID
	}

	return ids
}

func labels(idTypes []idTypeJSON) []string {
	out := make([]string, 0, len(idTypes))
	for _, idType := range idTypes {
		out = append(out, idType.Label)
	}

	return out
}
