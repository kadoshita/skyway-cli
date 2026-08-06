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
	// SkyWay 仕様: body の後に timestamp を連結して HMAC-SHA256 に食わせる
	mac := hmac.New(sha256.New, key)
	mac.Write(body)
	mac.Write([]byte(ts))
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
	// SkyWay 仕様のエンベロープに包まれた WEBHOOK_URL_VERIFICATION から抽出
	envelope := `{"type":"WEBHOOK_URL_VERIFICATION","appId":"app","timestamp":"2026-01-01T00:00:00Z","data":{"challenge":"abc123"},"schemaVersion":1}`
	if got := internal.IsWebhookChallenge([]byte(envelope)); got != "abc123" {
		t.Errorf("expected challenge abc123, got %q", got)
	}
	// 通常イベントは challenge 空
	normal := `{"type":"ROOM_MEMBER_JOINED","data":{"room":{"id":"r"}}}`
	if got := internal.IsWebhookChallenge([]byte(normal)); got != "" {
		t.Errorf("expected empty challenge for non-handshake, got %q", got)
	}
	// data.challenge があっても type が違えば handshake 扱いにしない
	wrongType := `{"type":"ROOM_CREATED","data":{"challenge":"abc"}}`
	if got := internal.IsWebhookChallenge([]byte(wrongType)); got != "" {
		t.Errorf("expected empty challenge when type is not handshake, got %q", got)
	}
	if got := internal.IsWebhookChallenge([]byte(`not-json`)); got != "" {
		t.Errorf("expected empty challenge for non-JSON, got %q", got)
	}
}
