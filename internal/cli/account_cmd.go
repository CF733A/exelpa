package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newAccountCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "account",
		Short: "Manage accounts",
	}
	cmd.AddCommand(newAccountCreateCmd(), newAccountUpdateCmd(), newAccountListCmd())
	return cmd
}

func newAccountCreateCmd() *cobra.Command {
	var number string
	var ownerID, bankID int
	var transit bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an account",
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := appFromCmd(cmd).Accounts.Create(cmd.Context(), number, ownerID, bankID, transit)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), id)
			return nil
		},
	}

	cmd.Flags().StringVar(&number, "number", "", "Account number (required)")
	cmd.Flags().IntVar(&ownerID, "owner-id", 0, "Existing owner ID (required)")
	cmd.Flags().IntVar(&bankID, "bank-id", 0, "Existing bank ID (required)")
	cmd.Flags().BoolVar(&transit, "transit", false, "Mark account as transit")
	_ = cmd.MarkFlagRequired("number")
	_ = cmd.MarkFlagRequired("owner-id")
	_ = cmd.MarkFlagRequired("bank-id")

	return cmd
}

func newAccountUpdateCmd() *cobra.Command {
	var id, ownerID, bankID int
	var number string
	var transit bool

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update an account",
		RunE: func(cmd *cobra.Command, args []string) error {
			var numberPtr *string
			var ownerIDPtr, bankIDPtr *int
			var transitPtr *bool

			if cmd.Flags().Changed("number") {
				numberPtr = &number
			}
			if cmd.Flags().Changed("owner-id") {
				ownerIDPtr = &ownerID
			}
			if cmd.Flags().Changed("bank-id") {
				bankIDPtr = &bankID
			}
			if cmd.Flags().Changed("transit") {
				transitPtr = &transit
			}

			return appFromCmd(cmd).Accounts.Update(cmd.Context(), id, numberPtr, ownerIDPtr, bankIDPtr, transitPtr)
		},
	}

	cmd.Flags().IntVar(&id, "id", 0, "Account ID (required)")
	cmd.Flags().StringVar(&number, "number", "", "New account number")
	cmd.Flags().IntVar(&ownerID, "owner-id", 0, "New existing owner ID")
	cmd.Flags().IntVar(&bankID, "bank-id", 0, "New existing bank ID")
	cmd.Flags().BoolVar(&transit, "transit", false, "New transit flag value")
	_ = cmd.MarkFlagRequired("id")

	return cmd
}

func newAccountListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List accounts",
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := appFromCmd(cmd).Accounts.List(cmd.Context())
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			for _, item := range items {
				fmt.Fprintf(out, "%d\t%s\t%s\t%s\t%t\n",
					item.Account.ID, item.Account.Number, item.OwnerName, item.BankName, item.Account.IsTransit)
			}
			return nil
		},
	}
}
