package eval

import (
	"bytes"
	"errors"
	"testing"

	"github.com/holmes89/mole/builtins"
	"github.com/holmes89/mole/env"
	"github.com/holmes89/mole/parser"
	"github.com/holmes89/mole/value"
)

// out collects print output in tests.
var out bytes.Buffer

func newEnv() *env.Env {
	en := env.New(nil)
	for _, e := range builtins.Table(Apply, &out) {
		en.Define(e.Name, e.Value)
	}
	return en
}

func run(src string) (string, error) {
	e, err := parser.ParseExpr(src)
	if err != nil {
		return "", err
	}
	v, err := Eval(e, newEnv())
	if err != nil {
		return "", err
	}
	return value.String(v), nil
}

func TestBasic(t *testing.T) {
	tests := []struct{ src, want string }{
		{"1 + 2 * 3", "7"},
		{`"mo" ^ "le"`, `"mole"`},
		{`if 10 > 5 then "big" else "small"`, `"big"`},
		{`(1, "two", true)`, `(1,"two",true)`},
		{"0 :: [1, 2] @ [3]", "[0,1,2,3]"},
		{"true andalso (false orelse true)", "true"},
		{"false andalso (1 div 0 = 1)", "false"},
		{"true orelse (1 div 0 = 1)", "true"},
		{"()", "()"},
		{"(1; 2)", "2"},
		{`Fail "x"`, `Fail "x"`},
		{"~7 div 2", "~4"},
	}
	for _, tc := range tests {
		got, err := run(tc.src)
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
		} else if got != tc.want {
			t.Errorf("%s = %s, want %s", tc.src, got, tc.want)
		}
	}
	var r *value.Raise
	if _, err := run("1 div 0"); !errors.As(err, &r) {
		t.Errorf("1 div 0: %v, want a raise", err)
	}
	if _, err := run("nope"); err == nil || err.Error() != "unbound variable: nope" {
		t.Errorf("nope: %v", err)
	}
	if _, err := run("if 1 then 2 else 3"); err == nil {
		t.Error("if on an int should fail")
	}
	if _, err := run("1 2"); err == nil || err.Error() != "not a function" {
		t.Errorf("1 2: %v", err)
	}
}
