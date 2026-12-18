package gotype

import (
	"strings"
	"testing"
)

func TestFuncParameterComment(t *testing.T) {
	var testdata = []string{
		`package a
func Func (A string /* A */,
B int, // B
) (
	C int, // C
) {}
`,
	}
	for _, src := range testdata {
		testFuncParameterComment(t, parseSource(t, src))
	}
}

func testFuncParameterComment(t *testing.T, scope Type) {

	typ, ok := scope.ChildByName("Func")
	if !ok {
		t.Fail()
	}
	typ = typ.Declaration()

	{
		num := typ.NumIn()
		for i := 0; i != num; i++ {
			v := typ.In(i)
			name := v.Name()
			comment := strings.TrimSpace(v.Comment().Text())
			if name != comment {
				t.Fatal("Error func parameter comment:", name, comment)
			}
		}
	}

	{
		num := typ.NumOut()
		for i := 0; i != num; i++ {
			v := typ.Out(i)
			name := v.Name()
			comment := strings.TrimSpace(v.Comment().Text())
			if name != comment {
				t.Fatal("Error func parameter comment:", name, comment)
			}
		}
	}
}

func TestFieldMethodDoc(t *testing.T) {
	var testdata = []string{
		`package a

type Type struct {}

// Method1
func(Type) Method1(){}

// Method2
func(Type) Method2(string)string{}
`,
	}
	for _, src := range testdata {
		testFieldMethodDoc(t, parseSource(t, src))
	}
}

func testFieldMethodDoc(t *testing.T, scope Type) {

	typ, ok := scope.ChildByName("Type")
	if !ok {
		t.Fail()
	}

	num := typ.NumMethod()
	for i := 0; i != num; i++ {
		v := typ.Method(i)
		name := v.Name()
		doc := strings.TrimSpace(v.Doc().Text())
		if name != doc {
			t.Fatal("Error method doc:", name, doc)
		}
	}
}

func TestInterfaceMethodComment(t *testing.T) {
	var testdata = []string{
		`package a

type Type interface {
	Method1() // Method1
	Method2(string) string // Method2
}
`,
	}
	for _, src := range testdata {
		testInterfaceMethodComment(t, parseSource(t, src))
	}
}

func testInterfaceMethodComment(t *testing.T, scope Type) {

	typ, ok := scope.ChildByName("Type")
	if !ok {
		t.Fail()
	}

	num := typ.NumMethod()
	for i := 0; i != num; i++ {
		v := typ.Method(i)
		name := v.Name()
		doc := strings.TrimSpace(v.Comment().Text())
		if name != doc {
			t.Fatal("Error field comment:", name, doc)
		}
	}
}

func TestInterfaceMethodDoc(t *testing.T) {
	var testdata = []string{
		`package a

type Type interface {
	// Method1
	Method1()
	// Method2
	Method2(string) string
}
`,
	}
	for _, src := range testdata {
		testInterfaceMethodDoc(t, parseSource(t, src))
	}
}

func testInterfaceMethodDoc(t *testing.T, scope Type) {

	typ, ok := scope.ChildByName("Type")
	if !ok {
		t.Fail()
	}

	num := typ.NumMethod()
	for i := 0; i != num; i++ {
		v := typ.Method(i)
		name := v.Name()
		doc := strings.TrimSpace(v.Doc().Text())
		if name != doc {
			t.Fatal("Error field doc:", name, doc)
		}
	}
}

func TestFieldComment(t *testing.T) {
	var testdata = []string{
		`package a

type Type struct {
	Field1 string  // Field1
	
	Field2 struct{
	
	} // Field2
}
`,
	}
	for _, src := range testdata {
		testFieldComment(t, parseSource(t, src))
	}
}

func testFieldComment(t *testing.T, scope Type) {

	typ, ok := scope.ChildByName("Type")
	if !ok {
		t.Fail()
	}

	num := typ.NumField()
	for i := 0; i != num; i++ {
		v := typ.Field(i)
		name := v.Name()
		doc := strings.TrimSpace(v.Comment().Text())
		if name != doc {
			t.Fatal("Error field comment:", name, doc)
		}
	}
}

func TestFieldDoc(t *testing.T) {
	var testdata = []string{
		`package a

type Type struct {
	// Field1
	Field1 string 
	
	// Field2
	Field2 struct{
	
	}
}
`,
	}
	for _, src := range testdata {
		testFieldDoc(t, parseSource(t, src))
	}
}

func testFieldDoc(t *testing.T, scope Type) {

	typ, ok := scope.ChildByName("Type")
	if !ok {
		t.Fail()
	}

	num := typ.NumField()
	for i := 0; i != num; i++ {
		v := typ.Field(i)
		name := v.Name()
		doc := strings.TrimSpace(v.Doc().Text())
		if name != doc {
			t.Fatal("Error field doc:", name, doc)
		}
	}
}

func TestDoc(t *testing.T) {
	var testdata = []string{
		`package a

// Const
const Const = ""

var (
	// Var
	Var = 0
)

// Type
type Type struct {}

// Func
func Func() {
}

`,
	}
	for _, src := range testdata {
		testDoc(t, parseSource(t, src))
	}
}

func testDoc(t *testing.T, scope Type) {

	num := scope.NumChild()
	for i := 0; i != num; i++ {
		v := scope.Child(i)
		name := v.Name()
		doc := strings.TrimSpace(v.Doc().Text())
		if name != doc {
			t.Fatal("Error doc:", name, doc)
		}
	}
}

func TestComment(t *testing.T) {
	var testdata = []string{
		`package a

const Const = "" // Const

var Var = 0 // Var

type Type struct {
	
} // Type

type Type2 struct {} // Type2

`,
	}
	for _, src := range testdata {
		testComment(t, parseSource(t, src))
	}
}

func testComment(t *testing.T, scope Type) {

	num := scope.NumChild()
	for i := 0; i != num; i++ {
		v := scope.Child(i)
		name := v.Name()
		comment := strings.TrimSpace(v.Comment().Text())
		if name != comment {
			t.Fatal("Error comment:", name, comment)
		}
	}
}

func TestInversion(t *testing.T) {
	var testdata = `package p

// S 
type S struct {
	t T
}

// T t
type T struct {
}

`

	scope := parseSource(t, testdata)
	s, ok := scope.ChildByName("S")
	if !ok {
		t.Log(ok)
		return
	}
	t0 := s.Field(0).Elem()
	d0 := t0.Doc().Text()

	t1, ok := scope.ChildByName("T")
	if !ok {
		t.Log(ok)
		return
	}
	d1 := t1.Doc().Text()
	if d0 != d1 {
		t.Fail()
	}
}

func TestGroupDoc(t *testing.T) {
	const src = `package a

// Types doc.
type (
	// A doc.
	A int
	B int // B comment
)

// Vars doc.
var (
	// V1 doc.
	V1 = 1
	V2 = 2 // V2 comment
)

// Consts doc.
const (
	C1 = iota // C1 comment
	// C2 doc.
	C2
)

/* Block doc. */
func F() {}
`
	scope := parseSource(t, src)
	tests := []struct {
		name, doc, comment string
	}{
		// A spec without its own doc gets the doc of its group.
		{"A", "A doc.", ""},
		{"B", "Types doc.", "B comment"},
		{"V1", "V1 doc.", ""},
		{"V2", "Vars doc.", "V2 comment"},
		{"C1", "Consts doc.", "C1 comment"},
		{"C2", "C2 doc.", ""},
		{"F", "Block doc.", ""},
	}
	for _, tt := range tests {
		v := child(t, scope, tt.name)
		if got := strings.TrimSpace(v.Doc().Text()); got != tt.doc {
			t.Errorf("%s doc = %q, want %q", tt.name, got, tt.doc)
		}
		if got := strings.TrimSpace(v.Comment().Text()); got != tt.comment {
			t.Errorf("%s comment = %q, want %q", tt.name, got, tt.comment)
		}
	}
}

func TestSharedComment(t *testing.T) {
	const src = `package a

type T struct {
	// XY doc.
	X, Y int // XY comment
}

type I interface {
	// M doc.
	M() // M comment
}

func F(a, b int /* ab */, c string /* c */) {}
`
	scope := parseSource(t, src)

	// Fields declared together share their doc and comment.
	typ := child(t, scope, "T")
	for _, name := range []string{"X", "Y"} {
		f, _ := typ.FieldByName(name)
		if doc := strings.TrimSpace(f.Doc().Text()); doc != "XY doc." {
			t.Errorf("%s doc = %q", name, doc)
		}
		if comment := strings.TrimSpace(f.Comment().Text()); comment != "XY comment" {
			t.Errorf("%s comment = %q", name, comment)
		}
	}

	m, _ := child(t, scope, "I").MethodByName("M")
	if doc, comment := strings.TrimSpace(m.Doc().Text()), strings.TrimSpace(m.Comment().Text()); doc != "M doc." || comment != "M comment" {
		t.Errorf("M doc = %q, comment = %q", doc, comment)
	}

	// A parameter comment belongs to the last name before it.
	f := child(t, scope, "F").Declaration()
	want := map[string]string{"a": "", "b": "ab", "c": "c"}
	for i := 0; i != f.NumIn(); i++ {
		p := f.In(i)
		if got := strings.TrimSpace(p.Comment().Text()); got != want[p.Name()] {
			t.Errorf("parameter %s comment = %q, want %q", p.Name(), got, want[p.Name()])
		}
	}
}

func TestMethodDoc(t *testing.T) {
	const src = `package a

type T struct{}

// Value doc.
func (T) Value() {}

// Pointer doc.
func (*T) Pointer() {}

type G[K comparable, V any] struct{}

// Generic doc.
func (g *G[K, V]) Generic() {}

// Paren doc.
func (t (T)) Paren() {}
`
	scope := parseSource(t, src)
	for typ, methods := range map[string][]string{
		"T": {"Value", "Pointer", "Paren"},
		"G": {"Generic"},
	} {
		v := child(t, scope, typ)
		for _, name := range methods {
			m, ok := v.MethodByName(name)
			if !ok {
				t.Errorf("%s.%s not found", typ, name)
				continue
			}
			if doc := strings.TrimSpace(m.Doc().Text()); doc != name+" doc." {
				t.Errorf("%s.%s doc = %q", typ, name, doc)
			}
		}
	}
}

func TestNoComment(t *testing.T) {
	const src = `package a

type T struct {
	A int
}

func F(a int) (b int) { return a }
`
	scope := parseSource(t, src)
	typ := child(t, scope, "T")
	if typ.Doc() != nil || typ.Comment() != nil {
		t.Error("T has a doc or a comment")
	}
	if f := typ.Field(0); f.Doc() != nil || f.Comment() != nil {
		t.Error("T.A has a doc or a comment")
	}
	f := child(t, scope, "F").Declaration()
	if f.In(0).Comment() != nil || f.Out(0).Comment() != nil {
		t.Error("parameters of F have comments")
	}
}
