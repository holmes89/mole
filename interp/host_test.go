package interp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHostSession(t *testing.T) {
	s := NewHostSession()
	check := func(src, output string, failed bool) {
		t.Helper()
		r := s.Eval(src)
		if r.Output != output || r.Failed != failed || r.Error != "" {
			t.Errorf("Eval(%q) = %+v, want output %q failed %v", src, r, output, failed)
		}
	}
	// print output and result lines share one ordered transcript.
	check(`(print "a"; print "b\n"; 5); 1 + 2;`, "ab\nval it = 5\nval it = 3\n", false)
	// Definitions persist between calls.
	check("fun f x = x + 1;", "val f = fn\n", false)
	check("f 41;", "val it = 42\n", false)
	// A failed declaration is reported and later ones still run.
	check("1 div 0; f 1;", "uncaught exception Div\nval it = 2\n", true)
	check("undefinedName;", "Error: unbound variable: undefinedName\n", true)
	check("val x = ", "Error: unexpected end of input\n", true)
	check("1 );", "Error: unexpected closing bracket\n", true)
	check(`use "lib.mole";`, "Error: use: no file system in the browser session\n", true)
	check("", "", false)

	s.Reset()
	check("f 1;", "Error: unbound variable: f\n", true)

	b, _ := json.Marshal(s.Eval("1;"))
	if string(b) != `{"output":"val it = 1\n","failed":false}` {
		t.Errorf("JSON = %s", b)
	}
}

func TestHostLimits(t *testing.T) {
	s := NewHostSession()
	r := s.Eval(strings.Repeat(" ", HostLimit+1))
	if r.Error != "source exceeds 1 MiB" || !r.Failed {
		t.Errorf("oversized source: %+v", r)
	}
	r = s.Eval(`val s = "` + strings.Repeat("x", 1024) + `"; fun spam n = if n = 0 then () else (print s; spam (n - 1)); spam 2000;`)
	if r.Error != "printed output exceeds 1 MiB" || !r.Failed || len(r.Output) > HostLimit {
		t.Errorf("output cap: error %q failed %v, %d bytes", r.Error, r.Failed, len(r.Output))
	}
	// The session works again on the next call.
	if r := s.Eval("1;"); r.Output != "val it = 1\n" || r.Error != "" {
		t.Errorf("after the cap: %+v", r)
	}
}
