package cmd

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/huh"
	"github.com/kadoshita/skyway-cli/internal/actions"
)

// channelLegacyOp identifies each legacy Channel API sub-flow inside the
// wizard.
type channelLegacyOp string

const (
	channelOpCreate channelLegacyOp = "channel:create"
	channelOpFind   channelLegacyOp = "channel:find"
	channelOpGet    channelLegacyOp = "channel:get"
	channelOpWatch  channelLegacyOp = "channel:watch"
)

// formChannelLegacy hides the deprecated Channel API operations behind a
// single wizard entry so they don't clutter the primary menu.
func formChannelLegacy(ctx context.Context, out io.Writer) error {
	fmt.Fprintln(os.Stderr, "warning: Channel API is deprecated. Prefer the Room wizard entries.")
	var op channelLegacyOp
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[channelLegacyOp]().Title("Legacy Channel operations").
				Description("Channel API は非推奨です。Room API をご利用ください。").
				Options(
					huh.NewOption("Channel create", channelOpCreate),
					huh.NewOption("Channel find", channelOpFind),
					huh.NewOption("Channel get (by id)", channelOpGet),
					huh.NewOption("Channel watch", channelOpWatch),
				).Value(&op),
		),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	switch op {
	case channelOpCreate:
		return formChannelCreate(ctx, out)
	case channelOpFind:
		return formChannelFind(ctx, out)
	case channelOpGet:
		return formChannelGet(ctx, out)
	case channelOpWatch:
		return formChannelWatch(ctx, out)
	}
	return nil
}

func channelBaseFields(appId, secretKey, url *string) []huh.Field {
	*appId = viperOrEmpty("skyway.app_id")
	*secretKey = viperOrEmpty("skyway.secret_key")
	*url = viperOrEmpty("skyway.channel.url")
	if *url == "" {
		*url = "https://channel.skyway.ntt.com/v1/json-rpc"
	}
	return []huh.Field{
		huh.NewInput().Title("SkyWay App ID").Value(appId).Validate(huh.ValidateNotEmpty()),
		huh.NewInput().Title("SkyWay Secret Key").EchoMode(huh.EchoModePassword).
			Value(secretKey).Validate(huh.ValidateNotEmpty()),
		huh.NewInput().Title("Channel API URL").Value(url),
	}
}

func formChannelCreate(ctx context.Context, out io.Writer) error {
	var name, metadata, appId, secretKey, url string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Channel 名").Value(&name),
			huh.NewInput().Title("Channel メタデータ").Value(&metadata),
		),
		huh.NewGroup(channelBaseFields(&appId, &secretKey, &url)...),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.ChannelCreate(ctx, actions.ChannelCreateInput{
		Name: name, Metadata: metadata,
		AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}

func formChannelFind(ctx context.Context, out io.Writer) error {
	var id, name, appId, secretKey, url string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Channel id").Value(&id),
			huh.NewInput().Title("Channel name").Value(&name),
		),
		huh.NewGroup(channelBaseFields(&appId, &secretKey, &url)...),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.ChannelFind(ctx, actions.ChannelFindInput{
		Id: id, Name: name,
		AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}

func formChannelGet(ctx context.Context, out io.Writer) error {
	var id, appId, secretKey, url string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Channel id (必須)").Value(&id).Validate(huh.ValidateNotEmpty()),
		),
		huh.NewGroup(channelBaseFields(&appId, &secretKey, &url)...),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.ChannelFind(ctx, actions.ChannelFindInput{
		Id:    id,
		AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}

func formChannelWatch(ctx context.Context, out io.Writer) error {
	var id, name, appId, secretKey, url string
	pretty := true
	appId = viperOrEmpty("skyway.app_id")
	secretKey = viperOrEmpty("skyway.secret_key")
	url = viperOrEmpty("skyway.rtc_api.url")
	if url == "" {
		url = "wss://rtc-api.skyway.ntt.com/ws"
	}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Channel id (id / name のどちらか必須)").Value(&id),
			huh.NewInput().Title("Channel name").Value(&name),
		),
		huh.NewGroup(
			huh.NewInput().Title("SkyWay App ID").Value(&appId).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("SkyWay Secret Key").EchoMode(huh.EchoModePassword).
				Value(&secretKey).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("RTC API WebSocket URL").Value(&url),
		),
		huh.NewGroup(huh.NewConfirm().Title("イベント JSON を整形 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.ChannelWatch(ctx, actions.ChannelWatchInput{
		Id: id, Name: name,
		AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}
