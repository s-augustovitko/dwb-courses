package validate

import (
	"github.com/go-playground/validator/v10"

	"dwb-courses/internal/config"
)

// StructValidator is the Fiber StructValidator backed by Validator.
type StructValidator struct {
	Validator *validator.Validate
}

// Validate validates a bound request struct.
func (v StructValidator) Validate(out any) error {
	return v.Validator.Struct(out)
}

// New returns the validator with the project's own tags registered.
func New(cfg *config.Config) *validator.Validate {
	v := validator.New()

	// RegisterValidation fails only on an empty tag or a nil function.
	_ = v.RegisterValidation("trimmed", isTrimmed)
	_ = v.RegisterValidation("singleline", isSingleLine)
	_ = v.RegisterValidation("multiline", isMultiLine)
	_ = v.RegisterValidation("emailaddress", isEmailAddress)
	_ = v.RegisterValidation("personname", isPersonName)
	_ = v.RegisterValidation("maxwords", hasMaxWords)
	_ = v.RegisterValidation("maxformids", hasMaxFormIDs(cfg))
	v.RegisterAlias("orderstatus", "oneof=DRAFT PENDING PARTIALLY_PAID PAID "+
		"PARTIALLY_REFUNDED REFUNDED CANCELLED")
	v.RegisterAlias("dialcode", "startswith=+,min=2,max=5")
	// Sent exactly when EmergencyContactPhone is.
	v.RegisterAlias("emergencydialcode", "required_with=EmergencyContactPhone,"+
		"excluded_without=EmergencyContactPhone,omitempty,dialcode")

	return v
}
