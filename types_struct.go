package gotype

import (
	"bytes"
)

type typeStruct struct {
	typeBase
	fields types // fields
}

func (t *typeStruct) String() string {
	buf := bytes.NewBuffer(nil)
	buf.WriteString("struct{")
	for i, v := range t.fields {
		if i != 0 {
			buf.WriteString("; ")
		}
		buf.WriteString(v.String())
	}
	buf.WriteByte('}')
	return buf.String()
}

func (t *typeStruct) Kind() Kind {
	return Struct
}

func (t *typeStruct) NumField() int {
	return t.fields.Len()
}

func (t *typeStruct) Field(i int) Type {
	return t.fields.Index(i)
}

// FieldByName returns the field with the given name, looking first at the
// fields declared by the struct and then at the fields promoted from embedded
// structs. A field at a shallower depth wins over a deeper one.
func (t *typeStruct) FieldByName(name string) (Type, bool) {
	if f, ok := directField(t, name); ok {
		return f, true
	}
	return lookupEmbedded(t, func(embedded Type) (Type, bool) {
		if embedded.Kind() != Struct {
			return nil, false
		}
		return directField(embedded, name)
	})
}

// MethodByName returns the method with the given name promoted from the
// embedded fields of the struct. A method at a shallower depth wins over a
// deeper one.
func (t *typeStruct) MethodByName(name string) (Type, bool) {
	return lookupEmbedded(t, func(embedded Type) (Type, bool) {
		if embedded.Kind() == Interface {
			return embedded.MethodByName(name)
		}
		return directMethod(embedded, name)
	})
}

// directField returns the field of struct t with the given name, ignoring
// fields promoted from embedded structs.
func directField(t Type, name string) (Type, bool) {
	n := t.NumField()
	for i := 0; i != n; i++ {
		f := t.Field(i)
		if f != nil && f.Name() == name {
			return f, true
		}
	}
	return nil, false
}

// directMethod returns the method declared on t with the given name,
// ignoring methods promoted from embedded fields.
func directMethod(t Type, name string) (Type, bool) {
	n := t.NumMethod()
	for i := 0; i != n; i++ {
		m := t.Method(i)
		if m != nil && m.Name() == name {
			return m, true
		}
	}
	return nil, false
}

// embeddedTypes returns the types embedded in struct t, with pointers followed.
func embeddedTypes(t Type) []Type {
	var out []Type
	n := t.NumField()
	for i := 0; i != n; i++ {
		f := t.Field(i)
		if f == nil || !f.IsAnonymous() {
			continue
		}
		if e := indirect(f.Elem()); e != nil {
			out = append(out, e)
		}
	}
	return out
}

// lookupEmbedded walks the types embedded in struct t breadth first, calling
// find for each of them until it reports a match. Each embedded type is
// visited once, so recursive embeddings such as `type T struct{ *T }` end.
func lookupEmbedded(t Type, find func(embedded Type) (Type, bool)) (Type, bool) {
	visited := map[Type]bool{}
	level := embeddedTypes(t)
	for len(level) != 0 {
		var next []Type
		for _, e := range level {
			if visited[e] {
				continue
			}
			visited[e] = true
			if r, ok := find(e); ok {
				return r, true
			}
			if e.Kind() == Struct {
				next = append(next, embeddedTypes(e)...)
			}
		}
		level = next
	}
	return nil, false
}
