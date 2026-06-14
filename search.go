package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type SearchMethod string

const (
	SearchMethodBasic SearchMethod = "basic"
)

var validSearchMethods = map[SearchMethod]struct{}{
	SearchMethodBasic: {},
}

type SearchTargetKind string

const (
	SearchTargetFile      SearchTargetKind = "file"
	SearchTargetDirectory SearchTargetKind = "directory"
)

type SearchOptions struct {
	Path       string
	Query      string
	Method     SearchMethod
	TargetKind SearchTargetKind
}

func parseSearchMethod(value string) (SearchMethod, error) {
	method := SearchMethod(value)
	if _, ok := validSearchMethods[method]; !ok {
		return "", fmt.Errorf("unsupported search method %q", value)
	}

	return method, nil
}

func inspectTarget(path string) (SearchTargetKind, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("inspect path %q: %w", path, err)
	}

	if info.IsDir() {
		return SearchTargetDirectory, nil
	}

	if info.Mode().IsRegular() {
		return SearchTargetFile, nil
	}

	return "", fmt.Errorf("path %q must be a regular file or directory", path)
}

func validateArgs(options *SearchOptions, method *string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != 2 {
			return fmt.Errorf("expected <path> and <query> arguments")
		}

		parsedMethod, err := parseSearchMethod(*method)
		if err != nil {
			return err
		}

		targetKind, err := inspectTarget(args[0])
		if err != nil {
			return err
		}

		if args[1] == "" {
			return fmt.Errorf("query must not be empty")
		}

		*options = SearchOptions{
			Path:       args[0],
			Query:      args[1],
			Method:     parsedMethod,
			TargetKind: targetKind,
		}

		return nil
	}
}
