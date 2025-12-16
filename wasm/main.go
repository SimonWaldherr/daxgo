//go:build js && wasm
// +build js,wasm

package main

import (
	"daxgo/dax"
	"syscall/js"
)

func main() {
	js.Global().Set("daxEval", js.FuncOf(daxEval))
	// Keep running
	select {}
}

func daxEval(this js.Value, args []js.Value) any {
	if len(args) < 2 {
		return map[string]any{"ok": false, "error": "usage: daxEval(expr, modelJson)"}
	}
	expr := args[0].String()
	modelJSON := args[1].String()

	m, err := dax.NewModelFromJSON([]byte(modelJSON))
	if err != nil {
		return map[string]any{"ok": false, "error": err.Error()}
	}
	ast, err := dax.Parse(expr)
	if err != nil {
		return map[string]any{"ok": false, "error": err.Error()}
	}
	v, err := dax.Eval(ast, dax.NewEvalCtx(m))
	if err != nil {
		return map[string]any{"ok": false, "error": err.Error()}
	}

	switch v.Kind {
	case dax.KindBlank:
		return map[string]any{"ok": true, "value": nil}
	case dax.KindNumber:
		return map[string]any{"ok": true, "value": v.Num}
	case dax.KindString:
		return map[string]any{"ok": true, "value": v.Str}
	case dax.KindBool:
		return map[string]any{"ok": true, "value": v.Bool}
	default:
		return map[string]any{"ok": true, "value": v.String()}
	}
}
