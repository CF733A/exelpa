package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newOwnerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "owner",
		Short: "Manage owners",
	}
	cmd.AddCommand(newOwnerCreateCmd(), newOwnerUpdateCmd(), newOwnerListCmd())
	return cmd
}

func newOwnerCreateCmd() *cobra.Command {
	var firstName, lastName, middleName, companyName string
	var clientGroupID int

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an owner",
		RunE: func(cmd *cobra.Command, args []string) error {
			var middleNamePtr, companyNamePtr *string
			if cmd.Flags().Changed("middle-name") {
				middleNamePtr = &middleName
			}
			if cmd.Flags().Changed("company-name") {
				companyNamePtr = &companyName
			}

			id, err := appFromCmd(cmd).Owners.Create(cmd.Context(), firstName, lastName, middleNamePtr, companyNamePtr, clientGroupID)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), id)
			return nil
		},
	}

	cmd.Flags().StringVar(&firstName, "first-name", "", "Owner first name (required)")
	cmd.Flags().StringVar(&lastName, "last-name", "", "Owner last name (required)")
	cmd.Flags().StringVar(&middleName, "middle-name", "", "Owner middle name")
	cmd.Flags().StringVar(&companyName, "company-name", "", "Owner company name")
	cmd.Flags().IntVar(&clientGroupID, "client-group-id", 0, "Client group ID (required)")
	_ = cmd.MarkFlagRequired("first-name")
	_ = cmd.MarkFlagRequired("last-name")
	_ = cmd.MarkFlagRequired("client-group-id")

	return cmd
}

func newOwnerUpdateCmd() *cobra.Command {
	var id int
	var firstName, lastName, middleName, companyName string
	var clientGroupID int

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update an owner",
		RunE: func(cmd *cobra.Command, args []string) error {
			var firstNamePtr, lastNamePtr, middleNamePtr, companyNamePtr *string
			var clientGroupIDPtr *int
			if cmd.Flags().Changed("first-name") {
				firstNamePtr = &firstName
			}
			if cmd.Flags().Changed("last-name") {
				lastNamePtr = &lastName
			}
			if cmd.Flags().Changed("middle-name") {
				middleNamePtr = &middleName
			}
			if cmd.Flags().Changed("company-name") {
				companyNamePtr = &companyName
			}
			if cmd.Flags().Changed("client-group-id") {
				clientGroupIDPtr = &clientGroupID
			}

			return appFromCmd(cmd).Owners.Update(cmd.Context(), id, firstNamePtr, lastNamePtr, middleNamePtr, companyNamePtr, clientGroupIDPtr)
		},
	}

	cmd.Flags().IntVar(&id, "id", 0, "Owner ID (required)")
	cmd.Flags().StringVar(&firstName, "first-name", "", "New first name")
	cmd.Flags().StringVar(&lastName, "last-name", "", "New last name")
	cmd.Flags().StringVar(&middleName, "middle-name", "", "New middle name")
	cmd.Flags().StringVar(&companyName, "company-name", "", "New company name")
	cmd.Flags().IntVar(&clientGroupID, "client-group-id", 0, "New client group ID")
	_ = cmd.MarkFlagRequired("id")

	return cmd
}

func newOwnerListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List owners",
		RunE: func(cmd *cobra.Command, args []string) error {
			owners, err := appFromCmd(cmd).Owners.List(cmd.Context())
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			for _, o := range owners {
				middleName := ""
				if o.MiddleName != nil {
					middleName = *o.MiddleName
				}
				companyName := ""
				if o.CompanyName != nil {
					companyName = *o.CompanyName
				}
				fmt.Fprintf(out, "%d\t%s\t%s\t%s\t%s\t%d\n", o.ID, o.LastName, o.FirstName, middleName, companyName, o.ClientGroupID)
			}
			return nil
		},
	}
}
