package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var sttStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop an STT session for a room",
	Run: func(cmd *cobra.Command, args []string) {
		roomName, err := cmd.Flags().GetString("room-name")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.STTBaseInput{
			RoomName:  roomName,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.stt.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.STTStop(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	sttCmd.AddCommand(sttStopCmd)

	sttStopCmd.Flags().String("room-name", "", "Room name (required)")
}
