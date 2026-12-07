// Command mole is the Mole ML REPL. It runs a program from standard input
// when input is not a terminal, and an interactive REPL when it is.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/holmes89/mole/interp"
)

var withTypes = interp.Milestone >= 2

func main() {
	in := interp.New(os.Stdout)
	fi, _ := os.Stdin.Stat()
	if fi != nil && fi.Mode()&os.ModeCharDevice != 0 {
		runTerminal(in)
		return
	}
	runPiped(in, os.Stdin)
}

// feed evaluates every complete declaration in buf, printing results and
// errors, and returns the unfinished remainder.
func feed(in *interp.Interpreter, buf string) (rest string) {
	chunks, rest, err := interp.SplitInput(buf)
	if err != nil {
		fmt.Println(interp.FormatError(err))
		return ""
	}
	for _, chunk := range chunks {
		results, err := in.Eval(chunk)
		for _, r := range results {
			fmt.Println(r.Line(withTypes))
		}
		if err != nil {
			fmt.Println(interp.FormatError(err))
		}
	}
	return rest
}

// runPiped runs a program read from r, with no banner and no prompts.
func runPiped(in *interp.Interpreter, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	buf := ""
	for scanner.Scan() {
		buf = feed(in, buf+scanner.Text()+"\n")
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error: " + err.Error())
	}
	if strings.TrimSpace(buf) != "" {
		fmt.Println("Error: unexpected end of input")
	}
}

func runTerminal(in *interp.Interpreter) {
	fmt.Println("interactive mode: see task 022")
}
