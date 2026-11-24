package main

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
var a: i8 = 0;
var b: i16 = 0;
var c: i32 = 0;
var d: i64 = 0;
var e: i128 = 0;
var f: int = 0;
var g: u8 = 0;
var h: u16 = 0;
var i: u32 = 0;
var j: u64 = 0;
var k: u128 = 0;
var l: uint = 0;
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
