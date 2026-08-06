package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// channelFindCmd represents the (deprecated) find command
var channelFindCmd = &cobra.Command{
	Use:        "find",
	Short:      "Find a channel by id or name (deprecated: use `room find`)",
	Deprecated: "Use `skyway-cli room find` instead.",
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.channel.url", cmd.Flags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		warnChannelDeprecated()
		id, err := cmd.Flags().GetString("id")
		cobra.CheckErr(err)
		name, err := cmd.Flags().GetString("name")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.ChannelFindInput{
			Id:        id,
			Name:      name,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.channel.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.ChannelFind(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	channelCmd.AddCommand(channelFindCmd)

	channelFindCmd.Flags().String("id", "", "Channel id")
	channelFindCmd.Flags().String("name", "", "Channel name")
	channelFindCmd.Flags().String("url", "https://channel.skyway.ntt.com/v1/json-rpc", "SkyWay Channel API URL. This option can also be set by the skyway.channel.url configuration or the SKYWAY_CHANNEL_URL environment variable.")
}
