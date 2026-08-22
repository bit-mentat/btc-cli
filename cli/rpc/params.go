package rpc

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Positional turns raw shell tokens into JSON-RPC params, the way bitcoin-cli
// does: a token that parses as complete JSON is sent as that JSON value,
// anything else is sent as a string.
//
//	getblock <hash> 2   -> ["<hash>", 2]      not ["<hash>", "2"]
//	sendmany "" '{"a":1}' -> ["", {"a":1}]
func Positional(args []string) []any {
	params := make([]any, 0, len(args))
	for _, a := range args {
		params = append(params, coerce(a))
	}
	return params
}

// Named parses key=value tokens for methods called with named arguments.
func Named(args []string) (map[string]any, error) {
	params := make(map[string]any, len(args))
	for _, a := range args {
		key, value, found := strings.Cut(a, "=")
		if !found || key == "" {
			return nil, fmt.Errorf("named argument %q must be in key=value form", a)
		}
		params[key] = coerce(value)
	}
	return params, nil
}

// coerce parses s as a JSON value, but only if the whole token is consumed.
// The trailing-token check matters: a legacy address like
// 1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa decodes as the number 1 with no error,
// leaving "A1zP..." unread. Without the io.EOF check it would be sent as 1.
func coerce(s string) any {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber() // keep 100000000 an integer instead of float64 -> 1e+08

	var v any
	if err := dec.Decode(&v); err != nil {
		return s
	}
	if _, err := dec.Token(); err != io.EOF {
		return s
	}
	return v
}
