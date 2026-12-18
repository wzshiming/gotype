package gotype

import (
	"errors"
	goparser "go/parser"
	"path/filepath"
	"strings"
	"testing"
)

func TestImporterImportCache(t *testing.T) {
	var calls []string
	imp := NewImporter(ImportHandler(func(path, src, dir string) {
		calls = append(calls, path)
		if !filepath.IsAbs(dir) {
			t.Errorf("ImportHandler dir %q is not absolute", dir)
		}
	}))

	a, err := imp.Import("./testdata/value", "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := imp.Import("./testdata/value", "")
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Error("importing the same package twice returned different scopes")
	}
	// The same directory through its import path is cached as well.
	c, err := imp.Import("github.com/wzshiming/gotype/testdata/value", "")
	if err != nil {
		t.Fatal(err)
	}
	if a != c {
		t.Error("importing the same directory by import path returned a different scope")
	}
	// The handler is also called for the packages imported while resolving
	// types, but only once per package.
	n := 0
	for _, path := range calls {
		if path == "./testdata/value" || path == "github.com/wzshiming/gotype/testdata/value" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("ImportHandler calls = %q, want one call for testdata/value", calls)
	}
	if a.IsGoroot() {
		t.Error("IsGoroot() = true for a package of this module")
	}

	scope := importPath(t, "github.com/wzshiming/gotype/testdata/value")
	if got := scope.PkgPath(); got != "github.com/wzshiming/gotype/testdata/value" {
		t.Errorf("PkgPath() = %q", got)
	}
	std := importPath(t, "encoding/json")
	if std.PkgPath() != "encoding/json" || !std.IsGoroot() || std.Name() != "json" {
		t.Errorf("encoding/json: PkgPath=%q IsGoroot=%v Name=%q", std.PkgPath(), std.IsGoroot(), std.Name())
	}
}

func TestImporterErrors(t *testing.T) {
	var errs []error
	imp := NewImporter(ErrorHandler(func(err error) {
		errs = append(errs, err)
	}))

	if _, err := imp.Import("example.com/does/not/exist", ""); err == nil {
		t.Error("Import of a missing package succeeded")
	}
	if len(errs) == 0 {
		t.Error("ErrorHandler was not called")
	}

	if _, err := imp.ImportSource("bad", []byte("package a\nfunc {")); err == nil {
		t.Error("ImportSource of invalid source succeeded")
	}

	// Errors of lazily resolved imports go to the error handler too.
	errs = nil
	scope, err := imp.ImportSource("lazy", []byte(`package a
import "example.com/does/not/exist"
var v = exist.Value
`))
	if err != nil {
		t.Fatal(err)
	}
	v := child(t, scope, "v").Declaration()
	if v.Kind() != Invalid {
		t.Errorf("Kind() = %v, want Invalid", v.Kind())
	}
	if len(errs) == 0 {
		t.Error("ErrorHandler was not called for an unresolved import")
	}

	// A nil error handler is allowed.
	imp = NewImporter(ErrorHandler(nil))
	if _, err := imp.Import("example.com/does/not/exist", ""); err == nil {
		t.Error("Import of a missing package succeeded")
	}
}

func TestImporterImportSourceCache(t *testing.T) {
	imp := NewImporter()
	a, err := imp.ImportSource("same", []byte("package a\nvar A int"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := imp.ImportSource("same", []byte("package b\nvar B int"))
	if err != nil {
		t.Fatal(err)
	}
	if a != b || b.Name() != "a" {
		t.Errorf("ImportSource is not cached by path: got package %s", b.Name())
	}
}

func TestImporterImportFileAndPackage(t *testing.T) {
	imp := NewImporter()
	fset := imp.FileSet()
	if fset == nil {
		t.Fatal("FileSet() = nil")
	}

	file, err := goparser.ParseFile(fset, "file.go", "package a\n// T doc\ntype T int", goparser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := imp.ImportFile("example.com/file", file)
	if err != nil {
		t.Fatal(err)
	}
	typ := child(t, scope, "T")
	if typ.Kind() != Int || typ.PkgPath() != "example.com/file" {
		t.Errorf("T: Kind=%v PkgPath=%q", typ.Kind(), typ.PkgPath())
	}
	if got := strings.TrimSpace(typ.Doc().Text()); got != "T doc" {
		t.Errorf("T doc = %q", got)
	}
	if pos := fset.Position(typ.Origin().Pos()); pos.Filename != "file.go" || pos.Line != 3 {
		t.Errorf("T position = %v, want file.go:3", pos)
	}

	pkgs, err := goparser.ParseDir(fset, "testdata/pkg", nil, goparser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pkg, ok := pkgs["a"]
	if !ok {
		t.Fatalf("package a not found in %v", pkgs)
	}
	scope, err = imp.ImportPackage("example.com/pkg", pkg)
	if err != nil {
		t.Fatal(err)
	}
	if got := scope.NumChild(); got != 2 {
		t.Errorf("NumChild() = %d, want 2", got)
	}
	// Each file has its own imports: the same name refers to different packages.
	crypto := child(t, scope, "cryptoReader").Declaration()
	math := child(t, scope, "mathReader").Declaration()
	if crypto.PkgPath() != "crypto/rand" || math.PkgPath() != "math/rand" {
		t.Errorf("PkgPath: crypto %q, math %q", crypto.PkgPath(), math.PkgPath())
	}
}

func TestImporterImportName(t *testing.T) {
	imp := NewImporter()
	name, goroot := imp.ImportName("encoding/json", "")
	if name != "json" || !goroot {
		t.Errorf("ImportName(encoding/json) = %q, %v, want json, true", name, goroot)
	}
	name, goroot = imp.ImportName("./testdata/kind", "")
	if name != "a" || goroot {
		t.Errorf("ImportName(./testdata/kind) = %q, %v, want a, false", name, goroot)
	}
	name, goroot = imp.ImportName("example.com/does/not/exist", "")
	if name != "" || goroot {
		t.Errorf("ImportName of a missing package = %q, %v", name, goroot)
	}
}

func TestImporterImports(t *testing.T) {
	const src = `package a

import (
	"fmt"
	str "strings"
	. "math"
	_ "embed"
)

var (
	Printf = fmt.Printf
	Upper  = str.ToUpper
	Max    = MaxInt8
	Ptr    = &fmt.Stringer(nil)
)
`
	scope := parseSource(t, src)

	printf := child(t, scope, "Printf").Declaration()
	if printf.Name() != "Printf" || printf.PkgPath() != "fmt" || !printf.IsGoroot() {
		t.Errorf("Printf: Name=%q PkgPath=%q IsGoroot=%v", printf.Name(), printf.PkgPath(), printf.IsGoroot())
	}
	if printf.String() != "fmt.Printf" {
		t.Errorf("Printf.String() = %q", printf.String())
	}

	upper := child(t, scope, "Upper").Declaration()
	if upper.PkgPath() != "strings" || upper.String() != "str.ToUpper" {
		t.Errorf("Upper: PkgPath=%q String=%q", upper.PkgPath(), upper.String())
	}
	if upper.Declaration().Kind() != Func {
		t.Errorf("Upper kind = %v, want Func", upper.Declaration().Kind())
	}

	max := child(t, scope, "Max").Declaration()
	if max.Name() != "MaxInt8" || max.Value() != "127" {
		t.Errorf("Max: Name=%q Value=%q", max.Name(), max.Value())
	}
}

func TestImporterCommentLocator(t *testing.T) {
	const src = `package a
func F(a int, // a
	b int, // b
) {}
`
	for _, locator := range []bool{false, true} {
		var options []Option
		if locator {
			options = append(options, WithCommentLocator())
		}
		imp := NewImporter(options...)
		scope, err := imp.ImportSource("_", []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		f := child(t, scope, "F").Declaration()
		for i := 0; i != f.NumIn(); i++ {
			comment := f.In(i).Comment()
			if locator && strings.TrimSpace(comment.Text()) != f.In(i).Name() {
				t.Errorf("with locator: comment of %s = %q", f.In(i).Name(), comment.Text())
			}
			if !locator && comment != nil {
				t.Errorf("without locator: comment of %s = %q, want none", f.In(i).Name(), comment.Text())
			}
		}
	}
}

func TestNoGoError(t *testing.T) {
	var err error = &NoGoError{Dir: "some/dir"}
	if got := err.Error(); got != "no Go source code files in some/dir" {
		t.Errorf("Error() = %q", got)
	}
	var target *NoGoError
	if !errors.As(err, &target) || target.Dir != "some/dir" {
		t.Error("errors.As failed")
	}
}

func TestImporterCgo(t *testing.T) {
	// Files that import "C" are parsed as well.
	imp := NewImporter()
	_, err := imp.ImportSource("cgo", []byte(`package a
import "C"
type T C.int
`))
	if err != nil {
		t.Fatal(err)
	}
}
