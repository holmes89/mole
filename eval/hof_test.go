package eval

import (
	"errors"
	"testing"

	"github.com/holmes89/mole/value"
)

func TestHigherOrder(t *testing.T) {
	tests := []struct{ src, want string }{
		{"map (fn n => n * n) [1, 2, 3];", "[1,4,9]"},
		{"foldl (fn (x, acc) => x + acc) 0 [1, 2, 3];", "6"},
		{"foldr (fn (x, acc) => x :: acc) [] [1, 2, 3];", "[1,2,3]"},
		{"foldl (fn (x, acc) => x :: acc) [] [1, 2, 3];", "[3,2,1]"},
		{"List.filter (fn n => n > 1) [1, 2, 3];", "[2,3]"},
		{"List.exists (fn n => n > 2) [1, 2, 3];", "true"},
		{"List.exists (fn n => n > 5) [1, 2, 3];", "false"},
		{"List.all (fn n => n > 0) [1, 2, 3];", "true"},
		{"List.exists (fn n => 1 div n = 1) [1, 0];", "true"},
		{"fun double x = x * 2; val quad = double o double; quad 3;", "12"},
	}
	for _, tc := range tests {
		got, err := program(tc.src)
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
		} else if got != tc.want {
			t.Errorf("%s = %s, want %s", tc.src, got, tc.want)
		}
	}

	out.Reset()
	got, err := program(`print "hi\n";`)
	if err != nil || got != "()" || out.String() != "hi\n" {
		t.Errorf(`print "hi\n" = %q, %v; wrote %q`, got, err, out.String())
	}

	var r *value.Raise
	if _, err := program("map (fn n => 1 div n) [1, 0];"); !errors.As(err, &r) {
		t.Errorf("map with div by zero: %v, want a raise", err)
	}
}
