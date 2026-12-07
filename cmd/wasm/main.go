//go:build js && wasm

// Command wasm exposes a Mole session to JavaScript for embedding hosts
// such as the Whelk browser shell. It exports:
//
//	moleHostVersion        1
//	moleHostEval(source)   JSON string {output, failed, error}
//	moleHostReset()        discards every definition
//
// and calls globalThis.moleReady() once the exports are installed.
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/holmes89/mole/interp"
)

func main() {
	session := interp.NewHostSession()
	js.Global().Set("moleHostVersion", 1)
	js.Global().Set("moleHostEval", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return `{"output":"","failed":true,"error":"moleHostEval expects one source string"}`
		}
		b, _ := json.Marshal(session.Eval(args[0].String()))
		return string(b)
	}))
	js.Global().Set("moleHostReset", js.FuncOf(func(js.Value, []js.Value) any {
		session.Reset()
		return nil
	}))
	if ready := js.Global().Get("moleReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {}
}
