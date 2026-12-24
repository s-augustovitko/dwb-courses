package registration_test

import (
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/registration"
)

type staffPersonBody struct {
	IDTypeID       uuid.UUID `json:"idTypeId"`
	DocumentNumber string    `json:"documentNumber"`
	FirstName      string    `json:"firstName"`
	LastName       string    `json:"lastName"`
	CountryCode    string    `json:"countryCode"`
	PhoneNumber    string    `json:"phoneNumber"`
	Email          string    `json:"email"`
}

func TestAdminUpdatePersonCorrectsTheData(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		change    func(*staffPersonBody)
		wantFirst string
		wantDoc   string
		wantEmail string
	}{
		{
			"a Unicode name and new email",
			func(b *staffPersonBody) {
				b.FirstName = "José Ñandú"
				b.Email = "jose.n@example.com"
			},
			"José Ñandú", testDocument, "jose.n@example.com",
		},
		{
			"a new document",
			func(b *staffPersonBody) { b.DocumentNumber = "87654321" },
			staffFirstName, "87654321", testEmail,
		},
		{
			"the same data",
			func(*staffPersonBody) {},
			staffFirstName, testDocument, testEmail,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			orderID := seedStaffOrder(
				t,
				app.Server.DB(),
				form,
				staffPendingOrder(),
			)
			body := staffPerson(form)
			tt.change(&body)

			view := staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPatch,
						Path:   staffOrderPath(orderID, ""),
						Body:   body,
						Cookie: cookie,
					},
				),
			)

			if view.FirstName != tt.wantFirst || view.Document != tt.wantDoc ||
				view.Email != tt.wantEmail {
				t.Errorf("update %+v = %q %q %q, want %q %q %q", body,
					view.FirstName, view.Document, view.Email,
					tt.wantFirst, tt.wantDoc, tt.wantEmail)
			}
		})
	}
}

func TestAdminUpdatePersonRejects(t *testing.T) {
	t.Parallel()

	cancelled := staffOrder{
		Status:    staffCancelled,
		Document:  testDocument,
		PaidCents: 0,
		Pending:   false,
	}

	tests := []struct {
		name        string
		order       staffOrder
		change      func(*staffPersonBody)
		wantStatus  int
		wantMessage api.ErrorType
		send        func(body any) any
	}{
		{
			"a document another registration holds", staffPendingOrder(),
			func(b *staffPersonBody) { b.DocumentNumber = "11111111" },
			http.StatusConflict, api.ErrorTypeConflict,
			sendBody,
		},
		{
			"a DNI with letters", staffPendingOrder(),
			func(b *staffPersonBody) { b.DocumentNumber = "12A45678" },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			staffCaseUnknownIDType, staffPendingOrder(),
			func(b *staffPersonBody) { b.IDTypeID = uuid.New() },
			http.StatusNotFound, api.ErrorTypeNotFound,
			sendBody,
		},
		{
			"an unknown dial code", staffPendingOrder(),
			func(b *staffPersonBody) { b.CountryCode = "+999" },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a name with digits", staffPendingOrder(),
			func(b *staffPersonBody) { b.FirstName = "Ana2" },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an untrimmed name", staffPendingOrder(),
			func(b *staffPersonBody) { b.FirstName = "Ana " },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an uppercase email", staffPendingOrder(),
			func(b *staffPersonBody) { b.Email = "Ana@example.com" },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a lowercase document", staffPendingOrder(),
			func(b *staffPersonBody) { b.DocumentNumber = "ab123456" },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an invalid email", staffPendingOrder(),
			func(b *staffPersonBody) { b.Email = "ana" },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			staffCaseCancelled, cancelled,
			func(*staffPersonBody) {},
			http.StatusConflict, api.ErrorTypeConflict,
			sendBody,
		},
		{
			staffCaseMalformed, staffPendingOrder(),
			func(*staffPersonBody) {},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendMalformed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			db := app.Server.DB()
			orderID := seedStaffOrder(t, db, form, tt.order)
			seedStaffOrder(t, db, form, staffOrder{
				Status:    staffPending,
				Document:  "11111111",
				PaidCents: 0,
				Pending:   false,
			})
			body := staffPerson(form)
			tt.change(&body)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodPatch,
					Path:   staffOrderPath(orderID, ""),
					Body:   tt.send(body),
					Cookie: cookie,
				},
			)
			staffWantError(
				t,
				res,
				staffWant{tt.name, tt.wantStatus, tt.wantMessage},
			)
		})
	}
}

func TestAdminUpdatePersonAcceptsADeactivatedStoredIDType(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	db := app.Server.DB()
	orderID := seedStaffOrder(t, db, form, staffPendingOrder())
	staffExec(t, db, "UPDATE id_types SET is_active = FALSE WHERE id = ?",
		form.DNI[:])

	view := staffDecode(
		t,
		app.Do(
			t,
			apitest.Request{
				Method: http.MethodPatch,
				Path:   staffOrderPath(orderID, ""),
				Body:   staffPerson(form),
				Cookie: cookie,
			},
		),
	)

	if view.IDTypeLabel != staffDNILabel {
		t.Errorf("id type after update = %q, want DNI", view.IDTypeLabel)
	}
}

// storedSections is what a submission holds in the sections a form can hide.
type storedSections struct {
	Arrival, Departure         sql.NullInt64
	Provider, Policy           sql.NullString
	Contact, Phone, Code, Mail sql.NullString
}

func loadSections(
	t *testing.T,
	db *sql.DB,
	orderID uuid.UUID,
) storedSections {
	t.Helper()

	var got storedSections
	if err := db.QueryRowContext(
		t.Context(),
		"SELECT s.arrival_date, s.departure_date, s.insurance_provider, "+
			"s.insurance_policy_number, s.emergency_contact_name, "+
			"s.emergency_contact_phone, s.emergency_contact_country_code, "+
			"s.emergency_contact_email FROM submissions s "+
			"JOIN orders o ON o.submission_id = s.id WHERE o.id = ?",
		orderID[:],
	).Scan(
		&got.Arrival, &got.Departure, &got.Provider, &got.Policy,
		&got.Contact, &got.Phone, &got.Code, &got.Mail,
	); err != nil {
		t.Fatalf("load sections of %s: %v", orderID, err)
	}

	return got
}

func TestAdminUpdatePersonKeepsWhatTheFormHides(t *testing.T) {
	t.Parallel()

	text := func(value string) sql.NullString {
		return sql.NullString{String: value, Valid: true}
	}
	travel := sql.NullInt64{Int64: 1700000000, Valid: true}
	full := storedSections{
		Arrival: travel, Departure: travel,
		Provider: text("Rímac"), Policy: text("P-1"),
		Contact: text("Luis"), Phone: text("988888888"),
		Code: text("+51"), Mail: text("luis@example.com"),
	}

	noTravel, noInsurance, noContact := full, full, full
	noTravel.Arrival = sql.NullInt64{Int64: 0, Valid: false}
	noTravel.Departure = noTravel.Arrival
	noInsurance.Provider = sql.NullString{String: "", Valid: false}
	noInsurance.Policy = noInsurance.Provider
	noContact.Contact = noInsurance.Provider
	noContact.Phone = noInsurance.Provider
	noContact.Code = noInsurance.Provider
	noContact.Mail = noInsurance.Provider

	// The body leaves every section empty, so only a shown one is cleared.
	tests := []struct {
		name string
		show string
		want storedSections
	}{
		{"every section hidden", "is_enabled", full},
		{"travel dates shown", "show_arrival_and_departure", noTravel},
		{"insurance shown", "show_insurance", noInsurance},
		{"emergency contact shown", "show_emergency_contact", noContact},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			db := app.Server.DB()
			orderID := seedStaffOrder(t, db, form, staffPendingOrder())
			staffExec(t, db, "UPDATE forms SET "+tt.show+" = TRUE")
			staffExec(
				t, db,
				"UPDATE submissions SET arrival_date = ?, "+
					"departure_date = ?, insurance_provider = ?, "+
					"insurance_policy_number = ?, emergency_contact_name = ?, "+
					"emergency_contact_phone = ?, "+
					"emergency_contact_country_code = ?, "+
					"emergency_contact_email = ?",
				full.Arrival, full.Departure, full.Provider, full.Policy,
				full.Contact, full.Phone, full.Code, full.Mail,
			)

			staffDecode(t, app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   staffOrderPath(orderID, ""),
				Body:   staffPerson(form),
				Cookie: cookie,
			}))

			if got := loadSections(t, db, orderID); got != tt.want {
				t.Errorf("sections after update = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAdminUpdatePersonReplacesTheLinkOfAChangedEmail(t *testing.T) {
	t.Parallel()

	confirmation := queuedConfirmation{
		orderID: uuid.Nil,
		kind:    registration.ConfirmationRegistered,
	}

	tests := []struct {
		name       string
		email      string
		jobsErr    error
		wantStatus int
		wantOld    int
		wantQueued []queuedConfirmation
	}{
		{
			"a new email", "ana.nueva@example.com", nil,
			http.StatusOK, http.StatusNotFound,
			[]queuedConfirmation{confirmation},
		},
		{"the same email", testEmail, nil, http.StatusOK, http.StatusOK, nil},
		{
			"an email job that cannot be queued",
			"ana.nueva@example.com", errors.New("queue down"),
			http.StatusInternalServerError, http.StatusOK, nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			cookie, _ := app.Login(t, auth.RoleWriter)
			form := app.seedForm(t, formWith(1, 0))
			draft := app.validBody(t, form)
			created := app.createDraft(t, draft)
			orderID := uuid.MustParse(created.Cart.OrderID)

			app.exec(t, "UPDATE orders SET status = 'PENDING'")
			app.jobs.fail(tt.jobsErr)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   staffOrderPath(orderID, ""),
				Body: staffPersonBody{
					IDTypeID:       draft.IDTypeID,
					DocumentNumber: draft.DocumentNumber,
					FirstName:      draft.FirstName,
					LastName:       draft.LastName,
					CountryCode:    draft.CountryCode,
					PhoneNumber:    draft.PhoneNumber,
					Email:          tt.email,
				},
				Cookie: cookie,
			})
			old := app.get(t, publicPath+"/"+created.Token)

			want := slices.Clone(tt.wantQueued)
			for i := range want {
				want[i].orderID = orderID
			}

			queued := app.jobs.confirmations()
			if res.Status != tt.wantStatus || old.Status != tt.wantOld ||
				!slices.Equal(queued, want) {
				t.Errorf(
					"update email to %s = %d, old link %d, queued %+v; "+
						"want %d, %d, %+v",
					tt.email, res.Status, old.Status, queued,
					tt.wantStatus, tt.wantOld, want,
				)
			}
		})
	}
}

func staffPerson(form staffForm) staffPersonBody {
	return staffPersonBody{
		IDTypeID:       form.DNI,
		DocumentNumber: testDocument,
		FirstName:      staffFirstName,
		LastName:       staffLastName,
		CountryCode:    "+51",
		PhoneNumber:    "999999999",
		Email:          testEmail,
	}
}
