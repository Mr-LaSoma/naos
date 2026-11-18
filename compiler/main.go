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
const a: i8 = 0;
const b: i16 = 0;
const c: i32 = 0;
const d: i64 = 0;
const e: i128 = 0;
const f: int = 0;
const g: u8 = 0;
const h: u16 = 0;
const i: u32 = 0;
const j: u64 = 0;
const k: u128 = 0;
const l: uint = 0;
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

	info, ast := typechecker.Check(typechecker.Config{StrictSameScope: true}, ctx, f)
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

	_ = info
	fmt.Println(ast)
}
