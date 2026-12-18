package gotype

import (
	"errors"
	"go/build"
	goparser "go/parser"
	"os"
	"path/filepath"
	"runtime"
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
import "example.com/lazy/missing"
var v = missing.Value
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
	// Files that import "C" are parsed as well, without trying to import
	// the pseudo-package "C".
	scope := parseSource(t, `package a
import "C"
type T C.int
var V = 1
`)
	if _, ok := scope.ChildByName("V"); !ok {
		t.Error("V is missing")
	}
	if got := child(t, scope, "T").Kind(); got != Invalid {
		t.Errorf("T kind = %v, want Invalid: C types are unknown", got)
	}
}

// writePackage writes the files of a package in dir/name and returns dir.
func writePackage(t *testing.T, dir, name string, files map[string]string) string {
	t.Helper()
	pkg := filepath.Join(dir, name)
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	for file, src := range files {
		if err := os.WriteFile(filepath.Join(pkg, file), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func childNames(scope Type) map[string]bool {
	names := map[string]bool{}
	for i := 0; i != scope.NumChild(); i++ {
		names[scope.Child(i).Name()] = true
	}
	return names
}

func TestImporterBuildConstraints(t *testing.T) {
	dir := writePackage(t, t.TempDir(), "p", map[string]string{
		"a.go":           "package p\n\nvar A = 1\n",
		"b.go":           "package p\n\nvar B = A\n",
		"ignored.go":     "//go:build ignore\n\npackage p\n\nvar Ignored = 1\n",
		"other_plan9.go": "package p\n\nvar Plan9 = 1\n",
		"a_test.go":      "package p\n\nvar InTest = 1\n",
		"x_test.go":      "package p_test\n\nvar External = 1\n",
		"cgo.go":         "package p\n\nimport \"C\"\n\nvar Cgo = 1\n",
		"README.md":      "not go\n",
	})
	if runtime.GOOS == "plan9" {
		t.Skip("plan9 files are part of the package on plan9")
	}

	imp := newTestImporter(t)
	scope, err := imp.Import("./p", dir)
	if err != nil {
		t.Fatal(err)
	}

	names := childNames(scope)
	for _, name := range []string{"A", "B"} {
		if !names[name] {
			t.Errorf("%s is missing", name)
		}
	}
	for _, name := range []string{"Ignored", "Plan9", "InTest", "External"} {
		if names[name] {
			t.Errorf("%s is excluded by the build but was parsed", name)
		}
	}
	// Files using cgo are part of the package when cgo is enabled.
	if names["Cgo"] != build.Default.CgoEnabled {
		t.Errorf("Cgo parsed = %v, cgo enabled = %v", names["Cgo"], build.Default.CgoEnabled)
	}
}

func TestImporterRelativeSrc(t *testing.T) {
	dir := writePackage(t, t.TempDir(), "sub", map[string]string{
		"a.go": "package other\n\ntype T struct{ A int }\n",
	})
	imp := newTestImporter(t)

	// The package name does not have to match the directory.
	name, goroot := imp.ImportName("./sub", dir)
	if name != "other" || goroot {
		t.Errorf("ImportName = %q, %v, want other, false", name, goroot)
	}
	scope, err := imp.Import("./sub", dir)
	if err != nil {
		t.Fatal(err)
	}
	if scope.Name() != "other" {
		t.Errorf("Name() = %q, want other", scope.Name())
	}
	again, err := imp.Import("../sub", filepath.Join(dir, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	if again != scope {
		t.Error("the same directory reached by another path was parsed again")
	}
}

func TestImporterBrokenPackages(t *testing.T) {
	dir := t.TempDir()
	writePackage(t, dir, "syntax", map[string]string{
		"a.go": "package p\n\nfunc {\n",
	})
	writePackage(t, dir, "mixed", map[string]string{
		"a.go": "package a\n",
		"b.go": "package b\n",
	})
	writePackage(t, dir, "empty", map[string]string{
		"README.md": "no Go here\n",
	})

	for _, name := range []string{"syntax", "mixed", "empty", "missing"} {
		var errs []error
		imp := NewImporter(ErrorHandler(func(err error) {
			errs = append(errs, err)
		}))
		scope, err := imp.Import("./"+name, dir)
		if err == nil || scope != nil {
			t.Errorf("%s: Import = %v, %v, want an error", name, scope, err)
		}
		if len(errs) == 0 {
			t.Errorf("%s: the error handler was not called", name)
		}
	}
}

func TestImporterDotImportError(t *testing.T) {
	var errs []error
	imp := NewImporter(ErrorHandler(func(err error) {
		errs = append(errs, err)
	}))
	scope, err := imp.ImportSource("dot", []byte(`package a
import . "example.com/does/not/exist"
var A = 1
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(errs) == 0 {
		t.Error("the error handler was not called")
	}
	// The rest of the file is still parsed.
	if _, ok := scope.ChildByName("A"); !ok {
		t.Error("A is missing")
	}
}

func TestImporterImportPackageCache(t *testing.T) {
	imp := NewImporter()
	pkgs, err := goparser.ParseDir(imp.FileSet(), "testdata/kind", nil, goparser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	a, err := imp.ImportPackage("example.com/kind", pkgs["a"])
	if err != nil {
		t.Fatal(err)
	}
	b, err := imp.ImportPackage("example.com/kind", pkgs["a"])
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Error("ImportPackage is not cached by path")
	}
}

func TestImporterFailuresReportedOnce(t *testing.T) {
	var errs []error
	imp := NewImporter(ErrorHandler(func(err error) {
		errs = append(errs, err)
	}))
	scope, err := imp.ImportSource("_", []byte(`package a
import pkg "example.com/does/not/exist"
var v pkg.Type
`))
	if err != nil {
		t.Fatal(err)
	}
	v := child(t, scope, "v").Declaration()
	for i := 0; i != 100; i++ {
		v.Kind()
		v.NumField()
		v.MethodByName("M")
	}
	for i := 0; i != 10; i++ {
		imp.Import("example.com/does/not/exist", "")
		imp.ImportName("example.com/does/not/exist", "")
	}
	// Once when finding the package and once for the import declaration.
	if len(errs) == 0 || len(errs) > 2 {
		t.Errorf("%d errors reported, want 1 or 2: %v", len(errs), errs)
	}
}
