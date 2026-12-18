package b

import (
	"github.com/wzshiming/gotype/testdata/defined/a"
)

// Name:"Alias" PkgPath:"github.com/wzshiming/gotype/testdata/defined/a" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
type Alias = a.A

// Name:"Named" PkgPath:"github.com/wzshiming/gotype/testdata/defined/a" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
type Named a.A

// Name:"Iface" PkgPath:"github.com/wzshiming/gotype/testdata/defined/a" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
type Iface a.I

// Name:"Local" PkgPath:"github.com/wzshiming/gotype/testdata/defined/b" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
// To:"FieldByName:Field" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
// To:"FieldByName:Field,Elem" Name:"A" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/a"
// To:"FieldByName:Ptr,Elem" DefinedPkgPath:""
// To:"FieldByName:Ptr,Elem,Elem" Name:"A" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/a"
// To:"FieldByName:Alias,Elem" Name:"Alias" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
// To:"FieldByName:Named,Elem" Name:"Named" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
// To:"FieldByName:Int,Elem" Name:"int" DefinedPkgPath:""
// To:"FieldByName:A" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
// To:"FieldByName:A,Elem" Name:"A" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/a"
type Local struct {
	Field a.A
	Ptr   *a.A
	Alias Alias
	Named Named
	Int   int
	a.A
}

// Name:"Func" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
// To:"Declaration,In:0" Name:"x" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
// To:"Declaration,In:0,Declaration" Name:"Alias" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
// To:"Declaration,Out:0,Declaration" Name:"A" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/a"
func Func(x Alias) (y a.A) {
	return
}

// Name:"Var" DefinedPkgPath:"github.com/wzshiming/gotype/testdata/defined/b"
var Var = a.F
