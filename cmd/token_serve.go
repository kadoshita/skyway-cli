package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// tokenServeCmd represents the serve command
var tokenServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serve SkyWay Auth Token by HTTP Server",
	Long:  `Serve SkyWay Auth Token when send GET request to /token. Version and --set overrides are inherited from the parent token command semantics.`,
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.app_id", cmd.Flags().Lookup("app-id"))
		viper.BindPFlag("skyway.secret_key", cmd.Flags().Lookup("secret-key"))
		viper.BindPFlag("skyway.token.expire", cmd.Flags().Lookup("expire"))
		viper.BindPFlag("skyway.token.tmpl", cmd.Flags().Lookup("tmpl"))
		viper.BindPFlag("skyway.token.version", cmd.Flags().Lookup("version"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		port, err := cmd.Flags().GetInt("port")
		cobra.CheckErr(err)
		setOverrides, err := cmd.Flags().GetStringSlice("set")
		cobra.CheckErr(err)

		in := actions.TokenServeInput{
			AppId:        viper.GetString("skyway.app_id"),
			SecretKey:    viper.GetString("skyway.secret_key"),
			Expire:       viper.GetInt("skyway.token.expire"),
			Tmpl:         viper.GetString("skyway.token.tmpl"),
			Version:      viper.GetInt("skyway.token.version"),
			SetOverrides: setOverrides,
			Port:         port,
		}
		cobra.CheckErr(actions.TokenServe(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	tokenCmd.AddCommand(tokenServeCmd)

	tokenServeCmd.Flags().String("app-id", "", "SkyWay App ID. This option can also be set by the skyway.app_id configuration or the SKYWAY_APP_ID environment variable.")
	tokenServeCmd.Flags().String("secret-key", "", "SkyWay Secret Key. This option can also be set by the skyway.secret_key configuration or the SKYWAY_SECRET_KEY environment variable.")
	tokenServeCmd.Flags().Int("expire", 3600, "Token expire time in seconds. This option can also be set by the skyway.token.expire configuration or the SKYWAY_TOKEN_EXPIRE environment variable.")
	tokenServeCmd.Flags().String("tmpl", "", "Token template JSON. When empty, v3 uses a built-in default; v2 requires a template. This option can also be set by the skyway.token.tmpl configuration or the SKYWAY_TOKEN_TMPL environment variable.")
	tokenServeCmd.Flags().Int("version", 3, "Auth Token version (2 = legacy, 3 = current default). This option can also be set by the skyway.token.version configuration or the SKYWAY_TOKEN_VERSION environment variable.")
	tokenServeCmd.Flags().StringSlice("set", nil, "Override token template values via sjson key=value pairs (repeatable).")

	tokenServeCmd.Flags().IntP("port", "p", 8080, "HTTP Server Port")
}
