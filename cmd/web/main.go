//go:build js && wasm

// Command web lets the demo page call the formatter from JavaScript.
package main

import (
	"syscall/js"

	"go-reloaded/reloaded"
)

func main() {
	js.Global().Set("goReloaded", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return reloaded.Format(args[0].String())
	}))
	js.Global().Call("goReloadedReady")
	select {}
}
