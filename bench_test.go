package gotype

import (
	"fmt"
	goparser "go/parser"
	"go/token"
	"strings"
	"testing"
)

// benchSource returns a synthetic package with n structs, each embedding the
// previous one and having methods and constants, to measure parsing and
// lookups on a package of a realistic size.
func benchSource(n int) string {
	var buf strings.Builder
	buf.WriteString("package bench\n\nimport \"time\"\n\n")
	buf.WriteString("type S0 struct {\n\tID int `json:\"id\"`\n}\n\n")
	for i := 1; i != n; i++ {
		fmt.Fprintf(&buf, "// S%d is a struct.\n", i)
		fmt.Fprintf(&buf, "type S%d struct {\n\t*S%d\n\tName%d string `json:\"name%d\"`\n\tAt time.Time\n\tTags []string\n\tMeta map[string]interface{}\n}\n\n", i, i-1, i, i)
		fmt.Fprintf(&buf, "func (s *S%d) Get%d(key string, args ...int) (string, error) { return \"\", nil }\n\n", i, i)
		fmt.Fprintf(&buf, "const C%d = 1 << %d\n\n", i, i%60)
	}
	return buf.String()
}

var (
	benchSmall = benchSource(10)
	benchLarge = benchSource(200)
)

func BenchmarkImportSource(b *testing.B) {
	for _, bm := range []struct {
		name string
		src  string
	}{
		{"Small", benchSmall},
		{"Large", benchLarge},
	} {
		b.Run(bm.name, func(b *testing.B) {
			src := []byte(bm.src)
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				imp := NewImporter()
				if _, err := imp.ImportSource("bench", src); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkImportFile measures gotype alone, on a file already parsed.
func BenchmarkImportFile(b *testing.B) {
	fset := token.NewFileSet()
	file, err := goparser.ParseFile(fset, "bench.go", benchLarge, goparser.ParseComments)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		imp := NewImporter()
		if _, err := imp.ImportFile("bench", file); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWalk parses a package and resolves every declaration in it.
func BenchmarkWalk(b *testing.B) {
	src := []byte(benchLarge)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		imp := NewImporter()
		scope, err := imp.ImportSource("bench", src)
		if err != nil {
			b.Fatal(err)
		}
		benchWalk(scope)
	}
}

func benchWalk(scope Type) {
	for i := 0; i != scope.NumChild(); i++ {
		v := scope.Child(i)
		_ = v.String()
		_ = v.Doc()
		switch v.Kind() {
		case Struct:
			for j := 0; j != v.NumField(); j++ {
				f := v.Field(j)
				_ = f.Elem().Kind()
				_ = f.Tag()
			}
			for j := 0; j != v.NumMethod(); j++ {
				_ = v.Method(j).Declaration().String()
			}
		case Declaration:
			_ = v.Value()
			_ = v.Declaration().Kind()
		}
	}
}

func BenchmarkImport(b *testing.B) {
	for _, path := range []string{"strings", "encoding/json"} {
		b.Run(strings.ReplaceAll(path, "/", "_"), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				imp := NewImporter()
				if _, err := imp.Import(path, ""); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func benchScope(b *testing.B) Type {
	b.Helper()
	scope, err := NewImporter().ImportSource("bench", []byte(benchLarge))
	if err != nil {
		b.Fatal(err)
	}
	return scope
}

func BenchmarkChildByName(b *testing.B) {
	scope := benchScope(b)
	names := []string{"S1", "S100", "S199", "C50", "Missing"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scope.ChildByName(names[i%len(names)])
	}
}

func BenchmarkFieldByName(b *testing.B) {
	scope := benchScope(b)
	for _, bm := range []struct {
		name, typ, field string
	}{
		{"Direct", "S10", "Name10"},
		{"Depth1", "S10", "Name9"},
		{"Depth9", "S10", "ID"},
		{"Missing", "S10", "Missing"},
	} {
		b.Run(bm.name, func(b *testing.B) {
			typ, _ := scope.ChildByName(bm.typ)
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				typ.FieldByName(bm.field)
			}
		})
	}
}

func BenchmarkMethodByName(b *testing.B) {
	scope := benchScope(b)
	for _, bm := range []struct {
		name, typ, method string
	}{
		{"Direct", "S10", "Get10"},
		{"Depth1", "S10", "Get9"},
		{"Depth8", "S10", "Get1"},
		{"Missing", "S10", "Missing"},
	} {
		b.Run(bm.name, func(b *testing.B) {
			typ, _ := scope.ChildByName(bm.typ)
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				typ.MethodByName(bm.method)
			}
		})
	}
}

func BenchmarkIdentical(b *testing.B) {
	const src = `package a
type List struct { Next *List; Value map[string][]int; F func(int, ...string) error }
`
	imp := NewImporter()
	x, err := imp.ImportSource("example.com/x", []byte(src))
	if err != nil {
		b.Fatal(err)
	}
	y, err := imp.ImportSource("example.com/y", []byte(src))
	if err != nil {
		b.Fatal(err)
	}
	lx, _ := x.ChildByName("List")
	ly, _ := y.ChildByName("List")
	if !Identical(lx, ly) {
		b.Fatal("not identical")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Identical(lx, ly)
	}
}

func BenchmarkImplements(b *testing.B) {
	imp := NewImporter()
	timeScope, err := imp.Import("time", "")
	if err != nil {
		b.Fatal(err)
	}
	encoding, err := imp.Import("encoding", "")
	if err != nil {
		b.Fatal(err)
	}
	typ, _ := timeScope.ChildByName("Time")
	inter, _ := encoding.ChildByName("TextMarshaler")
	if !Implements(typ, inter) {
		b.Fatal("time.Time does not implement encoding.TextMarshaler")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Implements(typ, inter)
	}
}

func BenchmarkString(b *testing.B) {
	scope := benchScope(b)
	typ, _ := scope.ChildByName("S10")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j != typ.NumField(); j++ {
			_ = typ.Field(j).String()
		}
	}
}

// BenchmarkConstantValue measures the evaluation of constant expressions.
// Values are cached once computed, so each iteration parses again.
func BenchmarkConstantValue(b *testing.B) {
	const src = `package a
const (
	A = iota * 10
	B
	C
	D = A + B<<C | 0xff
	E = "x" + "y"
	F = 1.5 * 2
)
`
	names := []string{"A", "B", "C", "D", "E", "F"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		scope, err := NewImporter().ImportSource("_", []byte(src))
		if err != nil {
			b.Fatal(err)
		}
		for _, name := range names {
			v, _ := scope.ChildByName(name)
			if v.Value() == "" {
				b.Fatalf("%s has no value", name)
			}
		}
	}
}
