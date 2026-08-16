package cmd

import (
	"errors"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// runInteractiveDefault launches the wizard. Used both by the explicit
// `interactive`/`wizard` command and as rootCmd's default Run when no
// subcommand is given.
//
// Requires a TTY. If stdin is not a terminal (e.g. piped input, CI), the
// caller should fall back to flag-based commands.
func runInteractiveDefault(cmd *cobra.Command) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("interactive mode requires a TTY")
	}
	return runWizard(cmd.Context(), cmd.OutOrStdout())
}

// interactiveCmd is the wizard entry point: a top-level command that walks
// the user through a form for whichever operation they pick from a menu.
// Every non-interactive CLI command has a corresponding wizard flow so users
// do not need to memorize flag names or the SkyWay parameter vocabulary.
var interactiveCmd = &cobra.Command{
	Use:     "interactive",
	Aliases: []string{"wizard"},
	Short:   "Interactive form-driven wizard for all skyway-cli operations",
	Long: `Presents a menu of every supported operation (Room, Recording, Token,
Webhook, STT, and legacy Channel) and prompts for parameters one field at a
time with helpful descriptions. Values you provide are wired into the same
internal/actions functions the non-interactive commands use, so behavior is
identical to running the flag-based command with the same parameters.

Requires a TTY. If stdin is not a terminal (e.g. piped input, CI), fall back
to the flag-based commands.`,
	Run: func(cmd *cobra.Command, args []string) {
		cobra.CheckErr(runInteractiveDefault(cmd))
	},
}

func init() {
	rootCmd.AddCommand(interactiveCmd)
}
