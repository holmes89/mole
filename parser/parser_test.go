package parser

import (
	"strings"
	"testing"

	"github.com/holmes89/mole/ast"
)

func TestAtoms(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"42", "42"},
		{"~5", "-5"},
		{"f x y", "(app (app f x) y)"},
		{"()", "()"},
		{"(1, \"two\", true)", "(tuple 1 \"two\" true)"},
		{`[1, 2]`, "(list 1 2)"},
		{"[]", "(list)"},
		{"(f 1; g 2)", "(seq (app f 1) (app g 2))"},
		{"Int.toString 3", "(app Int.toString 3)"},
	}

	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			expr, err := ParseExpr(tc.src)
			if err != nil && strings.HasPrefix(tc.want, "<error>") {
				return
			}
			if err != nil {
				t.Fatalf("ParseExpr(%q) error: %v", tc.src, err)
				return
			}
			got := ast.Show(expr)
			if got != tc.want {
				t.Errorf("Show() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	tests := []string{
		"(1",
		"1 )",
	}

	for _, src := range tests {
		t.Run(src, func(t *testing.T) {
			_, err := ParseExpr(src)
			if err == nil {
				t.Errorf("ParseExpr(%q) should return error", src)
			}
		})
	}
}

func TestInfix(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"1 + 2 * 3", "(app + (tuple 1 (app * (tuple 2 3))))"},
		{"1 - 2 - 3", "(app - (tuple (app - (tuple 1 2)) 3))"},
		{"0 :: [1] @ [2]", "(app :: (tuple 0 (app @ (tuple (list 1) (list 2)))))"},
		{"f x + 1", "(app + (tuple (app f x) 1))"},
		{"a andalso b orelse c", "(orelse (andalso a b) c)"},
		{"x div 3 = 1", "(app = (tuple (app div (tuple x 3)) 1))"},
		{"f o g", "(app o (tuple f g))"},
	}

	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			expr, err := ParseExpr(tc.src)
			if err != nil {
				t.Fatalf("ParseExpr(%q) error: %v", tc.src, err)
				return
			}
			got := ast.Show(expr)
			if got != tc.want {
				t.Errorf("Show() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestForms(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"if x > 5 then 1 else 2", "(if (app > (tuple x 5)) 1 2)"},
		{"fn a => fn b => a + b", "(fn (a (fn (b (app + (tuple a b))))))"},
		{"fn (a, _) => a", "(fn ((tuple a _) a))"},
		{"fn () => 1", "(fn (() 1))"},
		{"f (fn x => x) 1", "(app (app f (fn (x x))) 1)"},
	}

	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			expr, err := ParseExpr(tc.src)
			if err != nil && strings.HasPrefix(tc.want, "<error>") {
				return
			}
			if err != nil {
				t.Fatalf("ParseExpr(%q) error: %v", tc.src, err)
				return
			}
			got := ast.Show(expr)
			if got != tc.want {
				t.Errorf("Show() = %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("case not supported", func(t *testing.T) {
		_, err := ParseExpr("case x of y => y")
		if err == nil {
			t.Errorf("ParseExpr(%q) should return error", "case x of y => y")
			return
		}
		if !strings.Contains(err.Error(), "not supported") {
			t.Errorf("error message = %q, want to contain 'not supported'", err.Error())
		}
	})
}

func TestDecs(t *testing.T) {
	tests := []struct {
		src  string
		want []string
	}{
		{"val x = 10;", []string{"(val x 10)"}},
		{"1 + 2;", []string{"(val it (app + (tuple 1 2)))"}},
		{"fun add a b = a + b;", []string{"(fun add ((a b) (app + (tuple a b))))"}},
		{"val (a, b) = (1, 2); a;", []string{"(val (tuple a b) (tuple 1 2))", "(val it a)"}},
		{"fun f () = 1;", []string{"(fun f ((()) 1))"}},
	}
	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			decs, err := Parse(tc.src)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tc.src, err)
			}
			if len(decs) != len(tc.want) {
				t.Fatalf("got %d declarations, want %d", len(decs), len(tc.want))
			}
			for i, d := range decs {
				if got := ast.Show(d); got != tc.want[i] {
					t.Errorf("declaration %d = %s, want %s", i, got, tc.want[i])
				}
			}
		})
	}

	expr, err := ParseExpr("let val y = 5 val z = 6 in y * z end")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ast.Show(expr), "(let ((val y 5) (val z 6)) (app * (tuple y z)))"; got != want {
		t.Errorf("let = %s, want %s", got, want)
	}
	expr, err = ParseExpr("let val a = 1; val b = 2 in a; b end")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ast.Show(expr), "(let ((val a 1) (val b 2)) a b)"; got != want {
		t.Errorf("let = %s, want %s", got, want)
	}

	for _, src := range []string{"val x = 1", "datatype t = A;", "exception E;", "fun f = 1;"} {
		_, err := Parse(src)
		if err == nil {
			t.Errorf("Parse(%q) should fail", src)
		}
	}
	if _, err := Parse("datatype t = A;"); err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Errorf("datatype error = %v, want 'not supported'", err)
	}
}
