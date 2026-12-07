// Package eval evaluates Mole expressions and declarations.
package eval

import (
	"errors"
	"fmt"

	"github.com/holmes89/mole/ast"
	"github.com/holmes89/mole/env"
	"github.com/holmes89/mole/value"
)

// Closure is a function value: fn arms with the environment they close over.
type Closure struct {
	Arms []ast.Arm
	Env  *env.Env
}

// enter matches arg against the arms and returns the chosen body with a new
// frame holding the bindings, or raises Match.
func (c *Closure) enter(arg value.Value) (ast.Expr, *env.Env, error) {
	for _, arm := range c.Arms {
		if bs, ok := Match(arm.Pat, arg, c.Env); ok {
			frame := env.New(c.Env)
			for _, b := range bs {
				frame.Define(b.Name, b.Value)
			}
			return arm.Body, frame, nil
		}
	}
	return nil, nil, &value.Raise{Exn: value.ExnMatch}
}

// Eval evaluates e in en. It is a loop: tail positions assign a new e (and
// en) and continue, so tail calls do not grow the Go stack.
func Eval(e ast.Expr, en *env.Env) (value.Value, error) {
	for {
		switch x := e.(type) {
		case *ast.IntLit:
			return value.Int(x.Value), nil
		case *ast.StrLit:
			return value.Str(x.Value), nil
		case *ast.Var:
			v, ok := en.Get(x.Name)
			if !ok {
				return nil, fmt.Errorf("unbound variable: %s", x.Name)
			}
			return v, nil
		case *ast.Con:
			v, ok := en.Get(x.Name)
			if !ok {
				return nil, fmt.Errorf("unbound constructor: %s", x.Name)
			}
			return v, nil
		case *ast.Tuple:
			if len(x.Elems) == 0 {
				return value.Unit{}, nil
			}
			vs, err := evalAll(x.Elems, en)
			if err != nil {
				return nil, err
			}
			return value.Tuple(vs), nil
		case *ast.List:
			vs, err := evalAll(x.Elems, en)
			if err != nil {
				return nil, err
			}
			return value.FromSlice(vs), nil
		case *ast.If:
			b, err := evalBool(x.Cond, en, "if")
			if err != nil {
				return nil, err
			}
			if b {
				e = x.Then
			} else {
				e = x.Else
			}
		case *ast.AndAlso:
			b, err := evalBool(x.L, en, "andalso")
			if err != nil || !b {
				return value.Bool(false), err
			}
			e = x.R
		case *ast.OrElse:
			b, err := evalBool(x.L, en, "orelse")
			if err != nil || b {
				return value.Bool(true), err
			}
			e = x.R
		case *ast.Seq:
			for _, s := range x.Exprs[:len(x.Exprs)-1] {
				if _, err := Eval(s, en); err != nil {
					return nil, err
				}
			}
			e = x.Exprs[len(x.Exprs)-1]
		case *ast.App:
			f, err := Eval(x.Fn, en)
			if err != nil {
				return nil, err
			}
			arg, err := Eval(x.Arg, en)
			if err != nil {
				return nil, err
			}
			c, ok := f.(*Closure)
			if !ok {
				return Apply(f, arg)
			}
			body, frame, err := c.enter(arg)
			if err != nil {
				return nil, err
			}
			e, en = body, frame
		case *ast.Fn:
			return &Closure{Arms: x.Arms, Env: en}, nil
		case *ast.Let:
			frame := env.New(en)
			for _, d := range x.Decs {
				if _, err := ExecDec(d, frame); err != nil {
					return nil, err
				}
			}
			for _, b := range x.Body[:len(x.Body)-1] {
				if _, err := Eval(b, frame); err != nil {
					return nil, err
				}
			}
			e, en = x.Body[len(x.Body)-1], frame
		default:
			return nil, errors.New("not supported yet")
		}
	}
}

// Apply calls a function value with one argument.
func Apply(fn, arg value.Value) (value.Value, error) {
	switch f := fn.(type) {
	case value.Builtin:
		return f.Fn(arg)
	case value.ConFn:
		return value.Con{Name: f.Name, ID: f.ID, Arg: arg}, nil
	case *Closure:
		body, frame, err := f.enter(arg)
		if err != nil {
			return nil, err
		}
		return Eval(body, frame)
	}
	return nil, errors.New("not a function")
}

func evalAll(es []ast.Expr, en *env.Env) ([]value.Value, error) {
	vs := make([]value.Value, len(es))
	for i, e := range es {
		v, err := Eval(e, en)
		if err != nil {
			return nil, err
		}
		vs[i] = v
	}
	return vs, nil
}

func evalBool(e ast.Expr, en *env.Env, what string) (bool, error) {
	v, err := Eval(e, en)
	if err != nil {
		return false, err
	}
	b, ok := v.(value.Bool)
	if !ok {
		return false, fmt.Errorf("%s: expected bool", what)
	}
	return bool(b), nil
}
