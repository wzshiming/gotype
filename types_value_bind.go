package gotype

func newTypeValueBind(typ, val Type, info *info) Type {
	switch typ.Kind() {
	case Struct:
		if v, ok := val.(*typeValuePairs); ok {
			fl := typ.NumField()
			fields := make(types, 0, fl)
			for i := 0; i != fl; i++ {
				f := typ.Field(i)
				name := f.Name()
				b := f
				if val, ok := v.li.Search(name); ok {
					b = newTypeValueBind(f, val, info)
				}
				fields = append(fields, b)
			}
			return &typeStructValue{
				Type:   typ,
				fields: fields,
			}
		}
	case Declaration:
		name := typ.Name()
		t := newTypeValueBind(typ.Declaration(), val, info)
		ori := typ.Origin()
		if ori == nil {
			return newDeclaration(name, t)
		}
		doc, comment := typ.Doc(), typ.Comment()
		t = newTypeOrigin(t, ori, info, doc, comment)
		return newTypeOrigin(newDeclaration(name, t), ori, info, doc, comment)
	}

	return newValueBind(typ, val.Value)
}

func newValueBind(typ Type, valfunc func() string) *typeValueBind {
	if tv, ok := typ.(*typeValueBind); ok {
		return newValueBind(tv.Type, tv.Value)
	}
	return &typeValueBind{
		Type:    typ,
		valfunc: valfunc,
	}
}

func newEvalBind(val Type, index int64, info *infoFile) Type {
	ori := val.Origin()
	val = newValueBind(val, func() string {
		v, err := constantEval(ori, int64(index), info)
		if err != nil {
			return ""
		}
		return v.ExactString()
	})
	return val
}

type typeValueBind struct {
	Type
	valfunc func() string
	val     string

	// evaluating is set while the value is computed, so that constants
	// defined in terms of each other, which is invalid, have no value
	// instead of recursing forever.
	evaluating bool
}

func (t *typeValueBind) Value() string {
	if t.val == "" && !t.evaluating {
		t.evaluating = true
		t.val = t.valfunc()
		t.evaluating = false
	}
	return t.val
}

// typeStructValue is the type of a composite literal of a struct type,
// such as Point{X: 1}, with the values of the literal bound to the fields.
type typeStructValue struct {
	Type
	fields types
}

func (t *typeStructValue) NumField() int {
	return t.fields.Len()
}

func (t *typeStructValue) Field(i int) Type {
	return t.fields.Index(i)
}

func (t *typeStructValue) FieldByName(name string) (Type, bool) {
	if f, ok := directField(t, name); ok {
		return f, true
	}
	return t.Type.FieldByName(name)
}
