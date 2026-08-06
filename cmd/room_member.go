package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// roomMemberCmd groups member-scoped operations under `room member`.
var roomMemberCmd = &cobra.Command{
	Use:   "member",
	Short: "Room member operations",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("room member called")
	},
}

func init() {
	roomCmd.AddCommand(roomMemberCmd)
}
