package gotype

import (
	"strings"
)

// Equal reports whether t0 and t1 are identical types.
//
// Deprecated: Use Identical instead.
func Equal(t0 Type, t1 Type) bool {
	return Identical(t0, t1)
}

// Implements reports whether type t implements interface inter.
// It returns false if inter is not an interface.
func Implements(t Type, inter Type) bool {
	if t == nil || inter == nil {
		return false
	}
	if inter.Kind() == Declaration {
		inter = inter.Declaration()
	}

	if inter.Kind() != Interface {
		return false
	}

	if t.Kind() == Declaration {
		t = t.Declaration()
	}
	t = indirect(t)
	if t == nil {
		return false
	}

	lenMet0 := inter.NumField()
	for i := 0; i != lenMet0; i++ {
		m0 := inter.Field(i)
		name := m0.Name()
		m := m0.Declaration()
		switch m.Kind() {
		case Func:
			m1, ok := t.MethodByName(name)
			if !ok {
				return false
			}

			if !Identical(m0, m1) {
				return false
			}
		case Interface:
			if !Implements(t, m0) {
				return false
			}
		}
	}
	return true
}

// Identical reports whether t0 and t1 are identical types.
//
// Named types are identical when they have the same package path and name.
// Other types are compared structurally: struct fields must have the same
// names, tags and types, interface methods the same names and signatures,
// and function parameters the same types (parameter names are ignored).
func Identical(t0, t1 Type) bool {
	c := identicalChecker{cmpTags: true}
	return c.identical(t0, t1)
}

// IdenticalIgnoreTags reports whether t0 and t1 are identical types if tags are ignored.
func IdenticalIgnoreTags(t0, t1 Type) bool {
	c := identicalChecker{cmpTags: false}
	return c.identical(t0, t1)
}

type identicalChecker struct {
	cmpTags bool

	// seen holds the pairs of named types being compared, so that recursive
	// types such as `type List struct{ Next *List }` do not recurse forever.
	seen map[[2]Type]bool
}

func (c *identicalChecker) identical(t0, t1 Type) bool {
	if t0 == t1 {
		return true
	}
	if t0 == nil || t1 == nil {
		return false
	}

	k0 := t0.Kind()
	k1 := t1.Kind()

	// The name of a field or a declaration is not the name of a type,
	// so the shortcut for named types does not apply to them.
	if k0 != Field && k0 != Declaration && k1 != Field && k1 != Declaration {
		name := t0.Name()
		if name != "" && name == t1.Name() && t0.PkgPath() == t1.PkgPath() {
			return true
		}
	}

	if k0 != k1 {
		return false
	}

	if t0.Name() != "" || t1.Name() != "" {
		key := [2]Type{t0, t1}
		if c.seen[key] {
			// Already being compared further up: assume identical,
			// any difference is reported by that comparison.
			return true
		}
		if c.seen == nil {
			c.seen = map[[2]Type]bool{}
		}
		c.seen[key] = true
	}

	switch k0 {
	case Bool,
		Int, Int8, Int16, Int32, Int64,
		Uint, Uint8, Uint16, Uint32, Uint64,
		Uintptr,
		Float32, Float64,
		Complex64, Complex128,
		String, Byte, Rune, Error:
		return true
	case Slice, Ptr:
		return c.identical(t0.Elem(), t1.Elem())
	case Array:
		return t0.Len() == t1.Len() && c.identical(t0.Elem(), t1.Elem())
	case Chan:
		return t0.ChanDir() == t1.ChanDir() && c.identical(t0.Elem(), t1.Elem())
	case Map:
		return c.identical(t0.Key(), t1.Key()) && c.identical(t0.Elem(), t1.Elem())
	case Field:
		if t0.Name() != t1.Name() || t0.IsAnonymous() != t1.IsAnonymous() {
			return false
		}
		if c.cmpTags && t0.Tag() != t1.Tag() {
			return false
		}
		return c.identical(t0.Elem(), t1.Elem())
	case Scope:
		return t0.PkgPath() == t1.PkgPath()
	case Declaration:
		return c.identical(t0.Declaration(), t1.Declaration())
	case Func:
		if t0.IsVariadic() != t1.IsVariadic() {
			return false
		}
		numIn0 := t0.NumIn()
		numIn1 := t1.NumIn()
		if numIn0 != numIn1 {
			return false
		}
		for i := 0; i != numIn0; i++ {
			if !c.identical(t0.In(i), t1.In(i)) {
				return false
			}
		}

		numOut0 := t0.NumOut()
		numOut1 := t1.NumOut()
		if numOut0 != numOut1 {
			return false
		}
		for i := 0; i != numOut0; i++ {
			if !c.identical(t0.Out(i), t1.Out(i)) {
				return false
			}
		}
		return true
	case Interface:
		numMethod0 := t0.NumMethod()
		numMethod1 := t1.NumMethod()
		if numMethod0 != numMethod1 {
			return false
		}
		for i := 0; i != numMethod0; i++ {
			m0, m1 := t0.Method(i), t1.Method(i)
			if m0.Name() != m1.Name() {
				return false
			}
			if !c.identical(m0, m1) {
				return false
			}
		}
		return true
	case Struct:
		numField0 := t0.NumField()
		numField1 := t1.NumField()
		if numField0 != numField1 {
			return false
		}
		for i := 0; i != numField0; i++ {
			if !c.identical(t0.Field(i), t1.Field(i)) {
				return false
			}
		}
		return true
	}
	return false
}

// IsBuiltin reports whether t is one of the predeclared basic types,
// such as int, string or error, rather than a type defined from one.
func IsBuiltin(t Type) bool {
	kind := t.Kind()
	if kind <= predeclaredTypesBeg || kind >= predeclaredTypesEnd {
		return false
	}
	return t.Name() == strings.ToLower(kind.String())
}
