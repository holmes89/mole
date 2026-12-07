package interp

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lib.mole")
	if err := os.WriteFile(path, []byte("val a = 41;\nfun inc x = x + 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	in := New(&buf)
	rs, err := in.Eval(`use "` + path + `";`)
	if err != nil {
		t.Fatalf("use: %v", err)
	}
	if got := strings.Join(lines(rs), "|"); got != "val it = ()" {
		t.Errorf("use results = %q", got)
	}
	want := "[opening " + path + "]\nval a = 41\nval inc = fn\n"
	if buf.String() != want {
		t.Errorf("use wrote %q, want %q", buf.String(), want)
	}
	rs, err = in.Eval("inc a;")
	if err != nil || strings.Join(lines(rs), "|") != "val it = 42" {
		t.Errorf("inc a = %v, %v", lines(rs), err)
	}

	_, err = in.Eval(`use "/no/such/file.mole";`)
	if err == nil || FormatError(err) != "Error: use: cannot read /no/such/file.mole" {
		t.Errorf("missing file: %v", err)
	}
	rs, err = in.Eval("a;")
	if err != nil || strings.Join(lines(rs), "|") != "val it = 41" {
		t.Errorf("session after a failed use: %v, %v", lines(rs), err)
	}

	open := filepath.Join(t.TempDir(), "open.mole")
	if err := os.WriteFile(open, []byte("val b = 1;\nval c ="), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := in.Eval(`use "` + open + `";`); err == nil || !strings.Contains(err.Error(), "unexpected end of input") {
		t.Errorf("unfinished file: %v", err)
	}
}
