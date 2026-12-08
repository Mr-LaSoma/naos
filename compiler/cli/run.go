package cli

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/parser"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run <file> [-- args...]",
	Short: "Compiles and runs a source file",
	Long:  "Compiles the specified source file (.ns) into a temporary executable and runs it immediately. Arguments after -- are passed to the program.",
	Args:  cobra.ExactArgs(1),
	PreRunE: func(cmd *cobra.Command, args []string) error {
		switch emitFormat {
		case "ir", "ast", "exec":
			return nil
		default:
			return fmt.Errorf("invalid value for --emit: %q (must be ir, ast, or exec)", emitFormat)
		}
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := resolveSourcePath(args[0])

		switch emitFormat {
		case "ast":
			b, err := os.ReadFile(filePath)
			if err != nil {
				return fmt.Errorf("cannot read source file: %w", err)
			}

			ctx := &diag.Ctx{Src: diag.NewSource(filePath, string(b))}
			f := parser.Parse(parser.Config{}, ctx)
			if err := reportDiagnostics(ctx); err != nil {
				return err
			}

			fmt.Println(f.String())
			return nil

		case "ir":
			module, err := runPipeline(filePath)
			if err != nil {
				return err
			}

			fmt.Println(module.String())
			return nil
		}

		tmpBin, err := os.CreateTemp("", "naos-run-*")
		if err != nil {
			return fmt.Errorf("cannot create temp executable: %w", err)
		}
		binPath := tmpBin.Name()
		tmpBin.Close()
		defer os.Remove(binPath)

		if err := compileToBinary(filePath, binPath); err != nil {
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
	f.StringVarP(&emitFormat, "emit", "e", "exec", "Output format (ir|ast|exec)")
	f.StringVar(&clangFlags, "clang-flags", "", "Extra flags to pass to clang (e.g. \"-O2 -Wall\")")
}
