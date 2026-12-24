package registration_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/database"
	"dwb-courses/internal/registration"
)

const (
	staffCSVHeader = "Nombre completo,Curso,Tipo de documento," +
		"Número de documento,Estado,Tipo de pago,Moneda,Total,Saldo,Creada\n"
	staffBOM = "\uFEFF"

	// 2024-01-01 03:00 UTC is still 31/12/2023 in Lima.
	staffNewYearUTC = 1_704_078_000
)

func TestAdminExportAnswersTheFilteredCSV(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		query    string
		wantBody string
	}{
		{
			"no filter hides drafts",
			"",
			staffBOM + staffCSVHeader +
				"Ana Pérez,Curso,DNI,33333333,Cancelado,,PEN,100.00,100.00,14/11/2023\n" +
				"Ana Pérez,Curso,DNI,22222222,Pagado,Efectivo,PEN,100.00,0.00,14/11/2023\n" +
				"Ana Pérez,Curso,DNI,11111111,Pendiente,,PEN,100.00,100.00,14/11/2023\n",
		},
		{
			"a status and a search",
			"?status=PAID&status=PENDING&q=1111",
			staffBOM + staffCSVHeader +
				"Ana Pérez,Curso,DNI,11111111,Pendiente,,PEN,100.00,100.00,14/11/2023\n",
		},
		{
			"every search word in any order",
			"?q=" + url.QueryEscape("2222 pérez ANA"),
			staffBOM + staffCSVHeader +
				"Ana Pérez,Curso,DNI,22222222,Pagado,Efectivo,PEN,100.00,0.00,14/11/2023\n",
		},
		{
			"no match keeps the header",
			"?q=zzz",
			staffBOM + staffCSVHeader,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newStaffApp(t, newStaffJobs())
			cookie, _ := app.Login(t, auth.RoleReader)
			db := app.Server.DB()
			seedStaffListOrders(t, db, seedStaffForm(t, db))

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
				staffPath+"/export"+tt.query, http.NoBody)
			req.AddCookie(cookie)

			res, err := app.Fiber.Test(req, fiber.TestConfig{
				Timeout: 0, FailOnTimeout: false,
			})
			if err != nil {
				t.Fatalf("GET export%s error = %v", tt.query, err)
			}

			defer func() { _ = res.Body.Close() }()

			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatalf("read export body: %v", err)
			}

			contentType := res.Header.Get(fiber.HeaderContentType)
			disposition := res.Header.Get(fiber.HeaderContentDisposition)

			if res.StatusCode != http.StatusOK ||
				contentType != "text/csv; charset=utf-8" ||
				disposition != `attachment; filename="inscripciones.csv"` {
				t.Errorf(
					"GET export%s = %d %q %q, want 200 text/csv attachment",
					tt.query,
					res.StatusCode,
					contentType,
					disposition,
				)
			}

			if string(body) != tt.wantBody {
				t.Errorf("GET export%s body = %q, want %q",
					tt.query, body, tt.wantBody)
			}
		})
	}
}

func TestAdminExportRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
	}{
		{"an unknown status", "?status=LOST"},
		{
			"a search of eleven words",
			"?q=" + strings.TrimSuffix(strings.Repeat("a+", 11), "+"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, _ := staffAdmin(t)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodGet,
					Path:   staffPath + "/export" + tt.query,
					Body:   nil,
					Cookie: cookie,
				},
			)
			staffWantError(
				t,
				res,
				staffWant{
					tt.name,
					http.StatusBadRequest,
					api.ErrorTypeBadRequest,
				},
			)
		})
	}
}

func TestRegistrationCSVEscapesEveryField(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		row     database.ExportRegistrationsRow
		wantRow string
	}{
		{
			"commas, quotes and newlines are quoted",
			staffCSVRow("Ana, \"la\"", "Pérez\nRuiz", "Curso, 2024", ""),
			"\"Ana, \"\"la\"\" Pérez\nRuiz\",\"Curso, 2024\",DNI,12345678," +
				"Pagado,,PEN,-1.50,-1.50,31/12/2023\n",
		},
		{
			"Unicode is kept",
			staffCSVRow("José Ñandú", "Müller Øster", "Retiro", "CASH,YAPE"),
			"José Ñandú Müller Øster,Retiro,DNI,12345678,Pagado,\"Efectivo, Yape\"," +
				"PEN,-1.50,-1.50,31/12/2023\n",
		},
		{
			"a formula in every text cell is neutralized",
			staffCSVRowWith("=cmd|' /C calc'!A0", "+1", "@SUM(A1)", "-2+3"),
			"'=cmd|' /C calc'!A0 +1,'@SUM(A1),DNI,'-2+3,Pagado,,PEN,-1.50," +
				"-1.50,31/12/2023\n",
		},
		{
			"a leading plus is neutralized",
			staffCSVRow("+51 999", "Pérez", "Curso", ""),
			"'+51 999 Pérez,Curso,DNI,12345678,Pagado,,PEN,-1.50,-1.50,31/12/2023\n",
		},
		{
			"a leading minus is neutralized",
			staffCSVRow("-1+1", "Pérez", "Curso", ""),
			"'-1+1 Pérez,Curso,DNI,12345678,Pagado,,PEN,-1.50,-1.50,31/12/2023\n",
		},
		{
			"a leading tab is neutralized",
			staffCSVRow("\t=1", "Pérez", "Curso", ""),
			"'\t=1 Pérez,Curso,DNI,12345678,Pagado,,PEN,-1.50,-1.50,31/12/2023\n",
		},
		{
			"a leading carriage return is neutralized",
			staffCSVRow("\r=1", "Pérez", "Curso", ""),
			"\"'\r=1 Pérez\",Curso,DNI,12345678,Pagado,,PEN,-1.50,-1.50," +
				"31/12/2023\n",
		},
		{
			"a trigger character after the first one is kept",
			staffCSVRow("Ana=1", "Pérez-Ruiz", "Curso +1", ""),
			"Ana=1 Pérez-Ruiz,Curso +1,DNI,12345678,Pagado,,PEN,-1.50,-1.50," +
				"31/12/2023\n",
		},
		{
			"an empty title stays empty",
			staffCSVRow("Ana", "Pérez", "", ""),
			"Ana Pérez,,DNI,12345678,Pagado,,PEN,-1.50,-1.50,31/12/2023\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := registration.RegistrationCSV(
				[]database.ExportRegistrationsRow{tt.row})
			if err != nil {
				t.Fatalf("RegistrationCSV(%+v) error = %v", tt.row, err)
			}

			want := staffBOM + staffCSVHeader + tt.wantRow
			if string(got) != want {
				t.Errorf(
					"RegistrationCSV(%+v) = %q, want %q",
					tt.row,
					got,
					want,
				)
			}
		})
	}
}

func TestCSVLabelsTranslateKnownValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		methods string
		status  string
		want    string
	}{
		{"no payments", "", staffPending, " | Pendiente"},
		{
			"several methods",
			"CASH,BANK_TRANSFER,REFUND",
			staffPartiallyRefunded,
			"Efectivo, Transferencia, Reembolso | Reembolso parcial",
		},
		{
			"online and other",
			"ONLINE_PAYMENT,PLIN,OTHER",
			staffPartiallyPaid,
			"Pago en línea, Plin, Otro | Pago parcial",
		},
		{"unknown values pass through", "GIFT", "LOST", "GIFT | LOST"},
		{"every status label", "", staffDraft, " | Borrador"},
		{"refunded", "", staffRefunded, " | Reembolsado"},
		{"cancelled", "", staffCancelled, " | Cancelado"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := registration.CSVPaymentMethods(tt.methods) + " | " +
				registration.CSVStatusLabel(tt.status)
			if got != tt.want {
				t.Errorf("labels(%q, %q) = %q, want %q",
					tt.methods, tt.status, got, tt.want)
			}
		})
	}
}

func staffCSVRowWith(
	first, last, title, document string,
) database.ExportRegistrationsRow {
	row := staffCSVRow(first, last, title, "")
	row.DocumentNumber = document

	return row
}

func staffCSVRow(
	first, last, title, methods string,
) database.ExportRegistrationsRow {
	return database.ExportRegistrationsRow{
		Status:           staffPaid,
		CurrencyCode:     pen,
		CreatedAt:        staffNewYearUTC,
		FormTitle:        title,
		FirstName:        first,
		LastName:         last,
		IDTypeLabel:      staffDNILabel,
		DocumentNumber:   testDocument,
		TotalAmountCents: -150,
		AmountPaidCents:  0,
		PaymentMethods:   methods,
	}
}
