package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newGroupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group",
		Short: "Manage client groups",
	}
	cmd.AddCommand(newGroupCreateCmd(), newGroupListCmd())
	return cmd
}

func newGroupCreateCmd() *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a client group",
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := appFromCmd(cmd).ClientGroups.Create(cmd.Context(), name)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), id)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Client group name (required)")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}

func newGroupListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List client groups",
		RunE: func(cmd *cobra.Command, args []string) error {
			groups, err := appFromCmd(cmd).ClientGroups.List(cmd.Context())
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			for _, g := range groups {
				fmt.Fprintf(out, "%d\t%s\n", g.ID, g.Name)
			}
			return nil
		},
	}
}
