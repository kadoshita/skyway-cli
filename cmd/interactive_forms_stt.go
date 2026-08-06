package cmd

import (
	"context"
	"io"

	"github.com/charmbracelet/huh"
	"github.com/kadoshita/skyway-cli/internal/actions"
)

// sttBaseFields fills in shared STT input (auth + URL). STT is β-only, no
// default URL — leave empty and let the action reject if unset.
func sttBaseFields(roomName, appId, secretKey, url *string) []huh.Field {
	*appId = viperOrEmpty("skyway.app_id")
	*secretKey = viperOrEmpty("skyway.secret_key")
	*url = viperOrEmpty("skyway.stt.url")
	return []huh.Field{
		huh.NewInput().Title("Room 名").
			Description("STT を回す対象の Room 名").
			Value(roomName).Validate(huh.ValidateNotEmpty()),
		huh.NewInput().Title("SkyWay App ID").Value(appId).Validate(huh.ValidateNotEmpty()),
		huh.NewInput().Title("SkyWay Secret Key").EchoMode(huh.EchoModePassword).
			Value(secretKey).Validate(huh.ValidateNotEmpty()),
		huh.NewInput().Title("STT API URL").
			Description("β 提供停止中のためデフォルトなし。config で設定推奨。").
			Value(url).Validate(huh.ValidateNotEmpty()),
	}
}

func formSTTStart(ctx context.Context, out io.Writer) error {
	var roomName, appId, secretKey, url, paramsRaw string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(sttBaseFields(&roomName, &appId, &secretKey, &url)...),
		huh.NewGroup(
			huh.NewText().Title("追加パラメーター (key=value を1行1つ、省略可)").
				Description("例:\n  language=ja-JP\n  webhookUrl=https://example.com/hook").
				Value(&paramsRaw),
			huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty),
		),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	pairs := splitLines(paramsRaw)
	params, err := actions.ParseParamOverrides(pairs)
	if err != nil {
		return err
	}
	return actions.STTStart(ctx, actions.STTStartInput{
		STTBaseInput: actions.STTBaseInput{
			RoomName:  roomName,
			AppId:     appId,
			SecretKey: secretKey,
			URL:       url,
			Pretty:    pretty,
		},
		Params: params,
	}, out)
}

func formSTTStop(ctx context.Context, out io.Writer) error {
	var roomName, appId, secretKey, url string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(sttBaseFields(&roomName, &appId, &secretKey, &url)...),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.STTStop(ctx, actions.STTBaseInput{
		RoomName: roomName, AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}

func formSTTGet(ctx context.Context, out io.Writer) error {
	var roomName, appId, secretKey, url string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(sttBaseFields(&roomName, &appId, &secretKey, &url)...),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.STTGet(ctx, actions.STTBaseInput{
		RoomName: roomName, AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}

// splitLines splits raw multi-line text into non-empty trimmed lines.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			if line := trimSpace(s[start:i]); line != "" {
				out = append(out, line)
			}
			start = i + 1
		}
	}
	if line := trimSpace(s[start:]); line != "" {
		out = append(out, line)
	}
	return out
}

// trimSpace is a minimal replacement for strings.TrimSpace that avoids an
// extra import when the rest of the file has no strings dep.
func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
