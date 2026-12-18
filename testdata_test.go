package gotype

import (
	"fmt"
	"go/token"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The packages under testdata describe the expected results in the doc
// comments of their declarations. Each line of a doc comment that is made of
// key:"value" pairs is an assertion about the declaration, for example:
//
//	// Name:"Struct" NumField:"3"
//	// To:"Field:0,Elem" Name:"string"
//
// "To" moves from the declaration to another type, through a comma separated
// list of methods to call (see testdataNavigate). Every other key names a
// method of Type whose result must equal the value (see testdataChecks).
// Lines that are not made of such pairs are ignored.

func TestTestdata(t *testing.T) {
	var testpath = []string{
		"github.com/wzshiming/gotype/testdata/value",
		"github.com/wzshiming/gotype/testdata/kind",
		"github.com/wzshiming/gotype/testdata/type",
		"github.com/wzshiming/gotype/testdata/pkg",
		"github.com/wzshiming/gotype/testdata/generics",
		"github.com/wzshiming/gotype/testdata/defined/b",
		"./testdata/value",
		"./testdata/kind",
		"./testdata/type",
		"./testdata/pkg",
		"./testdata/generics",
	}
	for _, src := range testpath {
		t.Run(src, func(t *testing.T) {
			testTestdataPackage(t, src)
		})
	}
}

func testTestdataPackage(t *testing.T, src string) {
	imp := newTestImporter(t)
	scope, err := imp.Import(src, "")
	if err != nil {
		t.Fatal(err)
	}
	fset := imp.FileSet()
	num := scope.NumChild()
	if num == 0 {
		t.Fatal("no declarations found")
	}
	for i := 0; i != num; i++ {
		testTestdataType(t, fset, scope.Child(i))
	}
}

var testdataChecks = map[string]func(Type) string{
	"Value":          func(v Type) string { return v.Value() },
	"Name":           func(v Type) string { return v.Name() },
	"PkgPath":        func(v Type) string { return v.PkgPath() },
	"DefinedPkgPath": func(v Type) string { return v.DefinedPkgPath() },
	"String":         func(v Type) string { return v.String() },
	"Kind":           func(v Type) string { return v.Kind().String() },
	"Tag":            func(v Type) string { return string(v.Tag()) },
	"Len":            func(v Type) string { return strconv.Itoa(v.Len()) },
	"ChanDir":        func(v Type) string { return v.ChanDir().String() },
	"IsVariadic":     func(v Type) string { return strconv.FormatBool(v.IsVariadic()) },
	"IsAnonymous":    func(v Type) string { return strconv.FormatBool(v.IsAnonymous()) },
	"NumChild":       func(v Type) string { return strconv.Itoa(v.NumChild()) },
	"NumMethod":      func(v Type) string { return strconv.Itoa(v.NumMethod()) },
	"NumIn":          func(v Type) string { return strconv.Itoa(v.NumIn()) },
	"NumOut":         func(v Type) string { return strconv.Itoa(v.NumOut()) },
	"NumField":       func(v Type) string { return strconv.Itoa(v.NumField()) },
	"NumTypeParam":   func(v Type) string { return strconv.Itoa(v.NumTypeParam()) },
}

func testTestdataType(t *testing.T, fset *token.FileSet, decl Type) {
	t.Helper()
	pos := fset.Position(decl.Origin().Pos())

	for _, line := range strings.Split(decl.Doc().Text(), "\n") {
		keys, ok := testdataKeys(line)
		if !ok {
			continue
		}
		tag := reflect.StructTag(line)

		v := decl
		if to, ok := tag.Lookup("To"); ok {
			var err error
			v, err = testdataNavigate(v, to)
			if err != nil {
				t.Errorf("%s: %s: To:%q: %v", pos, decl.Name(), to, err)
				continue
			}
		}

		for _, key := range keys {
			if key == "To" {
				continue
			}
			check, ok := testdataChecks[key]
			if !ok {
				t.Errorf("%s: %s: unknown key %q in %q", pos, decl.Name(), key, line)
				continue
			}
			want, _ := tag.Lookup(key)
			got, err := testdataCall(v, check)
			if err != nil {
				t.Errorf("%s: %s: %s: %v", pos, decl.Name(), key, err)
				continue
			}
			if got != want {
				t.Errorf("%s: %s: %s = %q, want %q", pos, decl.Name(), key, got, want)
			}
		}
	}
}

// testdataNavigate follows a "To" path such as "Declaration,Field:0,Elem".
func testdataNavigate(v Type, path string) (Type, error) {
	for _, step := range strings.Split(path, ",") {
		method, arg := step, ""
		if i := strings.IndexByte(step, ':'); i != -1 {
			method, arg = step[:i], step[i+1:]
		}

		index := func(num func() int) (int, error) {
			i, err := strconv.Atoi(arg)
			if err != nil {
				return 0, fmt.Errorf("%s: invalid index %q", step, arg)
			}
			if n := num(); i < 0 || i >= n {
				return 0, fmt.Errorf("%s: index out of range [0, %d)", step, n)
			}
			return i, nil
		}
		byName := func(lookup func(string) (Type, bool)) (Type, error) {
			if arg == "" {
				return nil, fmt.Errorf("%s: missing name", step)
			}
			t, ok := lookup(arg)
			if !ok {
				return nil, fmt.Errorf("%s: not found", step)
			}
			return t, nil
		}

		var err error
		switch method {
		case "Elem":
			v = v.Elem()
		case "Declaration":
			v = v.Declaration()
		case "Key":
			v = v.Key()
		case "Constraint":
			v = v.Constraint()
		case "In":
			var i int
			if i, err = index(v.NumIn); err == nil {
				v = v.In(i)
			}
		case "Out":
			var i int
			if i, err = index(v.NumOut); err == nil {
				v = v.Out(i)
			}
		case "Field":
			var i int
			if i, err = index(v.NumField); err == nil {
				v = v.Field(i)
			}
		case "Method":
			var i int
			if i, err = index(v.NumMethod); err == nil {
				v = v.Method(i)
			}
		case "Child":
			var i int
			if i, err = index(v.NumChild); err == nil {
				v = v.Child(i)
			}
		case "TypeParam":
			var i int
			if i, err = index(v.NumTypeParam); err == nil {
				v = v.TypeParam(i)
			}
		case "FieldByName":
			v, err = byName(v.FieldByName)
		case "MethodByName":
			v, err = byName(v.MethodByName)
		case "ChildByName":
			v, err = byName(v.ChildByName)
		default:
			err = fmt.Errorf("unknown step %q", step)
		}
		if err != nil {
			return nil, err
		}
		if v == nil {
			return nil, fmt.Errorf("%s: got nil", step)
		}
	}
	return v, nil
}

// testdataCall calls check, turning a panic into an error.
func testdataCall(v Type, check func(Type) string) (s string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return check(v), nil
}

// testdataKeys returns the keys of line if it is entirely made of
// key:"value" pairs separated by spaces, as in a struct tag.
func testdataKeys(line string) ([]string, bool) {
	var keys []string
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			break
		}
		i := 0
		for i < len(line) && line[i] > ' ' && line[i] != ':' && line[i] != '"' {
			i++
		}
		if i == 0 || i+1 >= len(line) || line[i] != ':' || line[i+1] != '"' {
			return nil, false
		}
		key := line[:i]
		line = line[i+1:]

		// Scan the quoted value.
		i = 1
		for i < len(line) && line[i] != '"' {
			if line[i] == '\\' {
				i++
			}
			i++
		}
		if i >= len(line) {
			return nil, false
		}
		if _, err := strconv.Unquote(line[:i+1]); err != nil {
			return nil, false
		}
		line = line[i+1:]
		keys = append(keys, key)
	}
	return keys, len(keys) != 0
}

func TestTestdataKeys(t *testing.T) {
	tests := []struct {
		line string
		keys []string
	}{
		{``, nil},
		{`Generic type with constraint`, nil},
		{`Name:"a"`, []string{"Name"}},
		{`Name:"a" Value:""`, []string{"Name", "Value"}},
		{`To:"Field:0" Tag:"json:\"name\""`, []string{"To", "Tag"}},
		{`Name:"a" trailing`, nil},
		{`Name:"unterminated`, nil},
	}
	for _, tt := range tests {
		keys, ok := testdataKeys(tt.line)
		if ok != (tt.keys != nil) {
			t.Errorf("testdataKeys(%q) ok = %v", tt.line, ok)
			continue
		}
		if !reflect.DeepEqual(keys, tt.keys) {
			t.Errorf("testdataKeys(%q) = %q, want %q", tt.line, keys, tt.keys)
		}
	}

	// Every check must be a method of Type, so that the keys stay in sync.
	typ := reflect.TypeOf((*Type)(nil)).Elem()
	var names []string
	for name := range testdataChecks {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if _, ok := typ.MethodByName(name); !ok {
			t.Errorf("check %q is not a method of Type", name)
		}
	}
}
