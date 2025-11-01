package cmd

import (
	"fmt"
	"os"

	_ "github.com/jamesmcdonald/secret/internal/secret/gcp"
	"github.com/jamesmcdonald/secret/internal/version"
	"github.com/spf13/cobra"
)

func createRootCmd(backend string) *cobra.Command {
	var rootCmd = &cobra.Command{
		Use:           "secret",
		Short:         "A consistent interface to secrets in different backends",
		SilenceErrors: true,
		SilenceUsage:  true,
		Run: func(cmd *cobra.Command, args []string) {
			if v, _ := cmd.Flags().GetBool("version"); v {
				fmt.Printf("secret version %s [%s]\n", version.Version, version.Commit)
				return
			}
			_ = cmd.Help()
		},
	}
	rootCmd.Flags().BoolP("version", "v", false, "Print version information")
	rootCmd.PersistentFlags().String("backend", "gcp", "Secret backend")
	_ = rootCmd.PersistentFlags().MarkHidden("backend")
	rootCmd.AddCommand(createListCmd(backend))
	rootCmd.AddCommand(createReadCmd(backend))
	return rootCmd
}

func Execute(backend string) {
	rootCmd := createRootCmd(backend)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "secret:", err)
		os.Exit(1)
	}
}
