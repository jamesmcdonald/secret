package cmd

import (
	"context"

	"github.com/jamesmcdonald/secret/internal/secret"
	cobracs "github.com/jamesmcdonald/secret/pkg/configspec/cobra"
	"github.com/spf13/cobra"
)

func createReadCmd(backend string) *cobra.Command {
	be, err := secret.NewStore(backend, nil, false)
	if err != nil {
		panic(err)
	}
	var cmd = &cobra.Command{
		Use:     "read <secret>",
		Aliases: []string{"r", "get", "g", "show", "s"},
		Short:   "Read secret",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			config := cobracs.CollectFlags(cmd, be)
			be, err := secret.NewStore(backend, config, true)
			if err != nil {
				return err
			}

			format := secret.FormatYAML
			json, _ := cmd.Flags().GetBool("json")
			toml, _ := cmd.Flags().GetBool("toml")
			if json {
				format = secret.FormatJSON
			} else if toml {
				format = secret.FormatTOML
			}

			name := args[0]
			res, err := be.Get(context.Background(), name)
			if err != nil {
				return err
			}
			rendered, err := res.Marshal(format)
			if err != nil {
				return err
			}
			cmd.OutOrStdout().Write(rendered)

			return nil
		},
	}
	cobracs.BindFlags(cmd, be, backend)
	cmd.Flags().BoolP("toml", "t", false, "Output as TOML")
	cmd.Flags().BoolP("json", "j", false, "Output as JSON")
	cmd.MarkFlagsMutuallyExclusive("toml", "json")
	// get completers from backend
	return cmd
}
