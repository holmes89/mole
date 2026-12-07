package interp

import (
	"bytes"
	"strings"
	"testing"
)

func lines(rs []Result) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Line(false)
	}
	return out
}

func TestEval(t *testing.T) {
	var buf bytes.Buffer
	in := New(&buf)
	check := func(src string, want ...string) {
		t.Helper()
		rs, err := in.Eval(src)
		if err != nil {
			t.Fatalf("Eval(%q): %v", src, err)
		}
		if got := strings.Join(lines(rs), "\n"); got != strings.Join(want, "\n") {
			t.Errorf("Eval(%q) = %q, want %q", src, got, want)
		}
	}
	check("1 + 2;", "val it = 3")
	check(`val (a, b) = (1, "x");`, "val a = 1", `val b = "x"`)
	check("6 * 7; it + 1;", "val it = 42", "val it = 43")

	rs, err := in.Eval("val x = 10; undefinedName; ")
	if err == nil || len(rs) != 1 {
		t.Fatalf("expected one result and an error, got %v, %v", rs, err)
	}
	if !strings.HasPrefix(FormatError(err), "Error:") {
		t.Errorf("FormatError = %q", FormatError(err))
	}
	check("x;", "val it = 10")

	_, err = in.Eval("1 div 0;")
	if FormatError(err) != "uncaught exception Div" {
		t.Errorf("FormatError(1 div 0) = %q", FormatError(err))
	}

	check(`print "hello\n";`, "val it = ()")
	if buf.String() != "hello\n" {
		t.Errorf("print wrote %q", buf.String())
	}

	// Each declaration gets its own frame, so closures keep the binding they saw.
	check("val y = 1; val f = fn z => y + z; val y = 10; f 1;", "val y = 1", "val f = fn", "val y = 10", "val it = 2")

	// A failed declaration binds nothing.
	if _, err := in.Eval("val (p, q) = (1, 2, 3);"); err == nil {
		t.Fatal("expected a Bind failure")
	}
	if _, err := in.Eval("p;"); err == nil {
		t.Error("p should be unbound after a failed declaration")
	}

	if _, err := in.Eval("val = ;"); err == nil || !strings.HasPrefix(FormatError(err), "Error:") {
		t.Errorf("parse error: %v", err)
	}
}

func TestResultLine(t *testing.T) {
	r := Result{Kind: "val", Name: "it", Value: "3", Type: "int"}
	if r.Line(false) != "val it = 3" || r.Line(true) != "val it = 3 : int" {
		t.Errorf("Line = %q / %q", r.Line(false), r.Line(true))
	}
}
