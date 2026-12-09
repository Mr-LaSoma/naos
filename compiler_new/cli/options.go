package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// BuildOptions holds the parameters shared by build and run.
// Keeping them in a single struct makes the two commands behave the
// same way and lets us reuse the same helpers.
type BuildOptions struct {
	Output     string   // -o
	OptLevel   string   // -O
	Debug      bool     // -g
	Target     string   // --target
	ExtraClang []string // --clang-flag
}

// Validate returns an error if any of the options is invalid.
func (o *BuildOptions) Validate() error {
	switch o.OptLevel {
	case "0", "1", "2", "3", "s", "z":
		return nil
	}
	return fmt.Errorf("invalid --opt-level %q (must be 0, 1, 2, 3, s, or z)", o.OptLevel)
}

// clangArgs converts the options into the matching clang flags.
func (o *BuildOptions) clangArgs() []string {
	args := make([]string, 0, 4+len(o.ExtraClang))
	if o.OptLevel != "" {
		args = append(args, "-O"+o.OptLevel)
	}
	if o.Debug {
		args = append(args, "-g")
	}
	if o.Target != "" {
		args = append(args, "--target="+o.Target)
	}
	args = append(args, o.ExtraClang...)
	return args
}

// addCompileFlags registers the codegen / clang flags on cmd.
// Shared by build and run.
func addCompileFlags(cmd *cobra.Command, o *BuildOptions) {
	f := cmd.Flags()
	f.StringVarP(&o.OptLevel, "opt-level", "O", "0", "Optimization level (0|1|2|3|s|z)")
	f.BoolVarP(&o.Debug, "debug", "g", false, "Emit debug information")
	f.StringVar(&o.Target, "target", "", "LLVM target triple (default: host)")
	f.StringArrayVar(&o.ExtraClang, "clang-flag", nil, "Extra flag to pass to clang (repeatable)")
}

// addOutputFlag registers -o/--output on cmd. Only build uses it.
func addOutputFlag(cmd *cobra.Command, o *BuildOptions, description string) {
	cmd.Flags().StringVarP(&o.Output, "output", "o", "", description)
}
