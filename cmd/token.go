package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var tokenCmd = &cobra.Command{
	Use:   "token",
	Short: "SkyWay Auth Token Generate Decode and Verify",
	Long: `Generate, decode and verify SkyWay Auth Token.
when do not specify subcommand, generate token.
Note: This command requires the skyway.token.tmpl configuration for generate token.
This command cannot append additional scopes to token template configuration yet.`,
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.app_id", cmd.Flags().Lookup("app-id"))
		viper.BindPFlag("skyway.secret_key", cmd.Flags().Lookup("secret-key"))
		viper.BindPFlag("skyway.token.expire", cmd.Flags().Lookup("expire"))
		viper.BindPFlag("skyway.token.tmpl", cmd.Flags().Lookup("tmpl"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		isAdmin, err := cmd.Flags().GetBool("admin")
		cobra.CheckErr(err)

		in := actions.TokenGenerateInput{
			AppId:     viper.GetString("skyway.app_id"),
			SecretKey: viper.GetString("skyway.secret_key"),
			Expire:    viper.GetInt("skyway.token.expire"),
			Tmpl:      viper.GetString("skyway.token.tmpl"),
			IsAdmin:   isAdmin,
		}
		cobra.CheckErr(actions.TokenGenerate(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	rootCmd.AddCommand(tokenCmd)

	tokenCmd.Flags().String("app-id", "", "SkyWay App ID. This option can also be set by the skyway.app_id configuration or the SKYWAY_APP_ID environment variable.")
	tokenCmd.Flags().String("secret-key", "", "SkyWay Secret Key. This option can also be set by the skyway.secret_key configuration or the SKYWAY_SECRET_KEY environment variable.")
	tokenCmd.Flags().Int("expire", 3600, "Token expire time in seconds. This option can also be set by the skyway.token.expire configuration or the SKYWAY_TOKEN_EXPIRE environment variable.")
	tokenCmd.Flags().String("tmpl", "", "Token template. This option can also be set by the skyway.token.tmpl configuration or the SKYWAY_TOKEN_TMPL environment variable.")

	tokenCmd.Flags().Bool("admin", false, "Generate SkyWay Admin Auth Token")
}
