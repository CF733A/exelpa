package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newBankCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bank",
		Short: "Manage banks",
	}
	cmd.AddCommand(newBankCreateCmd(), newBankUpdateCmd(), newBankListCmd())
	return cmd
}

func newBankCreateCmd() *cobra.Command {
	var name string
	var bik string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a bank",
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := appFromCmd(cmd).Banks.Create(cmd.Context(), name, bikFlagToPtr(bik))
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), id)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Bank name (required)")
	cmd.Flags().StringVar(&bik, "bik", "", "Bank BIK (optional, digits only)")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}

func newBankUpdateCmd() *cobra.Command {
	var id int
	var name string
	var bik string

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a bank",
		RunE: func(cmd *cobra.Command, args []string) error {
			return appFromCmd(cmd).Banks.Update(cmd.Context(), id, name, bikFlagToPtr(bik))
		},
	}

	cmd.Flags().IntVar(&id, "id", 0, "Bank ID (required)")
	cmd.Flags().StringVar(&name, "name", "", "New bank name (required)")
	cmd.Flags().StringVar(&bik, "bik", "", "New bank BIK (optional, digits only)")
	_ = cmd.MarkFlagRequired("id")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}

func newBankListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List banks",
		RunE: func(cmd *cobra.Command, args []string) error {
			banks, err := appFromCmd(cmd).Banks.List(cmd.Context())
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			for _, b := range banks {
				bik := ""
				if b.Bik != nil {
					bik = *b.Bik
				}
				fmt.Fprintf(out, "%d\t%s\t%s\n", b.ID, b.Name, bik)
			}
			return nil
		},
	}
}

// bikFlagToPtr переводит пустой флаг --bik в nil
func bikFlagToPtr(bik string) *string {
	if bik == "" {
		return nil
	}
	return &bik
}
