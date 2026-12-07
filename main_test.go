package main

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/holmes89/mole/interp"
)

// piped runs src through runPiped and returns what it printed.
func piped(t *testing.T, src string) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = stdout }()
	runPiped(interp.New(w), strings.NewReader(src))
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestPiped(t *testing.T) {
	tests := []struct{ src, want string }{
		{"1 + 2;\nval x = 10;\nx * 2;\n", "val it = 3\nval x = 10\nval it = 20\n"},
		{"fun f x =\n  x + 1;\nf 1;\n", "val f = fn\nval it = 2\n"},
		{"1 div 0;\n2;\n", "uncaught exception Div\nval it = 2\n"},
		{"1 +", "Error: unexpected end of input\n"},
		{`print "a"; print "b\n";` + "\n", "aval it = ()\nb\nval it = ()\n"},
		{"1 );\n2;\n", "Error: unexpected closing bracket\nval it = 2\n"},
	}
	for _, tc := range tests {
		if got := piped(t, tc.src); got != tc.want {
			t.Errorf("piped %q = %q, want %q", tc.src, got, tc.want)
		}
	}
}
