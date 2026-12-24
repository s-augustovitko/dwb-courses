package auth

import (
	"context"
	"fmt"

	"github.com/matcornic/hermes/v2"

	"dwb-courses/internal/api"
	"dwb-courses/internal/mail"
)

type emailDataCreateUser struct {
	Email    string
	Name     string
	Password string
}

const createUserSubject = "¡Bienvenido a tu cuenta DWB Admin!"

func sendCreateUserEmail(
	ctx context.Context,
	deps api.MailDeps,
	userData emailDataCreateUser,
) error {
	err := deps.Mailer().SendEmail(ctx, mail.Content{
		To:      userData.Email,
		Subject: createUserSubject,
		Name:    userData.Name,
		Intros: []string{
			"¡Bienvenido a DWB Admin! " +
				"Estamos muy emocionados de tenerte a bordo",
		},
		Details: []hermes.Entry{
			{Key: "Usuario", Value: userData.Email},
			{Key: "Contraseña", Value: userData.Password},
		},
		Table:      nil,
		ActionText: "Entra a tu cuenta",
		Link:       deps.Cfg().Email.Link + api.AdminPath,
		QRPNG:      nil,
	})
	if err != nil {
		return fmt.Errorf("send welcome email: %w", err)
	}

	return nil
}
