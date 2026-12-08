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
	"github.com/llir/llvm/ir"
	"github.com/spf13/cobra"
)

var (
	emitFormat string
	outputPath string
	clangFlags string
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
		// default output goes next to the source file
		dir := filepath.Dir(filePath)
		base := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))

		switch emitFormat {
		case "ast":
			outPath := outputPath
			if outPath == "" {
				outPath = filepath.Join(dir, base+".ast")
			}
			return emitAST(filePath, outPath)
		case "ir":
			outPath := outputPath
			if outPath == "" {
				outPath = filepath.Join(dir, base+".ll")
			}
			return emitIR(filePath, outPath)
		default:
			outPath := outputPath
			if outPath == "" {
				outPath = filepath.Join(dir, ensureExeExt(base))
			}
			return compileToBinary(filePath, outPath)
		}
	},
}

// +------------------+
// | Pipeline helpers |
// +------------------+

// runPipeline runs parse → typecheck → codegen and returns the LLVM module.
// Diagnostics are printed as they are produced; a non-nil error means the
// pipeline was aborted.
func runPipeline(srcPath string) (*ir.Module, error) {
	b, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read source file: %w", err)
	}

	ctx := &diag.Ctx{Src: diag.NewSource(srcPath, string(b))}

	f := parser.Parse(parser.Config{}, ctx)
	if err := reportDiagnostics(ctx); err != nil {
		return nil, err
	}

	info := typechecker.Check(typechecker.Config{}, ctx, f)
	if err := reportDiagnostics(ctx); err != nil {
		return nil, err
	}

	module := codegen.Generate(ctx, info)
	if err := reportDiagnostics(ctx); err != nil {
		return nil, err
	}

	return module, nil
}

// emitAST writes the parsed AST to outPath.
func emitAST(srcPath, outPath string) error {
	b, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("cannot read source file: %w", err)
	}

	ctx := &diag.Ctx{Src: diag.NewSource(srcPath, string(b))}
	f := parser.Parse(parser.Config{}, ctx)
	if err := reportDiagnostics(ctx); err != nil {
		return err
	}

	if err := os.WriteFile(outPath, []byte(f.String()+"\n"), 0o644); err != nil {
		return fmt.Errorf("cannot write AST to %s: %w", outPath, err)
	}
	return nil
}

// emitIR writes the LLVM IR to outPath.
func emitIR(srcPath, outPath string) error {
	module, err := runPipeline(srcPath)
	if err != nil {
		return err
	}

	if err := os.WriteFile(outPath, []byte(fmt.Sprint(module)+"\n"), 0o644); err != nil {
		return fmt.Errorf("cannot write IR to %s: %w", outPath, err)
	}
	return nil
}

// compileToBinary runs the full pipeline and then invokes clang to produce
// an executable at outPath.
func compileToBinary(srcPath, outPath string) error {
	module, err := runPipeline(srcPath)
	if err != nil {
		return err
	}

	tmpLL, err := os.CreateTemp("", "naos-*.ll")
	if err != nil {
		return fmt.Errorf("cannot create temp IR file: %w", err)
	}
	llPath := tmpLL.Name()
	defer os.Remove(llPath)

	if _, err := tmpLL.WriteString(fmt.Sprint(module)); err != nil {
		tmpLL.Close()
		return fmt.Errorf("cannot write IR: %w", err)
	}
	tmpLL.Close()

	clangArgs := []string{llPath, "-o", outPath}
	if clangFlags != "" {
		clangArgs = append(clangArgs, strings.Fields(clangFlags)...)
	}

	out, err := exec.Command("clang", clangArgs...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("clang: %w\n%s", err, out)
	}

	return nil
}

// +--------------+
// | Diagnostics  |
// +--------------+

// reportDiagnostics prints the diagnostics in ctx (respecting the
// --ignore-* flags) and returns a non-nil error if any blocking error
// was present.
func reportDiagnostics(ctx *diag.Ctx) error {
	if len(ctx.Errs) == 0 {
		return nil
	}
	ctx.Errs.Sort()

	hasBlockingErr := false
	for _, e := range ctx.Errs {
		switch e.Severity {
		case diag.SeverityError:
			hasBlockingErr = true
			if isIgnoreErr {
				continue
			}
		case diag.SeverityWarning:
			if isIgnoreWarn {
				continue
			}
		case diag.SeverityNote:
			if isIgnoreNote {
				continue
			}
		}

		if isVerboseOutput {
			fmt.Fprintln(os.Stderr, e.Render(diag.ModeFromString(colorMode)))
		} else {
			fmt.Fprintln(os.Stderr, e)
		}
	}

	if hasBlockingErr {
		return fmt.Errorf("compilation failed")
	}
	return nil
}

// +-----------+
// | Helpers   |
// +-----------+

func ensureExeExt(path string) string {
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(path), ".exe") {
		return path + ".exe"
	}
	return path
}

func resolveSourcePath(input string) string {
	cleanPath := filepath.Clean(input)
	if filepath.Ext(cleanPath) == "" {
		cleanPath += ".ns"
	}
	return cleanPath
}

func init() {
	f := buildCmd.Flags()
	f.StringVarP(&emitFormat, "emit", "e", "exec", "Output format (ir|ast|exec)")
	f.StringVarP(&outputPath, "output", "o", "", "Output file path (default: <name> for exec, <name>.ast for ast, <name>.ll for ir)")
	f.StringVar(&clangFlags, "clang-flags", "", "Extra flags to pass to clang (e.g. \"-O2 -Wall\")")
}
