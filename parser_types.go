package gotype

import (
	"go/ast"
	"go/token"
	"reflect"
	"strconv"
	"strings"
)

func (r *parser) EvalType(expr ast.Expr) (ret Type) {
	return r.evalType(r.info.File(""), expr)
}

func (r *parser) evalType(info *infoFile, expr ast.Expr) (ret Type) {
	defer func() {
		if ret != nil {
			ret = newTypeOrigin(ret, expr, r.info, nil, nil)
		}
	}()
	switch t := expr.(type) {
	case *ast.BadExpr:
		return nil
	case *ast.Ident:
		if k := predeclaredTypes[t.Name]; k != 0 {
			s := newTypeBuiltin(k, "")
			return s
		}
		if t.Name == "true" || t.Name == "false" {
			return newTypeBuiltin(Bool, t.Name)
		}
		s := newTypeNamed(t.Name, nil, info)
		return s
	case *ast.BasicLit:
		if k := tokenTypes[t.Kind]; k != 0 {
			s := newTypeBuiltin(k, t.Value)
			return s
		}
		return nil
	case *ast.FuncLit:
		return r.evalType(info, t.Type)
	case *ast.CompositeLit:
		typ := r.evalType(info, t.Type)
		if typ == nil {
			return nil
		}

		if typ.Kind() != Struct {
			return typ
		}

		pairs := &typeValuePairs{}
		for _, v := range t.Elts {
			d := r.evalType(info, v)
			pairs.li.Add(d)
		}
		return newTypeValueBind(typ, pairs, r.info)
	case *ast.ParenExpr:
		return r.evalType(info, t.X)
	case *ast.SelectorExpr:
		s := r.evalType(info, t.X)
		name := t.Sel.Name
		return newSelector(s, name)
	case *ast.IndexExpr:
		typ := r.evalType(info, t.X)
		if typ == nil {
			return nil
		}

		// A generic type being instantiated, such as List[int], is returned
		// as is. Otherwise x[i] is an element of x.
		if typ.NumTypeParam() > 0 {
			return typ
		}
		switch x := underlyingDeclaration(typ); x.Kind() {
		case Array, Map, Slice:
			return x.Elem()
		case String:
			return newTypeBuiltin(Byte, "")
		case Ptr: // Pointer to array
			if elem := underlyingDeclaration(x.Elem()); elem != nil && elem.Kind() == Array {
				return elem.Elem()
			}
		}
		return typ
	case *ast.IndexListExpr:
		// Generic type instantiation with multiple type arguments
		// e.g., Pair[string, int]
		typ := r.evalType(info, t.X)
		if typ == nil {
			return nil
		}
		return typ
	case *ast.SliceExpr:
		typ := r.evalType(info, t.X)
		if typ == nil {
			return nil
		}

		// Slicing an array, or a pointer to an array, gives a slice.
		x := underlyingDeclaration(typ)
		if x.Kind() == Ptr {
			if elem := underlyingDeclaration(x.Elem()); elem != nil && elem.Kind() == Array {
				x = elem
			}
		}
		if x.Kind() == Array {
			return newTypeSlice(x.Elem())
		}
		return x
	case *ast.TypeAssertExpr:
		return r.evalType(info, t.Type)
	case *ast.CallExpr:
		switch b := t.Fun.(type) {
		case *ast.Ident:
			if bf, ok := builtinFunc[b.Name]; ok {
				switch bf {
				case builtinfuncInt:
					return newTypeBuiltin(Int, "")
				case builtinfuncPtrItem:
					if len(t.Args) == 0 {
						return nil
					}
					return newTypePtr(r.evalType(info, t.Args[0]))
				case builtinfuncItem:
					if len(t.Args) == 0 {
						return nil
					}
					return underlyingDeclaration(r.evalType(info, t.Args[0]))
				case builtinfuncInterface:
					return newTypeBuiltin(Interface, "")
				case builtinfuncVoid:
					return newTypeBuiltin(Invalid, "")
				}
			}
		}

		b := r.evalType(info, t.Fun)
		if b == nil {
			return nil
		}
		b = underlyingDeclaration(b)
		if b.Kind() == Func {
			l := b.NumOut()
			ts := make(types, 0, l)
			for i := 0; i != l; i++ {
				ts = append(ts, b.Out(i))
			}
			return newTypeTuple(ts)
		}
		return b
	case *ast.StarExpr:
		return newTypePtr(r.evalType(info, t.X))
	case *ast.UnaryExpr:
		switch t.Op {
		case token.AND: // &x
			return newTypePtr(underlyingDeclaration(r.evalType(info, t.X)))
		case token.ARROW: // <-ch
			x := underlyingDeclaration(r.evalType(info, t.X))
			if x != nil && x.Kind() == Chan {
				return x.Elem()
			}
			return x
		case token.NOT: // !x
			return newTypeBuiltin(Bool, "")
		}
		return underlyingDeclaration(r.evalType(info, t.X))
	case *ast.BinaryExpr:
		switch t.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ,
			token.LAND, token.LOR:
			return newTypeBuiltin(Bool, "")
		}
		return underlyingDeclaration(r.evalType(info, t.X))
	case *ast.KeyValueExpr:
		k := r.evalType(info, t.Key)
		v := r.evalType(info, t.Value)
		return newTypeValuePair(k, v)
	case *ast.ArrayType:
		if t.Len == nil {
			return newTypeSlice(r.evalType(info, t.Elt))
		}

		if ell, ok := t.Len.(*ast.Ellipsis); ok && ell.Ellipsis != 0 {
			return newTypeArray(r.evalType(info, t.Elt), 0)
		}

		length := newEvalBind(r.evalType(info, t.Len), 0, info)
		i, _ := strconv.ParseInt(length.Value(), 0, 0)
		return newTypeArray(r.evalType(info, t.Elt), int(i))
	case *ast.StructType:
		s := &typeStruct{}

		if t.Fields == nil {
			return s
		}
		for _, v := range t.Fields.List {
			ty := r.evalType(info, v.Type)
			var tag reflect.StructTag
			if v.Tag != nil {
				tv := v.Tag.Value
				tv = strings.Trim(tv, "`")
				tag = reflect.StructTag(tv)
			}

			if ty == nil {
				continue
			}

			if v.Names == nil {
				// An embedded field is named after its type, without any pointer
				// or package qualifier, e.g. "Inner" for both *Inner and pkg.Inner.
				name, _ := typeName(v.Type)
				if name == "" {
					name = ty.Name()
				}
				t := &typeStructField{
					name:      name,
					elem:      ty,
					tag:       tag,
					anonymous: true,
				}
				tt := newTypeOrigin(t, v, r.info, v.Doc, v.Comment)
				s.fields = append(s.fields, tt)
				continue
			}
			for _, name := range v.Names {
				n := name.Name
				if n == "" {
					n = "_"
				}
				t := &typeStructField{
					name: n,
					elem: ty,
					tag:  tag,
				}
				tt := newTypeOrigin(t, v, r.info, v.Doc, v.Comment)
				s.fields = append(s.fields, tt)
			}
		}
		return s
	case *ast.FuncType:
		s := &typeFunc{}

		// Handle type parameters for generic functions
		if t.TypeParams != nil && t.TypeParams.NumFields() > 0 {
			typeParams := make([]Type, 0, t.TypeParams.NumFields())
			for _, field := range t.TypeParams.List {
				constraint := r.evalType(info, field.Type)
				for _, name := range field.Names {
					param := newTypeParam(name.Name, constraint)
					typeParams = append(typeParams, param)
				}
			}
			s.typeParams = typeParams
		}

		if t.Params != nil {
			list := t.Params.List
			for pk, v := range list {
				if _, ok := v.Type.(*ast.Ellipsis); ok {
					s.variadic = true
				}
				ty := r.evalType(info, v.Type)
				if ty == nil {
					continue
				}

				if v.Names == nil {
					t := newDeclaration("_", ty)
					s.params = append(s.params, t)
					continue
				}
				for nk, name := range v.Names {
					tv := newDeclaration(name.Name, ty)
					tt := newTypeOrigin(tv, v, r.info, v.Doc, v.Comment)

					// Parameter comment, Because the default criteria are not handled.
					if r.isCommentLocator {
						var beg, end token.Pos
						if nk != len(v.Names)-1 {
							beg = name.End()
						} else {
							beg = v.Type.End()
						}

						if nk != len(v.Names)-1 {
							end = v.Names[nk+1].Pos()
						} else if pk != len(list)-1 {
							end = list[pk+1].Pos()
						} else {
							end = t.Params.End()
						}
						tt = newTypeCommentLocatorComment(tt, beg, end, r.comments)
					}

					s.params = append(s.params, tt)
				}
			}
		}
		if t.Results != nil {
			list := t.Results.List
			for pk, v := range list {
				ty := r.evalType(info, v.Type)
				if ty == nil {
					continue
				}

				if v.Names == nil {
					t := newDeclaration("_", ty)
					s.results = append(s.results, t)
					continue
				}
				for nk, name := range v.Names {
					tv := newDeclaration(name.Name, ty)
					tt := newTypeOrigin(tv, v, r.info, v.Doc, v.Comment)

					// Parameter comment, Because the default criteria are not handled.
					if r.isCommentLocator {
						var beg, end token.Pos
						if nk != len(v.Names)-1 {
							beg = name.End()
						} else {
							beg = v.Type.End()
						}
						if nk != len(v.Names)-1 {
							end = v.Names[nk+1].Pos()
						} else if pk != len(list)-1 {
							end = list[pk+1].Pos()
						} else {
							end = t.Results.End()
						}
						tt = newTypeCommentLocatorComment(tt, beg, end, r.comments)
					}

					s.results = append(s.results, tt)
				}
			}
		}

		return s
	case *ast.InterfaceType:
		s := &typeInterface{}
		if t.Methods == nil {
			return s
		}

		for _, v := range t.Methods.List {
			ty := r.evalType(info, v.Type)
			if ty == nil {
				continue
			}

			if v.Names == nil {
				t := newDeclaration(ty.Name(), ty)
				tt := newTypeOrigin(t, v, r.info, v.Doc, v.Comment)
				s.all.Add(tt)
				s.embedded.Add(tt)
			} else {
				for _, name := range v.Names {
					t := newDeclaration(name.Name, ty)
					tt := newTypeOrigin(t, v, r.info, v.Doc, v.Comment)
					s.all.Add(tt)
					s.method.Add(tt)
				}
			}
		}
		return s
	case *ast.MapType:
		k := r.evalType(info, t.Key)
		v := r.evalType(info, t.Value)
		s := newTypeMap(k, v)
		return s
	case *ast.ChanType:
		v := r.evalType(info, t.Value)
		s := newTypeChan(v, ChanDir(t.Dir))
		return s
	case *ast.Ellipsis:
		v := r.evalType(info, t.Elt)
		s := newTypeSlice(v)
		return s
	default:
	}
	return nil
}
