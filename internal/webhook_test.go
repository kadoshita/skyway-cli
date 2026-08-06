package internal_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/kadoshita/skyway-cli/internal"
)

func hexKey() (string, []byte) {
	key := []byte("0123456789abcdef0123456789abcdef")
	return hex.EncodeToString(key), key
}

func signWebhook(t *testing.T, key []byte, ts string, body []byte) string {
	t.Helper()
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(ts))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhookSignature_Valid(t *testing.T) {
	keyHex, key := hexKey()
	ts := fmt.Sprintf("%d", time.Now().Unix())
	body := []byte(`{"event":"ROOM_MEMBER_JOINED"}`)
	sig := signWebhook(t, key, ts, body)

	if err := internal.VerifyWebhookSignature(body, ts, sig, keyHex, false); err != nil {
		t.Errorf("expected valid signature, got err: %v", err)
	}
}

func TestVerifyWebhookSignature_WrongSignature(t *testing.T) {
	keyHex, _ := hexKey()
	ts := fmt.Sprintf("%d", time.Now().Unix())
	body := []byte(`{"event":"ROOM_MEMBER_JOINED"}`)
	// hex length matches SHA-256 output (32 bytes → 64 hex chars) so the
	// error we hit is signature mismatch, not "not valid hex".
	sig := "00000000000000000000000000000000000000000000000000000000deadbeef"

	if err := internal.VerifyWebhookSignature(body, ts, sig, keyHex, false); err == nil {
		t.Error("expected signature mismatch error")
	}
}

func TestVerifyWebhookSignature_StaleTimestamp(t *testing.T) {
	keyHex, key := hexKey()
	// 10 分前
	ts := fmt.Sprintf("%d", time.Now().Add(-10*time.Minute).Unix())
	body := []byte(`{"event":"stale"}`)
	sig := signWebhook(t, key, ts, body)

	if err := internal.VerifyWebhookSignature(body, ts, sig, keyHex, false); err == nil {
		t.Error("expected stale timestamp to be rejected")
	}
	// --allow-stale (allowStale=true) では通る
	if err := internal.VerifyWebhookSignature(body, ts, sig, keyHex, true); err != nil {
		t.Errorf("allowStale=true でも失敗: %v", err)
	}
}

func TestIsWebhookChallenge(t *testing.T) {
	if got := internal.IsWebhookChallenge([]byte(`{"challenge":"abc123"}`)); got != "abc123" {
		t.Errorf("expected challenge abc123, got %q", got)
	}
	if got := internal.IsWebhookChallenge([]byte(`{"event":"x"}`)); got != "" {
		t.Errorf("expected empty challenge for non-handshake, got %q", got)
	}
	if got := internal.IsWebhookChallenge([]byte(`not-json`)); got != "" {
		t.Errorf("expected empty challenge for non-JSON, got %q", got)
	}
}
