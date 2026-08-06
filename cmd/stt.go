package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// sttCmd groups SkyWay Speech-to-Text (STT) session control.
var sttCmd = &cobra.Command{
	Use:   "stt",
	Short: "SkyWay Speech-to-Text session control",
	Long: `Control SkyWay STT sessions (start / stop / get).

NOTE: SkyWay STT is currently in β pause. The endpoint layout and request
shape here follows the last published β documentation and may change when GA
lands. Set skyway.stt.url in your config (or --url) — there is no built-in
default because the URL is not yet frozen.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.app_id", cmd.PersistentFlags().Lookup("app-id"))
		viper.BindPFlag("skyway.secret_key", cmd.PersistentFlags().Lookup("secret-key"))
		viper.BindPFlag("skyway.stt.url", cmd.PersistentFlags().Lookup("url"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("stt called")
	},
}

func init() {
	rootCmd.AddCommand(sttCmd)

	sttCmd.PersistentFlags().String("app-id", "", "SkyWay App ID. This option can also be set by the skyway.app_id configuration or the SKYWAY_APP_ID environment variable.")
	sttCmd.PersistentFlags().String("secret-key", "", "SkyWay Secret Key. This option can also be set by the skyway.secret_key configuration or the SKYWAY_SECRET_KEY environment variable.")
	sttCmd.PersistentFlags().String("url", "", "SkyWay STT API URL (β; no default). This option can also be set by the skyway.stt.url configuration or the SKYWAY_STT_URL environment variable.")
	sttCmd.PersistentFlags().BoolP("pretty", "p", false, "Pretty print JSON")
}
