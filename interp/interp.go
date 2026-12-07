package interp

import (
	"errors"
	"fmt"
	"io"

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
	return &Interpreter{out: out, env: en}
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
		frame := env.New(in.env)
		bindings, err := eval.ExecDec(d, frame)
		if err != nil {
			return results, err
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
