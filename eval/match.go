package eval

import (
	"github.com/holmes89/mole/ast"
	"github.com/holmes89/mole/env"
	"github.com/holmes89/mole/value"
)

type Binding struct {
	Name  string
	Value value.Value
}

// Match reports whether v matches p, and the variables bound, left to right.
func Match(p ast.Pat, v value.Value, en *env.Env) ([]Binding, bool) {
	var bs []Binding
	if !match(p, v, en, &bs) {
		return nil, false
	}
	return bs, true
}

func match(p ast.Pat, v value.Value, en *env.Env, bs *[]Binding) bool {
	switch x := p.(type) {
	case *ast.PWild:
		return true
	case *ast.PVar:
		*bs = append(*bs, Binding{Name: x.Name, Value: v})
		return true
	case *ast.PTuple:
		if len(x.Elems) == 0 {
			_, ok := v.(value.Unit)
			return ok
		}
		t, ok := v.(value.Tuple)
		if !ok || len(t) != len(x.Elems) {
			return false
		}
		for i, el := range x.Elems {
			if !match(el, t[i], en, bs) {
				return false
			}
		}
		return true
	}
	return false
}
