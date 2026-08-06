package actions

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/kadoshita/skyway-cli/internal"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// SkyWay webhook signature headers. Names taken from the SkyWay Webhook
// specification.
const (
	WebhookHeaderTimestamp = "X-SkyWay-Request-Timestamp"
	WebhookHeaderSignature = "X-SkyWay-Signature"
)

// WebhookServeInput drives `skyway-cli webhook serve`.
type WebhookServeInput struct {
	SigningKey string
	Port       int
	AllowStale bool
}

// WebhookServe stands up an HTTP server that receives SkyWay webhooks.
//
// On POST /:
//   - If the body is a challenge handshake ({"challenge":"..."}), reply with
//     the challenge as plain text within 3 seconds (SkyWay's verification
//     handshake requirement).
//   - Otherwise verify the HMAC-SHA256 signature. On success, print the raw
//     body to out and reply 204. On failure, reply 401 and log via slog.
func WebhookServe(ctx context.Context, in WebhookServeInput, out io.Writer) error {
	if in.SigningKey == "" {
		return fmt.Errorf("--signing-key is required (or set skyway.webhook.signing_key)")
	}
	server := echo.New()
	server.HideBanner = true
	server.Use(middleware.Logger())

	server.POST("/", func(c echo.Context) error {
		body, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return c.String(http.StatusBadRequest, "failed to read body")
		}
		if challenge := internal.IsWebhookChallenge(body); challenge != "" {
			return c.String(http.StatusOK, challenge)
		}
		ts := c.Request().Header.Get(WebhookHeaderTimestamp)
		sig := c.Request().Header.Get(WebhookHeaderSignature)
		if err := internal.VerifyWebhookSignature(body, ts, sig, in.SigningKey, in.AllowStale); err != nil {
			slog.Warn("webhook signature verification failed", "err", err)
			return c.String(http.StatusUnauthorized, "signature verification failed")
		}
		fmt.Fprintln(out, string(body))
		return c.NoContent(http.StatusNoContent)
	})

	return server.Start(":" + fmt.Sprint(in.Port))
}

// WebhookVerifyInput drives `skyway-cli webhook verify`.
type WebhookVerifyInput struct {
	SigningKey string
	Timestamp  string
	Signature  string
	AllowStale bool
	In         io.Reader
}

// WebhookVerify reads the webhook body from in.In and verifies its signature
// against the provided key/timestamp/signature. On success, prints
// "Signature is valid" to out.
func WebhookVerify(ctx context.Context, in WebhookVerifyInput, out io.Writer) error {
	if in.SigningKey == "" {
		return fmt.Errorf("--signing-key is required (or set skyway.webhook.signing_key)")
	}
	body, err := io.ReadAll(bufio.NewReader(in.In))
	if err != nil {
		return err
	}
	if err := internal.VerifyWebhookSignature(body, in.Timestamp, in.Signature, in.SigningKey, in.AllowStale); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Signature is valid")
	return err
}
