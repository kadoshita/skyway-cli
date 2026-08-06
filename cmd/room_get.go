package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var roomGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a room by id",
	Args:  cobra.ExactArgs(1),
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.room.url", cmd.Flags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.RoomFindInput{
			Id:        args[0],
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.room.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.RoomFind(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	roomCmd.AddCommand(roomGetCmd)

	roomGetCmd.Flags().String("url", "https://room.skyway.ntt.com/v1/json-rpc", "SkyWay Room API URL. This option can also be set by the skyway.room.url configuration or the SKYWAY_ROOM_URL environment variable.")
}
