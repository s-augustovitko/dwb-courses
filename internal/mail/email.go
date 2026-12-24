package mail

import (
	"context"
	"fmt"
	"strings"

	"github.com/matcornic/hermes/v2"
)

const (
	// AmountColumn is the summary table column that is right-aligned.
	AmountColumn = "Monto"
	// NameColumn is the summary table column holding the line description.
	NameColumn = "Concepto"
	// QRMarker is replaced by the embedded QR image when content carries one.
	QRMarker = "[[QR]]"

	qrContentID = "qr"
	qrImageHTML = `<img src="cid:qr" alt="Código QR" width="240" ` +
		`height="240" style="display:block;margin:0 auto" />`
)

// Content describes an email: greeting, intros, optional key-value details,
// summary table, call-to-action button (when Link is set) and QR image.
type Content struct {
	To         string
	Subject    string
	Name       string
	Intros     []string
	Details    []hermes.Entry
	Table      [][]hermes.Entry
	ActionText string
	Link       string
	QRPNG      []byte
}

// SendEmail renders content with the email template and sends it.
func (m *Mailer) SendEmail(ctx context.Context, content Content) error {
	html, err := m.render(content)
	if err != nil {
		return err
	}

	err = m.Send(ctx, Message{
		From:         m.settings.From,
		To:           content.To,
		Subject:      content.Subject,
		HTML:         html,
		InlineImages: qrInlineImages(content.QRPNG),
	})
	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}

	return nil
}

func (m *Mailer) render(content Content) (string, error) {
	var table hermes.Table
	if content.Table != nil {
		table = hermes.Table{
			Data: content.Table,
			Columns: hermes.Columns{
				CustomWidth:     map[string]string{},
				CustomAlignment: map[string]string{AmountColumn: "right"},
			},
		}
	}

	html, err := m.GenerateHTML(hermes.Email{
		Body: hermes.Body{
			Name:         content.Name,
			Intros:       content.Intros,
			Greeting:     m.settings.Greeting,
			Signature:    m.settings.Signature,
			Table:        table,
			Dictionary:   content.Details,
			Title:        "",
			FreeMarkdown: "",
			Actions:      m.actions(content),
			Outros: []string{
				fmt.Sprintf(
					"¿Necesitas ayuda o tienes alguna pregunta? "+
						"Manda un correo a %s y con gusto te ayudaremos.",
					m.settings.Reply,
				),
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("render email: %w", err)
	}

	if content.QRPNG != nil {
		html = strings.Replace(html, QRMarker, qrImageHTML, 1)
	}

	return html, nil
}

func (m *Mailer) actions(content Content) []hermes.Action {
	if content.Link == "" {
		return nil
	}

	return []hermes.Action{{
		Instructions: "Haz clic aquí:",
		InviteCode:   "",
		Button: hermes.Button{
			Color:     m.settings.ButtonColor,
			TextColor: m.settings.ButtonText,
			Text:      content.ActionText,
			Link:      content.Link,
		},
	}}
}

func qrInlineImages(qr []byte) []InlineImage {
	if qr == nil {
		return nil
	}

	return []InlineImage{{
		CID:      qrContentID,
		Name:     "qr.png",
		MimeType: "image/png",
		Content:  qr,
	}}
}
