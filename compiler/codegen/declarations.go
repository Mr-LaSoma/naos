package codegen

import (
	"github.com/Mr-LaSoma/naos-scuola/ast"
	"github.com/Mr-LaSoma/naos-scuola/diag"
	"github.com/llir/llvm/ir/constant"
)

// parseTopLevelDeclaration is the dispatcher of the llvm ir generator methods for the
// declarations found inside the ast.File Declarations member.
//
// NOTE: if a non top level declaration is passed inside the method
// this will return false and add an error to the context.
func (g *Gen) parseTopLevelDeclaration(decl ast.Declaration) bool {
	switch decl := decl.(type) {
	case *ast.VarDeclaration:
		ok := g.parseVariableDeclaration(decl)
		return ok

	case *ast.ConstDeclaration:
		panic("const declaration not yet implemented")

	case *ast.FunctionDeclaration:
		panic("const declaration not yet implemented")
	}

	g.ctx.ErrorfAt(
		diag.KindInternal, decl.Span(),
		"unexpected top level declaration %v", decl,
	)
	return false
}

func (g *Gen) parseVariableDeclaration(decl *ast.VarDeclaration) bool {
	typ := g.parseGenericType(decl.Type, decl.Value)
	if typ == nil {
		return false
	}

	_ = g.module.NewGlobalDef(decl.Name, constant.NewZeroInitializer(typ))
	// non worka bene perchè non viene inizializzato con i valori veri, visto che le function calls non vanno.
	return false
}
