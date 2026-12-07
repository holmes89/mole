// Command mole is the Mole ML REPL. It runs a program from standard input
// when input is not a terminal, and an interactive REPL when it is.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/chzyer/readline"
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

// runTerminal runs the interactive REPL. The prompt is "- " for a new
// declaration and "= " while one is unfinished.
func runTerminal(in *interp.Interpreter) {
	fmt.Println("Mole ML (Ctrl-D to exit)")
	history := ""
	if home, err := os.UserHomeDir(); err == nil {
		history = filepath.Join(home, ".mole_history")
	}
	rl, err := readline.NewEx(&readline.Config{
		Prompt:                 "- ",
		HistoryFile:            history,
		DisableAutoSaveHistory: true,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "mole:", err)
		os.Exit(1)
	}
	defer rl.Close()
	buf, entry := "", ""
	for {
		line, err := rl.Readline()
		if errors.Is(err, readline.ErrInterrupt) {
			buf, entry = "", ""
			rl.SetPrompt("- ")
			continue
		}
		if err != nil { // io.EOF: Ctrl-D
			return
		}
		buf = feed(in, buf+line+"\n")
		entry = strings.TrimSpace(entry + " " + line)
		if strings.TrimSpace(buf) != "" {
			rl.SetPrompt("= ")
			continue
		}
		// The input is complete: save it to history as one entry.
		if entry != "" {
			_ = rl.SaveHistory(entry)
		}
		buf, entry = "", ""
		rl.SetPrompt("- ")
	}
}
