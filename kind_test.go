package gotype

import (
	"testing"
)

func TestKindString(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{Invalid, "Invalid"},
		{Bool, "Bool"},
		{Int, "Int"},
		{Uintptr, "Uintptr"},
		{Complex128, "Complex128"},
		{String, "String"},
		{Byte, "Byte"},
		{Rune, "Rune"},
		{Error, "Error"},
		{Array, "Array"},
		{Chan, "Chan"},
		{Func, "Func"},
		{Interface, "Interface"},
		{Map, "Map"},
		{Ptr, "Ptr"},
		{Slice, "Slice"},
		{Struct, "Struct"},
		{Field, "Field"},
		{Scope, "Scope"},
		{Declaration, "Declaration"},
		{TypeParam, "TypeParam"},
		{Kind(200), "Kind(200)"},
	}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, want %q", tt.kind, got, tt.want)
		}
	}
}

func TestPredeclaredTypes(t *testing.T) {
	// Every basic kind has a predeclared type of the same name.
	for k := predeclaredTypesBeg + 1; k != predeclaredTypesEnd; k++ {
		name := newTypeBuiltin(k, "").Name()
		if predeclaredTypes[name] != k {
			t.Errorf("predeclared type %q is %v, want %v", name, predeclaredTypes[name], k)
		}
	}
	if len(predeclaredTypes) != int(predeclaredTypesEnd-predeclaredTypesBeg-1) {
		t.Errorf("%d predeclared types", len(predeclaredTypes))
	}
}

func TestChanDirString(t *testing.T) {
	tests := []struct {
		dir  ChanDir
		want string
	}{
		{RecvDir, "RecvDir"},
		{SendDir, "SendDir"},
		{BothDir, "BothDir"},
		{ChanDir(0), "ChanDir(0)"},
	}
	for _, tt := range tests {
		if got := tt.dir.String(); got != tt.want {
			t.Errorf("ChanDir(%d).String() = %q, want %q", tt.dir, got, tt.want)
		}
	}
}

func TestBuiltinFuncString(t *testing.T) {
	tests := map[string]string{
		"len":     "builtinfuncInt",
		"new":     "builtinfuncPtrItem",
		"append":  "builtinfuncItem",
		"recover": "builtinfuncInterface",
		"panic":   "builtinfuncVoid",
	}
	for name, want := range tests {
		if got := builtinFunc[name].String(); got != want {
			t.Errorf("builtinFunc[%q].String() = %q, want %q", name, got, want)
		}
	}
}
