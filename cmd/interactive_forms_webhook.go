package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/kadoshita/skyway-cli/internal"
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/viper"
)

// stringReader is a tiny helper so form functions can hand a string to
// actions that expect an io.Reader (stdin).
func stringReader(s string) io.Reader { return strings.NewReader(s) }

func formWebhookServe(ctx context.Context, out io.Writer) error {
	var (
		signingKey string
		portStr    = "8080"
		allowStale bool
	)
	signingKey = viperOrEmpty("skyway.webhook.signing_key")

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Webhook signing key (hex)").
				Description("SkyWay Console で発行された署名検証キー").
				EchoMode(huh.EchoModePassword).
				Value(&signingKey).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("受信ポート").Value(&portStr).Validate(validPositiveInt),
			huh.NewConfirm().Title("--allow-stale (タイムスタンプ古すぎエラーを無視)").
				Description("ローカルで再生テストする際に有効化").
				Value(&allowStale),
		),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	port, _ := strconv.Atoi(portStr)
	fmt.Fprintf(os.Stderr, "starting webhook server on :%d ...\n", port)
	return actions.WebhookServe(ctx, actions.WebhookServeInput{
		SigningKey: signingKey, Port: port, AllowStale: allowStale,
	}, out)
}

func formWebhookSend(ctx context.Context, out io.Writer) error {
	var (
		url             string
		signingKey      string
		eventType       string
		useCustomData   bool
		customData      string
		appId           string
		dryRun          bool
	)
	pretty := true
	signingKey = viperOrEmpty("skyway.webhook.signing_key")
	appId = viperOrEmpty("skyway.app_id")

	// huh.Select は事前確定の候補が必要なので internal のリストをその場で
	// []huh.Option に詰め替える
	eventOpts := make([]huh.Option[string], 0, len(internal.WebhookEventTypes))
	for _, t := range internal.WebhookEventTypes {
		eventOpts = append(eventOpts, huh.NewOption(t, t))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("送信先 URL").
				Description("ダミー Webhook の POST 先。--dry-run 時は空でも可").
				Value(&url),
			huh.NewSelect[string]().Title("イベント種別").
				Description("SkyWay Webhook の公式イベント種別。WEBHOOK_URL_VERIFICATION は verification handshake 用").
				Options(eventOpts...).Value(&eventType),
			huh.NewInput().Title("SkyWay App ID").
				Description("payload の appId に埋め込む値").
				Value(&appId),
			huh.NewInput().Title("Signing key (hex)").
				Description("HMAC-SHA256 の署名鍵。SkyWay Console で発行された値と揃える").
				EchoMode(huh.EchoModePassword).
				Value(&signingKey).Validate(huh.ValidateNotEmpty()),
		),
		huh.NewGroup(
			huh.NewConfirm().Title("data フィールドを自分で指定しますか").
				Description("いいえ (推奨) を選ぶと、選択したイベント種別に応じた妥当なサンプルが自動生成されます").
				Value(&useCustomData),
			huh.NewText().Title("data (JSON)").
				Description("payload の data フィールドに使う JSON").
				Value(&customData).Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return fmt.Errorf("JSON を入力してください")
					}
					if !json.Valid([]byte(s)) {
						return fmt.Errorf("JSON として parse できません")
					}
					return nil
				}),
		).WithHideFunc(func() bool { return !useCustomData }),
		huh.NewGroup(
			huh.NewConfirm().Title("--dry-run (送信せず内容だけ表示)").Value(&dryRun),
			huh.NewConfirm().Title("結果 JSON を整形して表示 (pretty)").Value(&pretty),
		),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}

	var data json.RawMessage
	if useCustomData {
		data = json.RawMessage(customData)
	}

	// wizard は viper に書かないので、次回起動時に signing_key を覚えたければ
	// 明示的に viper.Set しておく (プロセス寿命内のみ)
	viper.Set("skyway.webhook.signing_key", signingKey)

	return actions.WebhookSend(ctx, actions.WebhookSendInput{
		URL:        url,
		SigningKey: signingKey,
		AppId:      appId,
		EventType:  eventType,
		Data:       data,
		DryRun:     dryRun,
		Pretty:     pretty,
	}, out)
}

func formWebhookVerify(ctx context.Context, out io.Writer) error {
	var (
		signingKey string
		timestamp  string
		signature  string
		body       string
		allowStale bool
	)
	signingKey = viperOrEmpty("skyway.webhook.signing_key")

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Signing key (hex)").
				EchoMode(huh.EchoModePassword).
				Value(&signingKey).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("X-SkyWay-Request-Timestamp").
				Description("unix 秒 (10 桁)").
				Value(&timestamp).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("X-SkyWay-Signature").
				Description("hex 文字列").
				Value(&signature).Validate(huh.ValidateNotEmpty()),
			huh.NewText().Title("Webhook 本文 (raw body)").
				Description("HMAC 計算に使われる元テキストをそのまま貼り付け").
				Value(&body).Validate(huh.ValidateNotEmpty()),
			huh.NewConfirm().Title("--allow-stale を有効化").Value(&allowStale),
		),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.WebhookVerify(ctx, actions.WebhookVerifyInput{
		SigningKey: signingKey,
		Timestamp:  timestamp,
		Signature:  signature,
		AllowStale: allowStale,
		In:         stringReader(body),
	}, out)
}
