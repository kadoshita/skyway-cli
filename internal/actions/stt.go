package actions

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/kadoshita/skyway-cli/internal"
)

// STTBaseInput is the shared authentication + URL shape for all STT actions.
type STTBaseInput struct {
	RoomName  string
	AppId     string
	SecretKey string
	URL       string
	Pretty    bool
}

// STTStartInput drives `skyway-cli stt start`.
type STTStartInput struct {
	STTBaseInput
	// Params is the raw JSON params body for POST /rooms/{name}/start.
	// Callers typically populate it from --param key=value flags.
	Params map[string]interface{}
}

// STTStart issues the STT start request. The STT service is in β pause; if
// the SkyWay Console rejects with 404, treat this command's success only as
// "request shape looked right".
func STTStart(ctx context.Context, in STTStartInput, out io.Writer) error {
	if err := requireSTTURL(in.STTBaseInput); err != nil {
		return err
	}
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	response, err := internal.StartSTT(in.RoomName, in.Params, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, response, in.Pretty)
}

// STTStop issues the STT stop request.
func STTStop(ctx context.Context, in STTBaseInput, out io.Writer) error {
	if err := requireSTTURL(in); err != nil {
		return err
	}
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	response, err := internal.StopSTT(in.RoomName, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, response, in.Pretty)
}

// STTGet fetches the current STT session state for a Room.
func STTGet(ctx context.Context, in STTBaseInput, out io.Writer) error {
	if err := requireSTTURL(in); err != nil {
		return err
	}
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	response, err := internal.GetSTT(in.RoomName, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, response, in.Pretty)
}

func requireSTTURL(in STTBaseInput) error {
	if in.URL == "" {
		return fmt.Errorf("STT URL is required (set --url or skyway.stt.url; STT is currently in β pause and the endpoint is not fixed)")
	}
	if in.RoomName == "" {
		return fmt.Errorf("--room-name is required")
	}
	return nil
}

// ParseParamOverrides converts a slice of "key=value" strings from CLI flags
// into a map suitable for STTStartInput.Params. Later occurrences overwrite
// earlier ones. Values containing "=" are preserved intact after the first "=".
func ParseParamOverrides(pairs []string) (map[string]interface{}, error) {
	out := map[string]interface{}{}
	for _, p := range pairs {
		i := strings.Index(p, "=")
		if i <= 0 {
			return nil, fmt.Errorf("--param must be key=value (got %q)", p)
		}
		out[p[:i]] = p[i+1:]
	}
	return out, nil
}
