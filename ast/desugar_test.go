package ast

import "testing"

func TestFunToFn(t *testing.T) {
	add := &FunDec{Name: "add", Clauses: []Clause{{
		Pats: []Pat{&PVar{Name: "a"}, &PVar{Name: "b"}},
		Body: &App{Fn: &Var{Name: "+"}, Arg: &Tuple{Elems: []Expr{&Var{Name: "a"}, &Var{Name: "b"}}}},
	}}}
	one := &FunDec{Name: "f", Clauses: []Clause{
		{Pats: []Pat{&PVar{Name: "x"}}, Body: &IntLit{Value: 1}},
		{Pats: []Pat{&PWild{}}, Body: &IntLit{Value: 2}},
	}}
	two := &FunDec{Name: "g", Clauses: []Clause{
		{Pats: []Pat{&PVar{Name: "a"}, &PWild{}}, Body: &Var{Name: "a"}},
		{Pats: []Pat{&PWild{}, &PVar{Name: "b"}}, Body: &Var{Name: "b"}},
	}}
	tests := []struct {
		d    *FunDec
		want string
	}{
		{add, "(fn (a (fn (b (app + (tuple a b))))))"},
		{one, "(fn (x 1) (_ 2))"},
		{two, "(fn ($1 (fn ($2 (app (fn ((tuple a _) a) ((tuple _ b) b)) (tuple $1 $2))))))"},
	}
	for _, tc := range tests {
		if got := Show(FunToFn(tc.d)); got != tc.want {
			t.Errorf("FunToFn(%s) = %s, want %s", tc.d.Name, got, tc.want)
		}
	}
}
