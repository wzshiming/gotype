package main

import (
	"bytes"
	"flag"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/wzshiming/gotype"
)

var update = flag.Bool("update", false, "update the golden files")

func TestGenerateGolden(t *testing.T) {
	got, err := generate(gotype.NewImporter(), "./testdata/sample", "", "")
	if err != nil {
		t.Fatal(err)
	}

	golden := filepath.Join("testdata", "sample.golden")
	if *update {
		if err := os.WriteFile(golden, got, 0o666); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("generated source differs from %s (run go test -update to refresh):\n%s", golden, got)
	}
}

func TestGenerateNames(t *testing.T) {
	got, err := generate(gotype.NewImporter(), "./testdata/sample", "renamed", "out.go")
	if err != nil {
		t.Fatal(err)
	}

	f, err := parser.ParseFile(token.NewFileSet(), "out.go", got, parser.ParseComments)
	if err != nil {
		t.Fatalf("generated source does not parse: %v\n%s", err, got)
	}
	if f.Name.Name != "renamed" {
		t.Errorf("package name = %q, want %q", f.Name.Name, "renamed")
	}
	for _, s := range [][]byte{
		[]byte(`//go:generate pkgimport -p renamed -i ./testdata/sample -o out.go`),
		[]byte(`Version = origin.Version`),
		[]byte(`ErrNotFound = origin.ErrNotFound`),
		[]byte(`Point = origin.Point`),
		[]byte(`Shape = origin.Shape`),
		[]byte(`NewPoint = origin.NewPoint`),
		[]byte(`Distance = origin.Distance`),
	} {
		if !bytes.Contains(got, s) {
			t.Errorf("generated source does not contain %q", s)
		}
	}
	for _, s := range [][]byte{
		[]byte(`unexported`),
		[]byte(`notFound`),
		[]byte(`abs`),
	} {
		if bytes.Contains(got, s) {
			t.Errorf("generated source contains unexported %q", s)
		}
	}
}

func TestGenerateStdlib(t *testing.T) {
	got, err := generate(gotype.NewImporter(), "mime", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "mime.go", got, 0); err != nil {
		t.Fatalf("generated source does not parse: %v\n%s", err, got)
	}
	for _, s := range [][]byte{
		[]byte(`package mime`),
		[]byte(`origin "mime"`),
		[]byte(`TypeByExtension = origin.TypeByExtension`),
		[]byte(`WordEncoder = origin.WordEncoder`),
	} {
		if !bytes.Contains(got, s) {
			t.Errorf("generated source does not contain %q", s)
		}
	}
}

func TestGenerateError(t *testing.T) {
	_, err := generate(gotype.NewImporter(), "./testdata/does-not-exist", "", "")
	if err == nil {
		t.Fatal("expected an error for a missing package")
	}
}

func TestComment(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"", ""},
		{"One line\n", "// One line"},
		{"First\nSecond\n", "// First\n// Second"},
		{"  indented\n", "// indented"},
		{"// already\n", "// already"},
	}
	for _, tt := range tests {
		if got := comment(tt.in); got != tt.want {
			t.Errorf("comment(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
