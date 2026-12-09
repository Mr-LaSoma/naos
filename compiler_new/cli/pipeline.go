package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/codegen"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/parser"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/llir/llvm/ir"
)

// parsed is a source file that has gone through (some of) the pipeline.
// Every method is a no-op if its stage has already run.
type parsed struct {
	path string
	ast  *ast.File
	ctx  *diag.Ctx
	info *typechecker.Info
}

// loadAndParse reads srcPath and parses it, reporting diagnostics.
func loadAndParse(srcPath string) (*parsed, error) {
	b, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read source file: %w", err)
	}
	ctx := &diag.Ctx{Src: diag.NewSource(srcPath, string(b))}

	vprint("Parsing %s", srcPath)
	f := parser.Parse(parser.Config{}, ctx)
	if err := reportDiagnostics(ctx); err != nil {
		return nil, err
	}
	return &parsed{path: srcPath, ast: f, ctx: ctx}, nil
}

// check runs the typechecker. Safe to call multiple times.
func (p *parsed) check() error {
	if p.info != nil {
		return nil
	}
	vprint("Typechecking %s", p.path)
	p.info = typechecker.Check(typechecker.Config{}, p.ctx, p.ast)
	return reportDiagnostics(p.ctx)
}

// module lowers the typechecked AST to LLVM IR. Calls check first.
func (p *parsed) module() (*ir.Module, error) {
	if err := p.check(); err != nil {
		return nil, err
	}
	vprint("Generating LLVM IR for %s", p.path)
	m := codegen.Generate(p.ctx, p.info)
	if err := reportDiagnostics(p.ctx); err != nil {
		return nil, err
	}
	return m, nil
}

// loadAndGenerate runs parse + typecheck + codegen and returns the module.
func loadAndGenerate(srcPath string) (*ir.Module, error) {
	p, err := loadAndParse(srcPath)
	if err != nil {
		return nil, err
	}
	return p.module()
}

// writeLLVM writes the module's unoptimized IR to path.
func writeLLVM(m *ir.Module, path string) error {
	vprint("Writing LLVM IR to %s", path)
	if err := os.WriteFile(path, []byte(m.String()+"\n"), 0o644); err != nil {
		return fmt.Errorf("cannot write LLVM IR to %s: %w", path, err)
	}
	return nil
}

// optimizedLLVM runs the full pipeline, then feeds the IR through clang's
// -O passes, and returns the text of the optimized IR.
func optimizedLLVM(srcPath string, opts *BuildOptions) (string, error) {
	m, err := loadAndGenerate(srcPath)
	if err != nil {
		return "", err
	}

	tmp, err := os.CreateTemp("", "naos-opt-*.ll")
	if err != nil {
		return "", fmt.Errorf("cannot create temp IR file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.WriteString(m.String()); err != nil {
		tmp.Close()
		return "", err
	}
	tmp.Close()

	args := []string{tmpPath, "-S", "-emit-llvm", "-o", "-"}
	args = append(args, opts.clangArgs()...)

	vprint("Optimizing LLVM IR with clang")
	out, err := exec.Command("clang", args...).Output()
	if err != nil {
		return "", fmt.Errorf("clang: %w", err)
	}
	return string(out), nil
}

// clangCompile writes the module as LLVM IR to a temp file and invokes
// clang to produce the requested artifact. kind is "exec", "obj", or "asm".
func clangCompile(m *ir.Module, outPath, kind string, opts *BuildOptions, extraFiles []string) error {
	tmp, err := os.CreateTemp("", "naos-*.ll")
	if err != nil {
		return fmt.Errorf("cannot create temp IR file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.WriteString(m.String()); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()

	args := []string{tmpPath, "-o", outPath}
	switch kind {
	case "obj":
		args = append(args, "-c")
	case "asm":
		args = append(args, "-S")
	}

	if kind == "exec" {
		args = append(args, extraFiles...)
	}

	args = append(args, opts.clangArgs()...)

	vprint("Invoking clang to produce %s", outPath)
	out, err := exec.Command("clang", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("clang: %w\n%s", err, out)
	}
	return nil
}

// externalFiles returns the resolved paths of every file declared with
// @extern(file = "..."), relative to the source file's directory.
func (p *parsed) externalFiles() []string {
	if p.info == nil || p.info.File == nil {
		return nil
	}
	dir := filepath.Dir(p.path)
	seen := map[string]bool{}
	var files []string

	for _, decl := range p.info.File.Declarations {
		fd, ok := decl.(*ast.FunctionDeclaration)
		if !ok {
			continue
		}
		ann := typechecker.FindAnnotation(fd, "extern")
		if ann == nil {
			continue
		}
		file, ok := ann.Args["file"]
		if !ok || file == "" {
			continue
		}
		if !filepath.IsAbs(file) {
			file = filepath.Join(dir, file)
		}
		if seen[file] {
			continue
		}
		seen[file] = true
		files = append(files, file)
	}
	return files
}

// reportDiagnostics prints ctx's diagnostics (respecting --ignore-* and
// --color) and returns an error if any blocking error was present.
func reportDiagnostics(ctx *diag.Ctx) error {
	if len(ctx.Errs) == 0 {
		return nil
	}
	ctx.Errs.Sort()

	mode := diag.ModeFromString(colorMode)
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
		fmt.Fprintln(os.Stderr, e.Render(mode))
	}

	if hasBlockingErr {
		return fmt.Errorf("compilation failed")
	}
	return nil
}

// vprint prints a verbose log line on stderr when --verbose is set.
func vprint(format string, args ...any) {
	if isVerboseOutput {
		fmt.Fprintf(os.Stderr, "[naos] "+format+"\n", args...)
	}
}

// resolveSourcePath normalizes the user-provided path:
//   - "./foo"      -> "./foo.ns"
//   - "src/bar.ns" -> "src/bar.ns"
func resolveSourcePath(input string) string {
	cleanPath := filepath.Clean(input)
	if filepath.Ext(cleanPath) == "" {
		cleanPath += ".ns"
	}
	return cleanPath
}
