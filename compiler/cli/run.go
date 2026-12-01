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
	Long:  "Compiles the specified source file (.ns) into a temporary executable and runs it immediately",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tmpBin, err := os.CreateTemp("", "naos-run-*")
		if err != nil {
			return fmt.Errorf("errore creazione file temporaneo: %w", err)
		}
		binPath := tmpBin.Name()
		tmpBin.Close()
		defer os.Remove(binPath)

		ok, err := compileToBinary(args[0], binPath)
		if err != nil || !ok {
			return err
		}

		runExec := exec.Command(binPath, args[1:]...)
		runExec.Stdin = os.Stdin
		runExec.Stdout = os.Stdout
		runExec.Stderr = os.Stderr

		if err := runExec.Run(); err != nil {
			if exitErr, isExit := err.(*exec.ExitError); isExit {
				os.Exit(exitErr.ExitCode())
			}
			return err
		}

		return nil
	},
}
