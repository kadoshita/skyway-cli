package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// WebhookEventType names every event kind SkyWay Webhook can deliver, in the
// exact string form that appears in the `type` field of the payload envelope.
// Handy as a fixed set for CLI/wizard selection.
var WebhookEventTypes = []string{
	"WEBHOOK_URL_VERIFICATION",
	"ROOM_CREATED",
	"ROOM_CLOSED",
	"ROOM_MEMBER_JOINED",
	"ROOM_MEMBER_LEFT",
	"ROOM_STREAM_PUBLISHED",
	"ROOM_STREAM_UNPUBLISHED",
	"ROOM_PUBLICATION_SUBSCRIBED",
	"ROOM_PUBLICATION_UNSUBSCRIBED",
	"RECORDING_FILE_STARTED",
	"RECORDING_FILE_SUCCEEDED",
	"RECORDING_FILE_FAILED",
	"RECORDING_FILE_ERROR_OCCURRED",
}

// SampleWebhookData returns a plausible `data` object for the given event
// type as a JSON-encoded byte slice, using fresh UUIDs so every send is
// distinguishable. Callers can pass the result straight into a WebhookPayload
// or override with their own JSON.
func SampleWebhookData(eventType string) (json.RawMessage, error) {
	roomFields := map[string]any{
		"id":       uuid.New().String(),
		"name":     "test-room",
		"metadata": "",
	}
	memberFields := map[string]any{
		"id":       uuid.New().String(),
		"name":     "test-member",
		"metadata": "",
	}
	publicationFields := map[string]any{
		"id":          uuid.New().String(),
		"publisher":   map[string]any{"id": uuid.New().String(), "name": "publisher"},
		"contentType": "VIDEO",
		"type":        "SFU",
		"isEnabled":   true,
		"metadata":    "",
	}

	var body any
	switch eventType {
	case "WEBHOOK_URL_VERIFICATION":
		body = map[string]any{"challenge": uuid.New().String()}
	case "ROOM_CREATED", "ROOM_CLOSED":
		body = map[string]any{"room": roomFields}
	case "ROOM_MEMBER_JOINED", "ROOM_MEMBER_LEFT":
		body = map[string]any{"room": roomFields, "member": memberFields}
	case "ROOM_STREAM_PUBLISHED", "ROOM_STREAM_UNPUBLISHED":
		body = map[string]any{"room": roomFields, "publication": publicationFields}
	case "ROOM_PUBLICATION_SUBSCRIBED", "ROOM_PUBLICATION_UNSUBSCRIBED":
		body = map[string]any{
			"room":         roomFields,
			"subscription": map[string]any{"id": uuid.New().String(), "subscriber": memberFields},
			"publication":  publicationFields,
		}
	case "RECORDING_FILE_STARTED", "RECORDING_FILE_SUCCEEDED", "RECORDING_FILE_FAILED", "RECORDING_FILE_ERROR_OCCURRED":
		body = map[string]any{
			"file": map[string]any{
				"name":     "sample.webm",
				"path":     "s3://bucket/sample.webm",
				"status":   recordingStatusForEvent(eventType),
				"errors":   []map[string]any{},
				"type":     "AUDIO_AND_VIDEO",
				"duration": 12345,
			},
		}
	default:
		return nil, fmt.Errorf("unknown event type: %s (see WebhookEventTypes for the accepted list)", eventType)
	}
	return json.Marshal(body)
}

func recordingStatusForEvent(eventType string) string {
	switch eventType {
	case "RECORDING_FILE_STARTED":
		return "RECORDING"
	case "RECORDING_FILE_SUCCEEDED":
		return "SUCCEEDED"
	case "RECORDING_FILE_FAILED", "RECORDING_FILE_ERROR_OCCURRED":
		return "FAILED"
	}
	return "RECORDING"
}

// BuildWebhookPayload constructs a full SkyWay Webhook envelope. If data is
// nil it substitutes the sample data for eventType. If timestamp is empty
// the current UTC time in ISO 8601 form is used.
func BuildWebhookPayload(eventType, appId, timestamp string, data json.RawMessage) (WebhookPayload, error) {
	if timestamp == "" {
		timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	if len(data) == 0 {
		sample, err := SampleWebhookData(eventType)
		if err != nil {
			return WebhookPayload{}, err
		}
		data = sample
	}
	return WebhookPayload{
		Type:          eventType,
		AppId:         appId,
		Timestamp:     timestamp,
		Data:          data,
		SchemaVersion: 1,
	}, nil
}

// SendWebhookRequest is what the caller feeds into SendWebhook. Constructed
// on top of BuildWebhookPayload so callers can either hand-craft the
// envelope or lean on the sample data.
type SendWebhookRequest struct {
	URL      string
	Payload  WebhookPayload
	SignedTs string // X-SkyWay-Request-Timestamp (unix seconds string). Auto-derived if empty.
	KeyHex   string // signing key (hex)
}

// SendWebhookResult captures what the send actually did.
type SendWebhookResult struct {
	URL          string          `json:"url"`
	Request      RequestDump     `json:"request"`
	StatusCode   int             `json:"statusCode,omitempty"`
	ResponseBody string          `json:"responseBody,omitempty"`
	Payload      WebhookPayload  `json:"payload"`
	Data         json.RawMessage `json:"-"`
}

// RequestDump summarizes the outbound HTTP request for logging / --dry-run.
type RequestDump struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// SendWebhook POSTs a signed SkyWay-shaped webhook to req.URL and returns
// the response summary. When dryRun is true it constructs and signs the
// request identically but does not send it — used to inspect exactly what
// will hit the wire.
func SendWebhook(req SendWebhookRequest, dryRun bool) (SendWebhookResult, error) {
	if req.URL == "" && !dryRun {
		return SendWebhookResult{}, fmt.Errorf("target URL is required (use --url)")
	}
	body, err := json.Marshal(req.Payload)
	if err != nil {
		return SendWebhookResult{}, err
	}
	signedTs := req.SignedTs
	if signedTs == "" {
		signedTs = strconv.FormatInt(time.Now().Unix(), 10)
	}
	sig, err := SignWebhookBody(body, signedTs, req.KeyHex)
	if err != nil {
		return SendWebhookResult{}, err
	}

	dump := RequestDump{
		Method: http.MethodPost,
		URL:    req.URL,
		Headers: map[string]string{
			"Content-Type":         "application/json",
			WebhookHeaderTimestamp: signedTs,
			WebhookHeaderSignature: sig,
			"User-Agent":           WebhookUserAgent,
		},
		Body: string(body),
	}
	result := SendWebhookResult{
		URL:     req.URL,
		Request: dump,
		Payload: req.Payload,
		Data:    req.Payload.Data,
	}
	if dryRun {
		return result, nil
	}

	httpReq, err := http.NewRequest(http.MethodPost, req.URL, bytes.NewReader(body))
	if err != nil {
		return result, err
	}
	for k, v := range dump.Headers {
		httpReq.Header.Set(k, v)
	}
	httpReq.Header.Set("User-Agent", WebhookUserAgent)

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()
	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		return result, err
	}
	result.StatusCode = res.StatusCode
	result.ResponseBody = string(respBody)
	return result, nil
}
