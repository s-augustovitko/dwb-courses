package idtypes

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

// ErrIncompleteOrder means an order update did not list every active id type.
var ErrIncompleteOrder = errors.New("the order must list every active id type")

// Router registers id type routes.
func Router(router fiber.Router, srv api.Server) {
	s := server{srv}
	r := router.Group("/id-type")

	r.Get("", auth.Guard(s, auth.PermissionRead, s.List))
	r.Get("/:id", auth.Guard(s, auth.PermissionRead, s.GetByID))

	r.Post("", auth.Guard(s, auth.PermissionWrite, s.Create))
	r.Put("/:id", auth.Guard(s, auth.PermissionWrite, s.Update))
	r.Patch("/order", auth.Guard(s, auth.PermissionWrite, s.UpdateOrder))

	r.Patch("/:id/active", auth.Guard(s, auth.PermissionAdmin, s.SetActive))
}

type server struct {
	api.Server
}

// CommonFields holds the id-type fields shared by create and update; requests
// embed it with validate:"validateFn=HoldsLetterDocuments".
type CommonFields struct {
	Label        string `json:"label"        validate:"required,max=100,trimmed,singleline"`
	MaxLen       int64  `json:"maxLen"       validate:"min=1,max=32"`
	AllowLetters bool   `json:"allowLetters"`
}

// HoldsLetterDocuments reports whether an id type that allows letters is long
// enough for the shortest lettered document.
func (f CommonFields) HoldsLetterDocuments() bool {
	return !f.AllowLetters || f.MaxLen >= validate.MinLetterDocumentLen
}

type idTypeResponse struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	SortOrder    int64  `json:"sortOrder"`
	AllowLetters bool   `json:"allowLetters"`
	MaxLen       int64  `json:"maxLen"`
}

func idTypeResFromDB(idType database.IDType) idTypeResponse {
	return idTypeResponse{
		ID:           api.UUIDString(idType.ID),
		Label:        idType.Label,
		SortOrder:    idType.SortOrder,
		AllowLetters: idType.AllowLetters,
		MaxLen:       idType.MaxLen,
	}
}
