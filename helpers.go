package main

import (
	"fmt"
	"regexp"
	"strconv"
)

// This file holds internal helpers shared by the template functions in func.go.
// Nothing here is exposed to templates, so it is intentionally excluded from the
// generated function map and docs (the generator only parses func.go).

// withRegex compiles expr and applies f to it, centralizing the compile and
// error handling shared by the regex template functions.
func withRegex[R any](expr string, f func(*regexp.Regexp) R) (R, error) {
	r, err := regexp.Compile(expr)
	if err != nil {
		var zero R
		return zero, err
	}
	return f(r), nil
}

// toFloat coerces a template value to float64. JSON numbers decode to float64
// while template numeric literals arrive as int, so arithmetic funcs normalize
// through here. float64(3) formats as "3", so integral results print cleanly.
func toFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	default:
		return 0
	}
}

// foldNums coerces each arg to float64 and folds them left-to-right from init,
// backing the variadic arithmetic functions.
func foldNums(init float64, op func(a, b float64) float64, nums []any) float64 {
	acc := init
	for _, n := range nums {
		acc = op(acc, toFloat(n))
	}
	return acc
}

// list2any widens a typed slice to []any so it composes with the list helpers.
func list2any[T any](s []T) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// toStrings renders each element with fmt.Sprint, the shared stringify step
// behind join and sortAlpha.
func toStrings[T any](s []T) []string {
	out := make([]string, len(s))
	for i, v := range s {
		out[i] = fmt.Sprint(v)
	}
	return out
}

// isEmpty reports whether v is the zero value for its type. JSON decodes into a
// fixed set of types, so a type switch covers every value a template can see.
func isEmpty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case bool:
		return !x
	case string:
		return x == ""
	case float64:
		return x == 0
	case int:
		return x == 0
	case []any:
		return len(x) == 0
	case map[string]any:
		return len(x) == 0
	default:
		return false
	}
}
