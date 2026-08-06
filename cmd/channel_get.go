package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// channelGetCmd represents the (deprecated) get command
var channelGetCmd = &cobra.Command{
	Use:        "get",
	Short:      "Get a channel (deprecated: use `room get`)",
	Args:       cobra.ExactArgs(1),
	Deprecated: "Use `skyway-cli room get` instead.",
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.channel.url", cmd.Flags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		warnChannelDeprecated()
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.ChannelFindInput{
			Id:        args[0],
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.channel.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.ChannelFind(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	channelCmd.AddCommand(channelGetCmd)

	channelGetCmd.Flags().String("url", "https://channel.skyway.ntt.com/v1/json-rpc", "SkyWay Channel API URL. This option can also be set by the skyway.channel.url configuration or the SKYWAY_CHANNEL_URL environment variable.")
}
