package value

import (
	"strconv"
	"strings"
)

// String prints a value the way the REPL shows it.
func String(v Value) string {
	switch x := v.(type) {
	case Int:
		if x < 0 {
			return "~" + strconv.FormatUint(uint64(-x), 10)
		}
		return strconv.FormatInt(int64(x), 10)
	case Str:
		return quote(string(x))
	case Bool:
		if x {
			return "true"
		}
		return "false"
	case Unit:
		return "()"
	case Tuple:
		return "(" + join(x) + ")"
	case *List:
		return "[" + join(x.Slice()) + "]"
	case Con:
		if x.Arg == nil {
			return x.Name
		}
		arg := String(x.Arg)
		if c, ok := x.Arg.(Con); ok && c.Arg != nil {
			arg = "(" + arg + ")"
		}
		return x.Name + " " + arg
	}
	return "fn"
}

func join(vs []Value) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = String(v)
	}
	return strings.Join(parts, ",")
}

func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
