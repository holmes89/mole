package builtins

import (
	"errors"
	"fmt"
	"strings"

	"github.com/holmes89/mole/value"
)

func typeError(name, want string) error { return fmt.Errorf("%s: expected %s", name, want) }

func asInt(name string, v value.Value) (int64, error) {
	n, ok := v.(value.Int)
	if !ok {
		return 0, typeError(name, "int")
	}
	return int64(n), nil
}

func pair(v value.Value) (value.Value, value.Value, bool) {
	t, ok := v.(value.Tuple)
	if !ok || len(t) != 2 {
		return nil, nil, false
	}
	return t[0], t[1], true
}

func asList(v value.Value) (*value.List, bool) {
	l, ok := v.(*value.List)
	return l, ok
}

// intOp is a builtin taking int * int.
func intOp(name string, f func(a, b int64) (value.Value, error)) value.Builtin {
	return fn(name, func(v value.Value) (value.Value, error) {
		x, y, ok := pair(v)
		a, okA := x.(value.Int)
		b, okB := y.(value.Int)
		if !ok || !okA || !okB {
			return nil, typeError(name, "int * int")
		}
		return f(int64(a), int64(b))
	})
}

func listFn(name string, f func(*value.List) (value.Value, error)) value.Builtin {
	return fn(name, func(v value.Value) (value.Value, error) {
		l, ok := asList(v)
		if !ok {
			return nil, typeError(name, "a list")
		}
		return f(l)
	})
}

// floorDiv and floorMod round toward negative infinity.
func floorDiv(a, b int64) (value.Value, error) {
	if b == 0 {
		return nil, &value.Raise{Exn: value.ExnDiv}
	}
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return value.Int(q), nil
}

func floorMod(a, b int64) (value.Value, error) {
	if b == 0 {
		return nil, &value.Raise{Exn: value.ExnDiv}
	}
	m := a % b
	if m != 0 && ((m < 0) != (b < 0)) {
		m += b
	}
	return value.Int(m), nil
}

var errCompareFunctions = errors.New("cannot compare functions")

// Equal is structural equality on equality types.
func Equal(a, b value.Value) (bool, error) {
	switch x := a.(type) {
	case value.Int, value.Str, value.Bool, value.Unit:
		return a == b, nil
	case value.Tuple:
		y, ok := b.(value.Tuple)
		if !ok || len(x) != len(y) {
			return false, nil
		}
		for i := range x {
			if eq, err := Equal(x[i], y[i]); err != nil || !eq {
				return false, err
			}
		}
		return true, nil
	case *value.List:
		y, ok := b.(*value.List)
		if !ok {
			return false, nil
		}
		for ; x != nil && y != nil; x, y = x.Tail, y.Tail {
			if eq, err := Equal(x.Head, y.Head); err != nil || !eq {
				return false, err
			}
		}
		return x == nil && y == nil, nil
	case value.Con:
		y, ok := b.(value.Con)
		if !ok || x.ID != y.ID {
			return false, nil
		}
		if x.Arg == nil || y.Arg == nil {
			return x.Arg == nil && y.Arg == nil, nil
		}
		return Equal(x.Arg, y.Arg)
	}
	return false, errCompareFunctions
}

func eqOp(name string, negate bool) value.Builtin {
	return fn(name, func(v value.Value) (value.Value, error) {
		a, b, ok := pair(v)
		if !ok {
			return nil, typeError(name, "a pair")
		}
		eq, err := Equal(a, b)
		if err != nil {
			return nil, err
		}
		return value.Bool(eq != negate), nil
	})
}

func concat(v value.Value) (value.Value, error) {
	x, y, ok := pair(v)
	a, okA := x.(value.Str)
	b, okB := y.(value.Str)
	if !ok || !okA || !okB {
		return nil, typeError("^", "string * string")
	}
	return a + b, nil
}

func cons(v value.Value) (value.Value, error) {
	h, t, ok := pair(v)
	l, okL := asList(t)
	if !ok || !okL {
		return nil, typeError("::", "'a * 'a list")
	}
	return &value.List{Head: h, Tail: l}, nil
}

func appendLists(v value.Value) (value.Value, error) {
	x, y, ok := pair(v)
	a, okA := asList(x)
	b, okB := asList(y)
	if !ok || !okA || !okB {
		return nil, typeError("@", "'a list * 'a list")
	}
	items := a.Slice()
	for i := len(items) - 1; i >= 0; i-- {
		b = &value.List{Head: items[i], Tail: b}
	}
	return b, nil
}

func stringConcat(l *value.List) (value.Value, error) {
	var b strings.Builder
	for ; l != nil; l = l.Tail {
		s, ok := l.Head.(value.Str)
		if !ok {
			return nil, typeError("String.concat", "string list")
		}
		b.WriteString(string(s))
	}
	return value.Str(b.String()), nil
}

func nth(v value.Value) (value.Value, error) {
	x, y, ok := pair(v)
	l, okL := asList(x)
	i, okI := y.(value.Int)
	if !ok || !okL || !okI {
		return nil, typeError("List.nth", "'a list * int")
	}
	if i < 0 {
		return nil, &value.Raise{Exn: value.ExnSubscript}
	}
	for ; l != nil; l = l.Tail {
		if i == 0 {
			return l.Head, nil
		}
		i--
	}
	return nil, &value.Raise{Exn: value.ExnSubscript}
}
