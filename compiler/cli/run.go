package cli

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run <file> [-- args...]",
	Short: "Compiles and runs a source file",
	Long:  "Compiles the specified source file (.ns) into a temporary executable and runs it immediately. Arguments after -- are passed to the program.",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tmpBin, err := os.CreateTemp("", "naos-run-*")
		if err != nil {
			return fmt.Errorf("cannot create temp executable: %w", err)
		}
		binPath := tmpBin.Name()
		tmpBin.Close()
		defer os.Remove(binPath)

		if err := compileToBinary(args[0], binPath); err != nil {
			return err
		}

		// args after -- are passed to the compiled program (Unix standard)
		var progArgs []string
		if dashIdx := cmd.Flags().ArgsLenAtDash(); dashIdx >= 0 {
			progArgs = args[dashIdx:]
		}

		runExec := exec.Command(binPath, progArgs...)
		runExec.Stdin = os.Stdin
		runExec.Stdout = os.Stdout
		runExec.Stderr = os.Stderr

		if err := runExec.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			return err
		}

		return nil
	},
}

func init() {
	f := runCmd.Flags()
	f.StringVar(&clangFlags, "clang-flags", "", "Extra flags to pass to clang (e.g. \"-O2 -Wall\")")
}
