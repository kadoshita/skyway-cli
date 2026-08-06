package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// warnChannelDeprecated prints a one-line stderr notice before running any
// Channel API subcommand. The functionality is preserved for backwards
// compatibility, but Channel API is deprecated in favor of Room API.
func warnChannelDeprecated() {
	fmt.Fprintln(os.Stderr, "warning: Channel API is deprecated. Use `skyway-cli room ...` instead.")
}

// channelCmd represents the (deprecated) channel command group.
var channelCmd = &cobra.Command{
	Use:        "channel",
	Short:      "Channel operations (deprecated: use `room`)",
	Deprecated: "Use `skyway-cli room ...` instead.",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.app_id", cmd.PersistentFlags().Lookup("app-id"))
		viper.BindPFlag("skyway.secret_key", cmd.PersistentFlags().Lookup("secret-key"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		warnChannelDeprecated()
		fmt.Println("channel called")
	},
}

func init() {
	rootCmd.AddCommand(channelCmd)

	channelCmd.PersistentFlags().String("app-id", "", "SkyWay App ID. This option can also be set by the skyway.app_id configuration or the SKYWAY_APP_ID environment variable.")
	channelCmd.PersistentFlags().String("secret-key", "", "SkyWay Secret Key. This option can also be set by the skyway.secret_key configuration or the SKYWAY_SECRET_KEY environment variable.")
	channelCmd.PersistentFlags().BoolP("pretty", "p", false, "Pretty print JSON")
}
