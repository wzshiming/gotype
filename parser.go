package gotype

import (
	"go/ast"
	"go/token"
	"strconv"
)

type parser struct {
	importer         importer
	isCommentLocator bool
	info             *info
	comments         []*ast.CommentGroup
}

// NewParser
func newParser(i importer, c bool, src string, pkg string, goroot bool) *parser {
	r := &parser{
		importer:         i,
		isCommentLocator: c,
		info:             newInfo(src, pkg, goroot),
	}
	return r
}

// ParsePackage parse package
func (r *parser) ParsePackage(pkg *ast.Package) Type {
	for filename, file := range pkg.Files {
		r.parseFile(r.info.File(filename), file)
	}
	tt := newTypeScope(pkg.Name, r.info)
	tt = newTypeOrigin(tt, pkg, r.info, nil, nil)
	return tt
}

// ParseFile parse file
func (r *parser) ParseFile(file *ast.File) Type {
	r.parseFile(r.info.File(""), file)
	tt := newTypeScope(file.Name.String(), r.info)
	tt = newTypeOrigin(tt, file, r.info, nil, nil)
	return tt
}

// parseFile parse file
func (r *parser) parseFile(info *infoFile, file *ast.File) {
	r.comments = file.Comments
	for _, decl := range file.Decls {
		r.parseDecl(info, decl)
	}
	r.comments = nil
}

// parseDecl parse declaration
func (r *parser) parseDecl(info *infoFile, decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		r.parseFunc(info, d)
	case *ast.GenDecl:
		switch d.Tok {
		case token.CONST, token.VAR:
			r.parseValue(info, d)
		case token.IMPORT:
			r.parseImport(info, d)
		case token.TYPE:
			r.parseType(info, d)
		}
	}
}

// parseFunc parse function
func (r *parser) parseFunc(info *infoFile, decl *ast.FuncDecl) {
	doc := decl.Doc

	if decl.Recv == nil {
		t := r.evalType(info, decl.Type)
		t = newDeclaration(decl.Name.Name, t)
		t = newTypeOrigin(t, decl, r.info, doc, nil)
		info.AddType(t)
		return
	}

	if len(decl.Recv.List) == 0 {
		return
	}
	recv := decl.Recv.List[0].Type
	name, imported := typeName(recv)
	if imported || name == "" {
		return
	}

	// The type parameters declared by the receiver of a method
	// on a generic type are in scope in the method signature.
	scope := info.WithTypeParams(r.evalRecvTypeParams(info, name, recv))
	t := r.evalType(scope, decl.Type)
	t = newDeclaration(decl.Name.Name, t)
	t = newTypeOrigin(t, decl, r.info, doc, nil)
	info.AddMethod(name, t)
}

// evalRecvTypeParams returns the type parameters declared by the receiver
// of a method on the generic type named base, e.g. K and V in (p *Pair[K, V]).
// Their constraints are those of the corresponding type parameters
// in the declaration of the receiver base type.
func (r *parser) evalRecvTypeParams(info *infoFile, base string, recv ast.Expr) []Type {
	exprs := receiverTypeParams(recv)
	if len(exprs) == 0 {
		return nil
	}
	params := make([]Type, 0, len(exprs))
	for index, expr := range exprs {
		ident, ok := expr.(*ast.Ident)
		if !ok {
			continue
		}
		param := newTypeParam(ident.Name, nil)
		// The receiver base type may be declared after the method.
		param.resolve = func() Type {
			typ, ok := info.Named.Search(base)
			if !ok || typ.NumTypeParam() <= index {
				return nil
			}
			return typ.TypeParam(index).Constraint()
		}
		params = append(params, newTypeOrigin(param, ident, r.info, nil, nil))
	}
	return params
}

// evalTypeParams returns the type parameters declared by the list,
// and the file info in which they are in scope.
func (r *parser) evalTypeParams(info *infoFile, list *ast.FieldList) ([]Type, *infoFile) {
	if list == nil || list.NumFields() == 0 {
		return nil, info
	}

	params := make([]Type, 0, list.NumFields())
	raws := make([]*typeTypeParam, 0, list.NumFields())
	for _, field := range list.List {
		for _, name := range field.Names {
			param := newTypeParam(name.Name, nil)
			raws = append(raws, param)
			params = append(params, newTypeOrigin(param, name, r.info, nil, nil))
		}
	}
	scope := info.WithTypeParams(params)

	// The constraints may refer to any type parameter in the list.
	i := 0
	for _, field := range list.List {
		constraint := r.evalType(scope, field.Type)
		for range field.Names {
			raws[i].constraint = constraint
			i++
		}
	}
	return params, scope
}

// parseType parse type
func (r *parser) parseType(info *infoFile, decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		s, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}

		doc := decl.Doc
		if s.Doc != nil {
			doc = s.Doc
		}
		comment := s.Comment

		// Handle type parameters for generic types
		typeParams, scope := r.evalTypeParams(info, s.TypeParams)
		tt := r.evalType(scope, s.Type)
		tt = newTypeGeneric(tt, typeParams)

		if s.Assign == 0 && tt.Kind() != Interface {
			tt = newTypeNamed(s.Name.Name, tt, info)
		} else {
			tt = newTypeAlias(s.Name.Name, tt)
		}

		tt = newTypeOrigin(tt, s, r.info, doc, comment)
		info.AddType(tt)
	}
}

// parserImport parser import
func (r *parser) parseImport(info *infoFile, decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		s, ok := spec.(*ast.ImportSpec)
		if !ok {
			continue
		}

		doc := decl.Doc
		if s.Doc != nil {
			doc = s.Doc
		}
		comment := s.Comment

		path, err := strconv.Unquote(s.Path.Value)
		if err != nil {
			continue
		}

		if r.importer == nil {
			continue
		}

		if s.Name == nil {
			tt := newTypeImport("", path, r.info.Src, r.importer)
			tt = newTypeOrigin(tt, s, r.info, doc, comment)
			info.AddPkg(tt)
		} else {
			switch s.Name.Name {
			case "_":
			case ".":
				p, err := r.importer.Import(path, r.info.PkgPath)
				if err != nil {
					r.importer.appendError(err)
					continue
				}
				l := p.NumChild()
				for i := 0; i != l; i++ {
					tt := p.Child(i)
					tt = newTypeOrigin(tt, s, r.info, doc, comment)
					info.AddPkg(tt)
				}
			default:
				tt := newTypeImport(s.Name.Name, path, r.info.Src, r.importer)
				tt = newTypeOrigin(tt, s, r.info, doc, comment)
				info.AddPkg(tt)
			}
		}
	}
}

// parseValue parse value
func (r *parser) parseValue(info *infoFile, decl *ast.GenDecl) {
	var prevVal ast.Expr
	var prevTyp ast.Expr

loop:
	for index, spec := range decl.Specs {
		s, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}

		doc := decl.Doc
		if s.Doc != nil {
			doc = s.Doc
		}
		comment := s.Comment

		ctyp := s.Type
		values := s.Values

		if decl.Tok == token.CONST && s.Type == nil && len(values) == 0 {
			values = append(values, prevVal)
			ctyp = prevTyp
		}

		var typ Type
		if ctyp != nil { // Type definition
			typ = r.evalType(info, ctyp)
			if decl.Tok == token.CONST {
				prevTyp = ctyp
			}
		}

		var val Type

		switch l := len(values); l {
		case 0:
		case 1:
			val = r.evalType(info, values[0])
			if decl.Tok == token.CONST {
				prevVal = values[0]
				val = newEvalBind(val, int64(index), info)
			}
			if tup, ok := val.(*typeTuple); ok {
				l := tup.all.Len()
				for i, v := range s.Names {
					if v.Name == "" {
						continue
					}
					if i == l {
						break
					}
					val = tup.all.Index(i)
					tt := newDeclaration(v.Name, val)
					tt = newTypeOrigin(tt, s, r.info, doc, comment)
					info.AddType(tt)
				}
				continue loop
			}
		default:
			l := len(values)
			for i, v := range s.Names {
				if v.Name == "" {
					continue
				}
				if i == l {
					break
				}
				val = r.evalType(info, values[i])
				if decl.Tok == token.CONST {
					val = newEvalBind(val, int64(index), info)
				}
				tt := newDeclaration(v.Name, val)
				tt = newTypeOrigin(tt, s, r.info, doc, comment)
				info.AddType(tt)
			}
			continue loop
		}

		for _, v := range s.Names {
			if v.Name == "" {
				continue
			}

			if typ == nil {
				if val != nil {
					tt := newDeclaration(v.Name, val)
					tt = newTypeOrigin(tt, s, r.info, doc, comment)
					info.AddType(tt)
				} else {
					// No action
				}
			} else {
				if val == nil {
					tt := newDeclaration(v.Name, typ)
					tt = newTypeOrigin(tt, s, r.info, doc, comment)
					info.AddType(tt)
				} else {
					tt := newDeclaration(v.Name, typ)
					tt = newTypeOrigin(tt, s, r.info, doc, comment)
					tt = newTypeValueBind(tt, val, r.info)
					info.AddType(tt)
				}
			}
		}
	}
}
