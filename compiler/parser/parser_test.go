package parser

// Tests for the Go parser. They run the real cgo tree-sitter binding
// (bindings-ts) against in-memory .ns snippets and inspect the
// resulting AST.
//
// PREREQUISITE: the C parser must be regenerated after any change to
// grammar.js or to any module under grammar/:
//
//     cd compiler/tree-sitter && tree-sitter generate
//
// If parser.c is stale, tests that exercise renamed fields (inner,
// return_type, op, function_type parameters) will fail with
// "declaration N out of range" or "want *ast.PointerType, got nil".
// TestGrammarParserAlignment makes this failure mode explicit.

import (
	"fmt"
	"testing"

	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
)

// ─────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────

// parseSrc parses src and returns the AST and the diagnostic context.
// Diagnostics are collected, never fatal; the caller decides.
func parseSrc(t *testing.T, src string) (*ast.File, *diag.Ctx) {
	t.Helper()
	ctx := &diag.Ctx{Src: diag.NewSource("test.ns", src)}
	f := Parse(Config{}, ctx)
	return f, ctx
}

// mustParse fails the test if parsing produces any diagnostic or a nil
// AST, and returns the AST.
func mustParse(t *testing.T, src string) *ast.File {
	t.Helper()
	f, ctx := parseSrc(t, src)
	if len(ctx.Errs) > 0 {
		for _, e := range ctx.Errs {
			t.Logf("diag: %s", e.Error())
		}
		t.Fatalf("unexpected %d diagnostics for %q", len(ctx.Errs), src)
	}
	if f == nil {
		t.Fatalf("nil AST file for %q", src)
	}
	return f
}

// mustFail fails the test if parsing does NOT produce any diagnostic.
func mustFail(t *testing.T, src string) {
	t.Helper()
	_, ctx := parseSrc(t, src)
	if len(ctx.Errs) == 0 {
		t.Fatalf("expected diagnostics, got none for %q", src)
	}
}

// declOf type-asserts the i-th declaration of f to T.
func declOf[T ast.Declaration](t *testing.T, f *ast.File, i int) T {
	t.Helper()
	var zero T
	if i >= len(f.Declarations) {
		t.Fatalf(
			"declaration %d out of range (%d total); "+
				"is parser.c stale? run `tree-sitter generate` in compiler/tree-sitter/",
			i, len(f.Declarations),
		)
	}
	v, ok := f.Declarations[i].(T)
	if !ok {
		t.Fatalf("declaration %d: want %T, got %T", i, zero, f.Declarations[i])
	}
	return v
}

// stmtOf type-asserts the i-th statement of b to T.
func stmtOf[T ast.Statement](t *testing.T, b *ast.BodyBlock, i int) T {
	t.Helper()
	var zero T
	if i >= len(b.Statements) {
		t.Fatalf("statement %d out of range (%d total)", i, len(b.Statements))
	}
	v, ok := b.Statements[i].(T)
	if !ok {
		t.Fatalf("statement %d: want %T, got %T", i, zero, b.Statements[i])
	}
	return v
}

// exprOf type-asserts e to T.
func exprOf[T ast.Expression](t *testing.T, e ast.Expression) T {
	t.Helper()
	var zero T
	v, ok := e.(T)
	if !ok {
		t.Fatalf("expression: want %T, got %T", zero, e)
	}
	return v
}

// typeOf type-asserts ty to T.
func typeOf[T ast.Type](t *testing.T, ty ast.Type) T {
	t.Helper()
	var zero T
	v, ok := ty.(T)
	if !ok {
		t.Fatalf("type: want %T, got %T", zero, ty)
	}
	return v
}

// bodyOf returns the body of a function declaration, failing if nil.
func bodyOf(t *testing.T, fd *ast.FunctionDeclaration) *ast.BodyBlock {
	t.Helper()
	if fd.Body == nil {
		t.Fatalf("function %q has no body", fd.Name)
	}
	return fd.Body
}

// ─────────────────────────────────────────────────────────────────────
// Grammar <-> parser alignment
// ─────────────────────────────────────────────────────────────────────

// TestGrammarParserAlignment fails when parser.c was generated from an
// older grammar.js that does not expose the fields this parser reads.
// It is the canary for "the grammar and the Go parser have drifted".
func TestGrammarParserAlignment(t *testing.T) {
	cases := []struct {
		desc string
		src  string
	}{
		{"type_declaration.op (alias)", "type A <- int;"},
		{"type_declaration.op (new type)", "type B <= int;"},
		{"pointer_type.inner", "var p *i32;"},
		{"function_type.parameters/return_type", "var fp fn(i32) -> bool;"},
		{"function_declaration.return_type", "fn f() -> i32 ---"},
	}
	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			f, ctx := parseSrc(t, tc.src)
			if len(ctx.Errs) > 0 {
				for _, e := range ctx.Errs {
					t.Logf("diag: %s", e.Error())
				}
				t.Fatalf("parse errors (run `tree-sitter generate` in compiler/tree-sitter/)")
			}
			if f == nil || len(f.Declarations) == 0 {
				t.Fatalf("nil or empty AST (run `tree-sitter generate` in compiler/tree-sitter/)")
			}
		})
	}
}

// TestRegistries checks that every tree-sitter kind the grammar can
// produce at each level has a registered parser. When you add a new
// kind, add it here too; otherwise the dispatcher will report
// "unexpected ... <kind>".
func TestRegistries(t *testing.T) {
	declKeys := []string{
		"var_declaration", "const_declaration",
		"function_declaration", "type_declaration",
	}
	for _, k := range declKeys {
		if _, ok := declParsers[k]; !ok {
			t.Errorf("declParsers missing %q", k)
		}
	}

	exprKeys := []string{
		"integer_literal", "float_literal", "bool_literal", "identifier",
		"function_call_expression", "binary_expression",
		"parenthesized_expression", "unary_expression",
	}
	for _, k := range exprKeys {
		if _, ok := exprParsers[k]; !ok {
			t.Errorf("exprParsers missing %q", k)
		}
	}

	stmtKeys := []string{
		"var_declaration", "const_declaration", "return_statement",
		"function_call_statement", "assignment_statement",
	}
	for _, k := range stmtKeys {
		if _, ok := stmtParsers[k]; !ok {
			t.Errorf("stmtParsers missing %q", k)
		}
	}

	typeKeys := []string{
		"builtin_type", "identifier", "pointer_type", "function_type",
	}
	for _, k := range typeKeys {
		if _, ok := typeParsers[k]; !ok {
			t.Errorf("typeParsers missing %q", k)
		}
	}
}

// ─────────────────────────────────────────────────────────────────────
// Basic shape
// ─────────────────────────────────────────────────────────────────────

func TestParseEmpty(t *testing.T) {
	f := mustParse(t, "")
	if len(f.Declarations) != 0 {
		t.Fatalf("expected 0 declarations, got %d", len(f.Declarations))
	}
}

func TestParseSourceOrder(t *testing.T) {
	f := mustParse(t, `
type T <- int;
var x T;
const c T <- 1;
fn f() -> T ---
`)
	if len(f.Declarations) != 4 {
		t.Fatalf("expected 4 declarations, got %d", len(f.Declarations))
	}
	declOf[*ast.TypeDeclaration](t, f, 0)
	declOf[*ast.VarDeclaration](t, f, 1)
	declOf[*ast.ConstDeclaration](t, f, 2)
	declOf[*ast.FunctionDeclaration](t, f, 3)
}

// ─────────────────────────────────────────────────────────────────────
// Variable and constant declarations
// ─────────────────────────────────────────────────────────────────────

func TestParseVarDecl(t *testing.T) {
	t.Run("type only", func(t *testing.T) {
		f := mustParse(t, "var x int;")
		d := declOf[*ast.VarDeclaration](t, f, 0)
		if d.Name != "x" {
			t.Errorf("name: got %q", d.Name)
		}
		bt := typeOf[*ast.BuiltinType](t, d.Type)
		if bt.Name != "int" {
			t.Errorf("type: got %q", bt.Name)
		}
		if _, ok := d.Value.(*ast.ZeroValueExpression); !ok {
			t.Errorf("value: want *ast.ZeroValueExpression, got %T", d.Value)
		}
	})

	t.Run("inferred value", func(t *testing.T) {
		f := mustParse(t, "var x <- 5;")
		d := declOf[*ast.VarDeclaration](t, f, 0)
		if _, ok := d.Type.(*ast.InferredType); !ok {
			t.Errorf("type: want *ast.InferredType, got %T", d.Type)
		}
		ie := exprOf[*ast.IntegerExpression](t, d.Value)
		if ie.Value != "5" {
			t.Errorf("value: got %q", ie.Value)
		}
	})

	t.Run("type and value", func(t *testing.T) {
		f := mustParse(t, "var x int <- 5;")
		d := declOf[*ast.VarDeclaration](t, f, 0)
		bt := typeOf[*ast.BuiltinType](t, d.Type)
		if bt.Name != "int" {
			t.Errorf("type: got %q", bt.Name)
		}
		ie := exprOf[*ast.IntegerExpression](t, d.Value)
		if ie.Value != "5" {
			t.Errorf("value: got %q", ie.Value)
		}
	})
}

func TestParseConstDecl(t *testing.T) {
	f := mustParse(t, "const pi f64 <- 3.14;")
	d := declOf[*ast.ConstDeclaration](t, f, 0)
	if d.Name != "pi" {
		t.Errorf("name: got %q", d.Name)
	}
	bt := typeOf[*ast.BuiltinType](t, d.Type)
	if bt.Name != "f64" {
		t.Errorf("type: got %q", bt.Name)
	}
	fe := exprOf[*ast.FloatExpression](t, d.Value)
	if fe.Value != "3.14" {
		t.Errorf("value: got %q", fe.Value)
	}
}

// ─────────────────────────────────────────────────────────────────────
// Type declarations: alias "<-" vs new type "<="
// ─────────────────────────────────────────────────────────────────────

func TestParseTypeDeclAlias(t *testing.T) {
	f := mustParse(t, "type A <- int;")
	td := declOf[*ast.TypeDeclaration](t, f, 0)
	if td.Name != "A" {
		t.Errorf("name: got %q", td.Name)
	}
	if !td.Alias {
		t.Error("expected Alias=true for '<-'")
	}
	bt := typeOf[*ast.BuiltinType](t, td.Type)
	if bt.Name != "int" {
		t.Errorf("type: got %q", bt.Name)
	}
}

func TestParseTypeDeclNewType(t *testing.T) {
	f := mustParse(t, "type B <= int;")
	td := declOf[*ast.TypeDeclaration](t, f, 0)
	if td.Name != "B" {
		t.Errorf("name: got %q", td.Name)
	}
	if td.Alias {
		t.Error("expected Alias=false for '<='")
	}
}

func TestParseTypeDeclPointer(t *testing.T) {
	f := mustParse(t, "type P <- *i32;")
	td := declOf[*ast.TypeDeclaration](t, f, 0)
	if !td.Alias {
		t.Error("expected alias")
	}
	pt := typeOf[*ast.PointerType](t, td.Type)
	bt := typeOf[*ast.BuiltinType](t, pt.Inner)
	if bt.Name != "i32" {
		t.Errorf("inner: got %q", bt.Name)
	}
}

// ─────────────────────────────────────────────────────────────────────
// Functions
// ─────────────────────────────────────────────────────────────────────

func TestParseFuncBodyless(t *testing.T) {
	f := mustParse(t, "fn f() -> void ---")
	fd := declOf[*ast.FunctionDeclaration](t, f, 0)
	if fd.Name != "f" {
		t.Errorf("name: got %q", fd.Name)
	}
	if fd.Body != nil {
		t.Error("expected bodyless function")
	}
	if len(fd.Parameters) != 0 {
		t.Errorf("parameters: got %d", len(fd.Parameters))
	}
	bt := typeOf[*ast.BuiltinType](t, fd.ReturnType)
	if bt.Name != "void" {
		t.Errorf("return type: got %q", bt.Name)
	}
}

func TestParseFuncWithBody(t *testing.T) {
	f := mustParse(t, "fn f() -> void {}")
	fd := declOf[*ast.FunctionDeclaration](t, f, 0)
	b := bodyOf(t, fd)
	if len(b.Statements) != 0 {
		t.Errorf("empty body: got %d statements", len(b.Statements))
	}
}

func TestParseFuncParams(t *testing.T) {
	f := mustParse(t, "fn f(a int, const b f64) -> i32 { return 0; }")
	fd := declOf[*ast.FunctionDeclaration](t, f, 0)
	if len(fd.Parameters) != 2 {
		t.Fatalf("parameters: got %d", len(fd.Parameters))
	}

	p0 := fd.Parameters[0]
	if p0.Name != "a" {
		t.Errorf("param 0 name: got %q", p0.Name)
	}
	if p0.IsConst {
		t.Error("param 0: expected non-const")
	}
	if bt := typeOf[*ast.BuiltinType](t, p0.Type); bt.Name != "int" {
		t.Errorf("param 0 type: got %q", bt.Name)
	}

	p1 := fd.Parameters[1]
	if p1.Name != "b" {
		t.Errorf("param 1 name: got %q", p1.Name)
	}
	if !p1.IsConst {
		t.Error("param 1: expected const")
	}
	if bt := typeOf[*ast.BuiltinType](t, p1.Type); bt.Name != "f64" {
		t.Errorf("param 1 type: got %q", bt.Name)
	}

	if bt := typeOf[*ast.BuiltinType](t, fd.ReturnType); bt.Name != "i32" {
		t.Errorf("return type: got %q", bt.Name)
	}
}

// ─────────────────────────────────────────────────────────────────────
// Annotations
// ─────────────────────────────────────────────────────────────────────

func TestParseAnnotationNoArgs(t *testing.T) {
	f := mustParse(t, "@inline fn f() -> int { return 0; }")
	fd := declOf[*ast.FunctionDeclaration](t, f, 0)
	if len(fd.Annotations) != 1 {
		t.Fatalf("annotations: got %d", len(fd.Annotations))
	}
	ann := fd.Annotations[0]
	if ann.Name != "inline" {
		t.Errorf("name: got %q", ann.Name)
	}
	if len(ann.Args) != 0 {
		t.Errorf("args: got %v", ann.Args)
	}
}

func TestParseAnnotationWithArgs(t *testing.T) {
	f := mustParse(t, `@extern(file = "f.c", name = "real_fn") fn f() -> void ---`)
	fd := declOf[*ast.FunctionDeclaration](t, f, 0)
	if len(fd.Annotations) != 1 {
		t.Fatalf("annotations: got %d", len(fd.Annotations))
	}
	ann := fd.Annotations[0]
	if ann.Name != "extern" {
		t.Errorf("name: got %q", ann.Name)
	}
	if got := ann.Args["file"]; got != "f.c" {
		t.Errorf("file arg: got %q", got)
	}
	if got := ann.Args["name"]; got != "real_fn" {
		t.Errorf("name arg: got %q", got)
	}
}

// ─────────────────────────────────────────────────────────────────────
// Types
// ─────────────────────────────────────────────────────────────────────

func TestParseNestedPointer(t *testing.T) {
	f := mustParse(t, "var p **i32;")
	d := declOf[*ast.VarDeclaration](t, f, 0)
	outer := typeOf[*ast.PointerType](t, d.Type)
	inner := typeOf[*ast.PointerType](t, outer.Inner)
	bt := typeOf[*ast.BuiltinType](t, inner.Inner)
	if bt.Name != "i32" {
		t.Errorf("innermost: got %q", bt.Name)
	}
}

func TestParseFunctionType(t *testing.T) {
	f := mustParse(t, "var fp fn(i32, f64) -> bool;")
	d := declOf[*ast.VarDeclaration](t, f, 0)
	ft := typeOf[*ast.FunctionType](t, d.Type)
	if len(ft.Params) != 2 {
		t.Fatalf("params: got %d", len(ft.Params))
	}
	if bt := typeOf[*ast.BuiltinType](t, ft.Params[0]); bt.Name != "i32" {
		t.Errorf("param 0: got %q", bt.Name)
	}
	if bt := typeOf[*ast.BuiltinType](t, ft.Params[1]); bt.Name != "f64" {
		t.Errorf("param 1: got %q", bt.Name)
	}
	if bt := typeOf[*ast.BuiltinType](t, ft.Result); bt.Name != "bool" {
		t.Errorf("result: got %q", bt.Name)
	}
}

func TestParseFunctionTypeEmpty(t *testing.T) {
	f := mustParse(t, "var fp fn() -> void;")
	d := declOf[*ast.VarDeclaration](t, f, 0)
	ft := typeOf[*ast.FunctionType](t, d.Type)
	if len(ft.Params) != 0 {
		t.Errorf("params: got %d", len(ft.Params))
	}
	if bt := typeOf[*ast.BuiltinType](t, ft.Result); bt.Name != "void" {
		t.Errorf("result: got %q", bt.Name)
	}
}

// ─────────────────────────────────────────────────────────────────────
// Expressions
// ─────────────────────────────────────────────────────────────────────

func TestParseExpressions(t *testing.T) {
	cases := []struct {
		name  string
		src   string
		check func(t *testing.T, e ast.Expression)
	}{
		{
			name: "integer decimal",
			src:  "var x <- 42;",
			check: func(t *testing.T, e ast.Expression) {
				ie := exprOf[*ast.IntegerExpression](t, e)
				if ie.Value != "42" {
					t.Errorf("got %q", ie.Value)
				}
			},
		},
		{
			name: "integer hex",
			src:  "var x <- 0x1F;",
			check: func(t *testing.T, e ast.Expression) {
				ie := exprOf[*ast.IntegerExpression](t, e)
				if ie.Value != "31" {
					t.Errorf("got %q", ie.Value)
				}
			},
		},
		{
			name: "integer binary",
			src:  "var x <- 0b101;",
			check: func(t *testing.T, e ast.Expression) {
				ie := exprOf[*ast.IntegerExpression](t, e)
				if ie.Value != "5" {
					t.Errorf("got %q", ie.Value)
				}
			},
		},
		{
			name: "float",
			src:  "var x <- 3.14;",
			check: func(t *testing.T, e ast.Expression) {
				fe := exprOf[*ast.FloatExpression](t, e)
				if fe.Value != "3.14" {
					t.Errorf("got %q", fe.Value)
				}
			},
		},
		{
			name: "bool true",
			src:  "var x <- true;",
			check: func(t *testing.T, e ast.Expression) {
				be := exprOf[*ast.BoolExpression](t, e)
				if !be.Value {
					t.Error("got false")
				}
			},
		},
		{
			name: "bool false",
			src:  "var x <- false;",
			check: func(t *testing.T, e ast.Expression) {
				be := exprOf[*ast.BoolExpression](t, e)
				if be.Value {
					t.Error("got true")
				}
			},
		},
		{
			name: "identifier reference",
			src:  "var x <- y;",
			check: func(t *testing.T, e ast.Expression) {
				we := exprOf[*ast.WordExpression](t, e)
				if we.Name != "y" {
					t.Errorf("got %q", we.Name)
				}
			},
		},
		{
			name: "unary minus",
			src:  "var x <- -5;",
			check: func(t *testing.T, e ast.Expression) {
				ue := exprOf[*ast.UnaryExpression](t, e)
				if ue.Operator != "-" {
					t.Errorf("op: got %q", ue.Operator)
				}
				exprOf[*ast.IntegerExpression](t, ue.Operand)
			},
		},
		{
			name: "unary not",
			src:  "var x <- !y;",
			check: func(t *testing.T, e ast.Expression) {
				ue := exprOf[*ast.UnaryExpression](t, e)
				if ue.Operator != "!" {
					t.Errorf("op: got %q", ue.Operator)
				}
			},
		},
		{
			name: "binary add",
			src:  "var x <- 1 + 2;",
			check: func(t *testing.T, e ast.Expression) {
				be := exprOf[*ast.BinaryExpression](t, e)
				if be.Operator != "+" {
					t.Errorf("op: got %q", be.Operator)
				}
				exprOf[*ast.IntegerExpression](t, be.Left)
				exprOf[*ast.IntegerExpression](t, be.Right)
			},
		},
		{
			name: "call no args",
			src:  "var x <- f();",
			check: func(t *testing.T, e ast.Expression) {
				ce := exprOf[*ast.FunctionCallExpression](t, e)
				if ce.Name != "f" {
					t.Errorf("name: got %q", ce.Name)
				}
				if len(ce.Arguments) != 0 {
					t.Errorf("args: got %d", len(ce.Arguments))
				}
			},
		},
		{
			name: "call with args",
			src:  "var x <- f(1, y);",
			check: func(t *testing.T, e ast.Expression) {
				ce := exprOf[*ast.FunctionCallExpression](t, e)
				if len(ce.Arguments) != 2 {
					t.Fatalf("args: got %d", len(ce.Arguments))
				}
				exprOf[*ast.IntegerExpression](t, ce.Arguments[0])
				exprOf[*ast.WordExpression](t, ce.Arguments[1])
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := mustParse(t, tc.src)
			d := declOf[*ast.VarDeclaration](t, f, 0)
			tc.check(t, d.Value)
		})
	}
}

func TestParsePrecedence(t *testing.T) {
	// "1 + 2 * 3" must parse as "1 + (2 * 3)".
	f := mustParse(t, "var x <- 1 + 2 * 3;")
	d := declOf[*ast.VarDeclaration](t, f, 0)
	be := exprOf[*ast.BinaryExpression](t, d.Value)
	if be.Operator != "+" {
		t.Fatalf("outer op: want '+', got %q", be.Operator)
	}
	right := exprOf[*ast.BinaryExpression](t, be.Right)
	if right.Operator != "*" {
		t.Errorf("right op: want '*', got %q", right.Operator)
	}
}

func TestParseLeftAssociativity(t *testing.T) {
	// "1 - 2 - 3" must parse as "(1 - 2) - 3".
	f := mustParse(t, "var x <- 1 - 2 - 3;")
	d := declOf[*ast.VarDeclaration](t, f, 0)
	be := exprOf[*ast.BinaryExpression](t, d.Value)
	if be.Operator != "-" {
		t.Fatalf("outer op: want '-', got %q", be.Operator)
	}
	left := exprOf[*ast.BinaryExpression](t, be.Left)
	if left.Operator != "-" {
		t.Errorf("left op: want '-', got %q", left.Operator)
	}
}

func TestParseParenthesized(t *testing.T) {
	// "(1 + 2) * 3" — parentheses are unwrapped: the outer node is
	// "*", and its left child is a "+" binary expression.
	f := mustParse(t, "var x <- (1 + 2) * 3;")
	d := declOf[*ast.VarDeclaration](t, f, 0)
	be := exprOf[*ast.BinaryExpression](t, d.Value)
	if be.Operator != "*" {
		t.Fatalf("outer op: want '*', got %q", be.Operator)
	}
	left := exprOf[*ast.BinaryExpression](t, be.Left)
	if left.Operator != "+" {
		t.Errorf("left op: want '+', got %q", left.Operator)
	}
}

// ─────────────────────────────────────────────────────────────────────
// Statements
// ─────────────────────────────────────────────────────────────────────

func TestParseStatements(t *testing.T) {
	src := `fn f() -> void {
    var x <- 5;
    x <- 10;
    g();
    return;
}`
	f := mustParse(t, src)
	fd := declOf[*ast.FunctionDeclaration](t, f, 0)
	b := bodyOf(t, fd)
	if len(b.Statements) != 4 {
		t.Fatalf("statements: got %d", len(b.Statements))
	}

	stmtOf[*ast.VarDeclaration](t, b, 0)
	stmtOf[*ast.AssignmentStatement](t, b, 1)
	stmtOf[*ast.FunctionCallExpression](t, b, 2)
	stmtOf[*ast.ReturnStatement](t, b, 3)
}

func TestParseReturnValue(t *testing.T) {
	f := mustParse(t, "fn f() -> int { return 7; }")
	fd := declOf[*ast.FunctionDeclaration](t, f, 0)
	b := bodyOf(t, fd)
	r := stmtOf[*ast.ReturnStatement](t, b, 0)
	if r.Expression == nil {
		t.Fatal("nil return expression")
	}
	ie := exprOf[*ast.IntegerExpression](t, r.Expression)
	if ie.Value != "7" {
		t.Errorf("got %q", ie.Value)
	}
}

func TestCallIsBothStatementAndExpression(t *testing.T) {
	// A call inside a body becomes a FunctionCallExpression that
	// implements Statement; a call used as a value becomes a
	// FunctionCallExpression that implements Expression. Same node.
	f := mustParse(t, "fn f() -> void { g(); }")
	fd := declOf[*ast.FunctionDeclaration](t, f, 0)
	b := bodyOf(t, fd)
	if _, ok := b.Statements[0].(*ast.FunctionCallExpression); !ok {
		t.Errorf("statement: got %T", b.Statements[0])
	}

	f = mustParse(t, "var x <- g();")
	v := declOf[*ast.VarDeclaration](t, f, 0)
	if _, ok := v.Value.(*ast.FunctionCallExpression); !ok {
		t.Errorf("expression: got %T", v.Value)
	}
}

// ─────────────────────────────────────────────────────────────────────
// Spans
// ─────────────────────────────────────────────────────────────────────

func TestParseSpan(t *testing.T) {
	// "var x int;" is 10 characters; the span is [1:1, 1:11).
	f := mustParse(t, "var x int;")
	d := declOf[*ast.VarDeclaration](t, f, 0)
	sp := d.Span()
	if sp.Start.Line != 1 || sp.Start.Column != 1 {
		t.Errorf("start: got %+v, want 1:1", sp.Start)
	}
	if sp.End.Line != 1 || sp.End.Column != 11 {
		t.Errorf("end: got %+v, want 1:11", sp.End)
	}
}

// ─────────────────────────────────────────────────────────────────────
// Errors
// ─────────────────────────────────────────────────────────────────────

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"missing semicolon", "var x int"},
		{"missing body marker", "fn f() -> void"},
		{"missing type op", "type A int;"},
		{"invalid annotation", "@@"},
		{"param without type", "fn f(a) -> void {}"},
		{"var without type or value", "var x;"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mustFail(t, tc.src)
		})
	}
}

// TestParseErrorDiagnostics checks that a failed parse produces at
// least one diagnostic with a non-empty message and a valid location.
func TestParseErrorDiagnostics(t *testing.T) {
	_, ctx := parseSrc(t, "var x int")
	if len(ctx.Errs) == 0 {
		t.Fatal("expected diagnostics")
	}
	for i, e := range ctx.Errs {
		if e.Msg == "" {
			t.Errorf("diag %d: empty message", i)
		}
		if e.Span.Start.Line < 1 {
			t.Errorf("diag %d: invalid line %d", i, e.Span.Start.Line)
		}
	}
}

// keep fmt imported even if some future edit removes the only use
var _ = fmt.Sprintf
