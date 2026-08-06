package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// channelWatchCmd represents the (deprecated) watch command
var channelWatchCmd = &cobra.Command{
	Use:        "watch",
	Short:      "Watch channel events (deprecated: use `room watch`)",
	Deprecated: "Use `skyway-cli room watch` instead.",
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.rtc_api.url", cmd.Flags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		warnChannelDeprecated()
		id, err := cmd.Flags().GetString("id")
		cobra.CheckErr(err)
		name, err := cmd.Flags().GetString("name")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.ChannelWatchInput{
			Id:        id,
			Name:      name,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.rtc_api.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.ChannelWatch(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	channelCmd.AddCommand(channelWatchCmd)

	channelWatchCmd.Flags().String("id", "", "Channel id")
	channelWatchCmd.Flags().String("name", "", "Channel name")

	channelWatchCmd.Flags().String("url", "wss://rtc-api.skyway.ntt.com/ws", "SkyWay RTC API URL. This option can also be set by the skyway.rtc_api.url configuration or the SKYWAY_RTC_API_URL environment variable.")
}
