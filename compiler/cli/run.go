package cli

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var (
	runPrintAST   bool
	runPrintIR    bool
	runPrintIRopt bool
	runOpts       BuildOptions
)

var runCmd = &cobra.Command{
	Use:     "run <file> [-- args...]",
	Aliases: []string{"r"},
	Short:   "Compiles and runs a source file",
	Long: `Compiles the given Naos source file to a temporary executable and runs it.

Arguments after -- are forwarded to the program.
Use --print-ast, --print-ir, or --print-ir-optimized to inspect the
compiler output without running anything.`,
	Args: cobra.ExactArgs(1),
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if err := runOpts.Validate(); err != nil {
			return err
		}
		n := 0
		for _, b := range []bool{runPrintAST, runPrintIR, runPrintIRopt} {
			if b {
				n++
			}
		}
		if n > 1 {
			return fmt.Errorf("--print-ast, --print-ir, and --print-ir-optimized are mutually exclusive")
		}
		// --print-ir-optimized defaults to -O2 unless the user says otherwise
		if runPrintIRopt && !cmd.Flags().Changed("opt-level") {
			runOpts.OptLevel = "2"
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		srcPath := resolveSourcePath(args[0])

		switch {
		case runPrintAST:
			p, err := loadAndParse(srcPath)
			if err != nil {
				return err
			}
			fmt.Println(p.ast.String())
			return nil

		case runPrintIR:
			m, err := loadAndGenerate(srcPath)
			if err != nil {
				return err
			}
			fmt.Println(m.String())
			return nil

		case runPrintIRopt:
			ir, err := optimizedLLVM(srcPath, &runOpts)
			if err != nil {
				return err
			}
			fmt.Print(ir)
			return nil
		}

		// Normal path: compile to a temp executable and run it.
		tmp, err := os.CreateTemp("", "naos-run-*")
		if err != nil {
			return fmt.Errorf("cannot create temp executable: %w", err)
		}
		binPath := tmp.Name()
		tmp.Close()
		defer os.Remove(binPath)

		if err := buildFile(srcPath, binPath, EmitExec, &runOpts); err != nil {
			return err
		}

		var progArgs []string
		if i := cmd.Flags().ArgsLenAtDash(); i >= 0 {
			progArgs = args[i:]
		}

		vprint("Running %s", binPath)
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
	f.BoolVar(&runPrintAST, "print-ast", false, "Print the Naos AST and exit")
	f.BoolVar(&runPrintIR, "print-ir", false, "Print the generated LLVM IR and exit")
	f.BoolVar(&runPrintIRopt, "print-ir-optimized", false, "Print the LLVM IR after clang optimization and exit (defaults to -O2 unless -O is given)")
	addCompileFlags(runCmd, &runOpts)
}
