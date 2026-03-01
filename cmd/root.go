package cmd

import (
	"fmt"
	"os"

	"rsync/sync"

	"github.com/spf13/cobra"
)

var (
	archive  bool
	delete   bool
	dryRun   bool
	verbose  bool
	preserve []string
)

var rootCmd = &cobra.Command{
	Use:   "rsync [flags] SOURCE DEST",
	Short: "A basic rsync implementation for local directory synchronization",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		source := args[0]
		dest := args[1]

		srcInfo, err := os.Stat(source)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if !srcInfo.IsDir() {
			fmt.Fprintf(os.Stderr, "Error: source must be a directory\n")
			os.Exit(1)
		}

		opts := sync.Options{
			Archive:  archive,
			Delete:   delete,
			DryRun:   dryRun,
			Verbose:  verbose,
			Preserve: preserve,
		}

		if err := sync.Sync(source, dest, opts); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func Execute() {
	rootCmd.Flags().BoolVarP(&archive, "archive", "a", false, "Archive mode (equivalent to -rlptgoD)")
	rootCmd.Flags().BoolVarP(&delete, "delete", "d", false, "Delete files not in source")
	rootCmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "Perform a trial run with no changes made")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Increase verbosity")
	rootCmd.Flags().StringArrayVarP(&preserve, "preserve", "p", []string{}, "Preserve specified attributes (mode, ownership, timestamps)")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
