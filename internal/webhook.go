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

// VerifyWebhookSignature checks a SkyWay webhook HMAC-SHA256 signature.
//
//   - body           : raw request body bytes
//   - timestamp      : X-SkyWay-Request-Timestamp header value (unix seconds)
//   - signatureHex   : X-SkyWay-Signature header value (hex-encoded HMAC)
//   - keyHex         : signing key from SkyWay Console (hex-encoded)
//   - allowStale     : when true, skip the timestamp freshness check
//
// The signed payload is timestamp||body — the exact concatenation SkyWay
// documents. Verify this with a real Console-issued webhook before shipping
// to production; if the canonicalization differs, adjust here in one place.
func VerifyWebhookSignature(body []byte, timestamp, signatureHex, keyHex string, allowStale bool) error {
	key, err := hex.DecodeString(keyHex)
	if err != nil {
		return fmt.Errorf("signing key is not valid hex: %w", err)
	}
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

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(timestamp))
	mac.Write(body)
	if !hmac.Equal(mac.Sum(nil), expected) {
		return fmt.Errorf("signature mismatch")
	}
	return nil
}

// IsWebhookChallenge returns the challenge value if body is a SkyWay webhook
// verification handshake payload ({"challenge":"..."}), and "" otherwise.
// The caller must reply with the returned string as plain text within 3s.
func IsWebhookChallenge(body []byte) string {
	var payload struct {
		Challenge string `json:"challenge"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return ""
	}
	return payload.Challenge
}
