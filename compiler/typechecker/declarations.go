package typechecker

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
)

// +-------------------+
// | Pass 0: type decls |
// +-------------------+

// collectTypes declares every type of the file (aliases and new types).
// It runs before collectFunctions so that function signatures and global
// variables can already refer to user defined types.
//
// NOTE: types are resolved in source order, so a type can only refer to
// types declared before it (forward references between types are not
// supported yet).
func (c *Checker) collectTypes(f *ast.File) {
	for _, d := range f.Declarations {
		if td, ok := d.(*ast.TypeDeclaration); ok {
			c.declareType(td)
		}
	}
}

// declareType resolves the base type of a type declaration and binds the
// name in the global scope.
//
//   - alias  ("type A <- T"):  the symbol points directly to the resolved
//     type of T, so A and T are the same type.
//   - new type ("type B <= T"): the symbol points to a NamedType wrapping
//     the resolved type of T, so B is a distinct type.
func (c *Checker) declareType(td *ast.TypeDeclaration) {
	base := c.resolveType(td.Type)
	if base == Invalid {
		return // the error was already reported by resolveType
	}

	var t Type
	if td.Alias {
		t = base
	} else {
		t = &NamedType{Name: td.Name, Base: base}
	}

	sym := &Symbol{Name: td.Name, Kind: SymType, Type: t, Decl: td, Span: td.Span()}

	prev := c.global.LookupLocal(td.Name)
	switch {
	case prev == nil:
		c.global.Insert(sym)
		c.info.defs[td] = sym

	case prev.Kind == SymType:
		c.errorf(td.Span(), "type %q is already defined", td.Name)
		c.notef(prev.Span, "previous definition of %q is here", td.Name)

	default:
		c.errorf(td.Span(), "%q is already declared as a %s", td.Name, prev.Kind)
		c.notef(prev.Span, "previous declaration of %q is here", td.Name)
	}
}

// +--------------------------+
// | Pass 1: function headers |
// +--------------------------+

// requiresBody reports whether a function must have a body.
//
// A function is allowed to be bodyless ("fn f() -> void ---") only when
// at least one of its annotations either forbids a body (@extern) or
// explicitly allows bodyless-ness (@builtin). Any other bodyless
// function is an error.
func requiresBody(fd *ast.FunctionDeclaration) bool {
	if fd.Body != nil {
		return false
	}
	for _, ann := range fd.Annotations {
		spec, ok := knownAnnotations[ann.Name]
		if !ok {
			continue
		}
		if spec.ForbidsBody || spec.AllowsBodyless {
			return false
		}
	}
	return true
}

// collectFunctions declares every function of the file with its
// signature, without looking at the bodies.
func (c *Checker) collectFunctions(f *ast.File) {
	for _, d := range f.Declarations {
		if fd, ok := d.(*ast.FunctionDeclaration); ok {
			c.declareFunction(fd)
		}
	}
}

// buildSignature resolves the types of a function header.
// It always returns a signature (with Invalid where needed) so the
// function stays callable and errors don't cascade.
func (c *Checker) buildSignature(fd *ast.FunctionDeclaration) *Signature {
	sig := &Signature{}
	seen := map[string]bool{}

	for _, p := range fd.Parameters {
		if seen[p.Name] {
			c.errorf(p.Span(), "duplicate parameter %q", p.Name)
		}
		seen[p.Name] = true

		t := c.resolveStorageType(p.Type)
		if t == nil { // can't be inferred, the grammar forbids it
			t = Invalid
		}
		sig.Params = append(sig.Params, t)
	}

	ret := c.resolveType(fd.ReturnType)
	if ret == nil {
		ret = Invalid
	}
	sig.Result = ret
	return sig
}

// declareFunction binds a function in the global scope.
//
// A function without a body is an error unless an annotation explicitly
// allows it (see requiresBody); it is declared anyway, so calls to it
// are still checked against its signature.
func (c *Checker) declareFunction(fd *ast.FunctionDeclaration) {
	c.checkAnnotations(fd)

	if requiresBody(fd) {
		c.errorf(fd.Span(),
			"function %q has no body (bodyless functions are reserved for @extern / @builtin)",
			fd.Name,
		)
	}

	sig := c.buildSignature(fd)
	sym := &Symbol{Name: fd.Name, Kind: SymFunc, Type: sig, Decl: fd, Span: fd.Span()}

	prev := c.global.LookupLocal(fd.Name)
	switch {
	case prev == nil:
		c.global.Insert(sym)
		c.info.defs[fd] = sym

	case prev.Kind != SymFunc:
		c.errorf(fd.Span(), "%q is already declared as a %s", fd.Name, prev.Kind)
		c.notef(prev.Span, "previous declaration of %q is here", fd.Name)

	default:
		c.errorf(fd.Span(), "function %q is already defined", fd.Name)
		c.notef(prev.Span, "previous definition of %q is here", fd.Name)
	}
}

// +-------------------+
// | Pass 2: variables |
// +-------------------+

// checkGlobals checks global variables and constants, in order.
func (c *Checker) checkGlobals(f *ast.File) {
	for _, d := range f.Declarations {
		switch d := d.(type) {
		case *ast.VarDeclaration:
			c.checkVariable(d, d.Name, d.Type, d.Value, SymVar, true)
		case *ast.ConstDeclaration:
			c.checkVariable(d, d.Name, d.Type, d.Value, SymConst, true)
		}
	}
}

// checkVariable checks any variable / constant declaration, global or
// local (the grammar rule is the same: _generic_variable_declaration).
//
// The value is checked BEFORE the name is declared, so in
// `var x <- x + 1` the right-hand x is the previous one (shadowing).
func (c *Checker) checkVariable(
	node ast.Node, name string, astType ast.Type,
	value ast.Expression, kind SymbolKind, strict bool,
) {
	declared := c.resolveStorageType(astType) // nil means "infer it"

	var t Type
	_, zero := value.(*ast.ZeroValueExpression)

	switch {
	case declared != nil && zero:
		t = declared // `var x: i8;`
		c.info.types[value] = t
	case declared != nil:
		c.checkAssignable(value, declared)
		t = declared
	default:
		t = c.inferValue(value, nil) // `var x := value;`
	}

	sym := &Symbol{Name: name, Kind: kind, Type: t, Decl: node, Span: node.Span()}
	c.info.defs[node] = sym
	c.declare(sym, strict)
}

// +--------------------------+
// | Pass 3: function bodies  |
// +--------------------------+

func (c *Checker) checkFunctionBodies(f *ast.File) {
	for _, d := range f.Declarations {
		fd, ok := d.(*ast.FunctionDeclaration)
		if !ok || fd.Body == nil {
			continue
		}

		// skip rejected redefinitions
		sym := c.info.defs[fd]
		if sym == nil || sym.Decl != ast.Node(fd) {
			continue
		}

		c.checkFunctionBody(fd, sym)
	}
}

func (c *Checker) checkFunctionBody(fd *ast.FunctionDeclaration, sym *Symbol) {
	sig := sym.Type.(*Signature)
	c.fn = &funcState{sig: sig, sym: sym}
	defer func() { c.fn = nil }()

	// parameters live in their own scope; the body gets a nested one,
	// so `var a` inside the body can shadow a parameter `a`.
	c.pushScope()
	defer c.popScope()

	for i, p := range fd.Parameters {
		ps := &Symbol{
			Name:    p.Name,
			Kind:    SymParam,
			Type:    sig.Params[i],
			Decl:    p,
			Span:    p.Span(),
			IsConst: p.IsConst,
		}
		c.info.defs[p] = ps
		c.scope.Insert(ps)
	}

	terminates := c.checkBlock(fd.Body)

	if !terminates && sig.Result != Void && sig.Result != Invalid {
		c.errorf(fd.Span(), "function %q must return a value of type %s", fd.Name, sig.Result)
	}
}
