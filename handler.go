package main

import (
	"strings"
	"sync"
)

var Handlers = map[string]func([]Value) Value{
	"PING":    ping,
	"SET":     set,
	"GET":     get,
	"HSET":    hset,
	"HGET":    hget,
	"HGETALL": hgetall,
}

var (
	sets   = make(map[string]string)
	setsMu sync.RWMutex

	hsets   = make(map[string]map[string]string)
	hsetsMu sync.RWMutex
)

func ping(args []Value) Value {
	if len(args) == 0 {
		return Value{typ: "string", str: "PONG"}
	}
	if len(args) != 1 || args[0].typ != "bulk" {
		return commandError("ping")
	}
	return Value{typ: "string", str: args[0].bulk}
}

func set(args []Value) Value {
	if len(args) != 2 || args[0].typ != "bulk" || args[1].typ != "bulk" {
		return commandError("set")
	}

	setsMu.Lock()
	sets[args[0].bulk] = args[1].bulk
	setsMu.Unlock()

	return Value{typ: "string", str: "OK"}
}

func get(args []Value) Value {
	if len(args) != 1 || args[0].typ != "bulk" {
		return commandError("get")
	}

	setsMu.RLock()
	value, ok := sets[args[0].bulk]
	setsMu.RUnlock()
	if !ok {
		return Value{typ: "null"}
	}

	return Value{typ: "bulk", bulk: value}
}

func hset(args []Value) Value {
	if len(args) != 3 || args[0].typ != "bulk" || args[1].typ != "bulk" || args[2].typ != "bulk" {
		return commandError("hset")
	}

	hsetsMu.Lock()
	if hsets[args[0].bulk] == nil {
		hsets[args[0].bulk] = make(map[string]string)
	}
	hsets[args[0].bulk][args[1].bulk] = args[2].bulk
	hsetsMu.Unlock()

	return Value{typ: "string", str: "OK"}
}

func hget(args []Value) Value {
	if len(args) != 2 || args[0].typ != "bulk" || args[1].typ != "bulk" {
		return commandError("hget")
	}

	hsetsMu.RLock()
	fields, hashExists := hsets[args[0].bulk]
	value, ok := fields[args[1].bulk]
	hsetsMu.RUnlock()
	if !hashExists || !ok {
		return Value{typ: "null"}
	}

	return Value{typ: "bulk", bulk: value}
}

func hgetall(args []Value) Value {
	if len(args) != 1 || args[0].typ != "bulk" {
		return commandError("hgetall")
	}

	hsetsMu.RLock()
	fields := hsets[args[0].bulk]
	result := make([]Value, 0, len(fields)*2)
	for field, value := range fields {
		result = append(result,
			Value{typ: "bulk", bulk: field},
			Value{typ: "bulk", bulk: value},
		)
	}
	hsetsMu.RUnlock()

	return Value{typ: "array", array: result}
}

func commandError(command string) Value {
	return Value{
		typ: "error",
		str: "ERR wrong number of arguments for '" + strings.ToLower(command) + "' command",
	}
}
