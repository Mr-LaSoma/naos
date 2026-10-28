package main

import (
	"fmt"
	"os"

	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/parser"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
)

func main() {
	ctx := &diag.Ctx{
		Src: diag.NewSource("test", `
fn x() -> void {
		const a: f16 = 2142155545476;
}
`),
	}

	f := parser.Parse(parser.Config{}, ctx)
	if ctx.Errs.AsError() != nil {
		gotErr := false
		for _, e := range ctx.Errs {
			if !gotErr && e.Severity == diag.SeverityError {
				gotErr = true
			}
			fmt.Println(e.Render(diag.ColorAlways))
		}

		if gotErr {
			os.Exit(1)
		}
	}

	_ = typechecker.Check(typechecker.Config{StrictSameScope: true}, ctx, f)
	if ctx.Errs.AsError() != nil {
		gotErr := false
		for _, e := range ctx.Errs {
			if !gotErr && e.Severity == diag.SeverityError {
				gotErr = true
			}
			fmt.Println(e.Render(diag.ColorAlways))
		}

		if gotErr {
			os.Exit(1)
		}
	}

	fmt.Println("YE")
}
