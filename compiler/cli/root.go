package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	clangFlags      string
	isIgnoreWarn    bool
	isIgnoreNote    bool
	isIgnoreErr     bool
	isVerboseOutput bool
	colorMode       string
)

var rootCmd = &cobra.Command{
	Use:          "naos",
	Short:        "Compiler for the Naos programming language",
	Long:         "Naos CLI compiler, created by Lavinia Valentini and Federico Giuliani.",
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		switch colorMode {
		case "always", "never", "auto":
			return nil
		default:
			return fmt.Errorf("invalid value for --color: %q (must be always, never, or auto)", colorMode)
		}
	},
}

func Run() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(versionCmd, buildCmd, runCmd)

	rootCmd.PersistentFlags().BoolVarP(&isVerboseOutput, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().StringVarP(&colorMode, "color", "c", "auto", "Color mode for output (always|never|auto)")

	rootCmd.PersistentFlags().BoolVar(&isIgnoreWarn, "ignore-warn", false, "Suppress warnings in the output")
	rootCmd.PersistentFlags().BoolVar(&isIgnoreNote, "ignore-note", false, "Suppress notes in the output")
	rootCmd.PersistentFlags().BoolVar(&isIgnoreErr, "ignore-err", false, "Suppress error messages in the output")
	rootCmd.PersistentFlags().StringVar(&clangFlags, "clang-flags", "", "Extra flags to pass directly to clang (e.g. \"-O2 -Wall\")")
}
