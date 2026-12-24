package registration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

type listParams struct {
	FormID uuid.UUID `query:"formId"`
	// Repeated status query keys; none hides drafts.
	Statuses []string `query:"status"           validate:"max=7,unique,dive,orderstatus"`
	Search   string   `query:"q"                validate:"max=100,trimmed,singleline,maxwords=10"`
	Limit    int      `query:"limit,default:50" validate:"min=1,max=100"`
	Offset   int      `query:"offset"           validate:"min=0,max=1000000"`
}

type listItem struct {
	OrderID        string    `json:"orderId"`
	Status         string    `json:"status"`
	FormID         string    `json:"formId"`
	FormTitle      string    `json:"formTitle"`
	FirstName      string    `json:"firstName"`
	LastName       string    `json:"lastName"`
	DocumentNumber string    `json:"documentNumber"`
	Email          string    `json:"email"`
	CurrencyCode   string    `json:"currencyCode"`
	TotalCents     int64     `json:"totalCents"`
	PaidCents      int64     `json:"paidCents"`
	CreatedAt      time.Time `json:"createdAt"`
}

type listResponse struct {
	Items   []listItem `json:"items"`
	HasMore bool       `json:"hasMore"`
}

// AdminList returns registrations for staff, newest first, with optional form,
// status and text filters.
func (s server) AdminList(c fiber.Ctx) error {
	var params listParams
	if err := c.Bind().Query(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	out, err := s.adminList(ctx, params)
	if err != nil {
		return err
	}

	return api.Success(c, out)
}

func (s server) adminList(
	ctx context.Context,
	params listParams,
) (listResponse, error) {
	pageSize := int64(params.Limit)

	args, err := listRegistrationsArgs(params, pageSize)
	if err != nil {
		return listResponse{}, err
	}

	rows, err := database.New(s.DB()).ListRegistrations(ctx, args)
	if err != nil {
		return listResponse{}, fmt.Errorf("list registrations: %w", err)
	}

	hasMore := int64(len(rows)) > pageSize
	if hasMore {
		rows = rows[:pageSize]
	}

	items := make([]listItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, listItemFromDB(row))
	}

	return listResponse{Items: items, HasMore: hasMore}, nil
}

type registrationFilters struct {
	FormID   []byte
	Statuses sql.NullString
	// A JSON array of the folded search words, each of which must match.
	SearchWords sql.NullString
}

func registrationFiltersFromParams(
	params listParams,
) (registrationFilters, error) {
	filters := registrationFilters{
		FormID: nil,
		Statuses: sql.NullString{
			String: strings.Join(params.Statuses, ","),
			Valid:  len(params.Statuses) > 0,
		},
		SearchWords: sql.NullString{String: "", Valid: false},
	}

	if params.FormID != uuid.Nil {
		filters.FormID = params.FormID[:]
	}

	words := strings.Fields(FoldSearch(params.Search))
	if len(words) > 0 {
		wordsJSON, err := json.Marshal(words)
		if err != nil {
			return filters, fmt.Errorf("encode search words: %w", err)
		}

		filters.SearchWords = sql.NullString{
			String: string(wordsJSON),
			Valid:  true,
		}
	}

	return filters, nil
}

func listRegistrationsArgs(
	params listParams,
	pageSize int64,
) (database.ListRegistrationsParams, error) {
	filters, err := registrationFiltersFromParams(params)
	if err != nil {
		return database.ListRegistrationsParams{}, err
	}

	return database.ListRegistrationsParams{
		FormID:      filters.FormID,
		Statuses:    filters.Statuses,
		SearchWords: filters.SearchWords,
		PageLimit:   pageSize + 1,
		PageOffset:  int64(params.Offset),
	}, nil
}

func listItemFromDB(row database.ListRegistrationsRow) listItem {
	return listItem{
		OrderID:        api.UUIDString(row.OrderID),
		Status:         row.Status,
		FormID:         api.UUIDString(row.FormID),
		FormTitle:      row.FormTitle,
		FirstName:      row.FirstName,
		LastName:       row.LastName,
		DocumentNumber: row.DocumentNumber,
		Email:          row.Email,
		CurrencyCode:   row.CurrencyCode,
		TotalCents:     row.TotalAmountCents,
		PaidCents:      row.AmountPaidCents,
		CreatedAt:      api.FromUnix(row.CreatedAt),
	}
}
