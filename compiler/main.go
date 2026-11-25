package main

import (
	"log"

	"github.com/Mr-LaSoma/naos-scuola/cli"
)

func main() {
	if err := cli.Run(); err != nil {
		log.Fatalln(err)
	}
}

/*
import (
	"fmt"
	"os"

	"github.com/Mr-LaSoma/naos-scuola/codegen"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/parser"
	"github.com/Mr-LaSoma/naos-scuola/typechecker"
)

func main() {
	ctx := &diag.Ctx{
		Src: diag.NewSource("test", `
const a: int = b();

fn b() -> int {
	return 1;
}

fn main() -> int {
	return a;
}
`),
	}

	f := parser.Parse(parser.Config{}, ctx)
	renderErrorsIfAny(ctx)

	info := typechecker.Check(typechecker.Config{StrictSameScope: true}, ctx, f)
	renderErrorsIfAny(ctx)

	module := codegen.Generate(ctx, info)
	renderErrorsIfAny(ctx)

	fmt.Println(module)
}

func renderErrorsIfAny(ctx *diag.Ctx) {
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
}
*/
