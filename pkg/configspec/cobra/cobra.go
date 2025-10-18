package cobra

import (
	"github.com/jamesmcdonald/secret/pkg/configspec"
	"github.com/spf13/cobra"
)

func BindFlags(cmd *cobra.Command, source any) {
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
