// Package builtins holds the table of predefined values and their ML types.
package builtins

import (
	"io"

	"github.com/holmes89/mole/value"
)

// ApplyFunc calls an ML function value.
type ApplyFunc func(fn, arg value.Value) (value.Value, error)

type Entry struct {
	Name  string
	Type  string // ML type, used from task 026 on
	Value value.Value
}

func fn(name string, f func(value.Value) (value.Value, error)) value.Builtin {
	return value.Builtin{Name: name, Fn: f}
}

// Table returns every builtin. apply calls an ML function value; print
// writes to out.
func Table(apply ApplyFunc, out io.Writer) []Entry {
	return append([]Entry{
		{"+", "int * int -> int", intOp("+", func(a, b int64) (value.Value, error) { return value.Int(a + b), nil })},
		{"-", "int * int -> int", intOp("-", func(a, b int64) (value.Value, error) { return value.Int(a - b), nil })},
		{"*", "int * int -> int", intOp("*", func(a, b int64) (value.Value, error) { return value.Int(a * b), nil })},
		{"div", "int * int -> int", intOp("div", floorDiv)},
		{"mod", "int * int -> int", intOp("mod", floorMod)},
		{"<", "int * int -> bool", intOp("<", func(a, b int64) (value.Value, error) { return value.Bool(a < b), nil })},
		{">", "int * int -> bool", intOp(">", func(a, b int64) (value.Value, error) { return value.Bool(a > b), nil })},
		{"<=", "int * int -> bool", intOp("<=", func(a, b int64) (value.Value, error) { return value.Bool(a <= b), nil })},
		{">=", "int * int -> bool", intOp(">=", func(a, b int64) (value.Value, error) { return value.Bool(a >= b), nil })},
		{"=", "'a * 'a -> bool", eqOp("=", false)},
		{"<>", "'a * 'a -> bool", eqOp("<>", true)},
		{"^", "string * string -> string", fn("^", concat)},
		{"::", "'a * 'a list -> 'a list", fn("::", cons)},
		{"@", "'a list * 'a list -> 'a list", fn("@", appendLists)},
		{"~", "int -> int", fn("~", func(v value.Value) (value.Value, error) {
			n, err := asInt("~", v)
			return value.Int(-n), err
		})},
		{"not", "bool -> bool", fn("not", func(v value.Value) (value.Value, error) {
			b, ok := v.(value.Bool)
			if !ok {
				return nil, typeError("not", "bool")
			}
			return !b, nil
		})},
		{"size", "string -> int", fn("size", func(v value.Value) (value.Value, error) {
			s, ok := v.(value.Str)
			if !ok {
				return nil, typeError("size", "string")
			}
			return value.Int(len(s)), nil
		})},
		{"hd", "'a list -> 'a", listFn("hd", func(l *value.List) (value.Value, error) {
			if l == nil {
				return nil, &value.Raise{Exn: value.ExnEmpty}
			}
			return l.Head, nil
		})},
		{"tl", "'a list -> 'a list", listFn("tl", func(l *value.List) (value.Value, error) {
			if l == nil {
				return nil, &value.Raise{Exn: value.ExnEmpty}
			}
			return l.Tail, nil
		})},
		{"null", "'a list -> bool", listFn("null", func(l *value.List) (value.Value, error) { return value.Bool(l == nil), nil })},
		{"length", "'a list -> int", listFn("length", func(l *value.List) (value.Value, error) { return value.Int(len(l.Slice())), nil })},
		{"rev", "'a list -> 'a list", listFn("rev", func(l *value.List) (value.Value, error) {
			var r *value.List
			for ; l != nil; l = l.Tail {
				r = &value.List{Head: l.Head, Tail: r}
			}
			return r, nil
		})},
		{"Int.toString", "int -> string", fn("Int.toString", func(v value.Value) (value.Value, error) {
			n, err := asInt("Int.toString", v)
			if err != nil {
				return nil, err
			}
			return value.Str(value.String(value.Int(n))), nil
		})},
		{"Int.abs", "int -> int", fn("Int.abs", func(v value.Value) (value.Value, error) {
			n, err := asInt("Int.abs", v)
			if n < 0 {
				n = -n
			}
			return value.Int(n), err
		})},
		{"Int.min", "int * int -> int", intOp("Int.min", func(a, b int64) (value.Value, error) { return value.Int(min(a, b)), nil })},
		{"Int.max", "int * int -> int", intOp("Int.max", func(a, b int64) (value.Value, error) { return value.Int(max(a, b)), nil })},
		{"String.concat", "string list -> string", listFn("String.concat", stringConcat)},
		{"List.nth", "'a list * int -> 'a", fn("List.nth", nth)},
		{"true", "bool", value.Bool(true)},
		{"false", "bool", value.Bool(false)},
		{"nil", "'a list", (*value.List)(nil)},
		{"Div", "exn", value.ExnDiv},
		{"Match", "exn", value.ExnMatch},
		{"Bind", "exn", value.ExnBind},
		{"Empty", "exn", value.ExnEmpty},
		{"Subscript", "exn", value.ExnSubscript},
		{"Fail", "string -> exn", value.ConFn{Name: "Fail", ID: value.FailID}},
	}, hofEntries(apply, out)...)
}
