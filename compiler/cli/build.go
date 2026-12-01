package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/codegen"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/parser"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/spf13/cobra"
)

var (
	isIgnoreWarn bool
	isIgnoreNote bool
	isIgnoreErr  bool
	emitFormat   string
	outputPath   string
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
		b, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read source file: %w", err)
		}

		ctx := &diag.Ctx{Src: diag.NewSource(filePath, string(b))}

		ast := parser.Parse(parser.Config{}, ctx)
		if handleDiagnostics(ctx) {
			return nil
		}
		if emitFormat == "ast" {
			fmt.Println(ast)
			return nil
		}

		irInput := typechecker.Check(typechecker.Config{}, ctx, ast)
		if handleDiagnostics(ctx) {
			return nil
		}

		module := codegen.Generate(ctx, irInput)
		if handleDiagnostics(ctx) {
			return nil
		}

		if emitFormat == "ir" {
			fmt.Println(module)
			return nil
		}

		// actual compilation

		outPath := outputPath
		if outPath == "" {
			outPath = strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
		}

		tmpLL, err := os.CreateTemp("", "naos-*.ll")
		if err != nil {
			return fmt.Errorf("error creation temporary file: %w", err)
		}
		llPath := tmpLL.Name()
		defer os.Remove(llPath)

		if _, err := tmpLL.WriteString(fmt.Sprint(module)); err != nil {
			tmpLL.Close()
			return fmt.Errorf("error while writing IR: %w", err)
		}
		tmpLL.Close()

		clangCmd := exec.Command("clang", llPath, "-o", outPath)
		if out, err := clangCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("compilation error: %w\nOutput:\n%s", err, string(out))
		}

		fmt.Printf("compilation compleated: ./%s\n", outPath)
		return nil

	},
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
