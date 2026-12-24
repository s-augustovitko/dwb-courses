package registration

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

const (
	csvDateLayout = "02/01/2006"
	csvUTCOffset  = -5 * time.Hour
)

// AdminExport returns the filtered registrations as a CSV download for staff.
func (s server) AdminExport(c fiber.Ctx) error {
	var params listParams
	if err := c.Bind().Query(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().LgCtx(c)
	defer cancel()

	body, err := s.adminExport(ctx, params)
	if err != nil {
		return err
	}

	c.Attachment("inscripciones.csv")
	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")

	return c.Send(body)
}

func (s server) adminExport(
	ctx context.Context,
	params listParams,
) ([]byte, error) {
	args, err := exportRegistrationsArgs(params)
	if err != nil {
		return nil, err
	}

	rows, err := database.New(s.DB()).ExportRegistrations(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("export registrations: %w", err)
	}

	body, err := registrationCSV(rows)
	if err != nil {
		return nil, fmt.Errorf("write registrations csv: %w", err)
	}

	return body, nil
}

func exportRegistrationsArgs(
	params listParams,
) (database.ExportRegistrationsParams, error) {
	filters, err := registrationFiltersFromParams(params)
	if err != nil {
		return database.ExportRegistrationsParams{}, err
	}

	return database.ExportRegistrationsParams{
		FormID:      filters.FormID,
		Statuses:    filters.Statuses,
		SearchWords: filters.SearchWords,
	}, nil
}

func registrationCSV(rows []database.ExportRegistrationsRow) ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteString("\uFEFF")

	writer := csv.NewWriter(&buffer)

	if err := writer.Write(csvColumns()); err != nil {
		return nil, err
	}

	for _, row := range rows {
		if err := writer.Write(csvRegistrationRow(row)); err != nil {
			return nil, err
		}
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func csvRegistrationRow(row database.ExportRegistrationsRow) []string {
	return []string{
		csvText(row.FirstName + " " + row.LastName),
		csvText(row.FormTitle),
		csvText(row.IDTypeLabel),
		csvText(row.DocumentNumber),
		csvStatusLabel(row.Status),
		csvPaymentMethods(row.PaymentMethods),
		row.CurrencyCode,
		api.FormatAmount(row.TotalAmountCents),
		api.FormatAmount(row.TotalAmountCents - row.AmountPaidCents),
		api.FromUnix(row.CreatedAt).
			In(time.FixedZone("UTC-5", int(csvUTCOffset/time.Second))).
			Format(csvDateLayout),
	}
}

// csvText stops spreadsheets from running entered text as a formula (OWASP CSV
// injection): a cell starting with = + - @ tab or CR gets a leading quote.
func csvText(text string) string {
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
		return "'" + text
	}

	return text
}

func csvColumns() []string {
	return []string{
		"Nombre completo",
		"Curso",
		"Tipo de documento",
		"Número de documento",
		"Estado",
		"Tipo de pago",
		"Moneda",
		"Total",
		"Saldo",
		"Creada",
	}
}

func csvStatusLabel(status string) string {
	switch status {
	case statusDraft:
		return "Borrador"
	case statusPending:
		return "Pendiente"
	case statusPartiallyPaid:
		return "Pago parcial"
	case statusPaid:
		return "Pagado"
	case statusPartiallyRefunded:
		return "Reembolso parcial"
	case statusRefunded:
		return "Reembolsado"
	case statusCancelled:
		return "Cancelado"
	default:
		return status
	}
}

func csvPaymentMethodLabel(method string) string {
	switch method {
	case "ONLINE_PAYMENT":
		return "Pago en línea"
	case "CASH":
		return "Efectivo"
	case "BANK_TRANSFER":
		return "Transferencia"
	case "YAPE":
		return "Yape"
	case "PLIN":
		return "Plin"
	case methodRefund:
		return "Reembolso"
	case "OTHER":
		return "Otro"
	default:
		return method
	}
}

func csvPaymentMethods(methods string) string {
	if methods == "" {
		return ""
	}

	labels := strings.Split(methods, ",")
	for i, method := range labels {
		labels[i] = csvPaymentMethodLabel(method)
	}

	return strings.Join(labels, ", ")
}
