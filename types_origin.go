package gotype

import (
	"go/ast"
)

func newTypeOrigin(v Type, ori ast.Node, info *info, doc, comment *ast.CommentGroup) Type {
	return &typeOrigin{
		Type:    v,
		info:    info,
		ori:     ori,
		doc:     doc,
		comment: comment,
	}
}

type typeOrigin struct {
	Type
	ori     ast.Node
	info    *info
	goroot  bool
	doc     *ast.CommentGroup
	comment *ast.CommentGroup
	pkgPath string
}

func (t *typeOrigin) Origin() ast.Node {
	return t.ori
}

func (t *typeOrigin) PkgPath() string {
	if t.pkgPath != "" {
		return t.pkgPath
	}
	t.pkgPath = t.Type.PkgPath()
	if t.pkgPath == "" {
		t.pkgPath = t.info.PkgPath
	}
	return t.pkgPath
}

// DefinedPkgPath returns the path of the package that declares this name.
// An origin that wraps a declaration knows it from its own package info;
// any other origin wraps a reference, which the wrapped type resolves.
func (t *typeOrigin) DefinedPkgPath() string {
	if t.isDeclaration() {
		return t.info.PkgPath
	}
	return t.Type.DefinedPkgPath()
}

// isDeclaration reports whether the origin is the place where its name is declared.
func (t *typeOrigin) isDeclaration() bool {
	if _, ok := t.ori.(*ast.TypeSpec); ok {
		// type T ..., type T = ...
		return true
	}
	switch t.Type.(type) {
	case *typeDeclaration, *typeStructField:
		// func, var, const, parameter, interface method and struct field
		return true
	}
	return false
}

func (t *typeOrigin) IsGoroot() bool {
	return t.info.Goroot || t.Type.IsGoroot()
}

func (t *typeOrigin) Doc() *ast.CommentGroup {
	if t.doc != nil {
		return t.doc
	}
	return t.Type.Doc()
}

func (t *typeOrigin) Comment() *ast.CommentGroup {
	if t.comment != nil {
		return t.comment
	}
	return t.Type.Comment()
}
