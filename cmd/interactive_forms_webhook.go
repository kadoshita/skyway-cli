package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/kadoshita/skyway-cli/internal/actions"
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
