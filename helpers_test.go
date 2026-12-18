package gotype

import (
	"testing"
)

// parseSource parses src as a single Go file and returns its scope.
func parseSource(t testing.TB, src string) Type {
	t.Helper()
	imp := newTestImporter(t)
	typ, err := imp.ImportSource("_", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return typ
}

// importPath imports the package with the given import path.
func importPath(t testing.TB, path string) Type {
	t.Helper()
	imp := newTestImporter(t)
	typ, err := imp.Import(path, "")
	if err != nil {
		t.Fatal(err)
	}
	return typ
}

// newTestImporter returns an importer that fails the test on any error.
func newTestImporter(t testing.TB) *Importer {
	return NewImporter(
		WithCommentLocator(),
		ErrorHandler(func(err error) {
			t.Error(err)
		}),
	)
}

// child returns the child of scope with the given name or fails the test.
func child(t testing.TB, scope Type, name string) Type {
	t.Helper()
	v, ok := scope.ChildByName(name)
	if !ok {
		t.Fatalf("%s not found in %s", name, scope)
	}
	return v
}

// expectPanic fails the test if f does not panic.
func expectPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: expected a panic", name)
		}
	}()
	f()
}
