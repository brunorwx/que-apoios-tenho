//go:build js && wasm

// Command wasm exposes the rules engine to the browser as globalThis.queApoios.
//
//	queApoios.evaluate(householdJSON) -> responseJSON | {"error": "..."}
//	queApoios.meta() -> {"years": [...], "rules_last_verified": "...", "municipalities": [...]}
//
// Everything runs locally: no network access, no storage.
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/brunorwx/que-apoios-tenho/api"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

func main() {
	set := params.MustDefault()
	obj := js.Global().Get("Object").New()
	obj.Set("evaluate", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 {
			return errorJSON("evaluate expects one JSON string")
		}
		return api.EvaluateJSON([]byte(args[0].String()), set)
	}))
	obj.Set("meta", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		b, err := json.Marshal(api.Meta(set))
		if err != nil {
			return errorJSON(err.Error())
		}
		return string(b)
	}))
	js.Global().Set("queApoios", obj)
	select {} // keep the Go runtime alive for callbacks
}

func errorJSON(msg string) string {
	b, _ := json.Marshal(map[string]string{"error": msg})
	return string(b)
}
