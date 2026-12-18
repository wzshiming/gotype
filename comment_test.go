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
