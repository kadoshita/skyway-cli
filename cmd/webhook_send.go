package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kadoshita/skyway-cli/internal"
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var webhookSendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send a signed dummy SkyWay webhook to a target URL",
	Long: `Constructs a SkyWay-shaped webhook envelope for the given event type,
signs it with your signing key (HMAC-SHA256, matching SkyWay's spec — body
concatenated with the header timestamp), and POSTs it to --url.

Useful for exercising a webhook receiver end-to-end without waiting for
real SkyWay traffic. Combine with ` + "`webhook serve`" + ` to smoke-test
the whole pipeline locally.

When --data is omitted, a plausible sample payload is generated for the
chosen event type (fresh UUIDs, a "test-room"/"test-member" pair, etc.).

Use --dry-run to print the request (headers + body + signature) without
actually sending it.

Event types (from the SkyWay Webhook specification):
  WEBHOOK_URL_VERIFICATION
  ROOM_CREATED, ROOM_CLOSED,
  ROOM_MEMBER_JOINED, ROOM_MEMBER_LEFT,
  ROOM_STREAM_PUBLISHED, ROOM_STREAM_UNPUBLISHED,
  ROOM_PUBLICATION_SUBSCRIBED, ROOM_PUBLICATION_UNSUBSCRIBED,
  RECORDING_FILE_STARTED, RECORDING_FILE_SUCCEEDED,
  RECORDING_FILE_FAILED, RECORDING_FILE_ERROR_OCCURRED`,
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.app_id", cmd.Flags().Lookup("app-id"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		url, err := cmd.Flags().GetString("url")
		cobra.CheckErr(err)
		eventType, err := cmd.Flags().GetString("event")
		cobra.CheckErr(err)
		dataRaw, err := cmd.Flags().GetString("data")
		cobra.CheckErr(err)
		timestamp, err := cmd.Flags().GetString("timestamp")
		cobra.CheckErr(err)
		signedTs, err := cmd.Flags().GetString("signed-timestamp")
		cobra.CheckErr(err)
		dryRun, err := cmd.Flags().GetBool("dry-run")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		if !isValidEventType(eventType) {
			cobra.CheckErr(fmt.Errorf("unknown event type: %s (see --help for the accepted list)", eventType))
		}

		var data json.RawMessage
		if strings.TrimSpace(dataRaw) != "" {
			// 事前に JSON 妥当性を確認 (SkyWay 受信側はエラー返さないため、送信前に落とす方が親切)
			if !json.Valid([]byte(dataRaw)) {
				cobra.CheckErr(fmt.Errorf("--data must be valid JSON"))
			}
			data = json.RawMessage(dataRaw)
		}

		in := actions.WebhookSendInput{
			URL:             url,
			SigningKey:      viper.GetString("skyway.webhook.signing_key"),
			AppId:           viper.GetString("skyway.app_id"),
			EventType:       eventType,
			Data:            data,
			Timestamp:       timestamp,
			SignedTimestamp: signedTs,
			DryRun:          dryRun,
			Pretty:          pretty,
		}
		cobra.CheckErr(actions.WebhookSend(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func isValidEventType(s string) bool {
	for _, t := range internal.WebhookEventTypes {
		if t == s {
			return true
		}
	}
	return false
}

func init() {
	webhookCmd.AddCommand(webhookSendCmd)

	webhookSendCmd.Flags().String("url", "", "Target webhook receiver URL")
	webhookSendCmd.Flags().String("event", "", "Event type (required — see --help for accepted values)")
	webhookSendCmd.Flags().String("data", "", "Payload data as JSON. When omitted, a plausible sample is generated for the event type.")
	webhookSendCmd.Flags().String("app-id", "", "SkyWay App ID embedded in the payload envelope. This option can also be set by the skyway.app_id configuration or the SKYWAY_APP_ID environment variable.")
	webhookSendCmd.Flags().String("timestamp", "", "ISO 8601 timestamp for the payload envelope (default: now UTC)")
	webhookSendCmd.Flags().String("signed-timestamp", "", "Value for the X-SkyWay-Request-Timestamp header (unix seconds, default: now)")
	webhookSendCmd.Flags().Bool("dry-run", false, "Print the request that would be sent (headers, body, signature) without sending it")
	webhookSendCmd.Flags().BoolP("pretty", "p", false, "Pretty print JSON")
}
