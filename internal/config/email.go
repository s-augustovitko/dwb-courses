package config

import (
	"github.com/matcornic/hermes/v2"

	"dwb-courses/internal/mail"
)

// MailSettings are the email settings the mail templates use.
func (c Config) MailSettings() mail.Settings {
	return mail.Settings{
		From:        c.Email.From,
		Reply:       c.Email.Reply,
		Greeting:    c.Email.Greeting,
		Signature:   c.Email.Signature,
		ButtonColor: c.Templates.PrimaryColor,
		ButtonText:  c.Templates.OnPrimaryColor,
		Product: hermes.Product{
			Name:        c.Email.Name,
			Link:        c.Email.Link,
			Logo:        c.Email.Header,
			Copyright:   c.Email.Copyright,
			TroubleText: c.Email.Troubleshoot,
		},
	}
}
