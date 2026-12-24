package registration_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/registration"
)

// foldedLastName is staffLastName as SearchText stores it.
const foldedLastName = "perez"

func TestFoldSearchFoldsCaseAccentsAndSpaces(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want string
	}{
		{"an accent", staffLastName, foldedLastName},
		{"upper case with an accent", "PÉREZ", foldedLastName},
		{"a tilde", "Ñandú", "nandu"},
		{"an umlaut", "Müller", "muller"},
		{"a sharp s folds to ss", "Straße", "strasse"},
		{"an email", "Ana.Pérez@Example.com", "ana.perez@example.com"},
		{"a document with letters", "AB12345", "ab12345"},
		{"outer spaces are trimmed", "  Ana María ", "ana maria"},
		{"inner spaces are collapsed", "Ana \t  Pérez", "ana perez"},
		{"no text", "", ""},
		{"only spaces", "   ", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := registration.FoldSearch(tt.text); got != tt.want {
				t.Errorf("FoldSearch(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestSearchTextJoinsTheFullName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                         string
		first, last, document, email string
		want                         string
	}{
		{
			"every field",
			"José", "Núñez", "12345678", "jose@example.com",
			"jose nunez\n12345678\njose@example.com",
		},
		{
			"a compound name",
			" María  José ", "De la Cruz", "AB1", "MJ@Example.com",
			"maria jose de la cruz\nab1\nmj@example.com",
		},
		{"empty fields", "", "", "", "", "\n\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := registration.SearchText(
				tt.first,
				tt.last,
				tt.document,
				tt.email,
			)
			if got != tt.want {
				t.Errorf(
					"SearchText(%q, %q, %q, %q) = %q, want %q",
					tt.first, tt.last, tt.document, tt.email, got, tt.want,
				)
			}
		})
	}
}

func TestAdminListSearchIgnoresCaseAndAccents(t *testing.T) {
	t.Parallel()

	all := []string{"33333333", "22222222", "11111111"}

	tests := []struct {
		name     string
		search   string
		wantDocs []string
	}{
		{"no accent", foldedLastName, all},
		{"upper case without an accent", "PEREZ", all},
		{"mixed case with an accent", "pÉr", all},
		{"upper case with an accent", "PÉREZ", all},
		{"the stored spelling", staffLastName, all},
		{"an email in upper case", "ANA@EXAMPLE", all},
		{"part of a document", "2222", []string{"22222222"}},
		{"a first and last name together", "ANA  Pérez", all},
		{"a last name before the first", "perez ana", all},
		{"no match", "lopez", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newStaffApp(t, newStaffJobs())
			cookie, _ := app.Login(t, auth.RoleReader)
			db := app.Server.DB()
			seedStaffListOrders(t, db, seedStaffForm(t, db))

			path := staffPath + "?q=" + url.QueryEscape(tt.search)
			if got := staffListDocs(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodGet,
						Path:   path,
						Body:   nil,
						Cookie: cookie,
					},
				),
			); !slices.Equal(
				got,
				tt.wantDocs,
			) {
				t.Errorf("GET %s = %v, want %v", path, got, tt.wantDocs)
			}
		})
	}
}

func TestAdminListMatchesEverySearchWord(t *testing.T) {
	t.Parallel()

	quispe := []string{"12345678"}

	tests := []struct {
		name     string
		search   string
		wantDocs []string
	}{
		{"no search", "", []string{"87654321", "12345678"}},
		{"words in order", "ana quispe", quispe},
		{"words in any order", "quispe ana", quispe},
		{"a name and a document", "quispe 1234", quispe},
		{"a name and an email", "quispe ANA@", quispe},
		{"words of two registrants", "ana lopez", []string{}},
		{"accents and case", "MARÍA Quíspe", quispe},
		{
			"ten words",
			"ana maria quispe 1234 ana maria quispe 1234 ana quispe",
			quispe,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newStaffApp(t, newStaffJobs())
			cookie, _ := app.Login(t, auth.RoleReader)
			db := app.Server.DB()
			form := seedStaffForm(t, db)
			seedStaffRegistrant(t, db, form, staffRegistrant{
				FirstName: "Ana María",
				LastName:  "Quispe",
				Document:  "12345678",
				Email:     "ana@example.com",
			})
			seedStaffRegistrant(t, db, form, staffRegistrant{
				FirstName: "Luis",
				LastName:  "López",
				Document:  "87654321",
				Email:     "luis@example.com",
			})

			path := staffPath + "?q=" + url.QueryEscape(tt.search)
			if got := staffListDocs(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodGet,
						Path:   path,
						Body:   nil,
						Cookie: cookie,
					},
				),
			); !slices.Equal(
				got,
				tt.wantDocs,
			) {
				t.Errorf("GET %s = %v, want %v", path, got, tt.wantDocs)
			}
		})
	}
}

func TestSearchFindsWhatEveryWritePathStored(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		register func(t *testing.T, a testApp) string
		search   string
	}{
		{
			"a public draft",
			func(t *testing.T, a testApp) string {
				t.Helper()

				form := a.seedForm(t, formWith(1, 0))
				a.createDraft(t, a.validBody(t, form))

				return "?status=DRAFT&q="
			},
			foldedLastName,
		},
		{
			"a staff registration",
			func(t *testing.T, a testApp) string {
				t.Helper()

				cookie, _ := a.Login(t, auth.RoleWriter)
				staffDecode(
					t,
					a.Do(
						t,
						apitest.Request{
							Method: http.MethodPost,
							Path:   staffPath,
							Body: staffCreate(
								seedStaffForm(t, a.Server.DB()),
							),
							Cookie: cookie,
						},
					),
				)

				return "?q="
			},
			"PEREZ",
		},
		{
			"a staff correction",
			func(t *testing.T, a testApp) string {
				t.Helper()

				cookie, _ := a.Login(t, auth.RoleWriter)
				form := seedStaffForm(t, a.Server.DB())
				orderID := seedStaffOrder(t, a.Server.DB(), form,
					staffPendingOrder())
				body := staffPerson(form)
				body.LastName = "Núñez"
				staffDecode(
					t,
					a.Do(
						t,
						apitest.Request{
							Method: http.MethodPatch,
							Path:   staffOrderPath(orderID, ""),
							Body:   body,
							Cookie: cookie,
						},
					),
				)

				return "?q="
			},
			"nunez",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			query := tt.register(t, app)
			cookie, _ := app.Login(t, auth.RoleReader)

			path := staffPath + query + url.QueryEscape(tt.search)

			got := staffListDocs(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodGet,
						Path:   path,
						Body:   nil,
						Cookie: cookie,
					},
				),
			)
			if len(got) != 1 {
				t.Errorf("GET %s = %v, want the one registration", path, got)
			}
		})
	}
}

func staffListDocs(t *testing.T, res apitest.Response) []string {
	t.Helper()

	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("list = %d %s, want 200", res.Status, res.Message)
	}

	var list staffListJSON
	if err := json.Unmarshal(res.Data, &list); err != nil {
		t.Fatalf("decode list %s: %v", res.Data, err)
	}

	docs := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		docs = append(docs, item.DocumentNumber)
	}

	return docs
}

type staffRegistrant struct {
	FirstName string
	LastName  string
	Document  string
	Email     string
}

// seedStaffRegistrant stores a pending order for the registrant, a second
// newer than the orders before it.
func seedStaffRegistrant(
	t *testing.T,
	db *sql.DB,
	form staffForm,
	registrant staffRegistrant,
) {
	t.Helper()

	orderID := seedStaffOrder(t, db, form, staffOrder{
		Status:    staffPending,
		Document:  registrant.Document,
		PaidCents: 0,
		Pending:   false,
	})
	staffExec(t, db, "UPDATE submissions SET search_text = ? WHERE id = "+
		"(SELECT submission_id FROM orders WHERE id = ?)",
		registration.SearchText(registrant.FirstName, registrant.LastName,
			registrant.Document, registrant.Email),
		orderID[:])
	staffExec(t, db, "UPDATE orders SET created_at = unixepoch() + "+
		"(SELECT COUNT(*) FROM orders) WHERE id = ?", orderID[:])
}
