package cli

import (
	"github.com/spf13/cobra"

	"exelpa-v2/internal/tui"
)

func newTUICmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Launch the interactive terminal UI",
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.Run(cmd.Context(), appFromCmd(cmd))
		},
	}
}
