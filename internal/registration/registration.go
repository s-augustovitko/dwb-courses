package registration

import (
	"errors"
	"fmt"
	"sync"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/config"
)

// Order statuses; the SQL queries and the orders.status CHECK use the same
// literals.
const (
	statusDraft             = "DRAFT"
	statusPending           = "PENDING"
	statusPartiallyPaid     = "PARTIALLY_PAID"
	statusPaid              = "PAID"
	statusPartiallyRefunded = "PARTIALLY_REFUNDED"
	statusRefunded          = "REFUNDED"
	statusCancelled         = "CANCELLED"
)

// Currencies a registration can be paid online in.
const (
	currencyPEN = "PEN"
	currencyUSD = "USD"
)

// WebhookPath is where Culqi posts its events; it needs no JSON content type.
const WebhookPath = "/public/webhooks/culqi"

// methodRefund is the payments.method of a refund.
const methodRefund = "REFUND"

// Errors returned by the registration logic.
var (
	ErrOrderCancelled = errors.New("the order is cancelled")
	ErrNotDraft       = errors.New(
		"the registration is not an editable draft",
	)
	ErrNotEditable  = errors.New("the registration cannot be changed now")
	ErrNotSubmitted = errors.New("the registration was not submitted")
	ErrNotPayable   = errors.New(
		"the registration cannot be paid online now",
	)
	ErrFormClosed       = errors.New("the form no longer takes registrations")
	ErrTooManyAttempts  = errors.New("too many online payment attempts")
	ErrInvalidPerson    = errors.New("invalid registrant data")
	ErrInvalidSelection = errors.New("invalid selection")
	ErrKeyTaken         = errors.New(
		"the document is held by another registration",
	)
	ErrDraftOtherEmail = errors.New(
		"the draft holding the document has another email",
	)
	ErrInvalidWebhook = errors.New("invalid webhook body")
	ErrCartChanged    = errors.New(
		"the draft total changed with the current prices",
	)
	ErrSelectionChanged = errors.New(
		"items or a donation no longer offered were removed from the draft",
	)
)

// The specific reasons behind ErrInvalidPerson and ErrInvalidSelection.
var (
	errInactiveIDType = fmt.Errorf(
		"%w: id type is not active",
		ErrInvalidPerson,
	)
	errDocumentFormat = fmt.Errorf(
		"%w: document number does not match the id type",
		ErrInvalidPerson,
	)
	errDialCode    = fmt.Errorf("%w: unknown dial code", ErrInvalidPerson)
	errTravelDates = fmt.Errorf("%w: invalid travel dates", ErrInvalidPerson)

	errNoItems = fmt.Errorf(
		"%w: no session or meal selected",
		ErrInvalidSelection,
	)
	errNoSession = fmt.Errorf(
		"%w: no session selected on a form with session selection",
		ErrInvalidSelection,
	)
	errItemNotOffered = fmt.Errorf(
		"%w: item is not an active item of the form",
		ErrInvalidSelection,
	)
	errItemNotPriced = fmt.Errorf(
		"%w: item has no price in the order currency",
		ErrInvalidSelection,
	)
	errDietaryRequired = fmt.Errorf(
		"%w: a dietary preference is required with meals",
		ErrInvalidSelection,
	)
	errDonation = fmt.Errorf(
		"%w: donation not allowed or above the maximum",
		ErrInvalidSelection,
	)
	errAudience = fmt.Errorf(
		"%w: currency does not match the audience",
		ErrInvalidSelection,
	)
	errDiscountsExceedItems = fmt.Errorf(
		"%w: discounts exceed the sessions and meals subtotal",
		ErrInvalidSelection,
	)
)

// Errors that never leave the package.
var (
	errCurrencyMismatch = errors.New(
		"charge currency differs from the order currency",
	)
	errTokenMoved = errors.New("order token moved meanwhile")
	// errRepriceUnchanged rolls back a reprice that kept the total, or of a
	// non-draft.
	errRepriceUnchanged = errors.New("reprice kept the total")
)

// Router registers the public registration routes and the staff routes.
func Router(router fiber.Router, srv api.Server) {
	s := server{
		Server: srv,
		locks:  api.NewKeyedLock(),
		attempts: &attemptCounter{
			mu:      sync.Mutex{},
			limit:   srv.Cfg().Registration.MaxChargeAttempts,
			window:  srv.Cfg().Registration.ChargeAttemptWindow,
			entries: map[string]attemptEntry{},
		},
	}
	s.publicRoutes(router)
	s.adminRoutes(router)
}

// publicRoutes registers the unauthenticated, rate-limited routes.
func (s server) publicRoutes(router fiber.Router) {
	public := router.Group(
		"/public/registration",
		api.RateLimiter(
			s,
			"registration",
			s.Cfg().RateLimit.PublicRegistrationIP,
		),
	)

	public.Post("", s.Create)
	public.Get("/:token", s.Get)
	public.Put("/:token", s.Update)
	public.Post("/:token/submit", s.Submit)
	public.Post(
		"/:token/pay",
		api.RateLimiter(s, "pay", s.Cfg().RateLimit.PaymentIP),
		s.Pay)
	public.Get("/:token/qr", s.QR)

	router.Post(
		WebhookPath,
		api.RateLimiter(s, "webhook", s.Cfg().RateLimit.WebhookIP),
		s.CulqiWebhook,
	)

	router.Get(
		"/public/payment/config",
		api.RateLimiter(s, "payconfig", s.Cfg().RateLimit.PaymentConfigIP),
		s.PaymentConfig,
	)
}

func (s server) adminRoutes(router fiber.Router) {
	staff := router.Group("/registration")

	staff.Get("",
		auth.Guard(s, auth.PermissionRead, s.AdminList))
	staff.Get("/export",
		auth.Guard(s, auth.PermissionRead, s.AdminExport))
	staff.Get("/:id",
		auth.Guard(s, auth.PermissionRead, s.AdminGet))

	staff.Post("",
		auth.Guard(s, auth.PermissionWrite, s.AdminCreate))
	staff.Patch("/:id",
		auth.Guard(s, auth.PermissionWrite, s.AdminUpdatePerson))
	staff.Put("/:id/items",
		auth.Guard(s, auth.PermissionWrite, s.AdminEditItems))
	staff.Put("/:id/donation",
		auth.Guard(s, auth.PermissionWrite, s.AdminEditDonation))
	staff.Post("/:id/discounts",
		auth.Guard(s, auth.PermissionWrite, s.AdminAddDiscount))
	staff.Delete(
		"/:id/discounts/:lineId",
		auth.Guard(s, auth.PermissionWrite, s.AdminRemoveDiscount))
	staff.Post("/:id/payments",
		auth.Guard(s, auth.PermissionWrite, s.AdminAddPayment))

	staff.Post("/:id/refunds",
		auth.Guard(s, auth.PermissionAdmin, s.AdminAddRefund))
	staff.Post("/:id/cancel",
		auth.Guard(s, auth.PermissionAdmin, s.AdminCancel))
}

// TokenPath is the bearer token identifying a registration in the :token param.
type TokenPath struct {
	Token string `uri:"token" validate:"required,len=43,base64rawurl"`
}

// RegistrantURL is the registrant's page for a public bearer token.
func RegistrantURL(cfg *config.Config, token string) string {
	return cfg.Email.Link + "/registrations/" + token
}

type server struct {
	api.Server

	locks    *api.KeyedLock
	attempts *attemptCounter
}

// Staff errors.
var (
	ErrOverrideNotAdded = errors.New(
		"price override for an item the request does not add",
	)
	ErrDiscountNotManual = errors.New(
		"not an active OTHER discount of the form",
	)
	ErrDiscountLineNotFound = errors.New("discount line not found")
	ErrDiscountAutomatic    = errors.New(
		"automatic discounts follow the selection",
	)
	ErrMoneyNotConfirmed = errors.New(
		"cancelling an order with money received needs confirmation",
	)
	ErrPaidChanged = errors.New(
		"the amount paid changed since the request was made",
	)
	ErrAboveBalance = errors.New("payment above the balance")
	ErrAboveNetPaid = errors.New("refund above the net amount paid")
)
