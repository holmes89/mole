package ast

import (
	"strconv"
	"strings"
)

// Show prints an Expr, Pat or Dec as a compact s-expression, for tests.
func Show(n any) string {
	switch x := n.(type) {
	case *IntLit:
		return strconv.FormatInt(x.Value, 10)
	case *StrLit:
		return strconv.Quote(x.Value)
	case *Var:
		return x.Name
	case *Con:
		return x.Name
	case *PVar:
		return x.Name
	case *PWild:
		return "_"
	case *Tuple:
		return tuple(showAll(x.Elems))
	case *PTuple:
		return tuple(showAll(x.Elems))
	case *List:
		return list("list", showAll(x.Elems))
	case *App:
		return "(app " + Show(x.Fn) + " " + Show(x.Arg) + ")"
	case *If:
		return "(if " + Show(x.Cond) + " " + Show(x.Then) + " " + Show(x.Else) + ")"
	case *Fn:
		arms := make([]string, len(x.Arms))
		for i, a := range x.Arms {
			arms[i] = "(" + Show(a.Pat) + " " + Show(a.Body) + ")"
		}
		return list("fn", arms)
	case *Let:
		return "(let (" + strings.Join(showAll(x.Decs), " ") + ") " + strings.Join(showAll(x.Body), " ") + ")"
	case *Seq:
		return list("seq", showAll(x.Exprs))
	case *AndAlso:
		return "(andalso " + Show(x.L) + " " + Show(x.R) + ")"
	case *OrElse:
		return "(orelse " + Show(x.L) + " " + Show(x.R) + ")"
	case *ValDec:
		return "(val " + Show(x.Pat) + " " + Show(x.Expr) + ")"
	case *FunDec:
		clauses := make([]string, len(x.Clauses))
		for i, c := range x.Clauses {
			clauses[i] = "((" + strings.Join(showAll(c.Pats), " ") + ") " + Show(c.Body) + ")"
		}
		return "(fun " + x.Name + " " + strings.Join(clauses, " ") + ")"
	}
	return "<?>"
}

func showAll[T any](xs []T) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = Show(x)
	}
	return out
}

func tuple(elems []string) string {
	if len(elems) == 0 {
		return "()"
	}
	return list("tuple", elems)
}

func list(head string, elems []string) string {
	if len(elems) == 0 {
		return "(" + head + ")"
	}
	return "(" + head + " " + strings.Join(elems, " ") + ")"
}
