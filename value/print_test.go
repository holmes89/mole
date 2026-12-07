package value

import "testing"

func TestString(t *testing.T) {
	some := func(v Value) Con { return Con{Name: "SOME", ID: 100, Arg: v} }
	tests := []struct {
		v    Value
		want string
	}{
		{Int(42), "42"},
		{Int(-3), "~3"},
		{Int(-9223372036854775808), "~9223372036854775808"},
		{Str("a\nb"), `"a\nb"`},
		{Str("t\t\\\""), `"t\t\\\""`},
		{Bool(true), "true"},
		{Bool(false), "false"},
		{Unit{}, "()"},
		{Tuple{Int(1), Str("two"), Bool(true)}, `(1,"two",true)`},
		{FromSlice([]Value{Int(1), Int(2), Int(3)}), "[1,2,3]"},
		{(*List)(nil), "[]"},
		{Con{Name: "Leaf", ID: 101}, "Leaf"},
		{Con{Name: "Circle", ID: 102, Arg: Int(2)}, "Circle 2"},
		{Con{Name: "Rect", ID: 103, Arg: Tuple{Int(2), Int(3)}}, "Rect (2,3)"},
		{Con{Name: "Fail", ID: FailID, Arg: Str("x")}, `Fail "x"`},
		{some(some(Int(-1))), "SOME (SOME ~1)"},
		{ConFn{Name: "SOME", ID: 100}, "fn"},
		{Builtin{Name: "f"}, "fn"},
		{struct{}{}, "fn"},
	}
	for _, tc := range tests {
		if got := String(tc.v); got != tc.want {
			t.Errorf("String(%#v) = %s, want %s", tc.v, got, tc.want)
		}
	}
}

func TestHelpers(t *testing.T) {
	if a, b := NextID(), NextID(); a < 100 || b != a+1 {
		t.Errorf("NextID gave %d then %d", a, b)
	}
	if got := FromSlice([]Value{Int(1), Int(2)}).Slice(); len(got) != 2 || got[1] != Int(2) {
		t.Errorf("Slice = %v", got)
	}
	if (*List)(nil).Slice() != nil {
		t.Error("empty list Slice should be nil")
	}
	if got := (&Raise{Exn: ExnDiv}).Error(); got != "uncaught exception Div" {
		t.Errorf("Raise.Error = %q", got)
	}
}
