package gotype

import (
	"testing"
)

func TestGenericMethodBeforeType(t *testing.T) {
	// Methods may be declared before their receiver base type,
	// e.g. in another file of the package.
	const src = `package a

func (p Pair[A, B]) Map[C any](f func(B) C) Pair[A, C] {
	return Pair[A, C]{Key: p.Key, Value: f(p.Value)}
}

type Pair[K comparable, V any] struct {
	Key   K
	Value V
}
`
	scope := Parse(t, src)

	pair, ok := scope.ChildByName("Pair")
	if !ok {
		t.Fatal("Pair not found")
	}
	if n := pair.NumMethod(); n != 1 {
		t.Fatalf("NumMethod() = %d, want 1", n)
	}

	m, ok := pair.MethodByName("Map")
	if !ok {
		t.Fatal("Map not found")
	}
	fn := m.Declaration()
	if got, want := fn.String(), "func[C any](f) (_)"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}

	// B is declared by the receiver and constrained as V in Pair.
	b := fn.In(0).Declaration().In(0).Declaration()
	if b.Name() != "B" || b.Kind() != TypeParam {
		t.Fatalf("got %s %s, want type parameter B", b.Name(), b.Kind())
	}
	if got := b.Constraint().Name(); got != "any" {
		t.Errorf("Constraint() = %q, want %q", got, "any")
	}

	c := fn.In(0).Declaration().Out(0).Declaration()
	if c.Name() != "C" || c.Kind() != TypeParam {
		t.Fatalf("got %s %s, want type parameter C", c.Name(), c.Kind())
	}
}
