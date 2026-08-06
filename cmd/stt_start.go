package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var sttStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start an STT session for a room",
	Long: `Starts an STT session by POSTing to /rooms/{room-name}/start.

Use --param key=value (repeatable) to pass STT-specific fields such as
language / model / webhookUrl. Because STT is in β pause, the accepted fields
are not fixed — check the SkyWay STT documentation for your app.`,
	Run: func(cmd *cobra.Command, args []string) {
		roomName, err := cmd.Flags().GetString("room-name")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)
		paramFlags, err := cmd.Flags().GetStringSlice("param")
		cobra.CheckErr(err)

		params, err := actions.ParseParamOverrides(paramFlags)
		cobra.CheckErr(err)

		in := actions.STTStartInput{
			STTBaseInput: actions.STTBaseInput{
				RoomName:  roomName,
				AppId:     viper.GetString("skyway.app_id"),
				SecretKey: viper.GetString("skyway.secret_key"),
				URL:       viper.GetString("skyway.stt.url"),
				Pretty:    pretty,
			},
			Params: params,
		}
		cobra.CheckErr(actions.STTStart(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	sttCmd.AddCommand(sttStartCmd)

	sttStartCmd.Flags().String("room-name", "", "Room name (required)")
	sttStartCmd.Flags().StringSlice("param", nil, "Optional STT start params (key=value, repeatable — e.g. --param language=ja-JP)")
}
