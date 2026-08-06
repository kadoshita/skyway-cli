package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// channelCreateCmd represents the (deprecated) create command
var channelCreateCmd = &cobra.Command{
	Use:        "create",
	Short:      "Create a channel (deprecated: use `room create`)",
	Deprecated: "Use `skyway-cli room create` instead.",
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.channel.url", cmd.Flags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		warnChannelDeprecated()
		channelName, err := cmd.Flags().GetString("name")
		cobra.CheckErr(err)
		metadata, err := cmd.Flags().GetString("metadata")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.ChannelCreateInput{
			Name:      channelName,
			Metadata:  metadata,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.channel.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.ChannelCreate(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	channelCmd.AddCommand(channelCreateCmd)

	channelCreateCmd.Flags().String("metadata", "", "Channel metadata")
	channelCreateCmd.Flags().String("name", "", "Channel name")
	channelCreateCmd.Flags().String("url", "https://channel.skyway.ntt.com/v1/json-rpc", "SkyWay Channel API URL. This option can also be set by the skyway.channel.url configuration or the SKYWAY_CHANNEL_URL environment variable.")
}
