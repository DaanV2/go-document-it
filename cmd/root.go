// Package cmd contains the CLI commands.
package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"charm.land/fang/v2"
	"charm.land/log/v2"
	"github.com/spf13/cobra"

	"github.com/DaanV2/go-document-it/infrastructure/logging"
	"github.com/DaanV2/go-document-it/infrastructure/version"
	"github.com/DaanV2/go-document-it/internal/generator"
)

// ErrStale is returned in check mode when markdown files are out of date.
var ErrStale = errors.New("markdown files are out of date, run go-document-it to update them")

// NewRootCmd builds the root command and all its subcommands.
func NewRootCmd() *cobra.Command {
	logOpts := logging.Options{}
	genOpts := generator.Options{}

	var check, dryRun bool

	root := &cobra.Command{
		Use:   "go-document-it [paths...]",
		Short: "Copy Go comments into markdown and HTML documents",
		Long: `go-document-it copies Go comments into sections of markdown and HTML files.

Add a directive to a comment to name the markdown file and the heading whose section it replaces:

    // Foo does the thing.
    //documentit:markdown ./docs/architecture/foo.md "## Foo"
    func Foo() {}

//documentit:md is accepted as a short form. The path is relative to the repository root: the nearest
parent directory containing .git (or go.mod outside git), unless --root is given. docs/foo.md,
./docs/foo.md and /docs/foo.md are equivalent.

//documentit:html <path> "#<id>" replaces the contents of the HTML element with that id instead, with
the comment rendered from markdown to HTML.
The section runs until the next heading of the same or a higher level and is replaced entirely,
starting with an HTML comment that records where the text came from.

Paths default to the current directory and are scanned recursively, skipping vendor, testdata and
directories starting with "." or "_".`,
		Example: `  go-document-it
  go-document-it ./...
  go-document-it --dry-run
  go-document-it --check ./internal ./cmd
  go-document-it --root ../.. ./...`,
		Args: cobra.ArbitraryArgs,
		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			return logging.Setup(logOpts)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			genOpts.Paths = args
			genOpts.DryRun = dryRun || check

			return run(cmd.OutOrStdout(), genOpts, check, dryRun)
		},
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&logOpts.Level, "log-level", "info", "log level (debug, info, warn, error, fatal)")
	root.PersistentFlags().StringVar(&logOpts.Format, "log-format", "text", "log format (text, json, logfmt)")
	root.Flags().BoolVar(&check, "check", false, "report out-of-date markdown files and exit non-zero instead of writing them")
	root.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "show the changes as a diff instead of writing them")
	root.Flags().StringVar(&genOpts.Root, "root", "", "directory that directive paths are relative to (default: nearest parent with .git, else go.mod)")

	return root
}

// Execute runs the root command with fang.
func Execute(ctx context.Context) error {
	opts := []fang.Option{fang.WithVersion(version.Version)}
	if version.Commit != "" {
		opts = append(opts, fang.WithCommit(version.Commit))
	}

	return fang.Execute(ctx, NewRootCmd(), opts...)
}

// run runs the generator and reports the changed files to out. In a dry run, it also prints their diffs.
func run(out io.Writer, opts generator.Options, check, dryRun bool) error {
	result, err := generator.Run(opts)
	if err != nil {
		return err
	}

	log.Debug("scan complete", "directives", result.Directives, "changed", len(result.Changed))

	verb := "updated"

	switch {
	case check:
		verb = "stale"
	case dryRun:
		verb = "would update"
	}

	paths := make([]string, 0, len(result.Changed))

	for i := range result.Changed {
		change := &result.Changed[i]
		paths = append(paths, change.Path)

		if _, err := fmt.Fprintf(out, "%s: %s\n", verb, change.Path); err != nil {
			return err
		}

		if dryRun {
			if _, err := io.WriteString(out, change.Diff()); err != nil {
				return err
			}
		}
	}

	if check && len(paths) > 0 {
		return fmt.Errorf("%w: %s", ErrStale, strings.Join(paths, ", "))
	}

	return nil
}
