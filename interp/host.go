package interp

import (
	"errors"
	"fmt"
	"strings"

	"github.com/holmes89/mole/value"
)

// HostLimit caps embedding input and printed output at 1 MiB.
const HostLimit = 1 << 20

// HostSession is an embedding session for hosts such as the Whelk browser
// shell. Definitions persist between calls to Eval until Reset. Evaluation
// is synchronous: a browser host runs the session in a dedicated worker and
// terminates the worker to interrupt it.
type HostSession struct {
	in  *Interpreter
	out *limitedOutput
}

// HostResult is what one Eval produced. Output is the REPL transcript:
// print output, result lines, and an error line for each failed
// declaration, in order, exactly as the CLI prints them. Failed is true when
// any declaration failed. Error reports a failure of the session itself
// (oversized source or output, an internal error).
type HostResult struct {
	Output string `json:"output"`
	Failed bool   `json:"failed"`
	Error  string `json:"error,omitempty"`
}

var errNoFileSystem = errors.New("use: no file system in the browser session")

// NewHostSession starts a fresh session.
func NewHostSession() *HostSession {
	s := &HostSession{}
	s.Reset()
	return s
}

// Reset discards every definition.
func (s *HostSession) Reset() {
	s.out = &limitedOutput{}
	s.in = New(s.out)
	s.in.env.Define("use", value.Builtin{Name: "use", Fn: func(value.Value) (value.Value, error) {
		return nil, errNoFileSystem
	}})
}

// Eval runs every declaration in source, each ending in ;.
func (s *HostSession) Eval(source string) (result HostResult) {
	if len(source) > HostLimit {
		return HostResult{Failed: true, Error: "source exceeds 1 MiB"}
	}
	s.out.reset()
	defer func() {
		if p := recover(); p != nil {
			result.Failed = true
			result.Error = fmt.Sprintf("internal: %v", p)
		}
		result.Output = string(s.out.data)
		if s.out.failed {
			result.Failed = true
			result.Error = "printed output exceeds 1 MiB"
		}
	}()
	chunks, rest, err := SplitInput(source)
	if err != nil {
		s.line(FormatError(err))
		result.Failed = true
		return result
	}
	for _, chunk := range chunks {
		results, err := s.in.Eval(chunk)
		for _, r := range results {
			s.line(r.Line(Milestone >= 2))
		}
		if err != nil {
			s.line(FormatError(err))
			result.Failed = true
		}
		if s.out.failed {
			return result
		}
	}
	if strings.TrimSpace(rest) != "" {
		s.line("Error: unexpected end of input")
		result.Failed = true
	}
	return result
}

func (s *HostSession) line(text string) { _, _ = s.out.Write([]byte(text + "\n")) }

// limitedOutput collects output up to HostLimit bytes.
type limitedOutput struct {
	data   []byte
	failed bool
}

func (b *limitedOutput) reset() { b.data, b.failed = nil, false }

func (b *limitedOutput) Write(p []byte) (int, error) {
	if b.failed || len(b.data)+len(p) > HostLimit {
		b.failed = true
		return 0, errors.New("printed output exceeds 1 MiB")
	}
	b.data = append(b.data, p...)
	return len(p), nil
}
