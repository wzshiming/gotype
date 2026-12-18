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
	case *ast.StarExpr: // Pointer receiver or embedded pointer
		return typeName(t.X)
	case *ast.ParenExpr:
		return typeName(t.X)
	case *ast.IndexExpr: // Generic type with a single type parameter
		return typeName(t.X)
	case *ast.IndexListExpr: // Generic type with multiple type parameters
		return typeName(t.X)
	}
	return "", false
}

// underlyingDeclaration follows declarations until it reaches their type,
// e.g. from the variable v in "var v []int" to []int.
func underlyingDeclaration(t Type) Type {
	for t != nil && t.Kind() == Declaration {
		t = t.Declaration()
	}
	return t
}

// indirect follows pointer types until it reaches a non-pointer type.
func indirect(t Type) Type {
	for t != nil && t.Kind() == Ptr {
		t = t.Elem()
	}
	return t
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
