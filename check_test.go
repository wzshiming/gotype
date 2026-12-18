package gotype

import (
	"testing"
)

func TestImplements(t *testing.T) {

	const src = `
	package a
	
	import "time"
	var now = time.Now()
	`
	scope := parseSource(t, src)

	typ, ok := scope.ChildByName("now")
	if !ok {
		t.Fail()
	}

	scopeTime := importPath(t, "time")
	val, ok := scopeTime.ChildByName("Time")
	if !ok {
		t.Fail()
		return
	}

	if !Identical(typ.Declaration().Declaration(), val) {
		t.Fail()
	}

	scopeEncodin := importPath(t, "encoding")
	inter, ok := scopeEncodin.ChildByName("TextMarshaler")
	if !ok {
		t.Fail()
		return
	}

	if !Implements(val, inter) {
		t.Fail()
	}
}

func TestIdentical(t *testing.T) {
	var src = `package a
import time "time"

type A struct {
	String string
	Int int
	Array [8]byte
	Channel chan int
	Interface interface{}
	Map map[string]string
	Time time.Time
}
type B struct {
	String string
	Int int
	Array [8]byte
	Channel chan int
	Interface interface{}
	Map map[string]string
	Time time.Time
}
`

	scopeSrc := parseSource(t, src)
	a, _ := scopeSrc.ChildByName("A")
	b, _ := scopeSrc.ChildByName("B")
	if !Identical(a, b) {
		t.Fail()
		return
	}
}

func TestEqual(t *testing.T) {
	scopeTime := importPath(t, "time")

	val, ok := scopeTime.ChildByName("Time")
	if !ok {
		t.Fail()
		return
	}

	now, ok := scopeTime.ChildByName("Now")
	if !ok {
		t.Fail()
		return
	}

	if !Equal(val, now.Declaration().Out(0).Declaration()) {
		t.Fail()
	}
}

const identicalSrc = `package a

import "fmt"

type S1 struct { A int }
type S2 struct { A int }
type S3 struct { A string }
type S4 struct { B int }
type S5 struct { A int ` + "`json:\"a\"`" + ` }
type S6 struct { A, B int }
type E1 struct { S1 }
type E2 struct { S S1 }

type F1 func(a int, b string) error
type F2 func(x int, y string) error
type F3 func(a int) error
type F4 func(a int, b ...string) error
type F5 func(a int, b []string) error

type I1 interface { M() int }
type I2 interface { M() int }
type I3 interface { N() int }
type I4 interface { M() string }

type L1 struct { Next *L1 }
type L2 struct { Next *L2 }
type L3 struct { Next *L3; Value int }

var (
	sl  []int
	sl2 []int
	sl3 []string
	mp  map[string]int
	mp2 map[string]int
	mp3 map[int]int
	ar  [3]int
	ar2 [4]int
	ch  chan int
	ch2 <-chan int
	pt  *int
	pt2 *string
	st  fmt.Stringer
)
`

func TestIdenticalTable(t *testing.T) {
	scope := parseSource(t, identicalSrc)
	get := func(name string) Type {
		v := child(t, scope, name)
		if v.Kind() == Declaration {
			v = v.Declaration()
		}
		return v
	}

	tests := []struct {
		a, b       string
		identical  bool
		ignoreTags bool
	}{
		{"S1", "S1", true, true},
		{"S1", "S2", true, true},
		{"S1", "S3", false, false}, // field types differ
		{"S1", "S4", false, false}, // field names differ
		{"S1", "S5", false, true},  // tags differ
		{"S1", "S6", false, false}, // number of fields differ
		{"E1", "E2", false, false}, // embedded or not
		{"F1", "F2", true, true},   // parameter names do not matter
		{"F1", "F3", false, false},
		{"F4", "F5", false, false}, // variadic or not
		{"I1", "I2", true, true},
		{"I1", "I3", false, false}, // method names differ
		{"I1", "I4", false, false}, // method signatures differ
		{"L1", "L2", true, true},   // recursive types
		{"L1", "L3", false, false},
		{"sl", "sl2", true, true},
		{"sl", "sl3", false, false},
		{"sl", "mp", false, false}, // unnamed types of different kinds
		{"mp", "mp2", true, true},
		{"mp", "mp3", false, false},
		{"ar", "ar2", false, false},
		{"ch", "ch2", false, false},
		{"pt", "pt2", false, false},
		{"S1", "sl", false, false},
	}
	for _, tt := range tests {
		a, b := get(tt.a), get(tt.b)
		if got := Identical(a, b); got != tt.identical {
			t.Errorf("Identical(%s, %s) = %v, want %v", tt.a, tt.b, got, tt.identical)
		}
		if got := Identical(b, a); got != tt.identical {
			t.Errorf("Identical(%s, %s) = %v, want %v", tt.b, tt.a, got, tt.identical)
		}
		if got := IdenticalIgnoreTags(a, b); got != tt.ignoreTags {
			t.Errorf("IdenticalIgnoreTags(%s, %s) = %v, want %v", tt.a, tt.b, got, tt.ignoreTags)
		}
	}

	if !Identical(nil, nil) {
		t.Error("Identical(nil, nil) = false, want true")
	}
	if Identical(get("S1"), nil) || Identical(nil, get("S1")) {
		t.Error("Identical with a single nil type = true, want false")
	}
}

func TestIdenticalAcrossPackages(t *testing.T) {
	const src = `package a
type List struct { Next *List; Value int }
`
	imp := newTestImporter(t)
	a, err := imp.ImportSource("example.com/a", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	b, err := imp.ImportSource("example.com/b", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	la := child(t, a, "List")
	lb := child(t, b, "List")
	if la.PkgPath() == lb.PkgPath() {
		t.Fatalf("expected different package paths, got %q", la.PkgPath())
	}
	// Recursive types from different packages are compared structurally
	// and must not recurse forever.
	if !Identical(la, lb) {
		t.Error("Identical(a.List, b.List) = false, want true")
	}
}

func TestImplementsTable(t *testing.T) {
	const src = `package a

import "fmt"

type I interface { M() int }
type IEmbed interface { I; N() }
type Empty interface {}

type Good struct{}
func (Good) M() int { return 0 }

type PtrGood struct{}
func (*PtrGood) M() int { return 0 }

type WrongSig struct{}
func (WrongSig) M() string { return "" }

type Missing struct{}

type Both struct{}
func (Both) M() int { return 0 }
func (Both) N() {}

type Promoted struct { Good }
type PromotedPtr struct { *Good }

type Str struct{}
func (Str) String() string { return "" }

var ptr *Good
`
	scope := parseSource(t, src)
	stringer := child(t, importPath(t, "fmt"), "Stringer")

	tests := []struct {
		typ, inter string
		want       bool
	}{
		{"Good", "I", true},
		{"PtrGood", "I", true},
		{"WrongSig", "I", false},
		{"Missing", "I", false},
		{"Good", "IEmbed", false},
		{"Both", "IEmbed", true},
		{"Promoted", "I", true},
		{"PromotedPtr", "I", true},
		{"ptr", "I", true},
		{"Missing", "Empty", true},
		{"Good", "Good", false}, // not an interface
	}
	for _, tt := range tests {
		got := Implements(child(t, scope, tt.typ), child(t, scope, tt.inter))
		if got != tt.want {
			t.Errorf("Implements(%s, %s) = %v, want %v", tt.typ, tt.inter, got, tt.want)
		}
	}

	if !Implements(child(t, scope, "Str"), stringer) {
		t.Error("Implements(Str, fmt.Stringer) = false, want true")
	}
	if Implements(child(t, scope, "Good"), stringer) {
		t.Error("Implements(Good, fmt.Stringer) = true, want false")
	}
	if Implements(nil, stringer) || Implements(child(t, scope, "Good"), nil) {
		t.Error("Implements with a nil type = true, want false")
	}
}

func TestIsBuiltin(t *testing.T) {
	const src = `package a
type MyInt int
type MyString string
type MyStruct struct{}
var (
	i   int
	s   string
	b   byte
	r   rune
	e   error
	f   float64
	sl  []int
	mi  MyInt
)
`
	scope := parseSource(t, src)
	tests := []struct {
		name string
		want bool
	}{
		{"i", true},
		{"s", true},
		{"b", true},
		{"r", true},
		{"e", true},
		{"f", true},
		{"sl", false},
		{"mi", false},
		{"MyInt", false},
		{"MyString", false},
		{"MyStruct", false},
	}
	for _, tt := range tests {
		v := child(t, scope, tt.name)
		if v.Kind() == Declaration {
			v = v.Declaration()
		}
		if got := IsBuiltin(v); got != tt.want {
			t.Errorf("IsBuiltin(%s) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
