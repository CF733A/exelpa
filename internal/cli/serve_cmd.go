package cli

import (
	"github.com/spf13/cobra"

	httpserver "exelpa-v2/internal/http"
)

func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Launch the web interface (HTTP server)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return httpserver.NewServer(appFromCmd(cmd)).Run(cmd.Context())
		},
	}
}
