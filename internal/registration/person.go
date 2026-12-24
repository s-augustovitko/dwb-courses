package registration

import (
	"database/sql"
	"regexp"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/countries"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

const (
	dayDuration        = 24 * time.Hour
	travelMonthsBack   = 3
	travelYearsForward = 1
)

var digitsPattern = regexp.MustCompile(`^[0-9]+$`)

// PersonFields is the registrant's personal data, exported because Bind().All
// skips unexported embedded fields.
type PersonFields struct {
	IDTypeID       uuid.UUID `json:"idTypeId"       validate:"required"`
	DocumentNumber string    `json:"documentNumber" validate:"required,max=32,alphanum,uppercase"`
	FirstName      string    `json:"firstName"      validate:"required,max=100,personname"`
	LastName       string    `json:"lastName"       validate:"required,max=100,personname"`
	CountryCode    string    `json:"countryCode"    validate:"required,dialcode"`
	PhoneNumber    string    `json:"phoneNumber"    validate:"required,number,min=6,max=15"`
	Email          string    `json:"email"          validate:"required,emailaddress,max=254"`

	ArrivalDate   *int64 `json:"arrivalDate"   validate:"omitempty,min=0"`
	DepartureDate *int64 `json:"departureDate" validate:"omitempty,min=0"`

	InsuranceProvider     *string `json:"insuranceProvider"     validate:"omitempty,max=100,trimmed,singleline"`
	InsurancePolicyNumber *string `json:"insurancePolicyNumber" validate:"omitempty,max=64,trimmed,singleline"`

	EmergencyContactName  *string `json:"emergencyContactName"  validate:"omitempty,max=100,personname"`
	EmergencyContactPhone *string `json:"emergencyContactPhone" validate:"omitempty,number,min=6,max=15"`
	EmergencyContactEmail *string `json:"emergencyContactEmail" validate:"omitempty,emailaddress,max=254"`

	EmergencyContactCountryCode *string `json:"emergencyContactCountryCode" validate:"emergencydialcode"`
}

// personRules is what the catalog, the id type and the clock allow
// in a registrant's data; stored is what the submission already holds.
type personRules struct {
	catalog *countries.Catalog
	idType  database.IDType
	now     time.Time
	stored  travelDates
}

type travelDates struct {
	arrival   sql.NullInt64
	departure sql.NullInt64
}

// applyRules checks what the request tags can't: dial codes, the document's id
// type and the travel dates. Sections the form hides are checked the same way.
func (p *PersonFields) applyRules(rules personRules) error {
	if !rules.catalog.IsDialCode(p.CountryCode) {
		return errDialCode
	}

	if !documentMatches(p.DocumentNumber, rules.idType) {
		return errDocumentFormat
	}

	if err := p.validateTravel(rules); err != nil {
		return err
	}

	return p.validateEmergencyContact(rules)
}

// documentMatches checks the length the id type allows, and digits only when
// it allows no letters.
func documentMatches(document string, idType database.IDType) bool {
	length := int64(len(document))

	if !idType.AllowLetters {
		return digitsPattern.MatchString(document) && length == idType.MaxLen
	}

	return length >= validate.MinLetterDocumentLen && length <= idType.MaxLen
}

// validateTravel checks the dates that were sent: arrival not after departure
// and each new date from 3 months back to 1 year ahead. Both are optional.
func (p *PersonFields) validateTravel(rules personRules) error {
	if p.ArrivalDate != nil && p.DepartureDate != nil &&
		*p.DepartureDate < *p.ArrivalDate {
		return errTravelDates
	}

	if p.ArrivalDate != nil &&
		!travelDateAllowed(*p.ArrivalDate, rules.stored.arrival, rules.now) {
		return errTravelDates
	}

	if p.DepartureDate != nil &&
		!travelDateAllowed(
			*p.DepartureDate,
			rules.stored.departure,
			rules.now,
		) {
		return errTravelDates
	}

	return nil
}

func travelDateAllowed(date int64, stored sql.NullInt64, now time.Time) bool {
	if stored.Valid && stored.Int64 == date {
		return true
	}

	today := now.UTC().Truncate(dayDuration)

	return date >= today.AddDate(0, -travelMonthsBack, 0).Unix() &&
		date <= today.AddDate(travelYearsForward, 0, 0).Unix()
}

func (p *PersonFields) validateEmergencyContact(rules personRules) error {
	if p.EmergencyContactCountryCode != nil &&
		!rules.catalog.IsDialCode(*p.EmergencyContactCountryCode) {
		return errDialCode
	}

	return nil
}

func nullString(value *string) sql.NullString {
	if value == nil || *value == "" {
		return sql.NullString{String: "", Valid: false}
	}

	return sql.NullString{String: *value, Valid: true}
}

func nullInt(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{Int64: 0, Valid: false}
	}

	return sql.NullInt64{Int64: *value, Valid: true}
}
