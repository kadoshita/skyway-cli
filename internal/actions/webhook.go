package actions

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/kadoshita/skyway-cli/internal"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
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
		ts := c.Request().Header.Get(internal.WebhookHeaderTimestamp)
		sig := c.Request().Header.Get(internal.WebhookHeaderSignature)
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

// WebhookSendInput drives `skyway-cli webhook send`.
// Sends a signed dummy webhook to a target URL for exercising a receiver.
type WebhookSendInput struct {
	URL        string
	SigningKey string
	AppId      string
	EventType  string
	// Data is the raw JSON to use for the payload's `data` field. When empty,
	// the sample data for EventType is filled in.
	Data json.RawMessage
	// Timestamp is the ISO 8601 string embedded in the payload envelope. When
	// empty, `now` (UTC) is used. Independent of the header timestamp.
	Timestamp string
	// SignedTimestamp is the X-SkyWay-Request-Timestamp header value (unix
	// seconds string). When empty, `now.Unix()` is used.
	SignedTimestamp string
	DryRun          bool
	Pretty          bool
}

// WebhookSend constructs a SkyWay-shaped payload, HMAC-signs it, and POSTs to
// in.URL. With DryRun the exact request that would be sent (headers, body,
// signature) is printed to out and no network call is made. Handy for
// exercising a receiver end-to-end without waiting for real SkyWay traffic.
func WebhookSend(ctx context.Context, in WebhookSendInput, out io.Writer) error {
	if in.SigningKey == "" {
		return fmt.Errorf("--signing-key is required (or set skyway.webhook.signing_key)")
	}
	if in.EventType == "" {
		return fmt.Errorf("--event is required (see WebhookEventTypes for the accepted list)")
	}
	if !in.DryRun && in.URL == "" {
		return fmt.Errorf("--url is required (target endpoint)")
	}
	payload, err := internal.BuildWebhookPayload(in.EventType, in.AppId, in.Timestamp, in.Data)
	if err != nil {
		return err
	}
	req := internal.SendWebhookRequest{
		URL:      in.URL,
		Payload:  payload,
		SignedTs: in.SignedTimestamp,
		KeyHex:   in.SigningKey,
	}
	result, err := internal.SendWebhook(req, in.DryRun)
	if err != nil {
		// Still print what we tried so operators can inspect the failed request.
		_ = WriteJSON(out, result, in.Pretty)
		return err
	}
	return WriteJSON(out, result, in.Pretty)
}
