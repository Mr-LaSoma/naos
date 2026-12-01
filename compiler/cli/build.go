package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/codegen"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/parser"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/spf13/cobra"
)

var (
	emitFormat string
	outputPath string
)

var buildCmd = &cobra.Command{
	Use:   "build <file>",
	Short: "Builds an executable",
	Long:  "Builds the executable for the specified source file (.ns)",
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
		outPath := outputPath
		if outPath == "" {
			outPath = strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
			outPath = ensureExeExt(outPath)
		}

		ok, err := compileToBinary(filePath, outPath)
		if !ok {
			return err
		}
		return nil
	},
}

// Compiles to binary a given file by the path and output path.
// if the method fails in any way it returns false and the error
func compileToBinary(srcInput string, outPath string) (ok bool, err error) {
	srcInput = resolveSourcePath(srcInput)
	b, err := os.ReadFile(srcInput)
	if err != nil {
		return false, fmt.Errorf("failed to read source file: %w", err)
	}

	ctx := &diag.Ctx{Src: diag.NewSource(srcInput, string(b))}

	ast := parser.Parse(parser.Config{}, ctx)
	if handleDiagnostics(ctx) {
		return false, nil
	}

	irInput := typechecker.Check(typechecker.Config{}, ctx, ast)
	if handleDiagnostics(ctx) {
		return false, nil
	}

	module := codegen.Generate(ctx, irInput)
	if handleDiagnostics(ctx) {
		return false, nil
	}

	// Temporary file LL
	tmpLL, err := os.CreateTemp("", "naos-*.ll")
	if err != nil {
		return false, fmt.Errorf("IR file creation error: %w", err)
	}
	llPath := tmpLL.Name()
	defer os.Remove(llPath)

	if _, err := tmpLL.WriteString(fmt.Sprint(module)); err != nil {
		tmpLL.Close()
		return false, fmt.Errorf("IR writing error: %w", err)
	}
	tmpLL.Close()

	// Actual compilation
	clangArgs := []string{llPath, "-o", outPath}
	if clangFlags != "" {
		clangArgs = append(clangArgs, strings.Fields(clangFlags)...)
	}

	clangCmd := exec.Command("clang", clangArgs...)
	if out, err := clangCmd.CombinedOutput(); err != nil {
		return false, fmt.Errorf("clang compilation error: %w\n%s", err, string(out))
	}

	return true, nil
}

func ensureExeExt(path string) string {
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(path), ".exe") {
		return path + ".exe"
	}
	return path
}

// handleDiagnostics stampa i messaggi rispettando i flag (--ignoreWarn, ecc.)
// e restituisce true se ci sono errori bloccanti.
func handleDiagnostics(ctx *diag.Ctx) bool {
	if len(ctx.Errs) == 0 {
		return false
	}

	hasBlockingErr := false
	for _, e := range ctx.Errs {
		if e.Severity == diag.SeverityError {
			hasBlockingErr = true
			if isIgnoreErr {
				continue
			}
		}
		if e.Severity == diag.SeverityWarning && isIgnoreWarn {
			continue
		}
		if e.Severity == diag.SeverityNote && isIgnoreNote {
			continue
		}

		if isVerboseOutput {
			fmt.Println(e.Render(diag.ModeFromString(colorMode)))
		} else {
			fmt.Println(e)
		}
	}
	ctx.Errs = nil

	return hasBlockingErr
}

func resolveSourcePath(input string) string {
	cleanPath := filepath.Clean(input)
	if filepath.Ext(cleanPath) == "" {
		cleanPath += ".ns"
	}
	return cleanPath
}

func init() {
	buildCmd.Flags().BoolVar(&isIgnoreWarn, "ignore-warn", false, "Suppress warnings in the output")
	buildCmd.Flags().BoolVar(&isIgnoreNote, "ignore-note", false, "Suppress notes in the output")
	buildCmd.Flags().BoolVar(&isIgnoreErr, "ignore-err", false, "Suppress error messages in the output")

	buildCmd.Flags().StringVarP(&emitFormat, "emit", "e", "exec", "Output format (ir|ast|exec)")
	buildCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output file path")
}
