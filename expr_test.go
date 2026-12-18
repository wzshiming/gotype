package gotype

import (
	"strings"
	"testing"
)

// Tests of the types given to the values of variables, i.e. of expressions.

// declType returns the type of the variable or constant name, following the
// declarations it refers to, e.g. the int of "var a = b" with "var b int".
func declType(t *testing.T, scope Type, name string) Type {
	t.Helper()
	v := child(t, scope, name)
	if v.Kind() != Declaration {
		t.Fatalf("%s is a %v, not a declaration", name, v.Kind())
	}
	return underlyingDeclaration(v)
}

func TestExprOperators(t *testing.T) {
	const src = `package a

var (
	n  int
	s  string
	ok bool
	ch chan string
	ro <-chan []int
)

var (
	eq     = n == 1
	lt     = n < 1
	and    = ok && ok
	or     = ok || n > 0
	not    = !ok
	neg    = -n
	xor    = ^n
	add    = n + 1
	shift  = n << 2
	concat = s + "!"
	addr   = &n
	recv   = <-ch
	recvRo = <-ro
	paren  = (n)
	lit    = 1 + n
)
`
	scope := parseSource(t, src)
	tests := []struct {
		name, want string
	}{
		{"eq", "bool"},
		{"lt", "bool"},
		{"and", "bool"},
		{"or", "bool"},
		{"not", "bool"},
		{"neg", "int"},
		{"xor", "int"},
		{"add", "int"},
		{"shift", "int"},
		{"concat", "string"},
		{"addr", "*int"},
		{"recv", "string"},
		{"recvRo", "[]int"},
		{"paren", "int"},
		{"lit", "int"},
	}
	for _, tt := range tests {
		if got := declType(t, scope, tt.name).String(); got != tt.want {
			t.Errorf("type of %s = %s, want %s", tt.name, got, tt.want)
		}
	}
}

func TestExprCalls(t *testing.T) {
	const src = `package a

import (
	"strconv"
	"time"
)

type Named int

type Point struct{ X, Y int }

func (p Point) Dist() int { return 0 }

func Pair() (first int, second string) { return 0, "" }

var (
	sl  []int
	m   map[string]bool
	pt  Point
	fn  func() error
)

var (
	conv      = Named(1)
	convParen = (Named)(2)
	appended  = append(sl, 1)
	made      = make(map[string]int)
	newed     = new(Point)
	length    = len(sl)
	capacity  = cap(sl)
	copied    = copy(sl, sl)
	recovered = recover()
	method    = pt.Dist()
	funcVar   = fn()
	single    = strconv.Itoa(1)

	first, second = Pair()
	when, err     = time.Parse("", "")
	onlyFirst     = Pair()
)
`
	scope := parseSource(t, src)
	tests := []struct {
		name, want string
	}{
		{"conv", "Named"},
		{"convParen", "Named"},
		{"appended", "[]int"},
		{"made", "map[string]int"},
		{"newed", "*Point"},
		{"length", "int"},
		{"capacity", "int"},
		{"copied", "int"},
		{"recovered", "interface"},
		{"method", "int"},
		{"funcVar", "error"},
		{"single", "string"},
		// Each variable gets its result of a call with several results.
		{"first", "int"},
		{"second", "string"},
		{"when", "Time"},
		{"err", "error"},
		{"onlyFirst", "int"},
	}
	for _, tt := range tests {
		if got := declType(t, scope, tt.name).String(); got != tt.want {
			t.Errorf("type of %s = %s, want %s", tt.name, got, tt.want)
		}
	}

	// The value of a call is the result parameter of the function,
	// so that its name is known.
	for name, want := range map[string]string{"first": "first", "second": "second", "when": "_"} {
		if got := child(t, scope, name).Declaration().Name(); got != want {
			t.Errorf("%s refers to the result %q, want %q", name, got, want)
		}
	}
}

func TestExprSelector(t *testing.T) {
	const src = `package a

import "time"

type Inner struct{ Deep int }

type Point struct {
	X, Y int
	Inner
}

func (p Point) Dist() int { return 0 }

var (
	pt Point
	pp *Point
)

var (
	field    = pt.X
	viaPtr   = pp.Y
	promoted = pt.Deep
	method   = pt.Dist
	expr     = Point.Dist
	imported = time.Now
	constant = time.Second
	missing  = pt.Missing
)
`
	scope := parseSource(t, src)

	// Selecting a field gives the field, whose Elem is its type.
	for _, name := range []string{"field", "viaPtr", "promoted"} {
		f := child(t, scope, name).Declaration()
		if f.Kind() != Field || f.Elem().Kind() != Int {
			t.Errorf("%s = %v (%v), want an int field", name, f, f.Kind())
		}
	}

	// Selecting a method gives the method.
	for _, name := range []string{"method", "expr"} {
		m := child(t, scope, name).Declaration()
		if m.Kind() != Declaration || m.Name() != "Dist" || m.Declaration().Kind() != Func {
			t.Errorf("%s = %v (%v), want the method Dist", name, m, m.Kind())
		}
	}

	// Selecting from a package gives its declaration, with its documentation.
	now := child(t, scope, "imported").Declaration()
	if now.Name() != "Now" || now.PkgPath() != "time" || now.String() != "time.Now" {
		t.Errorf("imported = %v: Name=%q PkgPath=%q", now, now.Name(), now.PkgPath())
	}
	if !strings.HasPrefix(now.Doc().Text(), "Now returns the current local time.") {
		t.Errorf("imported doc = %q", now.Doc().Text())
	}
	if now.Origin() == nil {
		t.Error("imported has no origin")
	}
	second := child(t, scope, "constant").Declaration()
	if second.Value() != "1000000000" {
		t.Errorf("time.Second value = %q, want 1000000000", second.Value())
	}

	// Selecting something missing gives an invalid type, not a panic.
	missing := child(t, scope, "missing").Declaration()
	if missing.Kind() != Invalid || missing.Name() != "Missing" || missing.Doc() != nil {
		t.Errorf("missing = %v (%v)", missing, missing.Kind())
	}
}

func TestExprCompositeLiteral(t *testing.T) {
	const src = `package a

type Inner struct{ Z int }

type Point struct {
	X, Y int
	Name string
	Inner
}

func (p Point) Dist() int { return 0 }

var (
	keyed      = Point{X: 1, Name: "p"}
	pointer    = &Point{Y: 2}
	positional = Point{1, 2, "", Inner{}}
	anonymous  = struct{ A, B int }{A: 3}
	slice      = []Point{{X: 1}}
	mapLit     = map[string]int{"a": 1}
	array      = [...]int{1, 2, 3}
)
`
	scope := parseSource(t, src)

	// The literal keeps its type, with the values bound to the fields.
	keyed := declType(t, scope, "keyed")
	if keyed.Name() != "Point" || keyed.String() != "Point" || keyed.Kind() != Struct {
		t.Errorf("keyed = %v (%v), want Point", keyed, keyed.Kind())
	}
	if _, ok := keyed.MethodByName("Dist"); !ok {
		t.Error("keyed has lost the methods of Point")
	}
	if keyed.NumField() != 4 {
		t.Fatalf("keyed has %d fields, want 4", keyed.NumField())
	}
	values := map[string]string{"X": "1", "Y": "", "Name": `"p"`, "Inner": ""}
	for i := 0; i != keyed.NumField(); i++ {
		f := keyed.Field(i)
		if got := f.Value(); got != values[f.Name()] {
			t.Errorf("keyed.%s = %q, want %q", f.Name(), got, values[f.Name()])
		}
	}
	if x, ok := keyed.FieldByName("X"); !ok || x.Value() != "1" {
		t.Errorf("keyed.FieldByName(X) = %v, %v", x, ok)
	}
	if _, ok := keyed.FieldByName("Z"); !ok {
		t.Error("keyed has lost the promoted field Z")
	}

	pointer := declType(t, scope, "pointer")
	if pointer.Kind() != Ptr || pointer.Elem().Name() != "Point" {
		t.Errorf("pointer = %v, want *Point", pointer)
	}
	if y, ok := pointer.Elem().FieldByName("Y"); !ok || y.Value() != "2" {
		t.Errorf("pointer.Y = %v, %v, want 2", y, ok)
	}

	// Positional values are not bound to fields.
	positional := declType(t, scope, "positional")
	if positional.Name() != "Point" || positional.Field(0).Value() != "" {
		t.Errorf("positional = %v, X = %q", positional, positional.Field(0).Value())
	}

	anonymous := declType(t, scope, "anonymous")
	if anonymous.String() != "struct{A int; B int}" || anonymous.Field(0).Value() != "3" {
		t.Errorf("anonymous = %v, A = %q", anonymous, anonymous.Field(0).Value())
	}

	for name, want := range map[string]string{
		"slice":  "[]Point",
		"mapLit": "map[string]int",
		"array":  "[0]int",
	} {
		if got := declType(t, scope, name).String(); got != want {
			t.Errorf("type of %s = %s, want %s", name, got, want)
		}
	}
}

func TestExprVariableValues(t *testing.T) {
	const src = `package a

var (
	str      = "text"
	raw      = ` + "`raw`" + `
	hex      = 0x10
	float    = 1.5
	char     = 'c'
	typed    int = 5
	noValue  int
	computed = len("abc")
)
`
	scope := parseSource(t, src)
	// Variables are not evaluated: they keep the literal as written.
	tests := []struct {
		name, value string
		kind        Kind
	}{
		{"str", `"text"`, String},
		{"raw", "`raw`", String},
		{"hex", "0x10", Int},
		{"float", "1.5", Float64},
		{"char", "'c'", Int32},
		{"typed", "5", Int},
		{"noValue", "", Int},
		{"computed", "", Int},
	}
	for _, tt := range tests {
		v := child(t, scope, tt.name)
		if got := v.Value(); got != tt.value {
			t.Errorf("%s.Value() = %q, want %q", tt.name, got, tt.value)
		}
		if got := v.Declaration().Kind(); got != tt.kind {
			t.Errorf("%s kind = %v, want %v", tt.name, got, tt.kind)
		}
	}
}

func TestExprForwardReference(t *testing.T) {
	const src = `package a

type A struct {
	B     B
	Later *Later
}

var v = later

type B int

type Later struct{ X string }

var later = Later{}
`
	scope := parseSource(t, src)
	a := child(t, scope, "A")
	if got := a.Field(0).Elem().Kind(); got != Int {
		t.Errorf("A.B kind = %v, want Int", got)
	}
	if got := a.Field(1).Elem().Elem().NumField(); got != 1 {
		t.Errorf("A.Later has %d fields, want 1", got)
	}
	if got := declType(t, scope, "v").Name(); got != "Later" {
		t.Errorf("type of v = %q, want Later", got)
	}
}
