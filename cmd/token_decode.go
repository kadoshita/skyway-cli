package cmd

import (
	"github.com/kadoshita/skyway-cli/internal/actions"
	"github.com/spf13/cobra"
)

// tokenDecodeCmd represents the decode command
var tokenDecodeCmd = &cobra.Command{
	Use:   "decode",
	Short: "Decode SkyWay Auth Token or SkyWay Admin Auth Token",
	Run: func(cmd *cobra.Command, args []string) {
		isAdmin, err := cmd.Flags().GetBool("admin")
		cobra.CheckErr(err)
		pretty, err := cmd.Flags().GetBool("pretty")
		cobra.CheckErr(err)

		in := actions.TokenDecodeInput{
			IsAdmin: isAdmin,
			Pretty:  pretty,
			In:      cmd.InOrStdin(),
		}
		cobra.CheckErr(actions.TokenDecode(cmd.Context(), in, cmd.OutOrStdout()))
	},
}

func init() {
	tokenCmd.AddCommand(tokenDecodeCmd)

	tokenDecodeCmd.Flags().BoolP("admin", "a", false, "Decode SkyWay Admin Auth Token")
	tokenDecodeCmd.Flags().BoolP("pretty", "p", false, "Pretty print JSON")
}
