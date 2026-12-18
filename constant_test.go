package gotype

import (
	"go/constant"
	"go/token"
	"testing"
)

func TestConstantValue(t *testing.T) {
	const src = `package a

type ByteSize float64

const (
	_           = iota
	KB ByteSize = 1 << (10 * iota)
	MB
	GB
)

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
	_
	Thursday
)

const (
	A, B = iota, iota * 10
	C, D
)

const (
	Int       = 42
	Float     = 1.5
	Imag      = 2i
	Rune      = 'x'
	Str       = "hello"
	Concat    = Str + ", world"
	Paren     = (Int + 1) * 2
	Shift     = Int >> 1
	Mod       = Int % 5
	Div       = Int / 4
	Neg       = -Int
	Not       = !(Int > 0)
	Xor       = Int ^ 0xff
	Converted = float64(Int)
	Typed     int64 = Int * 2
	Big       = 1 << 100
	Bigger    = Big * Big
	Ref       = Big >> 98
)

var notConst = 1
`
	scope := parseSource(t, src)

	tests := []struct {
		name, want string
	}{
		{"KB", "1024"},
		{"MB", "1048576"},
		{"GB", "1073741824"},
		{"Sunday", "0"},
		{"Monday", "1"},
		{"Tuesday", "2"},
		{"Thursday", "4"},
		{"A", "0"},
		{"B", "0"},
		{"C", "1"},
		{"D", "10"},
		{"Int", "42"},
		{"Float", "3/2"},
		{"Imag", "(0 + 2i)"},
		{"Rune", "120"},
		{"Str", `"hello"`},
		{"Concat", `"hello, world"`},
		{"Paren", "86"},
		{"Shift", "21"},
		{"Mod", "2"},
		{"Div", "21/2"},
		{"Neg", "-42"},
		{"Not", "false"},
		{"Xor", "213"},
		{"Converted", "42"},
		{"Typed", "84"},
		{"Big", "1267650600228229401496703205376"},
		{"Bigger", "1606938044258990275541962092341162602522202993782792835301376"},
		{"Ref", "4"},
	}
	for _, tt := range tests {
		v := child(t, scope, tt.name)
		if got := v.Value(); got != tt.want {
			t.Errorf("%s.Value() = %q, want %q", tt.name, got, tt.want)
		}
	}

	// Variables only get a value from basic literals, not from evaluation.
	if got := child(t, scope, "notConst").Value(); got != "1" {
		t.Errorf("notConst.Value() = %q, want %q", got, "1")
	}
}

func TestConstantParse(t *testing.T) {
	values := []constant.Value{
		constant.MakeBool(true),
		constant.MakeBool(false),
		constant.MakeInt64(0),
		constant.MakeInt64(-12),
		constant.MakeUint64(1<<64 - 1),
		constant.MakeFloat64(0.5),
		constant.MakeFloat64(-2.25),
		constant.MakeFromLiteral("0.1", token.FLOAT, 0),
		constant.MakeFromLiteral("1e400", token.FLOAT, 0),
		constant.MakeString(""),
		constant.MakeString("a\nb\t\"c\""),
		constant.MakeString("中文"),
		constant.Shift(constant.MakeInt64(1), token.SHL, 200),
		constant.MakeImag(constant.MakeInt64(2)),
		constant.BinaryOp(constant.MakeFloat64(1.5), token.SUB, constant.MakeImag(constant.MakeFromLiteral("0.1", token.FLOAT, 0))),
	}
	for _, want := range values {
		s := want.ExactString()
		got, err := constantParse(s)
		if err != nil {
			t.Errorf("constantParse(%q): %v", s, err)
			continue
		}
		if !constant.Compare(got, token.EQL, want) {
			t.Errorf("constantParse(%q) = %s, want %s", s, got.ExactString(), s)
		}
	}

	for _, s := range []string{"", "unknown", "abc", `"unterminated`, "1/", "-", "(1)", "(1 + 2)", "(x + 2i)"} {
		if v, err := constantParse(s); err == nil {
			t.Errorf("constantParse(%q) = %v, want an error", s, v)
		}
	}
}

func TestConstantReferences(t *testing.T) {
	const src = `package a

const (
	I        = 2i
	J        = I * 2
	R        = 1.5
	S        = R * 2
	Quote    = "\"q\""
	Quoted   = Quote + "!"
	Rune     = 'a'
	NextRune = Rune + 1
	Yes      = true
	No       = !Yes
)

// Constants defined in terms of each other are invalid: they have no
// value, but evaluating them must not recurse forever.
const (
	Cycle1 = Cycle2 + 1
	Cycle2 = Cycle1 + 1
	Self   = Self
)
`
	scope := parseSource(t, src)
	tests := []struct {
		name, want string
	}{
		{"J", "(0 + 4i)"},
		{"S", "3"},
		{"Quoted", `"\"q\"!"`},
		{"NextRune", "98"},
		{"No", "false"},
		{"Cycle1", ""},
		{"Cycle2", ""},
		{"Self", ""},
	}
	for _, tt := range tests {
		if got := child(t, scope, tt.name).Value(); got != tt.want {
			t.Errorf("%s.Value() = %q, want %q", tt.name, got, tt.want)
		}
	}
}
