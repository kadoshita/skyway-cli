package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// tokenVerifyCmd represents the verify command
var tokenVerifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify SkyWay Auth Token",
	PreRun: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("skyway.secret_key", cmd.Flags().Lookup("secret-key"))
	},
	Run: func(cmd *cobra.Command, args []string) {
		in := actions.TokenVerifyInput{
			SecretKey: viper.GetString("skyway.secret_key"),
			In:        cmd.InOrStdin(),
		}
		cobra.CheckErr(actions.TokenVerify(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	tokenCmd.AddCommand(tokenVerifyCmd)

	tokenVerifyCmd.Flags().String("secret-key", "", "SkyWay Secret Key. This option can also be set by the skyway.secret_key configuration or the SKYWAY_SECRET_KEY environment variable.")
}
