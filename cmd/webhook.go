package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// webhookCmd groups SkyWay webhook helpers (`serve` receiver + `verify`).
var webhookCmd = &cobra.Command{
	Use:   "webhook",
	Short: "SkyWay Webhook receive helpers",
	Long: `Utilities for receiving and verifying SkyWay webhooks.

Webhook endpoints and signing keys are configured via the SkyWay Console UI
(SkyWay does not currently expose a public admin API for webhook registration).
This CLI only helps with the receiver side.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.webhook.signing_key", cmd.PersistentFlags().Lookup("signing-key"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("webhook called")
	},
}

func init() {
	rootCmd.AddCommand(webhookCmd)

	webhookCmd.PersistentFlags().String("signing-key", "", "SkyWay webhook signing key (hex). This option can also be set by the skyway.webhook.signing_key configuration or the SKYWAY_WEBHOOK_SIGNING_KEY environment variable.")
}
