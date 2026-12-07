package interp

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/holmes89/mole/builtins"
	"github.com/holmes89/mole/env"
	"github.com/holmes89/mole/eval"
	"github.com/holmes89/mole/parser"
	"github.com/holmes89/mole/value"
)

// Milestone is raised when a milestone's golden file passes.
const Milestone = 1

// Result is one binding reported by the REPL.
type Result struct {
	Kind  string // "val" (later: "datatype", "exception")
	Name  string
	Value string // printed with value.String
	Type  string // "" until task 029
	Text  string // unused for "val"
}

// Line formats a result the way the REPL prints it.
func (r Result) Line(withTypes bool) string {
	s := "val " + r.Name + " = " + r.Value
	if withTypes && r.Type != "" {
		s += " : " + r.Type
	}
	return s
}

// Interpreter is a session: definitions persist between calls to Eval.
type Interpreter struct {
	out io.Writer
	env *env.Env
}

// New starts a session whose print output goes to out.
func New(out io.Writer) *Interpreter {
	en := env.New(nil)
	for _, e := range builtins.Table(eval.Apply, out) {
		en.Define(e.Name, e.Value)
	}
	in := &Interpreter{out: out, env: en}
	// use needs the session, so it is defined here. Type for later: string -> unit.
	en.Define("use", value.Builtin{Name: "use", Fn: in.use})
	return in
}

// use runs a source file inside the session, printing [opening path] and
// each result.
func (in *Interpreter) use(arg value.Value) (value.Value, error) {
	path, ok := arg.(value.Str)
	if !ok {
		return nil, errors.New("use: expected string")
	}
	src, err := os.ReadFile(string(path))
	if err != nil {
		return nil, fmt.Errorf("use: cannot read %s", path)
	}
	fmt.Fprintf(in.out, "[opening %s]\n", path)
	chunks, rest, err := SplitInput(string(src))
	if err != nil {
		return nil, err
	}
	for _, chunk := range chunks {
		results, err := in.Eval(chunk)
		for _, r := range results {
			fmt.Fprintln(in.out, r.Line(Milestone >= 2))
		}
		if err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(rest) != "" {
		return nil, errors.New("use: unexpected end of input")
	}
	return value.Unit{}, nil
}

// Eval parses and runs src. Each declaration runs in a new frame that is
// kept only on success, so a failed declaration binds nothing. It returns
// the results so far and the first error.
func (in *Interpreter) Eval(src string) (results []Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("internal: %v", r)
		}
	}()
	decs, err := parser.Parse(src)
	if err != nil {
		return nil, err
	}
	for _, d := range decs {
		before := in.env
		frame := env.New(before)
		bindings, err := eval.ExecDec(d, frame)
		if err != nil {
			return results, err
		}
		// A use inside the declaration moved in.env on; keep what it defined.
		if in.env != before {
			frame.SetParent(in.env)
		}
		in.env = frame
		for _, b := range bindings {
			results = append(results, Result{Kind: "val", Name: b.Name, Value: value.String(b.Value)})
		}
	}
	return results, nil
}

// FormatError formats an error from Eval for the REPL.
func FormatError(err error) string {
	var r *value.Raise
	if errors.As(err, &r) {
		return "uncaught exception " + value.String(r.Exn)
	}
	return "Error: " + err.Error()
}
