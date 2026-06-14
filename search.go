package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

type searchFunc func(path string, query string, out io.Writer) error

type SearchMethod string

const (
	SearchMethodBasic SearchMethod = "basic"
)

var searchMethods = map[SearchMethod]searchFunc{
	SearchMethodBasic: BasicSearch,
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
	if _, ok := searchMethods[method]; !ok {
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

func BasicSearch(path string, query string, out io.Writer) error {
	targetKind, err := inspectTarget(path)
	if err != nil {
		return err
	}

	if targetKind == SearchTargetFile {
		return BasicSearchFile(path, query, out)
	}

	if targetKind == SearchTargetDirectory {
		return BasicSearchDirectory(path, query, out)
	}

	return fmt.Errorf("unsupported target kind %q", targetKind)
}

func BasicSearchFile(path string, query string, out io.Writer) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open file %q: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		if strings.Contains(scanner.Text(), query) {
			if _, err := fmt.Fprintf(out, "%s:%d:%s\n", path, line, scanner.Text()); err != nil {
				return fmt.Errorf("write match output: %w", err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan file %q: %w", path, err)
	}

	return nil
}

func BasicSearchDirectory(directory string, query string, out io.Writer) error {
	files, err := os.ReadDir(directory)
	if err != nil {
		return fmt.Errorf("failed to read directory %q: %w", directory, err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue // Skip subdirectories for simplicity
		}
		filePath := filepath.Join(directory, file.Name())
		err := BasicSearchFile(filePath, query, out)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error searching in file %q: %v\n", filePath, err)
		}
	}
	return nil
}
