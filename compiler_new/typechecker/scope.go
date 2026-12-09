package typechecker

import (
	"fmt"

	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
)

// SymbolKind says what a name refers to.
type SymbolKind int

const (
	SymVar SymbolKind = iota
	SymConst
	SymParam
	SymFunc
	SymType
)

func (k SymbolKind) String() string {
	switch k {
	case SymVar:
		return "variable"
	case SymConst:
		return "constant"
	case SymParam:
		return "parameter"
	case SymFunc:
		return "function"
	case SymType:
		return "type"
	}
	return "symbol"
}

// Symbol is a named entity known to the typechecker.
type Symbol struct {
	Name    string
	Kind    SymbolKind
	Type    Type // for SymFunc this is a *Signature
	Decl    ast.Node
	IsConst bool
	Span    diag.Span
}

func (s *Symbol) String() string {
	return fmt.Sprintf("%s(%v): %v -> %v\n", s.Name, s.Kind, s.Type, s.Decl)
}

// Mutable reports whether the symbol can be assigned to
// (not used yet, ready for the assignment statements).
func (s *Symbol) Mutable() bool { return s.Kind == SymVar || (s.Kind == SymParam && !s.IsConst) }

// Scope is a lexical scope: a table of names with a link to the parent.
type Scope struct {
	parent  *Scope
	symbols map[string]*Symbol
}

func NewScope(parent *Scope) *Scope {
	return &Scope{parent: parent, symbols: map[string]*Symbol{}}
}

// Lookup searches the name in this scope and then in the parents,
// so the innermost declaration wins (this is what gives shadowing).
func (s *Scope) Lookup(name string) *Symbol {
	for sc := s; sc != nil; sc = sc.parent {
		if sym, ok := sc.symbols[name]; ok {
			return sym
		}
	}
	return nil
}

// LookupLocal searches only in this scope.
func (s *Scope) LookupLocal(name string) *Symbol { return s.symbols[name] }

// Insert binds the symbol in this scope, replacing a previous binding
// with the same name (shadowing). Checking whether that is legal is
// the Checker's job (see Checker.declare).
func (s *Scope) Insert(sym *Symbol) { s.symbols[sym.Name] = sym }
