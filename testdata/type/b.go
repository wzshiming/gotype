package a

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"time"
)

// Name:"MyStringer"
// Kind:"Interface"
type MyStringer fmt.Stringer

// Name:"a" Value:""
// To:"Declaration" Kind:"Interface" NumMethod:"1" NumField:"2" String:"interface{Stringer; MyString}"
// To:"Declaration,MethodByName:String,Declaration" String:"func() (_)" Value:""
var a = (interface {
	fmt.Stringer
	MyString() string
})(nil)

// Name:"b" Value:""
// To:"Declaration" Kind:"Struct" String:"struct{fmt.Stringer; String string `s:\"\"`}"
// To:"Declaration,MethodByName:String,Declaration" String:"func() (_)" Value:""
var b = struct {
	fmt.Stringer
	String string `s:""`
}{}

// Name:"c" Value:""
// To:"Declaration" Kind:"Map" String:"map[string]int" Value:""
// To:"Declaration,Key" Kind:"String"
// To:"Declaration,Elem" Kind:"Int"
var c = map[string]int{
	"S": 1,
}

// Name:"d" Value:""
// To:"Declaration" Kind:"Slice" String:"[]int" Value:""
// To:"Declaration,Elem" Kind:"Int"
var d = make([]int, 10)

// Name:"e" Value:""
// To:"Declaration" Kind:"Array" Len:"8" String:"[8]byte" Value:""
// To:"Declaration,Elem" Kind:"Byte"
var e = [8]byte{}

// Name:"s" Value:""
// Kind:"Interface" NumMethod:"1" String:"s" Value:""
type s fmt.Stringer

// Name:"t" Value:""
// Kind:"Struct" NumField:"3" String:"t" Value:""
type t time.Time

// Name:"v" Value:""
// Kind:"Map" String:"v" Value:""
// To:"Key" String:"string"
// To:"Elem" String:"[]string"
type v url.Values

// Name:"l" Value:""
// String:"l" Kind:"Slice" Value:""
// To:"Elem" String:"byte"
type l json.RawMessage

// Name:"w" Value:""
// String:"w" Kind:"Func" Value:""
type w filepath.WalkFunc
