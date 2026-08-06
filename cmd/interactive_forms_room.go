package cmd

import (
	"context"
	"io"

	"github.com/charmbracelet/huh"
	"github.com/kadoshita/skyway-cli/internal/actions"
)

// roomBaseFields returns the huh fields common to every Room subcommand:
// app id, secret key, and API URL. Values default to what's in viper.
func roomBaseFields(appId, secretKey, url *string) []huh.Field {
	*appId = viperOrEmpty("skyway.app_id")
	*secretKey = viperOrEmpty("skyway.secret_key")
	*url = viperOrEmpty("skyway.room.url")
	if *url == "" {
		*url = "https://room.skyway.ntt.com/v1/json-rpc"
	}
	return []huh.Field{
		huh.NewInput().Title("SkyWay App ID").
			Description("SkyWay Console で発行された UUID").
			Value(appId).Validate(huh.ValidateNotEmpty()),
		huh.NewInput().Title("SkyWay Secret Key").
			Description("Console で発行されたシークレットキー (入力は伏せられます)").
			EchoMode(huh.EchoModePassword).
			Value(secretKey).Validate(huh.ValidateNotEmpty()),
		huh.NewInput().Title("Room API URL").
			Description("既定は https://room.skyway.ntt.com/v1/json-rpc").
			Value(url),
	}
}

func formRoomCreate(ctx context.Context, out io.Writer) error {
	var name, metadata, appId, secretKey, url string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Room 名").
				Description("SkyWay Console で識別する名前 (省略時は id のみで参照)").
				Value(&name),
			huh.NewInput().Title("Room メタデータ").
				Description("任意の文字列。SDK 側で参照可能。省略可").
				Value(&metadata),
		),
		huh.NewGroup(roomBaseFields(&appId, &secretKey, &url)...),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.RoomCreate(ctx, actions.RoomCreateInput{
		Name: name, Metadata: metadata,
		AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}

func formRoomFind(ctx context.Context, out io.Writer) error {
	var id, name, appId, secretKey, url string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Room id").Description("id / name のどちらかは必須").Value(&id),
			huh.NewInput().Title("Room name").Value(&name),
		),
		huh.NewGroup(roomBaseFields(&appId, &secretKey, &url)...),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.RoomFind(ctx, actions.RoomFindInput{
		Id: id, Name: name,
		AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}

func formRoomGet(ctx context.Context, out io.Writer) error {
	var id, appId, secretKey, url string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Room id").
				Description("取得したい Room の id (必須)").
				Value(&id).Validate(huh.ValidateNotEmpty()),
		),
		huh.NewGroup(roomBaseFields(&appId, &secretKey, &url)...),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.RoomFind(ctx, actions.RoomFindInput{
		Id:    id,
		AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}

func formRoomUpsert(ctx context.Context, out io.Writer) error {
	var name, metadata, appId, secretKey, url string
	pretty := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Room 名 (必須)").
				Description("既存があればそれを返し、なければ作成 (findOrCreateRoom)").
				Value(&name).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("メタデータ (作成時のみ適用)").Value(&metadata),
		),
		huh.NewGroup(roomBaseFields(&appId, &secretKey, &url)...),
		huh.NewGroup(huh.NewConfirm().Title("JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.RoomUpsert(ctx, actions.RoomUpsertInput{
		Name: name, Metadata: metadata,
		AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}

func formRoomClose(ctx context.Context, out io.Writer) error {
	var id, appId, secretKey, url string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("閉じる Room の id (必須)").
				Description("closeRoom を呼びます。これは元に戻せない操作です").
				Value(&id).Validate(huh.ValidateNotEmpty()),
		),
		huh.NewGroup(roomBaseFields(&appId, &secretKey, &url)...),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.RoomClose(ctx, actions.RoomCloseInput{
		Id:    id,
		AppId: appId, SecretKey: secretKey, URL: url,
	}, out)
}

func formRoomMemberRemove(ctx context.Context, out io.Writer) error {
	var roomId, memberId, appId, secretKey, url string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Room id (必須)").Value(&roomId).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("Member id (必須)").
				Description("removeMember を呼び、対象の member を Room から切断").
				Value(&memberId).Validate(huh.ValidateNotEmpty()),
		),
		huh.NewGroup(roomBaseFields(&appId, &secretKey, &url)...),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.RoomMemberRemove(ctx, actions.RoomMemberRemoveInput{
		RoomId: roomId, MemberId: memberId,
		AppId: appId, SecretKey: secretKey, URL: url,
	}, out)
}

func formRoomWatch(ctx context.Context, out io.Writer) error {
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
			huh.NewInput().Title("Room id (id / name のどちらか必須)").Value(&id),
			huh.NewInput().Title("Room name").Value(&name),
		),
		huh.NewGroup(
			huh.NewInput().Title("SkyWay App ID").Value(&appId).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("SkyWay Secret Key").EchoMode(huh.EchoModePassword).
				Value(&secretKey).Validate(huh.ValidateNotEmpty()),
			huh.NewInput().Title("RTC API WebSocket URL").
				Description("既定は wss://rtc-api.skyway.ntt.com/ws").
				Value(&url),
		),
		huh.NewGroup(huh.NewConfirm().Title("イベント JSON を整形して表示 (pretty)").Value(&pretty)),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return actions.RoomWatch(ctx, actions.RoomWatchInput{
		Id: id, Name: name,
		AppId: appId, SecretKey: secretKey, URL: url, Pretty: pretty,
	}, out)
}
