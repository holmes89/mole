package builtins

import (
	"errors"
	"testing"

	"github.com/holmes89/mole/value"
)

func list(vs ...value.Value) *value.List { return value.FromSlice(vs) }

func call(t *testing.T, name string, arg value.Value) (value.Value, error) {
	t.Helper()
	for _, e := range Table(nil, nil) {
		if e.Name == name {
			b, ok := e.Value.(value.Builtin)
			if !ok {
				t.Fatalf("%s is not a builtin function", name)
			}
			return b.Fn(arg)
		}
	}
	t.Fatalf("no builtin %s", name)
	return nil, nil
}

func tup(a, b value.Value) value.Tuple { return value.Tuple{a, b} }

func TestBuiltins(t *testing.T) {
	tests := []struct {
		name string
		arg  value.Value
		want string
	}{
		{"+", tup(value.Int(1), value.Int(2)), "3"},
		{"div", tup(value.Int(-7), value.Int(2)), "~4"},
		{"mod", tup(value.Int(-7), value.Int(2)), "1"},
		{"div", tup(value.Int(7), value.Int(-2)), "~4"},
		{"mod", tup(value.Int(7), value.Int(-2)), "~1"},
		{"div", tup(value.Int(10), value.Int(3)), "3"},
		{"=", tup(list(value.Int(1), value.Int(2)), list(value.Int(1), value.Int(2))), "true"},
		{"=", tup(list(value.Int(1)), list(value.Int(1), value.Int(2))), "false"},
		{"<>", tup(value.Str("a"), value.Str("b")), "true"},
		{"=", tup(value.ExnDiv, value.ExnDiv), "true"},
		{"::", tup(value.Int(0), list(value.Int(1))), "[0,1]"},
		{"@", tup(list(value.Int(1)), list(value.Int(2), value.Int(3))), "[1,2,3]"},
		{"^", tup(value.Str("mo"), value.Str("le")), `"mole"`},
		{"Int.toString", value.Int(-42), `"~42"`},
		{"size", value.Str("mole"), "4"},
		{"rev", list(value.Int(1), value.Int(2), value.Int(3)), "[3,2,1]"},
		{"length", list(value.Int(1), value.Int(2)), "2"},
		{"null", list(), "true"},
		{"tl", list(value.Int(1), value.Int(2)), "[2]"},
		{"String.concat", list(value.Str("a"), value.Str("b")), `"ab"`},
		{"List.nth", tup(list(value.Int(5), value.Int(6)), value.Int(1)), "6"},
		{"Int.max", tup(value.Int(3), value.Int(-1)), "3"},
		{"Int.abs", value.Int(-5), "5"},
		{"~", value.Int(5), "~5"},
		{"not", value.Bool(true), "false"},
	}
	for _, tc := range tests {
		got, err := call(t, tc.name, tc.arg)
		if err != nil {
			t.Errorf("%s %s: %v", tc.name, value.String(tc.arg), err)
			continue
		}
		if value.String(got) != tc.want {
			t.Errorf("%s %s = %s, want %s", tc.name, value.String(tc.arg), value.String(got), tc.want)
		}
	}
}

func TestRaises(t *testing.T) {
	tests := []struct {
		name string
		arg  value.Value
		exn  value.Con
	}{
		{"div", tup(value.Int(1), value.Int(0)), value.ExnDiv},
		{"mod", tup(value.Int(1), value.Int(0)), value.ExnDiv},
		{"hd", list(), value.ExnEmpty},
		{"tl", list(), value.ExnEmpty},
		{"List.nth", tup(list(value.Int(1)), value.Int(1)), value.ExnSubscript},
	}
	for _, tc := range tests {
		_, err := call(t, tc.name, tc.arg)
		var r *value.Raise
		if !errors.As(err, &r) || r.Exn.ID != tc.exn.ID {
			t.Errorf("%s %s: error %v, want raise %s", tc.name, value.String(tc.arg), err, tc.exn.Name)
		}
	}
}

func TestErrors(t *testing.T) {
	if _, err := call(t, "+", value.Int(1)); err == nil || err.Error() != "+: expected int * int" {
		t.Errorf("+ 1: %v", err)
	}
	fnv := value.Builtin{Name: "f"}
	if _, err := call(t, "=", tup(fnv, fnv)); err == nil || err.Error() != "cannot compare functions" {
		t.Errorf("= on functions: %v", err)
	}
}

func TestTypes(t *testing.T) {
	for _, e := range Table(nil, nil) {
		if e.Type == "" {
			t.Errorf("%s has no type", e.Name)
		}
	}
}
