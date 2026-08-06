package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var roomCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a room",
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.room.url", cmd.Flags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		name, err := cmd.Flags().GetString("name")
		cobra.CheckErr(err)
		metadata, err := cmd.Flags().GetString("metadata")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.RoomCreateInput{
			Name:      name,
			Metadata:  metadata,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.room.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.RoomCreate(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	roomCmd.AddCommand(roomCreateCmd)

	roomCreateCmd.Flags().String("name", "", "Room name")
	roomCreateCmd.Flags().String("metadata", "", "Room metadata")
	roomCreateCmd.Flags().String("url", "https://room.skyway.ntt.com/v1/json-rpc", "SkyWay Room API URL. This option can also be set by the skyway.room.url configuration or the SKYWAY_ROOM_URL environment variable.")
}
