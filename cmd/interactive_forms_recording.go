package cmd

import (
	"context"
	"fmt"
	"io"

	"github.com/charmbracelet/huh"
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/viper"
)

// recordingScope is the recording target — either a Room (Room API path) or a
// Channel (legacy Channel API path). The wizard asks the user to choose so
// they don't have to know which flag maps to which internally.
type recordingScope string

const (
	recordingScopeRoom    recordingScope = "room"
	recordingScopeChannel recordingScope = "channel"
)

func formRecordingStart(ctx context.Context, out io.Writer) error {
	var (
		scope             recordingScope = recordingScopeRoom
		scopeId, pubId    string
		contentType       string
		outputServiceName string
		appId, secretKey  string
		url               string
	)
	pretty := true
	contentType = "video"

	appId = viperOrEmpty("skyway.app_id")
	secretKey = viperOrEmpty("skyway.secret_key")
	url = viperOrEmpty("skyway.recording.url")
	if url == "" {
		url = "https://recording.skyway.ntt.com/v1"
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[recordingScope]().Title("録画スコープ").
				Description("Room API を推奨。Channel API はレガシー。").
				Options(
					huh.NewOption("Room (推奨)", recordingScopeRoom),
					huh.NewOption("Channel (legacy)", recordingScopeChannel),
				).Value(&scope),
			huh.NewInput().Title("Room id / Channel id").
				Description("上で選んだスコープに応じた id を入力").
				Value(&scopeId).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("Publication id").
				Description("録画対象の Publication。'*' で全 publication").
				Value(&pubId).Suggestions([]string{"*"}),
			huh.NewSelect[string]().Title("Content type").
				Description("録画対象メディアの種別").
				Options(
					huh.NewOption("video", "video"),
					huh.NewOption("audio", "audio"),
				).Value(&contentType),
		),
		huh.NewGroup(
			huh.NewSelect[string]().Title("出力先サービス").
				Description("保存先クラウドストレージ。config で認証情報を設定しておく必要あり").
				Options(
					huh.NewOption("AWS S3 (aws)", "aws"),
					huh.NewOption("Google Cloud Storage (gcs)", "gcs"),
					huh.NewOption("Wasabi (wasabi)", "wasabi"),
				).Value(&outputServiceName),
			huh.NewInput().Title("SkyWay App ID").Value(&appId).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("SkyWay Secret Key").
				EchoMode(huh.EchoModePassword).
				Value(&secretKey).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("Recording API URL").Value(&url),
		),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}

	outputConfigKey := "skyway.recording.output." + outputServiceName
	if !viper.IsSet(outputConfigKey) {
		return fmt.Errorf("output service %s is not configured (add %s to your ~/.skyway-cli.yaml)", outputServiceName, outputConfigKey)
	}
	outputConfig, _ := viper.Get(outputConfigKey).(map[string]interface{})

	in := actions.RecordingStartInput{
		PublicationId:     pubId,
		ContentType:       contentType,
		OutputServiceName: outputServiceName,
		OutputConfig:      outputConfig,
		AppId:             appId,
		SecretKey:         secretKey,
		URL:               url,
		Pretty:            pretty,
	}
	if scope == recordingScopeRoom {
		in.RoomId = scopeId
	} else {
		in.ChannelId = scopeId
	}
	return actions.RecordingStart(ctx, in, out)
}

func recordingSessionForm(ctx context.Context, out io.Writer, title string, run func(actions.RecordingSessionInput) error) error {
	var (
		scope            recordingScope = recordingScopeRoom
		scopeId          string
		sessionId        string
		appId, secretKey string
		url              string
	)
	pretty := true
	appId = viperOrEmpty("skyway.app_id")
	secretKey = viperOrEmpty("skyway.secret_key")
	url = viperOrEmpty("skyway.recording.url")
	if url == "" {
		url = "https://recording.skyway.ntt.com/v1"
	}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[recordingScope]().Title(title + ": スコープ").
				Options(
					huh.NewOption("Room (推奨)", recordingScopeRoom),
					huh.NewOption("Channel (legacy)", recordingScopeChannel),
				).Value(&scope),
			huh.NewInput().Title("Room id / Channel id").Value(&scopeId).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("Session id").Value(&sessionId).Validate(huh.ValidateNotEmpty()),
		),
		huh.NewGroup(
			huh.NewInput().Title("SkyWay App ID").Value(&appId).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("SkyWay Secret Key").EchoMode(huh.EchoModePassword).
				Value(&secretKey).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("Recording API URL").Value(&url),
		),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	in := actions.RecordingSessionInput{
		SessionId: sessionId,
		AppId:     appId,
		SecretKey: secretKey,
		URL:       url,
		Pretty:    pretty,
	}
	if scope == recordingScopeRoom {
		in.RoomId = scopeId
	} else {
		in.ChannelId = scopeId
	}
	return run(in)
}

func formRecordingGet(ctx context.Context, out io.Writer) error {
	return recordingSessionForm(ctx, out, "Recording Get", func(in actions.RecordingSessionInput) error {
		return actions.RecordingGet(ctx, in, out)
	})
}

func formRecordingStop(ctx context.Context, out io.Writer) error {
	return recordingSessionForm(ctx, out, "Recording Stop", func(in actions.RecordingSessionInput) error {
		return actions.RecordingStop(ctx, in, out)
	})
}
