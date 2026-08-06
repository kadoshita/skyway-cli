package internal_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kadoshita/skyway-cli/internal"
)

// TestSendWebhook_SignsBodyPlusTimestamp confirms that the signature the
// sender puts in X-SkyWay-Signature matches what SkyWay's spec expects:
// HMAC-SHA256(key, body || timestamp). We verify by round-tripping through
// VerifyWebhookSignature on the receiver side.
func TestSendWebhook_SignsBodyPlusTimestamp(t *testing.T) {
	keyHex, _ := hexKey()

	var received struct {
		body []byte
		ts   string
		sig  string
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.body, _ = io.ReadAll(r.Body)
		received.ts = r.Header.Get(internal.WebhookHeaderTimestamp)
		received.sig = r.Header.Get(internal.WebhookHeaderSignature)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	payload, err := internal.BuildWebhookPayload("ROOM_MEMBER_JOINED", "app-uuid", "", nil)
	if err != nil {
		t.Fatalf("BuildWebhookPayload failed: %v", err)
	}
	res, err := internal.SendWebhook(internal.SendWebhookRequest{
		URL:     srv.URL,
		Payload: payload,
		KeyHex:  keyHex,
	}, false)
	if err != nil {
		t.Fatalf("SendWebhook failed: %v", err)
	}
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d body=%s", res.StatusCode, res.ResponseBody)
	}
	// 受信側で SkyWay 仕様通りに VerifyWebhookSignature を通ることを確認
	// (--allow-stale で timestamp 検査は無効化: httptest 実行時間の揺らぎに影響されないため)
	if err := internal.VerifyWebhookSignature(received.body, received.ts, received.sig, keyHex, true); err != nil {
		t.Errorf("sent signature failed verification: %v", err)
	}
}

func TestSendWebhook_DryRunSkipsNetwork(t *testing.T) {
	keyHex, _ := hexKey()
	payload, err := internal.BuildWebhookPayload("WEBHOOK_URL_VERIFICATION", "app-uuid", "", nil)
	if err != nil {
		t.Fatalf("BuildWebhookPayload failed: %v", err)
	}
	// URL 空でも --dry-run なら通る (実送信を要求されない)
	res, err := internal.SendWebhook(internal.SendWebhookRequest{
		URL:     "",
		Payload: payload,
		KeyHex:  keyHex,
	}, true)
	if err != nil {
		t.Fatalf("dry-run should succeed even without URL: %v", err)
	}
	if res.StatusCode != 0 {
		t.Errorf("dry-run should not populate StatusCode, got %d", res.StatusCode)
	}
	if res.Request.Headers[internal.WebhookHeaderSignature] == "" {
		t.Error("dry-run should still compute signature")
	}
}

func TestBuildWebhookPayload_SampleData(t *testing.T) {
	// 未知イベントは明示的にエラー
	if _, err := internal.BuildWebhookPayload("UNKNOWN_EVENT", "app", "", nil); err == nil {
		t.Error("expected error for unknown event type")
	}

	// WEBHOOK_URL_VERIFICATION のサンプルは data.challenge を持つ
	payload, err := internal.BuildWebhookPayload("WEBHOOK_URL_VERIFICATION", "app", "", nil)
	if err != nil {
		t.Fatalf("BuildWebhookPayload failed: %v", err)
	}
	var envelope map[string]any
	if err := json.Unmarshal(mustMarshal(t, payload), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope["type"] != "WEBHOOK_URL_VERIFICATION" {
		t.Errorf("expected type WEBHOOK_URL_VERIFICATION, got %v", envelope["type"])
	}
	if envelope["schemaVersion"].(float64) != 1 {
		t.Errorf("expected schemaVersion 1, got %v", envelope["schemaVersion"])
	}
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}
