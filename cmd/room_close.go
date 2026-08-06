package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var roomCloseCmd = &cobra.Command{
	Use:   "close",
	Short: "Close (delete) a room",
	Long:  `Calls closeRoom. This capability does not exist in the legacy Channel API.`,
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.room.url", cmd.Flags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		id, err := cmd.Flags().GetString("id")
		cobra.CheckErr(err)

		in := actions.RoomCloseInput{
			Id:        id,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.room.url"),
		}
		cobra.CheckErr(actions.RoomClose(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	roomCmd.AddCommand(roomCloseCmd)

	roomCloseCmd.Flags().String("id", "", "Room id (required)")
	roomCloseCmd.Flags().String("url", "https://room.skyway.ntt.com/v1/json-rpc", "SkyWay Room API URL. This option can also be set by the skyway.room.url configuration or the SKYWAY_ROOM_URL environment variable.")
}
