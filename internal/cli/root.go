// cli
package cli

import (
	"context"

	"github.com/spf13/cobra"

	"exelpa-v2/internal/run"
)

type appContextKey struct{}

func appFromCmd(cmd *cobra.Command) *run.App {
	return cmd.Context().Value(appContextKey{}).(*run.App)
}

// корневая команда
func NewRootCmd() (*cobra.Command, func()) {
	var cleanup func()

	root := &cobra.Command{
		Use:           "exelpa",
		Short:         "Admin CLI for managing exelpa-v2 reference data",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		app, c, err := run.New(cmd.Context())
		if err != nil {
			return err
		}
		cleanup = c

		cmd.SetContext(context.WithValue(cmd.Context(), appContextKey{}, app))
		return nil
	}

	root.AddCommand(newOwnerCmd(), newBankCmd(), newAccountCmd(), newGroupCmd(), newTUICmd(), newServeCmd())

	return root, func() {
		if cleanup != nil {
			cleanup()
		}
	}
}
