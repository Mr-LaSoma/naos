package main

import (
	"fmt"
	"os"

	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/Mr-LaSoma/naos-scuola/parser"
)

func main() {
	ctx := &diag.Ctx{
		Src: diag.NewSource("test", `
fn x() -> void {
	const a: int;
	var b := 0;
    return 8;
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

	fmt.Print(f)
}
