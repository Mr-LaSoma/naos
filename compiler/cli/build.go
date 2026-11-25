package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Mr-LaSoma/naos-scuola/codegen"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/parser"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
	"github.com/spf13/cobra"
)

var isIgnoreWarn bool
var isIgnoreNote bool
var isIgnoreErr bool
var emitFormat string

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Builds an executable",
	Long:  "Builds the executable for the specified file",
	Args:  cobra.ExactArgs(1),
	/* 	PreRunE: func(cmd *cobra.Command, a []string) error {
		if emitFormat != "ir" && emitFormat != "ast" && emitFormat != "exec" {
			return fmt.Errorf("values not valid for --emit: %q (ir|ast|exec)", emitFormat)
		}
		return nil
	}, */
	RunE: func(cmd *cobra.Command, args []string) error {
		if emitFormat != "ir" && emitFormat != "ast" && emitFormat != "exec" {
			return fmt.Errorf("values not valid for --emit: %q (ir|ast|exec)", emitFormat)
		}

		filePath := resolveSourcePath(args[0])
		b, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		ctx := &diag.Ctx{Src: diag.NewSource(filePath, string(b))}

		f := parser.Parse(parser.Config{}, ctx)
		err = ctx.Errs.AsError()
		if err != nil {
			return err
		}
		if emitFormat == "ast" {
			fmt.Println(f)
			return nil
		}

		i := typechecker.Check(typechecker.Config{}, ctx, f)
		err = ctx.Errs.AsError()
		if err != nil {
			return err
		}

		m := codegen.Generate(ctx, i)
		err = ctx.Errs.AsError()
		if err != nil {
			return err
		}
		if emitFormat == "ir" {
			fmt.Println(m)
			return nil
		}

		fmt.Println("caccia all'eseguibile, godo non lo troverai")
		return nil
	},
}

func resolveSourcePath(input string) string {
	cleanPath := filepath.Clean(input)

	if filepath.Ext(cleanPath) == "" {
		cleanPath += ".ns"
	}

	return cleanPath
}

func init() {
	buildCmd.Flags().BoolVar(&isIgnoreWarn, "ignoreWarn", false, "Doesn't show warnins in the output")
	buildCmd.Flags().BoolVar(&isIgnoreNote, "ignoreNote", false, "Doesn't show notes in the output")
	buildCmd.Flags().BoolVar(&isIgnoreErr, "ignoreErr", false, "Doesn't show errors in the output")

	buildCmd.Flags().StringVarP(&emitFormat, "emit", "e", "exec", "Output format (ir|ast|exec)")
}
