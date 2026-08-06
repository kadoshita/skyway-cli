package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// roomCmd is the parent for Room API operations (the Channel API successor).
var roomCmd = &cobra.Command{
	Use:   "room",
	Short: "Room operations",
	Long: `Manage SkyWay Rooms via the Room API (the successor to the Channel API).
Supported subcommands: create, find, get, upsert, close, member remove, watch.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.app_id", cmd.PersistentFlags().Lookup("app-id"))
		viper.BindPFlag("skyway.secret_key", cmd.PersistentFlags().Lookup("secret-key"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("room called")
	},
}

func init() {
	rootCmd.AddCommand(roomCmd)

	roomCmd.PersistentFlags().String("app-id", "", "SkyWay App ID. This option can also be set by the skyway.app_id configuration or the SKYWAY_APP_ID environment variable.")
	roomCmd.PersistentFlags().String("secret-key", "", "SkyWay Secret Key. This option can also be set by the skyway.secret_key configuration or the SKYWAY_SECRET_KEY environment variable.")
	roomCmd.PersistentFlags().BoolP("pretty", "p", false, "Pretty print JSON")
}
