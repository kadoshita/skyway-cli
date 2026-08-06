package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// webhookCmd groups SkyWay webhook helpers (`serve` receiver, `verify`,
// `send` dummy sender).
var webhookCmd = &cobra.Command{
	Use:   "webhook",
	Short: "SkyWay Webhook helpers (receive, verify, send)",
	Long: `Utilities for receiving, verifying, and sending SkyWay webhooks.

Webhook endpoints and signing keys are configured via the SkyWay Console UI
(SkyWay does not currently expose a public admin API for webhook registration).
This CLI helps with the receiver side (` + "`serve` / `verify`" + `) and with
generating signed dummy requests (` + "`send`" + `) for exercising a receiver.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("webhook called")
	},
}

func init() {
	rootCmd.AddCommand(webhookCmd)

	webhookCmd.PersistentFlags().String("signing-key", "", "SkyWay webhook signing key (hex). This option can also be set by the skyway.webhook.signing_key configuration or the SKYWAY_WEBHOOK_SIGNING_KEY environment variable.")
	// PersistentPreRun 経由の bind は、子コマンド側での cmd.PersistentFlags().Lookup
	// が親の PersistentFlags を見つけられず nil になり無効化されるため、init 時に
	// 直接束縛する。この pflag はプロセス全体で共有される。
	viper.BindPFlag("skyway.webhook.signing_key", webhookCmd.PersistentFlags().Lookup("signing-key"))
}
