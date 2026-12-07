package interp

import (
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {
	tests := []struct {
		src    string
		chunks []string
		rest   string
	}{
		{"1 + 2;", []string{"1 + 2;"}, ""},
		{"val x = 1; x;", []string{"val x = 1;", "x;"}, ""},
		{"val x = 1; x", []string{"val x = 1;"}, "x"},
		{`(print "a"; 5);`, []string{`(print "a"; 5);`}, ""},
		{"let val a = 1; val b = 2 in a end;", []string{"let val a = 1; val b = 2 in a end;"}, ""},
		{`print "a;b";`, []string{`print "a;b";`}, ""},
		{"(* x; y *) 5;", []string{"(* x; y *) 5;"}, ""},
		{`"abc`, nil, `"abc`},
		{"fun f x =\n  x;\nf 1;", []string{"fun f x =\n  x;", "f 1;"}, ""},
		{"1; (* open", []string{"1;"}, "(* open"},
	}
	for _, tc := range tests {
		chunks, rest, err := SplitInput(tc.src)
		if err != nil {
			t.Errorf("SplitInput(%q): %v", tc.src, err)
			continue
		}
		if strings.Join(chunks, "|") != strings.Join(tc.chunks, "|") || len(chunks) != len(tc.chunks) {
			t.Errorf("SplitInput(%q) chunks = %q, want %q", tc.src, chunks, tc.chunks)
		}
		if strings.TrimSpace(rest) != tc.rest {
			t.Errorf("SplitInput(%q) rest = %q, want %q", tc.src, rest, tc.rest)
		}
	}
	for _, src := range []string{"1 );", "#;"} {
		if _, _, err := SplitInput(src); err == nil {
			t.Errorf("SplitInput(%q) should fail", src)
		}
	}
}
