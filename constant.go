package gotype

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"strings"
)

func constantEval(expr ast.Node, iota int64, info *infoFile) (r constant.Value, err error) {
	switch t := expr.(type) {
	case *ast.BasicLit:
		r = constant.MakeFromLiteral(t.Value, t.Kind, 0)
		if r.Kind() == constant.Unknown {
			return nil, fmt.Errorf("invalid literal %s", t.Value)
		}
		return r, nil
	case *ast.UnaryExpr:
		x, err := constantEval(t.X, iota, info)
		if err != nil {
			return nil, err
		}
		r, err = constantUnaryOp(t.Op, x)
		if err != nil {
			return nil, err
		}
		return r, nil
	case *ast.BinaryExpr:
		x, err := constantEval(t.X, iota, info)
		if err != nil {
			return nil, err
		}
		y, err := constantEval(t.Y, iota, info)
		if err != nil {
			return nil, err
		}
		r, err = constantBinaryOp(t.Op, x, y)
		if err != nil {
			return nil, err
		}
		return r, nil
	case *ast.Ident:
		if t.Name == "iota" {
			r = constant.MakeInt64(iota)
			return r, nil
		}
		if val, ok := info.GetPkgOrType(t.Name); ok && val.Kind() == Declaration {
			return constantParse(val.Value())
		}
		switch t.Name {
		case "true":
			return constant.MakeBool(true), nil
		case "false":
			return constant.MakeBool(false), nil
		}
		return nil, fmt.Errorf("undefined ident %s", t.Name)
	case *ast.ParenExpr:
		r, err = constantEval(t.X, iota, info)
		if err != nil {
			return nil, err
		}
		return r, nil
	case *ast.CallExpr:
		// Conversions such as float64(x) keep the value of x.
		if len(t.Args) == 0 {
			return nil, fmt.Errorf("undefined call")
		}
		r, err = constantEval(t.Args[0], iota, info)
		if err != nil {
			return nil, err
		}
		return r, nil
	}
	return nil, fmt.Errorf("undefined expr")
}

// constantParse parses the string returned by constant.Value.ExactString,
// which is how the value of a constant is stored, back into a value.
func constantParse(s string) (constant.Value, error) {
	switch s {
	case "":
		return nil, fmt.Errorf("empty constant")
	case "true":
		return constant.MakeBool(true), nil
	case "false":
		return constant.MakeBool(false), nil
	}

	switch s[0] {
	case '(':
		// Complex numbers are written as "(re + imi)".
		re, im, ok := strings.Cut(strings.TrimSuffix(s[1:], ")"), " + ")
		if !ok || !strings.HasSuffix(im, "i") {
			return nil, fmt.Errorf("invalid constant %s", s)
		}
		x, err := constantParse(re)
		if err != nil {
			return nil, err
		}
		y, err := constantParse(strings.TrimSuffix(im, "i"))
		if err != nil {
			return nil, err
		}
		return constantBinaryOp(token.ADD, x, constant.MakeImag(y))
	case '"', '`':
		return constantLiteral(s, token.STRING)
	case '\'':
		return constantLiteral(s, token.CHAR)
	case '-':
		x, err := constantParse(s[1:])
		if err != nil {
			return nil, err
		}
		return constantUnaryOp(token.SUB, x)
	}

	// Rational numbers are written as "a/b".
	if i := strings.IndexByte(s, '/'); i != -1 {
		x, err := constantParse(s[:i])
		if err != nil {
			return nil, err
		}
		y, err := constantParse(s[i+1:])
		if err != nil {
			return nil, err
		}
		return constantBinaryOp(token.QUO, x, y)
	}

	if r, err := constantLiteral(s, token.INT); err == nil {
		return r, nil
	}
	return constantLiteral(s, token.FLOAT)
}

func constantLiteral(s string, tok token.Token) (constant.Value, error) {
	r := constant.MakeFromLiteral(s, tok, 0)
	if r.Kind() == constant.Unknown {
		return nil, fmt.Errorf("invalid constant %s", s)
	}
	return r, nil
}

func constantUnaryOp(op token.Token, y constant.Value) (r constant.Value, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("%v", x)
		}
	}()

	r = constant.UnaryOp(op, y, 0)
	return r, nil
}

func constantBinaryOp(op token.Token, x, y constant.Value) (r constant.Value, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("%v", x)
		}
	}()
	switch op {
	case token.SHL, token.SHR:
		n, _ := constant.Uint64Val(y)
		r = constant.Shift(x, op, uint(n))
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		r = constant.MakeBool(constant.Compare(x, op, y))
	default:
		r = constant.BinaryOp(x, op, y)
	}
	return r, nil
}
