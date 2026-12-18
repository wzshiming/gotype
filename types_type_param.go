package gotype

func newTypeParam(name string, constraint Type) *typeTypeParam {
	return &typeTypeParam{
		name:       name,
		constraint: constraint,
	}
}

type typeTypeParam struct {
	typeBase
	name       string
	constraint Type
	// resolve looks up a constraint that is not known while parsing,
	// such as that of a type parameter declared by a method receiver,
	// which is implied by the receiver base type declaration.
	resolve func() Type
}

func (t *typeTypeParam) Name() string {
	return t.name
}

func (t *typeTypeParam) String() string {
	if c := t.Constraint(); c != nil {
		return t.name + " " + c.String()
	}
	return t.name
}

func (t *typeTypeParam) Kind() Kind {
	return TypeParam
}

func (t *typeTypeParam) Constraint() Type {
	if t.constraint == nil && t.resolve != nil {
		t.constraint = t.resolve()
	}
	return t.constraint
}
