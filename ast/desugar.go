package ast

import "strconv"

// FunToFn turns a function declaration into an equivalent Fn expression.
// Every clause has the same number of patterns n.
//
//	n = 1:                 fn p | p' => ...  (one arm per clause)
//	n > 1, one clause:     fn p1 => fn p2 => body
//	n > 1, several clauses: fn $1 => fn $2 => (fn (p1, p2) => b1 | ...) ($1, $2)
func FunToFn(d *FunDec) Expr {
	node := d.Node
	n := len(d.Clauses[0].Pats)
	if n == 1 {
		arms := make([]Arm, len(d.Clauses))
		for i, c := range d.Clauses {
			arms[i] = Arm{Pat: c.Pats[0], Body: c.Body}
		}
		return &Fn{Node: node, Arms: arms}
	}
	if len(d.Clauses) == 1 {
		c := d.Clauses[0]
		body := c.Body
		for i := n - 1; i >= 0; i-- {
			body = &Fn{Node: node, Arms: []Arm{{Pat: c.Pats[i], Body: body}}}
		}
		return body
	}
	arms := make([]Arm, len(d.Clauses))
	for i, c := range d.Clauses {
		arms[i] = Arm{Pat: &PTuple{Node: node, Elems: c.Pats}, Body: c.Body}
	}
	args := make([]Expr, n)
	for i := range args {
		args[i] = &Var{Node: node, Name: "$" + strconv.Itoa(i+1)}
	}
	var body Expr = &App{Node: node, Fn: &Fn{Node: node, Arms: arms}, Arg: &Tuple{Node: node, Elems: args}}
	for i := n; i >= 1; i-- {
		body = &Fn{Node: node, Arms: []Arm{{Pat: &PVar{Node: node, Name: "$" + strconv.Itoa(i)}, Body: body}}}
	}
	return body
}
