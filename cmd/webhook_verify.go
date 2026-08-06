package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var webhookVerifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify a single SkyWay webhook signature (body from stdin)",
	Long: `Reads a webhook body from stdin and verifies its signature.
Handy for smoke-testing without spinning up the receiver.

Example:
  TS=1700000000
  BODY='{"event":"ROOM_MEMBER_JOINED"}'
  SIG=$(printf '%s%s' "$TS" "$BODY" | openssl dgst -sha256 -hmac <hex-key> | awk '{print $2}')
  printf '%s' "$BODY" | skyway-cli webhook verify \
    --signing-key <hex-key> --timestamp "$TS" --signature "$SIG"`,
	Run: func(cmd *cobra.Command, args []string) {
		timestamp, err := cmd.Flags().GetString("timestamp")
		cobra.CheckErr(err)
		signature, err := cmd.Flags().GetString("signature")
		cobra.CheckErr(err)
		allowStale, err := cmd.Flags().GetBool("allow-stale")
		cobra.CheckErr(err)

		in := actions.WebhookVerifyInput{
			SigningKey: viper.GetString("skyway.webhook.signing_key"),
			Timestamp:  timestamp,
			Signature:  signature,
			AllowStale: allowStale,
			In:         cmd.InOrStdin(),
		}
		cobra.CheckErr(actions.WebhookVerify(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	webhookCmd.AddCommand(webhookVerifyCmd)

	webhookVerifyCmd.Flags().String("timestamp", "", "Webhook request timestamp (X-SkyWay-Request-Timestamp)")
	webhookVerifyCmd.Flags().String("signature", "", "Webhook signature hex (X-SkyWay-Signature)")
	webhookVerifyCmd.Flags().Bool("allow-stale", false, "Skip the 5-minute timestamp freshness check")
}
