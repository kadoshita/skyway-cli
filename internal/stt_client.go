package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// STTStartParams is the body sent to POST /rooms/{roomName}/start.
// The exact fields for STT are still evolving (β pause), so we accept an
// arbitrary map. Callers with well-known params can construct the map from
// documented keys (language, model, webhookUrl, ...).
type STTStartParams map[string]interface{}

// STTResponse is the parsed JSON body returned by STT endpoints. We keep it
// generic because the response shape is still β and may change.
type STTResponse map[string]interface{}

// StartSTT begins an STT session for a Room by POSTing to /rooms/{name}/start.
// Endpoint shape is best-effort (β docs); when SkyWay finalizes GA the URL
// template here is the single place to update.
func StartSTT(roomName string, params STTStartParams, token, baseURL string) (STTResponse, error) {
	if roomName == "" {
		return nil, fmt.Errorf("roomName is required")
	}
	if params == nil {
		params = STTStartParams{}
	}
	body, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/rooms/%s/start", baseURL, roomName), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var out STTResponse
	_ = json.Unmarshal(respBody, &out)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return out, fmt.Errorf("STT start failed status: %d body: %s", res.StatusCode, string(respBody))
	}
	return out, nil
}

// StopSTT ends an STT session for a Room.
func StopSTT(roomName, token, baseURL string) (STTResponse, error) {
	if roomName == "" {
		return nil, fmt.Errorf("roomName is required")
	}
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/rooms/%s/stop", baseURL, roomName), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", userAgent)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var out STTResponse
	_ = json.Unmarshal(respBody, &out)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return out, fmt.Errorf("STT stop failed status: %d body: %s", res.StatusCode, string(respBody))
	}
	return out, nil
}

// GetSTT reports the current state of an STT session.
func GetSTT(roomName, token, baseURL string) (STTResponse, error) {
	if roomName == "" {
		return nil, fmt.Errorf("roomName is required")
	}
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/rooms/%s", baseURL, roomName), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", userAgent)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var out STTResponse
	_ = json.Unmarshal(respBody, &out)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return out, fmt.Errorf("STT get failed status: %d body: %s", res.StatusCode, string(respBody))
	}
	return out, nil
}
