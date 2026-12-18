package gotype_test

import (
	"fmt"

	"github.com/wzshiming/gotype"
)

func ExampleImporter_ImportSource() {
	const src = `package demo

// Point is a point in a plane.
type Point struct {
	X int ` + "`json:\"x\"`" + `
	Y int ` + "`json:\"y\"`" + `
}

// String returns the point as text.
func (p Point) String() string { return "" }
`
	imp := gotype.NewImporter()
	scope, err := imp.ImportSource("example.com/demo", []byte(src))
	if err != nil {
		panic(err)
	}

	point, _ := scope.ChildByName("Point")
	fmt.Println(point.Name(), point.Kind(), point.PkgPath())
	fmt.Print(point.Doc().Text())
	for i := 0; i != point.NumField(); i++ {
		field := point.Field(i)
		fmt.Println(field.Name(), field.Elem(), field.Tag().Get("json"))
	}

	method, _ := point.MethodByName("String")
	fmt.Println(method.Name(), method.Declaration())
	fmt.Print(method.Doc().Text())

	// Output:
	// Point Struct example.com/demo
	// Point is a point in a plane.
	// X int x
	// Y int y
	// String func() (_)
	// String returns the point as text.
}

func ExampleImporter_Import() {
	imp := gotype.NewImporter()
	scope, err := imp.Import("strings", "")
	if err != nil {
		panic(err)
	}

	toUpper, _ := scope.ChildByName("ToUpper")
	fn := toUpper.Declaration()
	fmt.Println(scope.Name(), toUpper.Name(), fn.Kind())
	fmt.Println(fn.NumIn(), fn.In(0).Name(), fn.In(0).Declaration())
	fmt.Println(fn.NumOut(), fn.Out(0).Declaration())

	// Output:
	// strings ToUpper Func
	// 1 s string
	// 1 string
}

func ExampleImplements() {
	const src = `package demo

type Celsius float64

func (c Celsius) String() string { return "" }
`
	imp := gotype.NewImporter()
	scope, err := imp.ImportSource("example.com/demo", []byte(src))
	if err != nil {
		panic(err)
	}
	fmtScope, err := imp.Import("fmt", "")
	if err != nil {
		panic(err)
	}

	celsius, _ := scope.ChildByName("Celsius")
	stringer, _ := fmtScope.ChildByName("Stringer")
	goStringer, _ := fmtScope.ChildByName("GoStringer")
	fmt.Println(gotype.Implements(celsius, stringer))
	fmt.Println(gotype.Implements(celsius, goStringer))

	// Output:
	// true
	// false
}

func ExampleIdentical() {
	const src = `package demo

type A struct { Name string ` + "`json:\"name\"`" + ` }
type B struct { Name string ` + "`yaml:\"name\"`" + ` }
type C struct { Name int }
`
	imp := gotype.NewImporter()
	scope, err := imp.ImportSource("example.com/demo", []byte(src))
	if err != nil {
		panic(err)
	}

	a, _ := scope.ChildByName("A")
	b, _ := scope.ChildByName("B")
	c, _ := scope.ChildByName("C")
	fmt.Println(gotype.Identical(a, b))
	fmt.Println(gotype.IdenticalIgnoreTags(a, b))
	fmt.Println(gotype.IdenticalIgnoreTags(a, c))

	// Output:
	// false
	// true
	// false
}

func ExampleType_Value() {
	const src = `package demo

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
)

const Greeting = "Hello, " + "World"
`
	imp := gotype.NewImporter()
	scope, err := imp.ImportSource("example.com/demo", []byte(src))
	if err != nil {
		panic(err)
	}

	for _, name := range []string{"Sunday", "Monday", "Tuesday", "Greeting"} {
		v, _ := scope.ChildByName(name)
		fmt.Println(name, v.Value())
	}

	// Output:
	// Sunday 0
	// Monday 1
	// Tuesday 2
	// Greeting "Hello, World"
}
