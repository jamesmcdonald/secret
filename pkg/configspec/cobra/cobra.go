package cobra

import (
	"context"

	"github.com/jamesmcdonald/secret/internal/secret"
	"github.com/jamesmcdonald/secret/pkg/configspec"
	. "github.com/spf13/cobra"
)

func BindFlags(cmd *Command, source any, backend string) {
	config := configspec.FromStruct(source)

	for _, param := range config {
		switch param.Type {
		case "string":
			def, ok := param.Default.(string)
			if !ok {
				def = ""
			}
			if param.Short != "" {
				cmd.Flags().StringP(param.Name, param.Short, def, param.Description)
			} else {
				cmd.Flags().String(param.Name, def, param.Description)
			}
		case "bool":
			def, ok := param.Default.(bool)
			if !ok {
				def = false
			}
			if param.Short != "" {
				cmd.Flags().BoolP(param.Name, param.Short, def, param.Description)
			} else {
				cmd.Flags().Bool(param.Name, def, param.Description)
			}
		case "int":
			def, ok := param.Default.(int)
			if !ok {
				def = 0
			}
			if param.Short != "" {
				cmd.Flags().IntP(param.Name, param.Short, def, param.Description)
			} else {
				cmd.Flags().Int(param.Name, def, param.Description)
			}
		}
		if param.Required {
			cmd.MarkFlagRequired(param.Name)
		}
		if param.Completer != "" {
			cmd.RegisterFlagCompletionFunc(param.Name, func(cmd *Command, args []string, toComplete string) ([]string, error) {
				// Create a temporary store to get completions
				store, err := secret.NewStore(backend, nil, false)
				if err != nil {
					return nil, err
				}
				// Collect current flag values
				config := CollectFlags(cmd, store)
				store, err = secret.NewStore(backend, config, true)
				if err != nil {
					// If connect fails, try without connecting
					store, err = secret.NewStore(backend, config, false)
					if err != nil {
						return nil, err
					}
				}
				return store.Complete(context.Background(), param.Completer, toComplete)
			})
		}
	}
}

func CollectFlags(cmd *cobra.Command, dest any) map[string]any {
	config := configspec.FromStruct(dest)
	out := make(map[string]any)

	for _, param := range config {
		switch param.Type {
		case "string":
			out[param.Name], _ = cmd.Flags().GetString(param.Name)
		case "bool":
			out[param.Name], _ = cmd.Flags().GetBool(param.Name)
		case "int":
			out[param.Name], _ = cmd.Flags().GetInt(param.Name)
		}
	}
	return out
}
