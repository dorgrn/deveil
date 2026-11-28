//go:build js && wasm

// Command deveil-wasm exposes the scanner to the browser demo as
// deveilScan(filename, text) -> JSON string. Text never leaves the page.
package main

import (
	"syscall/js"

	"github.com/dorgrn/deveil/internal/scan"
)

func main() {
	js.Global().Set("deveilScan", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 2 {
			return `{"error":"usage: deveilScan(filename, text)"}`
		}
		return scan.JSON(args[0].String(), args[1].String())
	}))
	js.Global().Set("deveilReady", true)
	select {}
}
