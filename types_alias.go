package gotype

func newTypeAlias(name string, typ Type) Type {
	return &typeAlias{
		name: name,
		Type: typ,
	}
}

type typeAlias struct {
	name string
	Type
}

func (t *typeAlias) Name() string {
	return t.name
}

func (t *typeAlias) String() string {
	return t.name
}

// DefinedPkgPath does not follow the aliased type: the alias is defined
// where it is declared, which the typeOrigin wrapping it reports.
func (t *typeAlias) DefinedPkgPath() string {
	return ""
}
