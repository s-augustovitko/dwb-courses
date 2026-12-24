package mail

import "github.com/matcornic/hermes/v2"

// Settings are the sender address, texts and colors every email uses.
type Settings struct {
	From        string
	Reply       string
	Greeting    string
	Signature   string
	ButtonColor string
	ButtonText  string
	Product     hermes.Product
}

// Mailer bundles the email sender, the templating engine and the settings.
type Mailer struct {
	Sender
	*hermes.Hermes

	settings Settings
}

// NewMailer builds the templating engine around the given email sender.
func NewMailer(settings Settings, sender Sender) *Mailer {
	return &Mailer{
		Sender: sender,
		Hermes: &hermes.Hermes{
			Product:            settings.Product,
			Theme:              &hermes.Default{},
			TextDirection:      hermes.TDLeftToRight,
			DisableCSSInlining: false,
		},
		settings: settings,
	}
}
