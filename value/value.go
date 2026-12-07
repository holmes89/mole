// Package value defines Mole's runtime values.
package value

import "sync/atomic"

type Value interface{}

type Int int64
type Str string
type Bool bool
type Unit struct{}
type Tuple []Value

// List is an immutable cons cell. A nil *List is the empty list.
type List struct {
	Head Value
	Tail *List
}

// Con is a constructor value or exception value: Leaf, SOME 1, Div, Fail "x".
type Con struct {
	Name string
	ID   int
	Arg  Value // nil when the constructor takes no argument
}

// ConFn is a constructor that still needs its argument: SOME, Fail.
type ConFn struct {
	Name string
	ID   int
}

// Builtin is a Go function taking one argument. Curried builtins return another Builtin.
type Builtin struct {
	Name string
	Fn   func(arg Value) (Value, error)
}

// Raise is the error for a raised exception.
type Raise struct{ Exn Con }

func (r *Raise) Error() string { return "uncaught exception " + String(r.Exn) }

// Built-in exceptions with fixed IDs.
var (
	ExnDiv       = Con{Name: "Div", ID: 1}
	ExnMatch     = Con{Name: "Match", ID: 2}
	ExnBind      = Con{Name: "Bind", ID: 3}
	ExnEmpty     = Con{Name: "Empty", ID: 4}
	ExnSubscript = Con{Name: "Subscript", ID: 5}
)

// FailID is the ID of the Fail exception constructor.
const FailID = 6

var nextID atomic.Int64

func init() { nextID.Store(99) }

// NextID returns 100, 101, 102, ... on successive calls.
func NextID() int { return int(nextID.Add(1)) }

// FromSlice builds a list from vs.
func FromSlice(vs []Value) *List {
	var l *List
	for i := len(vs) - 1; i >= 0; i-- {
		l = &List{Head: vs[i], Tail: l}
	}
	return l
}

// Slice returns the list's elements.
func (l *List) Slice() []Value {
	var out []Value
	for ; l != nil; l = l.Tail {
		out = append(out, l.Head)
	}
	return out
}
