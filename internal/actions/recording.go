package actions

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/kadoshita/skyway-cli/internal"
)

// RecordingOutputServiceOptionMap maps CLI --output-service values to the
// SkyWay Recording API "service" field values.
var RecordingOutputServiceOptionMap = map[string]string{
	"gcs":    "GOOGLE_CLOUD_STORAGE",
	"aws":    "AMAZON_S3",
	"wasabi": "WASABI",
}

// RecordingStartInput drives `skyway-cli recording start`.
type RecordingStartInput struct {
	ChannelId         string
	PublicationId     string
	ContentType       string
	OutputServiceName string
	// OutputConfig comes from viper.Get("skyway.recording.output.<service>"),
	// left as an untyped map so the caller does not need to import viper.
	OutputConfig map[string]interface{}
	AppId        string
	SecretKey    string
	URL          string
	Pretty       bool
}

// RecordingStart creates a recording session and prints the response as JSON.
func RecordingStart(ctx context.Context, in RecordingStartInput, out io.Writer) error {
	serviceLabel, ok := RecordingOutputServiceOptionMap[in.OutputServiceName]
	if !ok {
		return fmt.Errorf("unknown output service: %s", in.OutputServiceName)
	}

	outputService, err := internal.LoadRecordingOutputServiceConfig(in.OutputConfig)
	if err != nil {
		return err
	}
	outputService.Service = strings.ToUpper(serviceLabel)

	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	response, err := internal.CreateSession(in.ChannelId, in.PublicationId, in.ContentType, outputService, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, response, in.Pretty)
}

// RecordingSessionInput drives `recording get` and `recording stop` — both
// share the same shape.
type RecordingSessionInput struct {
	ChannelId string
	SessionId string
	AppId     string
	SecretKey string
	URL       string
	Pretty    bool
}

// RecordingGet fetches the current state of a recording session.
func RecordingGet(ctx context.Context, in RecordingSessionInput, out io.Writer) error {
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	response, err := internal.GetSession(in.ChannelId, in.SessionId, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, response, in.Pretty)
}

// RecordingStop deletes (finalizes) a recording session.
func RecordingStop(ctx context.Context, in RecordingSessionInput, out io.Writer) error {
	token, err := GenerateAdminToken(in.AppId, in.SecretKey, 3600, []string{})
	if err != nil {
		return err
	}
	response, err := internal.DeleteSession(in.ChannelId, in.SessionId, token, in.URL)
	if err != nil {
		return err
	}
	return WriteJSON(out, response, in.Pretty)
}
