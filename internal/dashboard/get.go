package dashboard

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

const cacheKeyPrefix = "dashboard:"

type getParams struct {
	// Repeated formIds query keys; none means every form. Fiber's query
	// binder has no converter for []uuid.UUID, so they bind as strings.
	FormIDs []string `query:"formIds" validate:"maxformids,dive,uuid"`
}

type earning struct {
	CurrencyCode string `json:"currencyCode"`
	TotalCents   int64  `json:"totalCents"`
	PaidCents    int64  `json:"paidCents"`
}

type sessionCount struct {
	SessionID   string    `json:"sessionId"`
	Name        string    `json:"name"`
	SessionDate time.Time `json:"sessionDate"`
	FormTitle   string    `json:"formTitle"`
	Status      string    `json:"status"`
	People      int64     `json:"people"`
}

type mealCount struct {
	MealID            string    `json:"mealId"`
	Name              string    `json:"name"`
	MealDate          time.Time `json:"mealDate"`
	FormTitle         string    `json:"formTitle"`
	Status            string    `json:"status"`
	DietaryPreference string    `json:"dietaryPreference"`
	People            int64     `json:"people"`
}

type paymentTotal struct {
	CurrencyCode string `json:"currencyCode"`
	CurrencyName string `json:"currencyName"`
	Method       string `json:"method"`
	Status       string `json:"status"`
	AmountCents  int64  `json:"amountCents"`
}

type statusCount struct {
	Status string `json:"status"`
	People int64  `json:"people"`
}

type getResponse struct {
	Earnings []earning      `json:"earnings"`
	Statuses []statusCount  `json:"statuses"`
	Sessions []sessionCount `json:"sessions"`
	Meals    []mealCount    `json:"meals"`
	Payments []paymentTotal `json:"payments"`
	// MaxFormIDs is dashboard.max_form_ids, so the SPA's picker stops there.
	MaxFormIDs int `json:"maxFormIds"`
}

// Get returns the dashboard totals, cached per form filter.
func (s server) Get(c fiber.Ctx) error {
	var params getParams
	if err := c.Bind().Query(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	res, err := s.get(ctx, s.Logger(c), params)
	if err != nil {
		return err
	}

	res.MaxFormIDs = s.Cfg().Dashboard.MaxFormIDs

	return api.Success(c, res)
}

// get answers from the cache when it can, else loads the totals and caches
// them; a failing cache never fails the request.
func (s server) get(
	ctx context.Context,
	logger *slog.Logger,
	params getParams,
) (getResponse, error) {
	formIDs, err := hexFormIDs(params.FormIDs)
	if err != nil {
		return getResponse{}, err
	}

	cacheKey := cacheKeyPrefix + formIDs.String

	if res, ok := s.cached(logger, cacheKey); ok {
		return res, nil
	}

	res, err := loadResponse(ctx, database.New(s.DB()), formIDs)
	if err != nil {
		return getResponse{}, err
	}

	s.cache(logger, cacheKey, res)

	return res, nil
}

// cached returns the response stored under key, logging a failing cache.
func (s server) cached(logger *slog.Logger, key string) (getResponse, bool) {
	var res getResponse

	data, err := s.Storage().Get(key)
	if err != nil {
		logger.Warn("could not read cached dashboard", slog.Any("error", err))

		return res, false
	}

	if data == nil {
		return res, false
	}

	if err := json.Unmarshal(data, &res); err != nil {
		logger.Warn("could not decode cached dashboard", slog.Any("error", err))

		return res, false
	}

	return res, true
}

// cache stores res under key, logging a failing cache.
func (s server) cache(logger *slog.Logger, key string, res getResponse) {
	data, err := json.Marshal(res)
	if err != nil {
		logger.Warn("could not encode dashboard", slog.Any("error", err))

		return
	}

	err = s.Storage().Set(key, data, s.Cfg().Dashboard.CacheTTL)
	if err != nil {
		logger.Warn("could not cache dashboard", slog.Any("error", err))
	}
}

// hexFormIDs turns the UUID list into the sorted, deduplicated hex list the
// queries match on, so the same forms in any order share a cache entry.
func hexFormIDs(formIDs []string) (sql.NullString, error) {
	if len(formIDs) == 0 {
		return sql.NullString{String: "", Valid: false}, nil
	}

	ids := make([]string, 0, len(formIDs))

	for _, raw := range formIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			return sql.NullString{String: "", Valid: false},
				fmt.Errorf("parse form id %q: %w", raw, err)
		}

		ids = append(ids, hex.EncodeToString(id[:]))
	}

	slices.Sort(ids)

	return sql.NullString{
		String: strings.Join(slices.Compact(ids), ","),
		Valid:  true,
	}, nil
}

func loadResponse(
	ctx context.Context,
	q *database.Queries,
	formIDs sql.NullString,
) (getResponse, error) {
	earningRows, err := q.DashboardEarnings(ctx, formIDs)
	if err != nil {
		return getResponse{}, fmt.Errorf("load dashboard earnings: %w", err)
	}

	statusRows, err := q.DashboardStatusCounts(ctx, formIDs)
	if err != nil {
		return getResponse{}, fmt.Errorf("load dashboard statuses: %w", err)
	}

	sessionRows, err := q.DashboardSessionCounts(ctx, formIDs)
	if err != nil {
		return getResponse{}, fmt.Errorf("load dashboard sessions: %w", err)
	}

	mealRows, err := q.DashboardMealCounts(ctx, formIDs)
	if err != nil {
		return getResponse{}, fmt.Errorf("load dashboard meals: %w", err)
	}

	paymentRows, err := q.DashboardPaymentTotals(ctx, formIDs)
	if err != nil {
		return getResponse{}, fmt.Errorf("load dashboard payments: %w", err)
	}

	return getResponse{
		Earnings: mapRows(earningRows, earningFromDB),
		Statuses: mapRows(statusRows, statusCountFromDB),
		Sessions: mapRows(sessionRows, sessionCountFromDB),
		Meals:    mapRows(mealRows, mealCountFromDB),
		Payments: mapRows(paymentRows, paymentTotalFromDB),
		// Get sets it from the config, so the cache never holds a stale one.
		MaxFormIDs: 0,
	}, nil
}

func mapRows[Row, Item any](rows []Row, fromDB func(Row) Item) []Item {
	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, fromDB(row))
	}

	return items
}

func earningFromDB(row database.DashboardEarningsRow) earning {
	return earning{
		CurrencyCode: row.CurrencyCode,
		TotalCents:   row.TotalAmountCents,
		PaidCents:    row.AmountPaidCents,
	}
}

func statusCountFromDB(row database.DashboardStatusCountsRow) statusCount {
	return statusCount{
		Status: row.Status,
		People: row.People,
	}
}

func sessionCountFromDB(row database.DashboardSessionCountsRow) sessionCount {
	return sessionCount{
		SessionID:   api.UUIDString(row.SessionID),
		Name:        row.Name,
		SessionDate: api.FromUnix(row.SessionDate),
		FormTitle:   row.FormTitle,
		Status:      row.Status,
		People:      row.People,
	}
}

func mealCountFromDB(row database.DashboardMealCountsRow) mealCount {
	return mealCount{
		MealID:            api.UUIDString(row.MealID),
		Name:              row.Name,
		MealDate:          api.FromUnix(row.MealDate),
		FormTitle:         row.FormTitle,
		Status:            row.Status,
		DietaryPreference: row.DietaryPreference.String,
		People:            row.People,
	}
}

func paymentTotalFromDB(row database.DashboardPaymentTotalsRow) paymentTotal {
	return paymentTotal{
		CurrencyCode: row.CurrencyCode,
		CurrencyName: row.CurrencyName,
		Method:       row.Method,
		Status:       row.Status,
		AmountCents:  row.AmountCents,
	}
}
