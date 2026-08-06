package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var roomMemberRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Forcibly remove a member from a room",
	Long:  `Calls removeMember. This capability does not exist in the legacy Channel API.`,
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.room.url", cmd.Flags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		roomId, err := cmd.Flags().GetString("room-id")
		cobra.CheckErr(err)
		memberId, err := cmd.Flags().GetString("member-id")
		cobra.CheckErr(err)

		in := actions.RoomMemberRemoveInput{
			RoomId:    roomId,
			MemberId:  memberId,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.room.url"),
		}
		cobra.CheckErr(actions.RoomMemberRemove(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	roomMemberCmd.AddCommand(roomMemberRemoveCmd)

	roomMemberRemoveCmd.Flags().String("room-id", "", "Room id (required)")
	roomMemberRemoveCmd.Flags().String("member-id", "", "Member id (required)")
	roomMemberRemoveCmd.Flags().String("url", "https://room.skyway.ntt.com/v1/json-rpc", "SkyWay Room API URL. This option can also be set by the skyway.room.url configuration or the SKYWAY_ROOM_URL environment variable.")
}
