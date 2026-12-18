package a

// String:"Struct" NumField:"3" NumMethod:"1"
// To:"FieldByName:Name" Tag:"json:\"name\""
// To:"Field:0" Tag:"json:\"name\""
// To:"Field:0,Elem" Name:"string"
// To:"FieldByName:Age" Tag:"json:\"age\""
// To:"FieldByName:Msg,Elem,FieldByName:Msg2" Tag:"json:\"msg\""
// To:"FieldByName:Msg2" Tag:"json:\"msg\""
// To:"Field:1" Tag:"json:\"age\""
// To:"Field:1,Elem" Name:"int"
// To:"MethodByName:String" Name:"String"
// To:"Method:0" Name:"String"
// To:"MethodByName:Message1" Name:"Message1"
// To:"MethodByName:Message2" Name:"Message2"
type Struct struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	Msg
}

func (s *Struct) String() string {
	return ""
}

type Msg struct {
	Msg2 string `json:"msg"`
}

func (Msg) Message1() string {
	return ""
}
func (Msg) Message2() string {
	return ""
}

// Embedding through a pointer: the field is named after the type, and the
// fields and methods of the embedded type are promoted.
// Kind:"Struct" NumField:"2" NumMethod:"0"
// To:"Field:0" Name:"Msg" IsAnonymous:"true" String:"*Msg"
// To:"Field:1" Name:"Struct" IsAnonymous:"true" String:"Struct"
// To:"FieldByName:Msg2" Name:"Msg2" Tag:"json:\"msg\""
// To:"FieldByName:Age" Name:"Age"
// To:"MethodByName:Message1" Name:"Message1"
// To:"MethodByName:String" Name:"String"
type PtrEmbed struct {
	*Msg
	Struct
}

// Embedding a non-struct type.
// Kind:"Struct" NumField:"1"
// To:"Field:0" Name:"Int" IsAnonymous:"true"
// To:"FieldByName:Int" Name:"Int"
// To:"MethodByName:Double" Name:"Double"
type IntEmbed struct {
	Int
}

// Kind:"Int"
type Int int

func (i Int) Double() Int {
	return i * 2
}

// A shallower field wins over a deeper one.
// To:"FieldByName:Msg2" String:"Msg2 int"
type Shallow struct {
	Struct
	Msg2 int
}

// Recursive embedding must not loop forever.
// Kind:"Struct"
// To:"Field:0" Name:"Recursive" IsAnonymous:"true"
// To:"FieldByName:Value" Name:"Value"
type Recursive struct {
	*Recursive
	Value int
}

// Name:"Variadic"
// To:"Declaration" Kind:"Func" NumIn:"2" NumOut:"1" IsVariadic:"true" String:"func(format, args...) (_)"
// To:"Declaration,In:1" Name:"args" String:"args"
// To:"Declaration,In:1,Declaration" Kind:"Slice" String:"[]interface{}"
func Variadic(format string, args ...interface{}) string {
	return format
}

// To:"Field:0,Elem" Kind:"Chan" ChanDir:"BothDir" String:"chan int"
// To:"Field:1,Elem" Kind:"Chan" ChanDir:"RecvDir" String:"chan<- int"
// To:"Field:2,Elem" Kind:"Chan" ChanDir:"SendDir" String:"<-chan int"
type Chans struct {
	Both chan int
	Send chan<- int
	Recv <-chan int
}
