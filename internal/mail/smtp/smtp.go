// Package smtp sends emails through an SMTP server (Mailpit locally).
package smtp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	gomail "github.com/wneessen/go-mail"

	"dwb-courses/internal/mail"
)

// TLS modes of Settings.TLS.
const (
	// TLSNone sends in plain text, for a local server such as Mailpit.
	TLSNone = "none"
	// TLSStartTLS upgrades the connection with STARTTLS and fails without it.
	TLSStartTLS = "starttls"
	// TLSImplicit connects over TLS from the start (usually port 465).
	TLSImplicit = "tls"
)

var errUnknownTLS = errors.New("smtp: tls must be none, starttls or tls")

// Settings configure the SMTP server; a Username turns on PLAIN auth.
type Settings struct {
	Host     string
	Port     int
	Username string
	Password string
	TLS      string
	// Timeout bounds one send.
	Timeout time.Duration
}

// Client sends emails through one SMTP server.
type Client struct {
	client  *gomail.Client
	timeout time.Duration
}

// New builds a Client; it connects only when sending.
func New(settings Settings) (*Client, error) {
	options := []gomail.Option{gomail.WithPort(settings.Port)}

	switch settings.TLS {
	case TLSNone:
		options = append(options, gomail.WithTLSPolicy(gomail.NoTLS))
	case TLSStartTLS:
		options = append(options, gomail.WithTLSPolicy(gomail.TLSMandatory))
	case TLSImplicit:
		options = append(options, gomail.WithSSL())
	default:
		return nil, errUnknownTLS
	}

	if settings.Username != "" {
		options = append(options,
			gomail.WithSMTPAuth(gomail.SMTPAuthPlain),
			gomail.WithUsername(settings.Username),
			gomail.WithPassword(settings.Password),
		)
	}

	client, err := gomail.NewClient(settings.Host, options...)
	if err != nil {
		return nil, fmt.Errorf("smtp configure client: %w", err)
	}

	return &Client{client: client, timeout: settings.Timeout}, nil
}

// Send sends one email; its errors never carry the recipient.
func (c *Client) Send(ctx context.Context, message mail.Message) error {
	msg, err := newMsg(message)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if err := c.client.DialAndSendWithContext(ctx, msg); err != nil {
		return sendError(err)
	}

	return nil
}

func newMsg(message mail.Message) (*gomail.Msg, error) {
	msg := gomail.NewMsg()

	if err := msg.From(message.From); err != nil {
		return nil, fmt.Errorf("smtp from address: %w", err)
	}

	// go-mail's address errors quote the address.
	if err := msg.To(message.To); err != nil {
		return nil, errors.New("smtp send email: invalid recipient address")
	}

	msg.Subject(message.Subject)
	msg.SetBodyString(gomail.TypeTextHTML, message.HTML)

	for _, image := range message.InlineImages {
		err := msg.EmbedReader(
			image.Name,
			bytes.NewReader(image.Content),
			gomail.WithFileContentID("<"+image.CID+">"),
			gomail.WithFileContentType(gomail.ContentType(image.MimeType)),
		)
		if err != nil {
			return nil, fmt.Errorf("smtp embed image: %w", err)
		}
	}

	return msg, nil
}

// sendError keeps the reason and SMTP codes but drops the recipients and the
// server's text, which may quote the address.
func sendError(err error) error {
	if sendErr, ok := errors.AsType[*gomail.SendError](err); ok {
		return fmt.Errorf(
			"smtp send email: %s (code %d, status %q)",
			sendErr.Reason,
			sendErr.ErrorCode(),
			sendErr.EnhancedStatusCode(),
		)
	}

	return fmt.Errorf("smtp send email: %w", err)
}
