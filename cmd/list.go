package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func createListCmd(backend string) *cobra.Command {
	var listCmd = &cobra.Command{
		Use:           "list",
		Short:         "List secrets",
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Listing secrets from backend:", backend)
			return nil
		},
	}
	listCmd.Flags().BoolP("filter", "f", false, "Filter listing")
	return listCmd
}
