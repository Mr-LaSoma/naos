package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

// emitKind is the kind of artifact produced by `naos build`.
type emitKind string

const (
	EmitExec emitKind = "exec" // linked executable (default)
	EmitObj  emitKind = "obj"  // object file (.o)
	EmitAsm  emitKind = "asm"  // assembly (.s)
	EmitLLVM emitKind = "llvm" // LLVM IR text (.ll)
	EmitAST  emitKind = "ast"  // Naos AST dump (.ast)
)

func parseEmitKind(s string) (emitKind, error) {
	switch k := emitKind(s); k {
	case EmitExec, EmitObj, EmitAsm, EmitLLVM, EmitAST:
		return k, nil
	}
	return "", fmt.Errorf("invalid --emit %q (must be exec, obj, asm, llvm, or ast)", s)
}

// defaultExtension is the extension an artifact of this kind should have.
func (k emitKind) defaultExtension() string {
	switch k {
	case EmitExec:
		if runtime.GOOS == "windows" {
			return ".exe"
		}
		return ""
	case EmitObj:
		return ".o"
	case EmitAsm:
		return ".s"
	case EmitLLVM:
		return ".ll"
	case EmitAST:
		return ".ast"
	}
	return ""
}

var (
	buildKind string
	buildOpts BuildOptions
)

var buildCmd = &cobra.Command{
	Use:     "build <file>",
	Aliases: []string{"b"},
	Short:   "Compiles a source file into an executable or another artifact",
	Long: `Compiles the given Naos source file (.ns).

By default a native executable is written next to the source file.
Use -e/--emit to stop at an earlier stage (obj, asm, llvm, ast)
and -O/-g/--target/--clang-flag to control the final toolchain.`,
	Args: cobra.ExactArgs(1),
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if _, err := parseEmitKind(buildKind); err != nil {
			return err
		}
		return buildOpts.Validate()
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		kind, _ := parseEmitKind(buildKind)
		srcPath := resolveSourcePath(args[0])
		outPath := buildOpts.Output
		if outPath == "" {
			outPath = defaultOutputPath(srcPath, kind)
		}
		return buildFile(srcPath, outPath, kind, &buildOpts)
	},
}

// buildFile compiles srcPath according to kind, writing to outPath.
func buildFile(srcPath, outPath string, kind emitKind, opts *BuildOptions) error {
	// AST is a special case: no typecheck, no codegen.
	if kind == EmitAST {
		return emitAST(srcPath, outPath)
	}

	p, err := loadAndParse(srcPath)
	if err != nil {
		return err
	}
	m, err := p.module()
	if err != nil {
		return err
	}

	if kind == EmitLLVM {
		return writeLLVM(m, outPath)
	}

	externs := p.externalFiles()

	return clangCompile(m, outPath, string(kind), opts, externs)
}

// emitAST parses srcPath and writes the AST text to outPath.
func emitAST(srcPath, outPath string) error {
	p, err := loadAndParse(srcPath)
	if err != nil {
		return err
	}
	vprint("Writing AST to %s", outPath)
	if err := os.WriteFile(outPath, []byte(p.ast.String()+"\n"), 0o644); err != nil {
		return fmt.Errorf("cannot write AST to %s: %w", outPath, err)
	}
	return nil
}

// defaultOutputPath returns the default file name for a source file and
// emit kind: next to the source, with the natural extension.
func defaultOutputPath(srcPath string, kind emitKind) string {
	dir := filepath.Dir(srcPath)
	base := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	return filepath.Join(dir, base+kind.defaultExtension())
}

func init() {
	buildCmd.Flags().StringVarP(&buildKind, "emit", "e", string(EmitExec),
		"Artifact to produce: exec|obj|asm|llvm|ast")
	addCompileFlags(buildCmd, &buildOpts)
	addOutputFlag(buildCmd, &buildOpts, "Output path (default: <name> with an extension that matches --emit)")
}
