package handlers

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"github.com/resend/resend-go/v4"
)

// sendEmail sends an HTML email through Resend.
// Configure RESEND_API_KEY and EMAIL_FROM (e.g. "TaskScheduler <noreply@yourdomain.com>",
// on a domain verified in Resend) in configs/dev.env.
func sendEmail(to, subject, html string) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	if apiKey == "" {
		return errors.New("RESEND_API_KEY is not set")
	}
	from := os.Getenv("EMAIL_FROM")
	if from == "" {
		return errors.New("EMAIL_FROM is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sent, err := resend.NewClient(apiKey).Emails.SendWithContext(ctx, &resend.SendEmailRequest{
		From:    from,
		To:      []string{to},
		Subject: subject,
		Html:    html,
	})
	if err != nil {
		return err
	}
	log.Printf("Email %q sent to %s (resend id %s)", subject, to, sent.Id)
	return nil
}
