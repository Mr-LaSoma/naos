package typechecker

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
)

// +-------------------+
// | Pass 0: type decls |
// +-------------------+

// collectTypes declares every type of the file (aliases and new types).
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
		return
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

// collectFunctions declares every function of the file with its
// signature, without looking at the bodies.
func (c *Checker) collectFunctions(f *ast.File) {
	for _, d := range f.Declarations {
		switch d := d.(type) {
		case *ast.FunctionDeclaration:
			c.declareFunction(d)
		case *ast.ExternDeclaration:
			c.declareExtern(d)
		}
	}
}

// buildSignature resolves the types of a function header.
func (c *Checker) buildSignature(name string, params []*ast.FunctionParameter, retType ast.Type) *Signature {
	sig := &Signature{}
	seen := map[string]bool{}

	for _, p := range params {
		if seen[p.Name] {
			c.errorf(p.Span(), "duplicate parameter %q", p.Name)
		}
		seen[p.Name] = true

		t := c.resolveStorageType(p.Type)
		if t == nil {
			t = Invalid
		}
		sig.Params = append(sig.Params, t)
	}

	ret := c.resolveType(retType)
	if ret == nil {
		ret = Invalid
	}
	sig.Result = ret
	return sig
}

// declareFunction binds a function in the global scope.
func (c *Checker) declareFunction(fd *ast.FunctionDeclaration) {
	if fd.Body == nil {
		c.errorf(fd.Span(), "function %q has no body", fd.Name)
	}
	sig := c.buildSignature(fd.Name, fd.Parameters, fd.ReturnType)
	sym := &Symbol{Name: fd.Name, Kind: SymFunc, Type: sig, Decl: fd, Span: fd.Span()}
	if c.insertFunction(sym) {
		c.registerLLVMName(fd.Name, sym)
	}
}

// declareExtern binds an extern function in the global scope.
//
// The signature is the same as a regular function: calls to the Naos
// name are typechecked exactly like calls to a Naos function. The
// codegen is the only place that cares about CName (it becomes the
// LLVM symbol).
func (c *Checker) declareExtern(ed *ast.ExternDeclaration) {
	for _, p := range ed.Parameters {
		if p.IsConst {
			c.errorf(p.Span(), "extern functions cannot have const parameters")
		}
		if hasInternalConst(p.Type) {
			c.errorf(p.Span(), "extern function parameter cannot have const qualified type")
		}
	}
	sig := c.buildSignature(ed.Name, ed.Parameters, ed.ReturnType)
	sym := &Symbol{Name: ed.Name, Kind: SymFunc, Type: sig, Decl: ed, Span: ed.Span()}
	if !c.insertFunction(sym) {
		return
	}
	name := ed.Name
	if ed.CName != "" {
		name = ed.CName
	}
	c.registerLLVMName(name, sym)
}

// hasPointerConst reports whether the AST type contains a const-qualified
// pointer anywhere in its structure. Used to reject "*const T",
// "[*]const T", "**const T", "*const *T", etc. in extern parameter
// types.
func hasInternalConst(t ast.Type) bool {
	switch t := t.(type) {
	case *ast.PointerType:
		return t.Const || hasInternalConst(t.Inner)
	case *ast.ArrayPtrType:
		return t.Const || hasInternalConst(t.Elem)
	}
	return false
}

// insertFunction binds a function symbol in the global scope, sharing
// the duplicate detection between regular functions and externs.
// Returns true if the symbol was inserted (i.e. no Naos-name conflict).
func (c *Checker) insertFunction(sym *Symbol) bool {
	prev := c.global.LookupLocal(sym.Name)
	switch {
	case prev == nil:
		c.global.Insert(sym)
		c.info.defs[sym.Decl] = sym
		return true

	case prev.Kind != SymFunc:
		c.errorf(sym.Span, "%q is already declared as a %s", sym.Name, prev.Kind)
		c.notef(prev.Span, "previous declaration of %q is here", sym.Name)

	default:
		c.errorf(sym.Span, "function %q is already defined", sym.Name)
		c.notef(prev.Span, "previous definition of %q is here", sym.Name)
	}
	return false
}

// registerLLVMName records that name is emitted by sym at LLVM module level
func (c *Checker) registerLLVMName(name string, sym *Symbol) {
	if prev, ok := c.cNames[name]; ok {
		c.errorf(sym.Span,
			"LLVM symbol %q is already declared by %q", name, prev.Name)
		c.notef(prev.Span, "previous declaration of %q is here", prev.Name)
		return
	}
	c.cNames[name] = sym
}

// +-------------------+
// | Pass 2: variables |
// +-------------------+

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
	declared := c.resolveStorageType(astType)

	var t Type
	_, zero := value.(*ast.ZeroValueExpression)

	switch {
	case declared != nil && zero:
		t = declared
		c.info.types[value] = t
	case declared != nil:
		c.checkAssignable(value, declared)
		t = declared
	default:
		t = c.inferValue(value, nil)
	}

	sym := &Symbol{Name: name, Kind: kind, Type: t, Decl: node, Span: node.Span()}
	c.info.defs[node] = sym
	c.declare(sym, strict)
}

// +-------------------------+
// | Pass 2b: Default Values |
// +-------------------------+

// checkDefaults validates the defaults of every function / extern.
//
// A default may be any expression assignable to the parameter's type.
// It is checked in the current (global) scope, NOT in the function's
// parameter scope: a default cannot reference other parameters.
//
// Runs after checkGlobals so that globals referenced by defaults are
// already in scope.
func (c *Checker) checkDefaults(f *ast.File) {
	for _, d := range f.Declarations {
		var params []*ast.FunctionParameter
		var decl ast.Node
		switch dd := d.(type) {
		case *ast.FunctionDeclaration:
			params = dd.Parameters
			decl = dd
		case *ast.ExternDeclaration:
			params = dd.Parameters
			decl = dd
		default:
			continue
		}

		sym := c.info.defs[decl]
		if sym == nil {
			continue
		}
		sig, ok := sym.Type.(*Signature)
		if !ok {
			continue
		}

		seenDefault := false
		for i, p := range params {
			if p.Default == nil {
				if seenDefault {
					c.errorf(p.Span(),
						"parameter %q has no default, but a previous parameter does",
						p.Name)
				}
				continue
			}
			seenDefault = true

			paramType := sig.Params[i]
			if paramType == Invalid {
				continue
			}
			c.checkAssignable(p.Default, paramType)
		}
	}
}

// defaultCount returns the number of trailing parameters of a function
// that have a default value. It returns 0 for symbols whose
// declaration is not a function (e.g. a function-typed variable).
func defaultCount(sym *Symbol) int {
	var params []*ast.FunctionParameter
	switch d := sym.Decl.(type) {
	case *ast.FunctionDeclaration:
		params = d.Parameters

	case *ast.ExternDeclaration:
		params = d.Parameters

	default:
		return 0
	}
	n := 0
	for _, p := range params {
		if p.Default != nil {
			n++
		}
	}
	return n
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
