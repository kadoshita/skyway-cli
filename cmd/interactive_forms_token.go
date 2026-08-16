package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/charmbracelet/huh"
	"github.com/kadoshita/skyway-cli/internal/actions"
)

// tokenModeChoice selects between Auth Token (scope-bearing) and Admin Auth
// Token (no scope, full admin power).
type tokenModeChoice string

const (
	tokenModeAuth  tokenModeChoice = "auth"
	tokenModeAdmin tokenModeChoice = "admin"
)

func formTokenGenerate(ctx context.Context, out io.Writer) error {
	var (
		mode      tokenModeChoice = tokenModeAuth
		version   string          = "3"
		appId     string
		secretKey string
		expireStr string = "3600"
		useSFU    bool
		maxSubs   string = "10"
	)

	appId = viperOrEmpty("skyway.app_id")
	secretKey = viperOrEmpty("skyway.secret_key")

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[tokenModeChoice]().Title("トークン種別").
				Description("Auth Token = クライアント配布用 / Admin Auth Token = サーバー API 用").
				Options(
					huh.NewOption("Auth Token (クライアント用)", tokenModeAuth),
					huh.NewOption("Admin Auth Token (サーバー用)", tokenModeAdmin),
				).Value(&mode),
			huh.NewInput().Title("SkyWay App ID").Value(&appId).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("SkyWay Secret Key").EchoMode(huh.EchoModePassword).
				Value(&secretKey).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("有効期限 (秒)").
				Description("最大 3 日 (259200 秒)").
				Value(&expireStr).Validate(validPositiveInt),
		),
		huh.NewGroup(
			huh.NewSelect[string]().Title("Auth Token バージョン").
				Description("v3 が最新。既存クライアント SDK が v2 を使っている場合は v2").
				Options(huh.NewOption("v3 (最新)", "3"), huh.NewOption("v2 (レガシー)", "2")).
				Value(&version),
		).WithHideFunc(func() bool { return mode == tokenModeAdmin }),
		huh.NewGroup(
			huh.NewConfirm().Title("SFU を有効化しますか").
				Description("SFU 有効時は Publication/Subscription を SFU 経由でルーティング").
				Value(&useSFU),
			huh.NewInput().Title("SFU maxSubscribersLimit").
				Description("0-99 の範囲。多いほど SFU の負荷が高くなる").
				Value(&maxSubs).Validate(validSFUMaxSubscribersLimit),
		).WithHideFunc(func() bool { return mode == tokenModeAdmin || version != "3" }),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}

	expire, _ := strconv.Atoi(expireStr)
	vNum, _ := strconv.Atoi(version)
	var overrides []string
	var tmpl string
	if mode == tokenModeAuth && version == "3" {
		if useSFU {
			overrides = append(overrides,
				"scope.rooms.0.sfu.enabled=true",
				"scope.rooms.0.sfu.maxSubscribersLimit="+maxSubs,
			)
		} else {
			// デフォルトテンプレートには sfu.enabled=true, maxSubscribersLimit=99
			// が焼き込まれているため、enabled=false の override だけでは
			// maxSubscribersLimit が残ってしまう。テンプレートから消しておく。
			var err error
			tmpl, err = actions.DeleteTokenTemplateKeys(actions.DefaultTokenTemplateV3,
				[]string{"scope.rooms.0.sfu.maxSubscribersLimit"})
			if err != nil {
				return err
			}
			overrides = append(overrides, "scope.rooms.0.sfu.enabled=false")
		}
	}

	in := actions.TokenGenerateInput{
		AppId:        appId,
		SecretKey:    secretKey,
		Expire:       expire,
		Tmpl:         tmpl,
		Version:      vNum,
		SetOverrides: overrides,
		IsAdmin:      mode == tokenModeAdmin,
	}
	return actions.TokenGenerate(ctx, in, out)
}

func formTokenVerify(ctx context.Context, out io.Writer) error {
	var token, secretKey string
	secretKey = viperOrEmpty("skyway.secret_key")
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewText().Title("検証するトークン").
				Description("JWT をそのまま貼り付け (末尾に改行があってもOK)").
				Value(&token).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("SkyWay Secret Key").
				EchoMode(huh.EchoModePassword).
				Value(&secretKey).Validate(huh.ValidateNotEmpty()),
		),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	// TokenVerify は改行区切りで読むので、末尾に改行がなければ足す
	if len(token) == 0 || token[len(token)-1] != '\n' {
		token += "\n"
	}
	return actions.TokenVerify(ctx, actions.TokenVerifyInput{
		SecretKey: secretKey,
		In:        stringReader(token),
	}, out)
}

func formTokenDecode(ctx context.Context, out io.Writer) error {
	var token string
	var isAdmin, pretty bool
	pretty = true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewText().Title("デコードするトークン").
				Description("署名検証は行わず claim だけを取り出します").
				Value(&token).Validate(huh.ValidateNotEmpty()),
			huh.NewConfirm().Title("Admin Auth Token としてデコードしますか").
				Description("Admin Token は scope を持ちません").
				Value(&isAdmin),
			huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty),
		),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	if len(token) == 0 || token[len(token)-1] != '\n' {
		token += "\n"
	}
	return actions.TokenDecode(ctx, actions.TokenDecodeInput{
		IsAdmin: isAdmin, Pretty: pretty,
		In: stringReader(token),
	}, out)
}

func formTokenServe(ctx context.Context, out io.Writer) error {
	var (
		appId     string
		secretKey string
		expireStr = "3600"
		version   = "3"
		portStr   = "8080"
	)
	appId = viperOrEmpty("skyway.app_id")
	secretKey = viperOrEmpty("skyway.secret_key")

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("SkyWay App ID").Value(&appId).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("SkyWay Secret Key").EchoMode(huh.EchoModePassword).
				Value(&secretKey).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("トークン有効期限 (秒)").Value(&expireStr).Validate(validPositiveInt),
			huh.NewSelect[string]().Title("Auth Token バージョン").
				Options(huh.NewOption("v3", "3"), huh.NewOption("v2", "2")).Value(&version),
			huh.NewInput().Title("HTTP サーバーポート").Value(&portStr).Validate(validPositiveInt),
		),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	expire, _ := strconv.Atoi(expireStr)
	port, _ := strconv.Atoi(portStr)
	vNum, _ := strconv.Atoi(version)
	fmt.Fprintf(os.Stderr, "starting token server on :%d (v%d)...\n", port, vNum)
	return actions.TokenServe(ctx, actions.TokenServeInput{
		AppId: appId, SecretKey: secretKey,
		Expire: expire, Version: vNum, Port: port,
	}, out)
}

// validPositiveInt is a huh validator that ensures the value parses as a
// positive integer.
func validPositiveInt(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("整数を入力してください")
	}
	if n <= 0 {
		return fmt.Errorf("0 より大きい値を入力してください")
	}
	return nil
}

// validSFUMaxSubscribersLimit is a huh validator for the SFU
// maxSubscribersLimit field, which accepts 0-99 (unlike the other numeric
// fields in this form, 0 is a valid value here).
func validSFUMaxSubscribersLimit(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("整数を入力してください")
	}
	if n < 0 || n > 99 {
		return fmt.Errorf("0 から 99 の範囲で入力してください")
	}
	return nil
}
