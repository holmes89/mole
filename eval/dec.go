package eval

import (
	"errors"

	"github.com/holmes89/mole/ast"
	"github.com/holmes89/mole/env"
	"github.com/holmes89/mole/value"
)

// ExecDec runs a declaration, defines its names in en, and returns them in order.
func ExecDec(d ast.Dec, en *env.Env) ([]Binding, error) {
	switch x := d.(type) {
	case *ast.ValDec:
		v, err := Eval(x.Expr, en)
		if err != nil {
			return nil, err
		}
		bs, ok := Match(x.Pat, v, en)
		if !ok {
			return nil, &value.Raise{Exn: value.ExnBind}
		}
		for _, b := range bs {
			en.Define(b.Name, b.Value)
		}
		return bs, nil
	case *ast.FunDec:
		// The closure's Env is en itself, so the function can call itself.
		c := &Closure{Arms: ast.FunToFn(x).(*ast.Fn).Arms, Env: en}
		en.Define(x.Name, c)
		return []Binding{{Name: x.Name, Value: c}}, nil
	}
	return nil, errors.New("declaration not supported")
}
