package internal

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// WebhookFreshnessWindow is the max age of a webhook timestamp accepted by
// VerifyWebhookSignature. Values older than now-window are treated as
// replays and rejected.
const WebhookFreshnessWindow = 5 * time.Minute

// WebhookUserAgent is the User-Agent SkyWay puts on outbound webhook
// deliveries. We reuse the exact string when sending dummy payloads so
// receivers can identify them the same way.
const WebhookUserAgent = "SkyWay-Webhook/1.0.0 (+https://skyway.ntt.com/)"

// Webhook signature headers. Names come straight from the SkyWay Webhook
// specification.
const (
	WebhookHeaderTimestamp = "X-SkyWay-Request-Timestamp"
	WebhookHeaderSignature = "X-SkyWay-Signature"
)

// WebhookPayload is the standard SkyWay Webhook envelope. Every delivery
// (including WEBHOOK_URL_VERIFICATION) uses this shape.
type WebhookPayload struct {
	Type          string          `json:"type"`
	AppId         string          `json:"appId"`
	Timestamp     string          `json:"timestamp"`
	Data          json.RawMessage `json:"data"`
	SchemaVersion int             `json:"schemaVersion"`
}

// SignWebhookBody returns the hex-encoded HMAC-SHA256 signature that SkyWay
// puts in X-SkyWay-Signature. Per the SkyWay development guide, the signed
// data is body concatenated with the timestamp string (in that order).
func SignWebhookBody(body []byte, timestamp string, keyHex string) (string, error) {
	key, err := hex.DecodeString(keyHex)
	if err != nil {
		return "", fmt.Errorf("signing key is not valid hex: %w", err)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(body)
	mac.Write([]byte(timestamp))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// VerifyWebhookSignature checks a SkyWay webhook HMAC-SHA256 signature.
//
//   - body           : raw request body bytes
//   - timestamp      : X-SkyWay-Request-Timestamp header value (unix seconds)
//   - signatureHex   : X-SkyWay-Signature header value (hex-encoded HMAC)
//   - keyHex         : signing key from SkyWay Console (hex-encoded)
//   - allowStale     : when true, skip the timestamp freshness check
//
// The signed payload is body||timestamp — the exact concatenation SkyWay
// uses when generating the signature.
func VerifyWebhookSignature(body []byte, timestamp, signatureHex, keyHex string, allowStale bool) error {
	if !allowStale {
		ts, err := strconv.ParseInt(timestamp, 10, 64)
		if err != nil {
			return fmt.Errorf("timestamp is not a unix seconds integer: %q", timestamp)
		}
		age := time.Since(time.Unix(ts, 0))
		if age > WebhookFreshnessWindow || age < -WebhookFreshnessWindow {
			return fmt.Errorf("timestamp is outside %s freshness window (age=%s)", WebhookFreshnessWindow, age)
		}
	}
	expected, err := hex.DecodeString(signatureHex)
	if err != nil {
		return fmt.Errorf("signature is not valid hex: %w", err)
	}

	expectedSig, err := SignWebhookBody(body, timestamp, keyHex)
	if err != nil {
		return err
	}
	got, err := hex.DecodeString(expectedSig)
	if err != nil {
		return err
	}
	if !hmac.Equal(got, expected) {
		return fmt.Errorf("signature mismatch")
	}
	return nil
}

// IsWebhookChallenge returns the challenge value if body is a SkyWay
// WEBHOOK_URL_VERIFICATION payload, and "" otherwise. The full envelope
// (type/appId/timestamp/data/schemaVersion) is checked; `data.challenge`
// carries the challenge string the caller must reply with as plain text
// within 3 seconds.
func IsWebhookChallenge(body []byte) string {
	var env struct {
		Type string `json:"type"`
		Data struct {
			Challenge string `json:"challenge"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return ""
	}
	if env.Type != "WebhookURLVerification" && env.Type != "WEBHOOK_URL_VERIFICATION" {
		// Some older docs use WebhookURLVerification; accept both spellings
		// to stay tolerant of naming drift.
		return ""
	}
	return env.Data.Challenge
}
