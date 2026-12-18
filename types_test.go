package gotype

import (
	"fmt"
	"testing"
)

func TestTypeString(t *testing.T) {
	const src = `package a

import "time"

type Named int

var (
	vInt       int
	vPtr       *int
	vPtrPtr    **string
	vSlice     []byte
	vArray     [4]int
	vArrayLen  [...]int
	vMap       map[string][]int
	vChan      chan int
	vChanSend  chan<- int
	vChanRecv  <-chan int
	vFunc      func(a int, b string) (c error)
	vFuncAnon  func(int) bool
	vVariadic  func(f string, args ...int)
	vStruct    struct{ A int; B string ` + "`json:\"b\"`" + ` }
	vEmpty     struct{}
	vIface     interface{ M() }
	vEmptyIfc  interface{}
	vNamed     Named
	vImported  time.Duration
	vCompos    = []Named{1, 2}
	vAddr      = &Named(1)
	vNew       = new(Named)
	vMake      = make(map[string]Named)
	vLen       = len("abc")
	vRecover   = recover()
	vIndex     = vSlice[0]
	vMapIndex  = vMap["a"]
	vSliceExpr = vSlice[1:]
	vAssert    = vEmptyIfc.(Named)
	vFuncLit   = func() int { return 0 }
	vCall      = vFuncLit()
	vStrIndex  = "abc"[1]
	vArrSlice  = vArray[:2]
	vArrPtr    = &vArray
	vPtrSlice  = vArrPtr[1:]
	vPtrIndex  = vArrPtr[1]
)
`
	scope := parseSource(t, src)
	tests := []struct {
		name   string
		kind   Kind
		string string
	}{
		{"vInt", Int, "int"},
		{"vPtr", Ptr, "*int"},
		{"vPtrPtr", Ptr, "**string"},
		{"vSlice", Slice, "[]byte"},
		{"vArray", Array, "[4]int"},
		{"vArrayLen", Array, "[0]int"},
		{"vMap", Map, "map[string][]int"},
		{"vChan", Chan, "chan int"},
		{"vChanSend", Chan, "chan<- int"},
		{"vChanRecv", Chan, "<-chan int"},
		{"vFunc", Func, "func(a, b) (c)"},
		{"vFuncAnon", Func, "func(_) (_)"},
		{"vVariadic", Func, "func(f, args...) ()"},
		{"vStruct", Struct, "struct{A int; B string `json:\"b\"`}"},
		{"vEmpty", Struct, "struct{}"},
		{"vIface", Interface, "interface{M}"},
		{"vEmptyIfc", Interface, "interface{}"},
		{"vNamed", Int, "Named"},
		{"vImported", Int64, "time.Duration"},
		{"vCompos", Slice, "[]Named"},
		{"vAddr", Ptr, "*Named"},
		{"vNew", Ptr, "*Named"},
		{"vMake", Map, "map[string]Named"},
		{"vLen", Int, "int"},
		{"vRecover", Interface, "interface"},
		{"vIndex", Byte, "byte"},
		{"vStrIndex", Byte, "byte"},
		{"vArrSlice", Slice, "[]int"},
		{"vPtrSlice", Slice, "[]int"},
		{"vPtrIndex", Int, "int"},
		{"vMapIndex", Slice, "[]int"},
		{"vSliceExpr", Slice, "[]byte"},
		{"vAssert", Int, "Named"},
		{"vFuncLit", Func, "func() (_)"},
		{"vCall", Declaration, "_"}, // the result parameter of the function
	}
	for _, tt := range tests {
		v := child(t, scope, tt.name)
		if v.Kind() != Declaration {
			t.Errorf("%s.Kind() = %v, want Declaration", tt.name, v.Kind())
			continue
		}
		d := v.Declaration()
		if got := d.Kind(); got != tt.kind {
			t.Errorf("%s: Kind() = %v, want %v", tt.name, got, tt.kind)
		}
		if got := d.String(); got != tt.string {
			t.Errorf("%s: String() = %q, want %q", tt.name, got, tt.string)
		}
	}
}

func TestTypeAccessors(t *testing.T) {
	const src = `package a

type Point struct {
	X, Y int
	Name string ` + "`json:\"name,omitempty\"`" + `
	_    int
}

type Func func(a, b int, c ...string) (n int, err error)

type Array [8]Point

type Map map[string]*Point

type Chan chan<- Point
`
	scope := parseSource(t, src)

	point := child(t, scope, "Point")
	if got := point.NumField(); got != 4 {
		t.Fatalf("Point.NumField() = %d, want 4", got)
	}
	wantFields := []string{"X", "Y", "Name", "_"}
	for i, want := range wantFields {
		f := point.Field(i)
		if f.Kind() != Field || f.Name() != want || f.IsAnonymous() {
			t.Errorf("Point.Field(%d) = %s %v anonymous=%v, want field %s", i, f.Name(), f.Kind(), f.IsAnonymous(), want)
		}
	}
	name, ok := point.FieldByName("Name")
	if !ok {
		t.Fatal("Point.FieldByName(Name) not found")
	}
	if got := name.Tag().Get("json"); got != "name,omitempty" {
		t.Errorf("Name tag json = %q, want %q", got, "name,omitempty")
	}
	if got := name.Elem().Kind(); got != String {
		t.Errorf("Name.Elem().Kind() = %v, want String", got)
	}
	if _, ok := point.FieldByName("Z"); ok {
		t.Error("Point.FieldByName(Z) found, want not found")
	}
	if got := point.Field(10); got != nil {
		t.Errorf("Point.Field(10) = %v, want nil", got)
	}

	fn := child(t, scope, "Func")
	if fn.NumIn() != 3 || fn.NumOut() != 2 || !fn.IsVariadic() {
		t.Errorf("Func: NumIn=%d NumOut=%d IsVariadic=%v, want 3 2 true", fn.NumIn(), fn.NumOut(), fn.IsVariadic())
	}
	for i, want := range []string{"a", "b", "c"} {
		if got := fn.In(i).Name(); got != want {
			t.Errorf("Func.In(%d).Name() = %q, want %q", i, got, want)
		}
	}
	if got := fn.In(2).Declaration().String(); got != "[]string" {
		t.Errorf("Func.In(2) = %q, want []string", got)
	}
	for i, want := range []string{"n", "err"} {
		if got := fn.Out(i).Name(); got != want {
			t.Errorf("Func.Out(%d).Name() = %q, want %q", i, got, want)
		}
	}

	array := child(t, scope, "Array")
	if array.Kind() != Array || array.Len() != 8 || array.Elem().Name() != "Point" {
		t.Errorf("Array: Kind=%v Len=%d Elem=%v", array.Kind(), array.Len(), array.Elem())
	}

	m := child(t, scope, "Map")
	if m.Key().Kind() != String || m.Elem().Kind() != Ptr || m.Elem().Elem().Name() != "Point" {
		t.Errorf("Map: Key=%v Elem=%v", m.Key(), m.Elem())
	}

	ch := child(t, scope, "Chan")
	if ch.ChanDir() != RecvDir || ch.Elem().Kind() != Struct {
		t.Errorf("Chan: ChanDir=%v Elem=%v", ch.ChanDir(), ch.Elem())
	}
}

func TestTypeEmbedded(t *testing.T) {
	const src = `package a

import (
	"fmt"
	"strings"
)

type Base struct { ID int }
func (Base) Hello() string { return "" }
func (*Base) Bye() {}

type Middle struct {
	*Base
	Level int
}

type Top struct {
	Middle
	strings.Builder
}

type Loop1 struct { *Loop2; A int }
type Loop2 struct { *Loop1; B int }

type Shadow struct {
	Middle
	ID string
}

type WithIface struct {
	fmt.Stringer
}
`
	scope := parseSource(t, src)

	top := child(t, scope, "Top")
	if got := top.Field(0).Name(); got != "Middle" {
		t.Errorf("Top.Field(0).Name() = %q, want Middle", got)
	}
	if got := top.Field(1).Name(); got != "Builder" {
		t.Errorf("Top.Field(1).Name() = %q, want Builder", got)
	}
	for _, name := range []string{"Middle", "Builder", "Level", "Base", "ID"} {
		if _, ok := top.FieldByName(name); !ok {
			t.Errorf("Top.FieldByName(%s) not found", name)
		}
	}
	for _, name := range []string{"Hello", "Bye", "String", "WriteString", "Len"} {
		if _, ok := top.MethodByName(name); !ok {
			t.Errorf("Top.MethodByName(%s) not found", name)
		}
	}
	if _, ok := top.MethodByName("Missing"); ok {
		t.Error("Top.MethodByName(Missing) found, want not found")
	}
	if got := top.NumMethod(); got != 0 {
		t.Errorf("Top.NumMethod() = %d, want 0: promoted methods are not counted", got)
	}

	// The shallower field wins.
	id, ok := child(t, scope, "Shadow").FieldByName("ID")
	if !ok || id.Elem().Kind() != String {
		t.Errorf("Shadow.FieldByName(ID) = %v, %v, want the string field", id, ok)
	}

	// Mutually recursive embedding terminates.
	loop := child(t, scope, "Loop1")
	for _, name := range []string{"A", "B", "Loop2", "Loop1"} {
		if _, ok := loop.FieldByName(name); !ok {
			t.Errorf("Loop1.FieldByName(%s) not found", name)
		}
	}
	if _, ok := loop.FieldByName("C"); ok {
		t.Error("Loop1.FieldByName(C) found, want not found")
	}
	if _, ok := loop.MethodByName("C"); ok {
		t.Error("Loop1.MethodByName(C) found, want not found")
	}

	// Embedded interfaces promote methods, not fields.
	withIface := child(t, scope, "WithIface")
	if _, ok := withIface.MethodByName("String"); !ok {
		t.Error("WithIface.MethodByName(String) not found")
	}
	if _, ok := withIface.FieldByName("String"); ok {
		t.Error("WithIface.FieldByName(String) found, want not found")
	}
}

func TestTypeMethods(t *testing.T) {
	const src = `package a

type T struct{}

func (T) B() {}
func (*T) A() {}
func (t T) C(x int) string { return "" }

// Doc of free function.
func Free() {}

type Iface interface {
	Embedded
	Z()
	Y(int) error
}

type Embedded interface {
	X()
}
`
	scope := parseSource(t, src)
	typ := child(t, scope, "T")
	if got := typ.NumMethod(); got != 3 {
		t.Fatalf("T.NumMethod() = %d, want 3", got)
	}
	seen := map[string]bool{}
	for i := 0; i != typ.NumMethod(); i++ {
		m := typ.Method(i)
		if m.Kind() != Declaration || m.Declaration().Kind() != Func {
			t.Errorf("T.Method(%d) = %v %v, want a func declaration", i, m, m.Kind())
		}
		seen[m.Name()] = true
	}
	for _, name := range []string{"A", "B", "C"} {
		if !seen[name] {
			t.Errorf("T has no method %s", name)
		}
	}
	if got := typ.Method(3); got != nil {
		t.Errorf("T.Method(3) = %v, want nil", got)
	}
	c, _ := typ.MethodByName("C")
	if c.Declaration().NumIn() != 1 || c.Declaration().NumOut() != 1 {
		t.Errorf("T.C has %d in, %d out, want 1, 1", c.Declaration().NumIn(), c.Declaration().NumOut())
	}

	// Methods are not package level declarations.
	if _, ok := scope.ChildByName("A"); ok {
		t.Error("method A is a child of the package scope")
	}
	free := child(t, scope, "Free")
	if free.Declaration().Kind() != Func {
		t.Errorf("Free.Declaration().Kind() = %v, want Func", free.Declaration().Kind())
	}

	iface := child(t, scope, "Iface")
	if got := iface.NumMethod(); got != 2 {
		t.Errorf("Iface.NumMethod() = %d, want 2", got)
	}
	if got := iface.NumField(); got != 3 {
		t.Errorf("Iface.NumField() = %d, want 3", got)
	}
	for _, name := range []string{"X", "Y", "Z"} {
		if _, ok := iface.MethodByName(name); !ok {
			t.Errorf("Iface.MethodByName(%s) not found", name)
		}
	}
}

func TestTypeGenerics(t *testing.T) {
	const src = `package a

type Number interface {
	~int | ~float64
}

type List[T any] struct {
	items []T
}

func (l *List[T]) Push(v T) { l.items = append(l.items, v) }
func (l List[T]) Len() int { return len(l.items) }

type Map[K comparable, V Number] map[K]V

func (m Map[K, V]) Sum() V { return 0 }

func Sum[T Number](values ...T) T { return 0 }

var ints List[int]

type Vec[T any] []T

var vec Vec[int]
var vecElem = vec[0]
`
	scope := parseSource(t, src)

	list := child(t, scope, "List")
	if got := list.String(); got != "List[T any]" {
		t.Errorf("List.String() = %q", got)
	}
	if list.NumTypeParam() != 1 || list.TypeParam(0).Name() != "T" {
		t.Errorf("List type params: %d", list.NumTypeParam())
	}
	if got := list.NumMethod(); got != 2 {
		t.Errorf("List.NumMethod() = %d, want 2", got)
	}
	if _, ok := list.MethodByName("Push"); !ok {
		t.Error("List.MethodByName(Push) not found")
	}

	m := child(t, scope, "Map")
	if got := m.Kind(); got != Map {
		t.Errorf("Map.Kind() = %v, want Map", got)
	}
	if got := m.String(); got != "Map[K comparable, V Number]" {
		t.Errorf("Map.String() = %q", got)
	}
	if got := m.TypeParam(1).Constraint().Name(); got != "Number" {
		t.Errorf("Map V constraint = %q, want Number", got)
	}
	if _, ok := m.MethodByName("Sum"); !ok {
		t.Error("Map.MethodByName(Sum) not found")
	}

	sum := child(t, scope, "Sum").Declaration()
	if sum.NumTypeParam() != 1 || !sum.IsVariadic() {
		t.Errorf("Sum: NumTypeParam=%d IsVariadic=%v", sum.NumTypeParam(), sum.IsVariadic())
	}
	if got := sum.TypeParam(0).Kind(); got != TypeParam {
		t.Errorf("Sum.TypeParam(0).Kind() = %v, want TypeParam", got)
	}

	// Instantiation keeps the generic type.
	ints := child(t, scope, "ints").Declaration()
	if got := ints.Name(); got != "List" {
		t.Errorf("ints type name = %q, want List", got)
	}

	// Instantiating a generic slice type is not indexing it.
	vec := child(t, scope, "vec").Declaration()
	if vec.Name() != "Vec" || vec.Kind() != Slice {
		t.Errorf("vec type = %v (%v), want Vec (Slice)", vec, vec.Kind())
	}
	if elem := child(t, scope, "vecElem").Declaration(); elem.Name() != "T" {
		t.Errorf("vecElem type = %v, want T", elem)
	}

	expectPanic(t, "TypeParam out of range", func() { list.TypeParam(1) })
	expectPanic(t, "TypeParam of func out of range", func() { sum.TypeParam(-1) })
}

func TestTypeAlias(t *testing.T) {
	const src = `package a

import "fmt"

type Target struct{ A int }

type Alias = Target

type IfaceDef fmt.Stringer

type SliceAlias = []int
`
	scope := parseSource(t, src)

	alias := child(t, scope, "Alias")
	if alias.Name() != "Alias" || alias.String() != "Alias" {
		t.Errorf("Alias: Name=%q String=%q", alias.Name(), alias.String())
	}
	if alias.Kind() != Struct || alias.NumField() != 1 {
		t.Errorf("Alias: Kind=%v NumField=%d", alias.Kind(), alias.NumField())
	}
	if !Identical(alias, child(t, scope, "Target")) {
		t.Error("Alias is not identical to Target")
	}

	iface := child(t, scope, "IfaceDef")
	if iface.Kind() != Interface || iface.NumMethod() != 1 {
		t.Errorf("IfaceDef: Kind=%v NumMethod=%d", iface.Kind(), iface.NumMethod())
	}

	sl := child(t, scope, "SliceAlias")
	if sl.Kind() != Slice || sl.Elem().Kind() != Int {
		t.Errorf("SliceAlias: Kind=%v Elem=%v", sl.Kind(), sl.Elem())
	}
}

func TestTypeUnresolved(t *testing.T) {
	const src = `package a

var v Unknown
var s unknown.Type
`
	scope := parseSource(t, src)
	v := child(t, scope, "v").Declaration()
	if v.Kind() != Invalid {
		t.Errorf("unresolved Kind() = %v, want Invalid", v.Kind())
	}
	// Accessors of an unresolved type return zero values instead of panicking.
	if v.NumField() != 0 || v.NumMethod() != 0 || v.NumChild() != 0 || v.Elem() != nil || v.Key() != nil {
		t.Error("unresolved type returned non-zero values")
	}
	if _, ok := v.FieldByName("A"); ok {
		t.Error("unresolved FieldByName found a field")
	}
	if _, ok := v.MethodByName("A"); ok {
		t.Error("unresolved MethodByName found a method")
	}

	s := child(t, scope, "s").Declaration()
	if s.Kind() != Invalid || s.Name() != "Type" {
		t.Errorf("unresolved selector: Kind=%v Name=%q", s.Kind(), s.Name())
	}
}

func TestTypeBasePanics(t *testing.T) {
	const src = `package a
var i int
`
	i := child(t, parseSource(t, src), "i").Declaration()
	expectPanic(t, "Key", func() { i.Key() })
	expectPanic(t, "Elem", func() { i.Elem() })
	expectPanic(t, "Declaration", func() { i.Declaration() })
	expectPanic(t, "Tag", func() { i.Tag() })
	expectPanic(t, "Len", func() { i.Len() })
	expectPanic(t, "ChanDir", func() { i.ChanDir() })
	expectPanic(t, "In", func() { i.In(0) })
	expectPanic(t, "NumIn", func() { i.NumIn() })
	expectPanic(t, "Out", func() { i.Out(0) })
	expectPanic(t, "NumOut", func() { i.NumOut() })
	expectPanic(t, "IsVariadic", func() { i.IsVariadic() })
	expectPanic(t, "Field", func() { i.Field(0) })
	expectPanic(t, "FieldByName", func() { i.FieldByName("") })
	expectPanic(t, "NumField", func() { i.NumField() })
	expectPanic(t, "IsAnonymous", func() { i.IsAnonymous() })
	expectPanic(t, "TypeParam", func() { i.TypeParam(0) })
	expectPanic(t, "Constraint", func() { i.Constraint() })

	// These are defined for every kind of type.
	if i.NumMethod() != 0 || i.Method(0) != nil || i.NumChild() != 0 || i.Child(0) != nil || i.NumTypeParam() != 0 {
		t.Error("int has methods, children or type parameters")
	}
	if _, ok := i.MethodByName("A"); ok {
		t.Error("int has a method A")
	}
	if _, ok := i.ChildByName("A"); ok {
		t.Error("int has a child A")
	}
}

func TestScope(t *testing.T) {
	const src = `package a

import (
	"fmt"
	str "strings"
	_ "embed"
)

const C = 1
var V = fmt.Sprint(str.ToUpper("a"))
type T struct{}
func F() {}
func (T) M() {}
`
	scope := parseSource(t, src)
	if scope.Kind() != Scope || scope.Name() != "a" || scope.String() != "a" {
		t.Errorf("scope: Kind=%v Name=%q String=%q", scope.Kind(), scope.Name(), scope.String())
	}
	if got := scope.NumChild(); got != 4 {
		t.Errorf("NumChild() = %d, want 4", got)
	}
	names := map[string]bool{}
	for i := 0; i != scope.NumChild(); i++ {
		names[scope.Child(i).Name()] = true
	}
	for _, name := range []string{"C", "V", "T", "F"} {
		if !names[name] {
			t.Errorf("child %s missing", name)
		}
	}
	if scope.Child(-1) != nil || scope.Child(4) != nil {
		t.Error("Child out of range returned a type")
	}
	if _, ok := scope.ChildByName("fmt"); ok {
		t.Error("imports are children of the scope")
	}

	// The value of a call is the result parameter of the function.
	v := child(t, scope, "V").Declaration()
	if v.Kind() != Declaration || v.Declaration().Kind() != String {
		t.Errorf("V = %v (%v), want the string result of fmt.Sprint", v, v.Kind())
	}
}

// typeAccessor calls a method of Type.
type typeAccessor struct {
	name string
	f    func(Type) interface{}
}

// typeAccessors call every method of Type but String, Name and PkgPath.
var typeAccessors = []typeAccessor{
	{"Kind", func(v Type) interface{} { return v.Kind() }},
	{"Key", func(v Type) interface{} { return v.Key() }},
	{"Elem", func(v Type) interface{} { return v.Elem() }},
	{"Len", func(v Type) interface{} { return v.Len() }},
	{"ChanDir", func(v Type) interface{} { return v.ChanDir() }},
	{"NumIn", func(v Type) interface{} { return v.NumIn() }},
	{"In", func(v Type) interface{} { return v.In(0) }},
	{"NumOut", func(v Type) interface{} { return v.NumOut() }},
	{"Out", func(v Type) interface{} { return v.Out(0) }},
	{"IsVariadic", func(v Type) interface{} { return v.IsVariadic() }},
	{"NumField", func(v Type) interface{} { return v.NumField() }},
	{"Field", func(v Type) interface{} { return v.Field(0) }},
	{"FieldByName", func(v Type) interface{} { f, ok := v.FieldByName("V"); return fmt.Sprint(f, ok) }},
	{"IsAnonymous", func(v Type) interface{} { return v.IsAnonymous() }},
	{"Tag", func(v Type) interface{} { return v.Tag() }},
	{"Value", func(v Type) interface{} { return v.Value() }},
	{"Declaration", func(v Type) interface{} { return v.Declaration() }},
	{"NumMethod", func(v Type) interface{} { return v.NumMethod() }},
	{"Method", func(v Type) interface{} { return v.Method(0) }},
	{"MethodByName", func(v Type) interface{} { m, ok := v.MethodByName("V"); return fmt.Sprint(m, ok) }},
	{"NumChild", func(v Type) interface{} { return v.NumChild() }},
	{"Child", func(v Type) interface{} { return v.Child(0) }},
	{"ChildByName", func(v Type) interface{} { c, ok := v.ChildByName("V"); return fmt.Sprint(c, ok) }},
	{"NumTypeParam", func(v Type) interface{} { return v.NumTypeParam() }},
	{"TypeParam", func(v Type) interface{} { return v.TypeParam(0) }},
	{"Constraint", func(v Type) interface{} { return v.Constraint() }},
	{"IsGoroot", func(v Type) interface{} { return v.IsGoroot() }},
	{"Origin", func(v Type) interface{} { return v.Origin() != nil }},
	{"Doc", func(v Type) interface{} { return v.Doc().Text() }},
	{"Comment", func(v Type) interface{} { return v.Comment().Text() }},
}

// callAccessor returns the result of c on v as text, or "panic".
func callAccessor(v Type, c typeAccessor) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "panic"
		}
	}()
	return fmt.Sprint(c.f(v))
}

// TestTypeDelegation checks that types which refer to other types, such as
// named types and selectors (pkg.Name), give the same results as the types
// they refer to.
func TestTypeDelegation(t *testing.T) {
	const src = `package a

import (
	"net/url"
	"path/filepath"
	"time"
)

type Walk filepath.WalkFunc
type Time time.Time

var values url.Values
var month time.Month

type Box[T any] struct{ V T }
type BoxAlias Box
`
	imp := newTestImporter(t)
	scope, err := imp.ImportSource("example.com/a", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	pkg := func(path string) Type {
		s, err := imp.Import(path, "")
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	tests := []struct {
		name   string
		ref    Type
		target Type
	}{
		{"named selector func", child(t, scope, "Walk"), child(t, pkg("path/filepath"), "WalkFunc")},
		{"named selector struct", child(t, scope, "Time"), child(t, pkg("time"), "Time")},
		{"selector map", child(t, scope, "values").Declaration(), child(t, pkg("net/url"), "Values")},
		{"selector int", child(t, scope, "month").Declaration(), child(t, pkg("time"), "Month")},
		{"named generic", child(t, scope, "BoxAlias"), child(t, scope, "Box")},
	}

	// A defined type has its own methods and documentation.
	own := map[string]bool{
		"NumMethod": true, "Method": true, "MethodByName": true,
		"Origin": true, "Doc": true, "Comment": true,
	}
	for _, tt := range tests {
		for _, c := range typeAccessors {
			if own[c.name] {
				continue
			}
			got, want := callAccessor(tt.ref, c), callAccessor(tt.target, c)
			// A wrapper may return a zero value where the target panics.
			if want == "panic" {
				continue
			}
			if got != want {
				t.Errorf("%s: %s = %s, want %s", tt.name, c.name, got, want)
			}
		}
	}
}

func TestTypeImport(t *testing.T) {
	imp := newTestImporter(t)
	for _, tt := range []struct {
		name, path, wantName string
	}{
		{"", "encoding/json", "json"},
		{"j", "encoding/json", "j"},
	} {
		v := newTypeImport(tt.name, tt.path, "", imp)
		if v.Kind() != Scope || v.Name() != tt.wantName || v.PkgPath() != tt.path || v.String() != tt.path || !v.IsGoroot() {
			t.Errorf("import %q %q: Kind=%v Name=%q PkgPath=%q String=%q IsGoroot=%v",
				tt.name, tt.path, v.Kind(), v.Name(), v.PkgPath(), v.String(), v.IsGoroot())
		}
		if v.NumChild() == 0 || v.Child(0) == nil {
			t.Errorf("import %q has no children", tt.path)
		}
		if _, ok := v.ChildByName("Marshal"); !ok {
			t.Errorf("import %q has no child Marshal", tt.path)
		}
	}

	missing := newTypeImport("", "example.com/missing", "", NewImporter())
	if missing.NumChild() != 0 || missing.Child(0) != nil || missing.Name() != "" {
		t.Error("missing import has children or a name")
	}
	if _, ok := missing.ChildByName("A"); ok {
		t.Error("missing import has a child")
	}
}

func TestTypeUnresolvedNeverPanics(t *testing.T) {
	const src = `package a

import "example.com/does/not/exist"

type S struct{ A int }

var (
	s        S
	named    Unknown
	imported exist.Type
	member   = s.Missing
	deep     = s.Missing.Deeper
	call     = undefined()
	index    = undefined[0]
)
`
	imp := NewImporter() // errors about the missing package are expected
	scope, err := imp.ImportSource("_", []byte(src))
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"named", "imported", "member", "deep", "call", "index"} {
		v := underlyingDeclaration(child(t, scope, name))
		if v == nil {
			continue
		}
		if v.Kind() != Invalid {
			t.Errorf("%s kind = %v, want Invalid", name, v.Kind())
		}
		for _, c := range typeAccessors {
			if got := callAccessor(v, c); got == "panic" {
				t.Errorf("%s.%s panics", name, c.name)
			}
		}
		_ = v.String()
		_ = v.Name()
		_ = v.PkgPath()
	}
}

func TestTypeGenericInterface(t *testing.T) {
	const src = `package a

import "io"

type Getter[T any] interface {
	Get() T
}

type Box[T any] struct{ V T }

type Holder struct {
	Box[int]
	*Getter[string]
}

type ReadCloser interface {
	io.Reader
	Close() error
}
`
	scope := parseSource(t, src)

	getter := child(t, scope, "Getter")
	if getter.Kind() != Interface || getter.NumTypeParam() != 1 || getter.NumMethod() != 1 {
		t.Errorf("Getter: Kind=%v NumTypeParam=%d NumMethod=%d", getter.Kind(), getter.NumTypeParam(), getter.NumMethod())
	}
	if _, ok := getter.MethodByName("Get"); !ok {
		t.Error("Getter.Get not found")
	}

	// Embedded generic types are named after the generic type.
	holder := child(t, scope, "Holder")
	for i, want := range []string{"Box", "Getter"} {
		if got := holder.Field(i).Name(); got != want {
			t.Errorf("Holder.Field(%d).Name() = %q, want %q", i, got, want)
		}
	}
	if _, ok := holder.FieldByName("V"); !ok {
		t.Error("Holder.V is not promoted from Box[int]")
	}
	if _, ok := holder.MethodByName("Get"); !ok {
		t.Error("Holder.Get is not promoted from *Getter[string]")
	}

	// Methods of interfaces embedded from other packages are found.
	rc := child(t, scope, "ReadCloser")
	for _, name := range []string{"Read", "Close"} {
		if _, ok := rc.MethodByName(name); !ok {
			t.Errorf("ReadCloser.%s not found", name)
		}
	}
	if got := rc.NumMethod(); got != 1 {
		t.Errorf("ReadCloser.NumMethod() = %d, want 1: embedded methods are not counted", got)
	}
	// The fields of an interface are its methods and embedded interfaces.
	if got := rc.NumField(); got != 2 {
		t.Errorf("ReadCloser.NumField() = %d, want 2", got)
	}
	for _, name := range []string{"Reader", "Close"} {
		if _, ok := rc.FieldByName(name); !ok {
			t.Errorf("ReadCloser.FieldByName(%s) not found", name)
		}
	}
	if _, ok := rc.FieldByName("Read"); ok {
		t.Error("ReadCloser.FieldByName(Read) found a method of an embedded interface")
	}
}
