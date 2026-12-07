package eval

import (
	"errors"
	"testing"

	"github.com/holmes89/mole/parser"
	"github.com/holmes89/mole/value"
)

// program runs src one declaration at a time in one env and returns the
// printed value of the last binding.
func program(src string) (string, error) {
	decs, err := parser.Parse(src)
	if err != nil {
		return "", err
	}
	en := newEnv()
	last := ""
	for _, d := range decs {
		bs, err := ExecDec(d, en)
		if err != nil {
			return "", err
		}
		if len(bs) > 0 {
			last = value.String(bs[len(bs)-1].Value)
		}
	}
	return last, nil
}

func TestClosures(t *testing.T) {
	tests := []struct{ src, want string }{
		{"val add = fn a => fn b => a + b; add 2 3;", "5"},
		{"fun fact n = if n = 0 then 1 else n * fact (n - 1); fact 10;", "3628800"},
		{"let val y = 5 val z = 6 in y * z end;", "30"},
		{`val (a, b) = (1, "x"); b;`, `"x"`},
		{"(fn (x, _) => x) (1, 2);", "1"},
		{"fun k x y = x; k 1 2;", "1"},
		{"val f = fn x => x;", "fn"},
		{"let val a = 1 in (fn b => a + b) 2 end;", "3"},
		{"fun f () = 7; f ();", "7"},
		{"let fun sq x = x * x in sq 4; sq 5 end;", "25"},
	}
	for _, tc := range tests {
		got, err := program(tc.src)
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
		} else if got != tc.want {
			t.Errorf("%s = %s, want %s", tc.src, got, tc.want)
		}
	}
	var r *value.Raise
	if _, err := program("val (a, b) = (1, 2, 3);"); !errors.As(err, &r) || r.Exn.ID != value.ExnBind.ID {
		t.Errorf("bind failure: %v", err)
	}
	if _, err := program("(fn () => 1) 5;"); !errors.As(err, &r) || r.Exn.ID != value.ExnMatch.ID {
		t.Errorf("match failure: %v", err)
	}
}
