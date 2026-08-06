package cmd

import (
	"context"
	"fmt"
	"io"

	"github.com/charmbracelet/huh"
	"github.com/spf13/viper"
)

// wizardOp identifies each menu entry, keeping label / dispatcher wiring in
// one table.
type wizardOp string

const (
	opRoomCreate       wizardOp = "room:create"
	opRoomFind         wizardOp = "room:find"
	opRoomGet          wizardOp = "room:get"
	opRoomUpsert       wizardOp = "room:upsert"
	opRoomClose        wizardOp = "room:close"
	opRoomMemberRemove wizardOp = "room:member:remove"
	opRoomWatch        wizardOp = "room:watch"

	opRecordingStart wizardOp = "recording:start"
	opRecordingGet   wizardOp = "recording:get"
	opRecordingStop  wizardOp = "recording:stop"

	opTokenGenerate wizardOp = "token:generate"
	opTokenVerify   wizardOp = "token:verify"
	opTokenDecode   wizardOp = "token:decode"
	opTokenServe    wizardOp = "token:serve"

	opWebhookServe  wizardOp = "webhook:serve"
	opWebhookVerify wizardOp = "webhook:verify"
	opWebhookSend   wizardOp = "webhook:send"

	opSTTStart wizardOp = "stt:start"
	opSTTStop  wizardOp = "stt:stop"
	opSTTGet   wizardOp = "stt:get"

	opChannelLegacy wizardOp = "channel:legacy"
)

// wizardMenuEntry pairs a menu label with its dispatch. Ordered to keep the
// menu grouped by feature area.
var wizardMenu = []struct {
	Label string
	Op    wizardOp
}{
	{"[Room] Create", opRoomCreate},
	{"[Room] Find (by id or name)", opRoomFind},
	{"[Room] Get (by id)", opRoomGet},
	{"[Room] Upsert (find or create)", opRoomUpsert},
	{"[Room] Close", opRoomClose},
	{"[Room] Member remove", opRoomMemberRemove},
	{"[Room] Watch events", opRoomWatch},
	{"[Recording] Start", opRecordingStart},
	{"[Recording] Get", opRecordingGet},
	{"[Recording] Stop", opRecordingStop},
	{"[Token] Generate", opTokenGenerate},
	{"[Token] Verify", opTokenVerify},
	{"[Token] Decode", opTokenDecode},
	{"[Token] Serve (HTTP)", opTokenServe},
	{"[Webhook] Serve (receive & verify)", opWebhookServe},
	{"[Webhook] Verify (single signature)", opWebhookVerify},
	{"[Webhook] Send (dummy signed request)", opWebhookSend},
	{"[STT] Start", opSTTStart},
	{"[STT] Stop", opSTTStop},
	{"[STT] Get", opSTTGet},
	{"[Channel] Legacy channel operations (deprecated)", opChannelLegacy},
}

// runWizard shows the top menu and dispatches to the selected form.
// Each form function is responsible for its own huh.Form and its own
// call into internal/actions.
func runWizard(ctx context.Context, out io.Writer) error {
	var choice wizardOp
	options := make([]huh.Option[wizardOp], 0, len(wizardMenu))
	for _, e := range wizardMenu {
		options = append(options, huh.NewOption(e.Label, e.Op))
	}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[wizardOp]().
				Title("skyway-cli wizard").
				Description("使いたい操作を選択してください").
				Options(options...).
				Value(&choice),
		),
	)
	if err := form.RunWithContext(ctx); err != nil {
		return err
	}
	return dispatchWizard(ctx, out, choice)
}

func dispatchWizard(ctx context.Context, out io.Writer, op wizardOp) error {
	switch op {
	case opRoomCreate:
		return formRoomCreate(ctx, out)
	case opRoomFind:
		return formRoomFind(ctx, out)
	case opRoomGet:
		return formRoomGet(ctx, out)
	case opRoomUpsert:
		return formRoomUpsert(ctx, out)
	case opRoomClose:
		return formRoomClose(ctx, out)
	case opRoomMemberRemove:
		return formRoomMemberRemove(ctx, out)
	case opRoomWatch:
		return formRoomWatch(ctx, out)
	case opRecordingStart:
		return formRecordingStart(ctx, out)
	case opRecordingGet:
		return formRecordingGet(ctx, out)
	case opRecordingStop:
		return formRecordingStop(ctx, out)
	case opTokenGenerate:
		return formTokenGenerate(ctx, out)
	case opTokenVerify:
		return formTokenVerify(ctx, out)
	case opTokenDecode:
		return formTokenDecode(ctx, out)
	case opTokenServe:
		return formTokenServe(ctx, out)
	case opWebhookServe:
		return formWebhookServe(ctx, out)
	case opWebhookVerify:
		return formWebhookVerify(ctx, out)
	case opWebhookSend:
		return formWebhookSend(ctx, out)
	case opSTTStart:
		return formSTTStart(ctx, out)
	case opSTTStop:
		return formSTTStop(ctx, out)
	case opSTTGet:
		return formSTTGet(ctx, out)
	case opChannelLegacy:
		return formChannelLegacy(ctx, out)
	default:
		return fmt.Errorf("unknown wizard op: %s", op)
	}
}

// viperOrEmpty returns the viper string, or "" — a tiny helper to keep form
// code readable when we want to pre-fill from config without failing on
// missing keys.
func viperOrEmpty(key string) string {
	return viper.GetString(key)
}
