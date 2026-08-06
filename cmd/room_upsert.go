package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var roomUpsertCmd = &cobra.Command{
	Use:   "upsert",
	Short: "Find a room by name, or create one if it does not exist",
	Long:  `Wraps the findOrCreateRoom RPC. Handy for scripts that need to be idempotent.`,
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

		in := actions.RoomUpsertInput{
			Name:      name,
			Metadata:  metadata,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.room.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.RoomUpsert(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	roomCmd.AddCommand(roomUpsertCmd)

	roomUpsertCmd.Flags().String("name", "", "Room name")
	roomUpsertCmd.Flags().String("metadata", "", "Room metadata (only applied when creating)")
	roomUpsertCmd.Flags().String("url", "https://room.skyway.ntt.com/v1/json-rpc", "SkyWay Room API URL. This option can also be set by the skyway.room.url configuration or the SKYWAY_ROOM_URL environment variable.")
}
