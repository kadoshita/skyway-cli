package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// recordingStopCmd represents the stop command
var recordingStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop recording by delete a recording session",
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
		cobra.CheckErr(actions.RecordingStop(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	recordingCmd.AddCommand(recordingStopCmd)

	recordingStopCmd.Flags().String("channel-id", "", "Channel ID")
	recordingStopCmd.Flags().String("session-id", "", "RecordingSession ID")
}
