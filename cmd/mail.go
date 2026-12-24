package main

import (
	"dwb-courses/internal/config"
	"dwb-courses/internal/mail"
	"dwb-courses/internal/mail/smtp"
	"dwb-courses/internal/mail/zoho"
)

func newMailer(cfg *config.Config) (*mail.Mailer, error) {
	sender, err := newSender(cfg)
	if err != nil {
		return nil, err
	}

	return mail.NewMailer(cfg.MailSettings(), sender), nil
}

func newSender(cfg *config.Config) (mail.Sender, error) {
	if cfg.Email.Provider == config.EmailProviderSMTP {
		client, err := smtp.New(smtp.Settings{
			Host:     cfg.SMTP.Host,
			Port:     cfg.SMTP.Port,
			Username: cfg.SMTP.Username,
			Password: cfg.SMTP.Password,
			TLS:      cfg.SMTP.TLS,
			Timeout:  cfg.SMTP.Timeout,
		})
		if err != nil {
			return nil, err
		}

		return client, nil
	}

	return zoho.New(cfg.Zoho.BaseURL, cfg.Zoho.APIKey, cfg.Zoho.Timeout), nil
}
