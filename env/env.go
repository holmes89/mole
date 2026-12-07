// Package env provides chained environments that map names to values or types.
package env

type Env struct {
	vars   map[string]any
	parent *Env
}

// New returns an empty frame on top of parent, which may be nil.
func New(parent *Env) *Env { return &Env{vars: map[string]any{}, parent: parent} }

// Define sets name in this frame.
func (e *Env) Define(name string, v any) { e.vars[name] = v }

// Get looks name up in this frame, then in the parents.
func (e *Env) Get(name string) (any, bool) {
	for f := e; f != nil; f = f.parent {
		if v, ok := f.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

// Parent returns the enclosing frame.
func (e *Env) Parent() *Env { return e.parent }

// SetParent changes the enclosing frame.
func (e *Env) SetParent(p *Env) { e.parent = p }
