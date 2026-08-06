package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var roomWatchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch room events over WebSocket",
	Long: `Subscribes to Room-scoped events via wss://rtc-api.skyway.ntt.com/ws.
Uses the subscribeRoomEvents JSON-RPC method (Channel API's equivalent was
subscribeChannelEvents). If rtc-api rejects the v2-shaped token, verify the
method name and token version against the current SkyWay Room API docs.`,
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.rtc_api.url", cmd.Flags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		id, err := cmd.Flags().GetString("id")
		cobra.CheckErr(err)
		name, err := cmd.Flags().GetString("name")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.RoomWatchInput{
			Id:        id,
			Name:      name,
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			URL:       viper.GetString("skyway.rtc_api.url"),
			Pretty:    pretty,
		}
		cobra.CheckErr(actions.RoomWatch(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	roomCmd.AddCommand(roomWatchCmd)

	roomWatchCmd.Flags().String("id", "", "Room id")
	roomWatchCmd.Flags().String("name", "", "Room name")
	roomWatchCmd.Flags().String("url", "wss://rtc-api.skyway.ntt.com/ws", "SkyWay RTC API URL. This option can also be set by the skyway.rtc_api.url configuration or the SKYWAY_RTC_API_URL environment variable.")
}
