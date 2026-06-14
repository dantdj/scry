package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type searchRunner func(SearchOptions) error

func main() {
	if err := newRootCommand(runSearch).Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCommand(runner searchRunner) *cobra.Command {
	var method string
	var options SearchOptions

	cmd := &cobra.Command{
		Use:          "scry <path> <query>",
		Short:        "Search for text in files and directories",
		Args:         validateArgs(&options, &method),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runner(options)
		},
	}

	cmd.Flags().StringVarP(&method, "method", "m", string(SearchMethodBasic), "search method to use")

	return cmd
}

func runSearch(options SearchOptions) error {
	if options.TargetKind == SearchTargetFile {
		return BasicSearchFile(options.Path, options.Query)
	}

	if options.TargetKind == SearchTargetDirectory {
		return BasicSearchDirectory(options.Path, options.Query)
	}

	// Should never be hit, as target kind is calculated, but just in case...
	return fmt.Errorf("unsupported target kind %q", options.TargetKind)
}
