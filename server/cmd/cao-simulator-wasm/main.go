//go:build js && wasm

// Command cao-simulator-wasm exposes CAO's Go enterprise simulator to the
// browser dashboard demo as globalThis.__caoSimulator.
package main

import (
	"encoding/json"
	"errors"
	"strings"
	"syscall/js"

	"github.com/githubnext/gh-cao/server/internal/simulator/enterprise"
)

func respond(value any, err error) any {
	if err != nil {
		kind := "Error"
		var rangeError enterprise.RangeError
		var typeError enterprise.TypeError
		switch {
		case errors.As(err, &rangeError):
			kind = "RangeError"
		case errors.As(err, &typeError):
			kind = "TypeError"
		}
		return encode(map[string]any{"error": map[string]string{"type": kind, "message": err.Error()}})
	}
	return encode(map[string]any{"value": value})
}

func encode(value any) string {
	var buffer strings.Builder
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return `{"error":{"type":"Error","message":"Synthetic simulator could not encode its result."}}`
	}
	return buffer.String()
}

func function(handler func(args []js.Value) (any, error)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any { return respond(handler(args)) })
}

func main() {
	activities := map[int]*enterprise.Activity{}
	nextHandle := 0
	api := map[string]any{
		"constants": function(func([]js.Value) (any, error) { return enterprise.Constants(), nil }),
		"repository": function(func(args []js.Value) (any, error) {
			return enterprise.Repository(args[0].Float())
		}),
		"repositories": function(func(args []js.Value) (any, error) {
			start, count := args[0].Float(), args[1].Int()
			names := make([]string, 0, max(count, 0))
			for offset := range count {
				name, err := enterprise.Repository(start + float64(offset))
				if err != nil {
					return nil, err
				}
				names = append(names, name)
			}
			return names, nil
		}),
		"inventory": function(func(args []js.Value) (any, error) {
			return enterprise.InventoryInput(args[0].Float(), args[1].String())
		}),
		"memory": function(func(args []js.Value) (any, error) { return enterprise.Memory(args[0].Float()), nil }),
		"activityStart": function(func(args []js.Value) (any, error) {
			var options enterprise.ActivityOptions
			if err := json.Unmarshal([]byte(args[1].String()), &options); err != nil {
				return nil, enterprise.TypeError{Message: "Synthetic activity options must be JSON."}
			}
			activity, err := enterprise.NewActivity(args[0].Float(), options)
			if err != nil {
				return nil, err
			}
			nextHandle++
			activities[nextHandle] = activity
			return map[string]any{"handle": nextHandle, "plan": activity.Plan()}, nil
		}),
		// activityNext returns [json, ...sessions]; each run record's
		// session is replaced by its index so large JSONL text is never re-escaped.
		"activityNext": js.FuncOf(func(_ js.Value, args []js.Value) any {
			handle := args[0].Int()
			activity, ok := activities[handle]
			if !ok {
				return respond(nil, enterprise.SimulationError{Message: "Synthetic activity handle is closed."})
			}
			batch, err := activity.Next()
			if err != nil || batch == nil {
				delete(activities, handle)
				return respond(batch, err)
			}
			sessions := []any{}
			for _, record := range batch.Records {
				if fields, ok := record.(map[string]any); ok {
					if session, ok := fields["session"].(string); ok {
						sessions = append(sessions, session)
						fields["session"] = len(sessions)
					}
				}
			}
			return js.ValueOf(append([]any{respond(batch, nil)}, sessions...))
		}),
		"activityClose": function(func(args []js.Value) (any, error) {
			delete(activities, args[0].Int())
			return nil, nil
		}),
	}
	js.Global().Set("__caoSimulator", js.ValueOf(api))
	select {}
}
