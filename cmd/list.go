package cmd

import (
	"context"
	"fmt"

	"github.com/jamesmcdonald/secret/internal/secret"
	cobracs "github.com/jamesmcdonald/secret/pkg/configspec/cobra"
	"github.com/spf13/cobra"
)

func createListCmd(backend string) *cobra.Command {
	be, err := secret.NewStore(backend, nil, false)
	if err != nil {
		panic(err)
	}
	var cmd = &cobra.Command{
		Use:           "list",
		Short:         "List secrets",
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, args []string) error {
			config := cobracs.CollectFlags(cmd, be)
			be, err := secret.NewStore(backend, config, true)
			if err != nil {
				return err
			}
			res, err := be.List(context.Background(), "")
			if err != nil {
				return err
			}
			for _, r := range res {
				fmt.Fprintln(cmd.OutOrStdout(), r.Name)
			}

			return nil
		},
	}
	cobracs.BindFlags(cmd, be, backend)
	// get completers from backend
	cmd.Flags().BoolP("filter", "f", false, "Filter listing")
	return cmd
}
