package builtins

import (
	"io"

	"github.com/holmes89/mole/value"
)

// hofEntries are the builtins that call ML functions through apply, plus print.
func hofEntries(apply ApplyFunc, out io.Writer) []Entry {
	return []Entry{
		{"map", "('a -> 'b) -> 'a list -> 'b list", curry("map", func(f value.Value) value.Value {
			return listFn("map", func(l *value.List) (value.Value, error) {
				var out []value.Value
				for ; l != nil; l = l.Tail {
					v, err := apply(f, l.Head)
					if err != nil {
						return nil, err
					}
					out = append(out, v)
				}
				return value.FromSlice(out), nil
			})
		})},
		{"foldl", "('a * 'b -> 'b) -> 'b -> 'a list -> 'b", fold("foldl", apply, false)},
		{"foldr", "('a * 'b -> 'b) -> 'b -> 'a list -> 'b", fold("foldr", apply, true)},
		{"List.filter", "('a -> bool) -> 'a list -> 'a list", predicate("List.filter", apply, func(l *value.List, test func(value.Value) (bool, error)) (value.Value, error) {
			var out []value.Value
			for ; l != nil; l = l.Tail {
				ok, err := test(l.Head)
				if err != nil {
					return nil, err
				}
				if ok {
					out = append(out, l.Head)
				}
			}
			return value.FromSlice(out), nil
		})},
		{"List.exists", "('a -> bool) -> 'a list -> bool", predicate("List.exists", apply, func(l *value.List, test func(value.Value) (bool, error)) (value.Value, error) {
			for ; l != nil; l = l.Tail {
				if ok, err := test(l.Head); err != nil || ok {
					return value.Bool(ok), err
				}
			}
			return value.Bool(false), nil
		})},
		{"List.all", "('a -> bool) -> 'a list -> bool", predicate("List.all", apply, func(l *value.List, test func(value.Value) (bool, error)) (value.Value, error) {
			for ; l != nil; l = l.Tail {
				if ok, err := test(l.Head); err != nil || !ok {
					return value.Bool(ok), err
				}
			}
			return value.Bool(true), nil
		})},
		{"o", "('b -> 'c) * ('a -> 'b) -> 'a -> 'c", fn("o", func(v value.Value) (value.Value, error) {
			f, g, ok := pair(v)
			if !ok {
				return nil, typeError("o", "a pair of functions")
			}
			return fn("o", func(x value.Value) (value.Value, error) {
				y, err := apply(g, x)
				if err != nil {
					return nil, err
				}
				return apply(f, y)
			}), nil
		})},
		{"print", "string -> unit", fn("print", func(v value.Value) (value.Value, error) {
			s, ok := v.(value.Str)
			if !ok {
				return nil, typeError("print", "string")
			}
			if _, err := io.WriteString(out, string(s)); err != nil {
				return nil, err
			}
			return value.Unit{}, nil
		})},
	}
}

// curry makes a builtin that takes its first argument and returns next(arg).
func curry(name string, next func(value.Value) value.Value) value.Builtin {
	return fn(name, func(v value.Value) (value.Value, error) { return next(v), nil })
}

func fold(name string, apply ApplyFunc, right bool) value.Builtin {
	return curry(name, func(f value.Value) value.Value {
		return curry(name, func(acc value.Value) value.Value {
			return listFn(name, func(l *value.List) (value.Value, error) {
				items := l.Slice()
				for i := range items {
					x := items[i]
					if right {
						x = items[len(items)-1-i]
					}
					var err error
					if acc, err = apply(f, value.Tuple{x, acc}); err != nil {
						return nil, err
					}
				}
				return acc, nil
			})
		})
	})
}

func predicate(name string, apply ApplyFunc, run func(*value.List, func(value.Value) (bool, error)) (value.Value, error)) value.Builtin {
	return curry(name, func(f value.Value) value.Value {
		test := func(x value.Value) (bool, error) {
			v, err := apply(f, x)
			if err != nil {
				return false, err
			}
			b, ok := v.(value.Bool)
			if !ok {
				return false, typeError(name, "a function returning bool")
			}
			return bool(b), nil
		}
		return listFn(name, func(l *value.List) (value.Value, error) { return run(l, test) })
	})
}
