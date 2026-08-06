package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var sttGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get the current STT session state for a room",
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
		cobra.CheckErr(actions.STTGet(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	sttCmd.AddCommand(sttGetCmd)

	sttGetCmd.Flags().String("room-name", "", "Room name (required)")
}
