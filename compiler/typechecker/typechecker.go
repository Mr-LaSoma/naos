// Package typechecker verifies the types of a Naos AST.
//
// It works in three passes over the file:
//
//  1. collect:  declares every function signature (so functions can be
//     called before their definition)
//  2. globals:  checks global variables / constants in order
//  3. bodies:   checks the body of every function
//
// To add a feature:
//   - new type            -> types.go (+ resolve.go)
//   - new declaration     -> declarations.go (+ a pass in CheckFile if needed)
//   - new statement       -> statements.go (case in checkStatement)
//   - new expression      -> expressions.go (case in inferExprInner)
package typechecker

import (
	"fmt"

	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
)

// Config holds the typechecker options.
//
// NOTE: Config{} is the default configuration.
type Config struct {
	// StrictSameScope forbids redeclaring a name inside the same local
	// scope. By default (false) shadowing is allowed everywhere, even in
	// the same scope, like in Rust: `var a := 1; var a := 2.5;`.
	// Global declarations are always unique.
	StrictSameScope bool
}

// Info is the single result of the typechecking. It bundles the checked
// file with every table the later passes (codegen) need, so the rest of
// the pipeline only ever deals with this one object.
//
// The AST is left untouched: all the semantic information lives in the
// tables below and is exposed through the accessor methods (TypeOf,
// SymbolOf, Referenced).
type Info struct {
	// File is the file that was typechecked.
	File *ast.File

	types map[ast.Expression]Type    // expression -> inferred type
	defs  map[ast.Node]*Symbol       // declaration / parameter node -> symbol
	uses  map[ast.Expression]*Symbol // identifier / call -> symbol it refers to
}

func newInfo() *Info {
	return &Info{
		types: map[ast.Expression]Type{},
		defs:  map[ast.Node]*Symbol{},
		uses:  map[ast.Expression]*Symbol{},
	}
}

// TypeOf returns the type the checker inferred for e, or Invalid when e
// was not typechecked or produced an error.
func (i *Info) TypeOf(e ast.Expression) Type {
	if t, ok := i.types[e]; ok {
		return t
	}
	return Invalid
}

// SymbolOf returns the symbol declared by n (a var/const/fn declaration
// or a function parameter), or nil when n is not a declaration.
func (i *Info) SymbolOf(n ast.Node) *Symbol {
	return i.defs[n]
}

// Referenced returns the symbol an identifier or call expression refers
// to, or nil when e is not a reference.
func (i *Info) Referenced(e ast.Expression) *Symbol {
	return i.uses[e]
}

// funcState is what the checker knows about the function being checked.
type funcState struct {
	sig *Signature
	sym *Symbol
}

// Checker holds the state of a typechecking run.
type Checker struct {
	cfg    Config
	ctx    *diag.Ctx
	info   *Info
	global *Scope
	scope  *Scope
	fn     *funcState         // nil outside of functions
	cNames map[string]*Symbol // extern functions cnames
}

// New creates a Checker. Diagnostics are reported in ctx.
func New(cfg Config, ctx *diag.Ctx) *Checker {
	if ctx == nil {
		panic("can't pass nil context to the typechecker")
	}
	g := NewScope(nil)
	c := &Checker{cfg: cfg, ctx: ctx, info: newInfo(), global: g, scope: g, cNames: map[string]*Symbol{}}
	c.registerBuiltinTypes()

	return c
}

// Check typechecks a file and returns the collected type information.
// Errors are added to ctx.Errs; the result is only meaningful if
// no error was reported.
func Check(cfg Config, ctx *diag.Ctx, f *ast.File) *Info {
	return New(cfg, ctx).CheckFile(f)
}

// CheckFile runs all the passes on a file and returns the collected
// type information, which also holds the file itself.
func (c *Checker) CheckFile(f *ast.File) *Info {
	if f == nil {
		return c.info
	}
	c.info.File = f

	c.collectTypes(f)
	c.collectFunctions(f)
	c.checkGlobals(f)
	c.checkDefaults(f)
	c.checkFunctionBodies(f)

	return c.info
}

// +---------+
// | Helpers |
// +---------+

func (c *Checker) errorf(span diag.Span, format string, args ...any) {
	c.ctx.ErrorfAt(diag.KindSemantic, span, format, args...)
}

func (c *Checker) warnf(span diag.Span, format string, args ...any) {
	c.ctx.WarnfAt(diag.KindSemantic, span, format, args...)
}

func (c *Checker) notef(span diag.Span, format string, args ...any) {
	c.ctx.NotefAt(diag.KindSemantic, span, format, args...)
}

func (c *Checker) internalf(span diag.Span, format string, args ...any) {
	c.ctx.ErrorfAt(diag.KindInternal, span, "%s", fmt.Sprintf(format, args...))
}

func (c *Checker) pushScope() { c.scope = NewScope(c.scope) }
func (c *Checker) popScope()  { c.scope = c.scope.parent }

// declare binds a symbol in the current scope.
// If strict is true, redeclaring a name of the same scope is an error,
// otherwise the new symbol shadows the previous one.
func (c *Checker) declare(sym *Symbol, strict bool) {
	if prev := c.scope.LookupLocal(sym.Name); prev != nil && strict {
		c.errorf(sym.Span, "%q is already declared in this scope", sym.Name)
		c.notef(prev.Span, "previous declaration of %q is here", sym.Name)
		return
	}
	c.scope.Insert(sym)
}

// registerBuiltinTypes binds every builtin type name in the global scope
// as a SymType, so they can be used both as types and as conversion
// functions (`int(x)`, `i32(x)`, `f64(x)`, …).
//
// void is skipped: it has no values, so `void(x)` should be
// "undefined function", not a conversion error.
func (c *Checker) registerBuiltinTypes() {
	for name, t := range BuiltinTypes {
		if t == Void {
			continue
		}

		c.global.Insert(&Symbol{
			Name: name,
			Kind: SymType,
			Type: t,
		})
	}
}
