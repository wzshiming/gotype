package gotype

func newTypeTuple(all types) Type {
	switch len(all) {
	case 0:
		return nil
	case 1:
		return all[0]
	default:
		return &typeTuple{
			Type: all[0],
			all:  all,
		}
	}

}

type typeTuple struct {
	Type       // [0]
	all  types // [:]
}

// asTuple returns the tuple t refers to, if any. Tuples are the results of
// calls to functions with several results, as in "a, b := f()".
func asTuple(t Type) (*typeTuple, bool) {
	for {
		switch v := t.(type) {
		case *typeTuple:
			return v, true
		case *typeOrigin:
			t = v.Type
		default:
			return nil, false
		}
	}
}
