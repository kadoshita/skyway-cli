package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var webhookServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Receive SkyWay webhooks and print verified payloads to stdout",
	Long: `Starts an HTTP server that:
  - Responds to the SkyWay verification handshake ({"challenge":"..."}) within 3s.
  - Verifies each request's HMAC-SHA256 signature using --signing-key.
  - On success, prints the raw JSON body to stdout and returns 204.
  - On failure, returns 401 and logs the error.`,
	Run: func(cmd *cobra.Command, args []string) {
		port, err := cmd.Flags().GetInt("port")
		cobra.CheckErr(err)
		allowStale, err := cmd.Flags().GetBool("allow-stale")
		cobra.CheckErr(err)

		in := actions.WebhookServeInput{
			SigningKey: viper.GetString("skyway.webhook.signing_key"),
			Port:       port,
			AllowStale: allowStale,
		}
		cobra.CheckErr(actions.WebhookServe(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	webhookCmd.AddCommand(webhookServeCmd)

	webhookServeCmd.Flags().IntP("port", "p", 8080, "HTTP server port")
	webhookServeCmd.Flags().Bool("allow-stale", false, "Skip the 5-minute timestamp freshness check (for local replay debugging)")
}
