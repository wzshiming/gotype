package gotype

import (
	"go/ast"
	"go/token"
	"strings"
)

type importer interface {
	appendError(err error)
	Import(path string, src string) (Type, error)
	ImportName(path string, src string) (name string, goroot bool)
}

// typeName Parses the expression to get the type name and whether it is imported
func typeName(x ast.Expr) (name string, imported bool) {
	switch t := x.(type) {
	case *ast.Ident: // Defined by the current package
		return t.Name, false
	case *ast.SelectorExpr: // Defined by the imported
		if _, ok := t.X.(*ast.Ident); ok {
			return t.Sel.Name, true
		}
	case *ast.StarExpr:
		return typeName(t.X)
	case *ast.ParenExpr:
		return typeName(t.X)
	case *ast.IndexExpr: // Receiver of a generic type, e.g. Box[T]
		return typeName(t.X)
	case *ast.IndexListExpr: // Receiver of a generic type, e.g. Pair[K, V]
		return typeName(t.X)
	}
	return
}

// receiverTypeParams returns the type parameters declared by the receiver
// of a method on a generic type, e.g. K and V in (p *Pair[K, V]).
func receiverTypeParams(x ast.Expr) []ast.Expr {
	switch t := x.(type) {
	case *ast.StarExpr:
		return receiverTypeParams(t.X)
	case *ast.ParenExpr:
		return receiverTypeParams(t.X)
	case *ast.IndexExpr:
		return []ast.Expr{t.Index}
	case *ast.IndexListExpr:
		return t.Indices
	}
	return nil
}

func init() {
	for i := predeclaredTypesBeg + 1; i != predeclaredTypesEnd; i++ {
		k := strings.ToLower(i.String())
		predeclaredTypes[k] = i
	}
}

var predeclaredTypes = map[string]Kind{}

var tokenTypes = map[token.Token]Kind{
	token.INT:    Int,
	token.FLOAT:  Float64,
	token.IMAG:   Complex128,
	token.CHAR:   Int32,
	token.STRING: String,
}

var builtinFunc = map[string]builtinfunc{
	"append":  builtinfuncItem,
	"close":   builtinfuncVoid,
	"delete":  builtinfuncVoid,
	"panic":   builtinfuncVoid,
	"recover": builtinfuncInterface,
	"imag":    builtinfuncInt,
	"real":    builtinfuncInt,
	"make":    builtinfuncItem,
	"new":     builtinfuncPtrItem,
	"cap":     builtinfuncInt,
	"copy":    builtinfuncInt,
	"len":     builtinfuncInt,
}
