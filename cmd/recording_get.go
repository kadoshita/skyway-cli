package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// recordingGetCmd represents the get command
var recordingGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a recording session",
	Run: func(cmd *cobra.Command, args []string) {
		channelId, err := cmd.Flags().GetString("channel-id")
		cobra.CheckErr(err)
		sessionId, err := cmd.Flags().GetString("session-id")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.RecordingSessionInput{
			ChannelId: channelId,
			SessionId: sessionId,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.recording.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.RecordingGet(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	recordingCmd.AddCommand(recordingGetCmd)

	recordingGetCmd.Flags().String("channel-id", "", "Channel ID")
	recordingGetCmd.Flags().String("session-id", "", "RecordingSession ID")
}
