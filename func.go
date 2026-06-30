package main

// Every template function lives here as a named wrapper with a doc comment and a
// //gotmpl:category marker. internal/gendoc parses this file to generate the
// funcMap and the -funcs documentation in funcs_gen.go, so it is the single
// source of truth: add a function here, run `go generate`, and it is wired up.
//
// Conventions:
//   - The wrapper's name is the template name. Where the name is a Go keyword or
//     builtin we cannot shadow, add a "//gotmpl:name <template-name>" directive.
//   - The subject argument comes last so functions compose in pipelines, e.g.
//     {{ .x | trimPrefix "foo" }}.
//
//go:generate go run ./internal/gendoc

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

//gotmpl:category string

// lower returns s lowercased.
func lower(s string) string { return strings.ToLower(s) }

// upper returns s uppercased.
func upper(s string) string { return strings.ToUpper(s) }

// repeat returns s concatenated count times.
func repeat(count int, s string) string { return strings.Repeat(s, count) }

// trim removes leading and trailing whitespace from s.
func trim(s string) string { return strings.TrimSpace(s) }

// trimAll removes all leading and trailing characters in cutset from s.
func trimAll(cutset, s string) string { return strings.Trim(s, cutset) }

// trimLeft removes all leading characters in cutset from s.
func trimLeft(cutset, s string) string { return strings.TrimLeft(s, cutset) }

// trimRight removes all trailing characters in cutset from s.
func trimRight(cutset, s string) string { return strings.TrimRight(s, cutset) }

// trimPrefix removes prefix from the start of s if present.
func trimPrefix(prefix, s string) string { return strings.TrimPrefix(s, prefix) }

// trimSuffix removes suffix from the end of s if present.
func trimSuffix(suffix, s string) string { return strings.TrimSuffix(s, suffix) }

// quote returns s formatted as a double-quoted Go string literal.
func quote(s any) string { return fmt.Sprintf("%q", fmt.Sprint(s)) }

// nospace removes all whitespace from s.
func nospace(s string) string { return strings.Join(strings.Fields(s), "") }

// cat joins its non-empty arguments with single spaces.
func cat(items ...any) string {
	ss := make([]string, 0, len(items))
	for _, it := range items {
		if s := fmt.Sprint(it); s != "" {
			ss = append(ss, s)
		}
	}
	return strings.Join(ss, " ")
}

// substr returns the runes of s from start up to end, clamping out-of-range
// indices so it never panics.
func substr(start, end int, s string) string {
	r := []rune(s)
	if start < 0 {
		start = 0
	}
	if end > len(r) {
		end = len(r)
	}
	if start >= end {
		return ""
	}
	return string(r[start:end])
}

// trunc keeps the first n runes of s, or the last -n runes when n is negative.
func trunc(n int, s string) string {
	r := []rune(s)
	switch {
	case n >= 0 && n < len(r):
		return string(r[:n])
	case n < 0 && -n < len(r):
		return string(r[len(r)+n:])
	default:
		return s
	}
}

// indent prepends n spaces to every line of s.
func indent(n int, s string) string {
	pad := strings.Repeat(" ", n)
	return pad + strings.ReplaceAll(s, "\n", "\n"+pad)
}

// nindent is like indent but also prepends a leading newline.
func nindent(n int, s string) string { return "\n" + indent(n, s) }

// contains reports whether s contains substr.
func contains(substr, s string) bool { return strings.Contains(s, substr) }

// hasPrefix reports whether s begins with prefix.
func hasPrefix(prefix, s string) bool { return strings.HasPrefix(s, prefix) }

// hasSuffix reports whether s ends with suffix.
func hasSuffix(suffix, s string) bool { return strings.HasSuffix(s, suffix) }

// count returns the number of non-overlapping occurrences of substr in s.
func count(substr, s string) int { return strings.Count(s, substr) }

// replace returns s with every occurrence of old replaced by new.
func replace(old, new, s string) string { return strings.ReplaceAll(s, old, new) }

// split splits s around each instance of sep, returning the parts as a list.
func split(sep, s string) []any { return list2any(strings.Split(s, sep)) }

// fields splits s around whitespace, returning the parts as a list.
func fields(s string) []any { return list2any(strings.Fields(s)) }

// join concatenates the elements of list, inserting sep between them.
func join(sep string, list []any) string { return strings.Join(toStrings(list), sep) }

//gotmpl:category math

// atoi parses s as a base-10 integer.
func atoi(s string) (int, error) { return strconv.Atoi(s) }

// add returns the sum of its arguments.
func add(nums ...any) float64 { return foldNums(0, func(a, b float64) float64 { return a + b }, nums) }

// sub returns a minus b.
func sub(a, b any) float64 { return toFloat(a) - toFloat(b) }

// mul returns the product of its arguments.
func mul(nums ...any) float64 { return foldNums(1, func(a, b float64) float64 { return a * b }, nums) }

// div returns a divided by b.
func div(a, b any) float64 { return toFloat(a) / toFloat(b) }

// mod returns the remainder of a divided by b.
func mod(a, b any) float64 { return math.Mod(toFloat(a), toFloat(b)) }

// max returns the largest of its arguments.
func max(nums ...any) float64 { return foldNums(math.Inf(-1), math.Max, nums) }

// min returns the smallest of its arguments.
func min(nums ...any) float64 { return foldNums(math.Inf(1), math.Min, nums) }

//gotmpl:category path

// base returns the last element of slash-separated path p.
func base(p string) string { return path.Base(p) }

// clean returns the shortest equivalent of slash-separated path p.
func clean(p string) string { return path.Clean(p) }

// dir returns all but the last element of slash-separated path p.
func dir(p string) string { return path.Dir(p) }

// ext returns the file name extension of path p.
func ext(p string) string { return path.Ext(p) }

// isAbs reports whether path p is absolute.
func isAbs(p string) bool { return path.IsAbs(p) }

//gotmpl:category regexp

// regexMatch reports whether s contains a match of the regular expression pattern.
func regexMatch(pattern, s string) (bool, error) { return regexp.MatchString(pattern, s) }

// regexFind returns the leftmost match of expr in s, or "" if none.
func regexFind(expr, s string) (string, error) {
	return withRegex(expr, func(r *regexp.Regexp) string { return r.FindString(s) })
}

// regexReplaceAll replaces all matches of expr in src with repl.
func regexReplaceAll(expr, repl, src string) (string, error) {
	return withRegex(expr, func(r *regexp.Regexp) string { return r.ReplaceAllString(src, repl) })
}

// regexQuoteMeta escapes all regular-expression metacharacters in s.
func regexQuoteMeta(s string) string { return regexp.QuoteMeta(s) }

//gotmpl:category crypto

// sha256sum returns the hex-encoded SHA-256 digest of s.
func sha256sum(s string) string {
	hash := sha256.Sum256([]byte(s))
	return hex.EncodeToString(hash[:])
}

//gotmpl:category date

// now returns the current local time.
func now() time.Time { return time.Now() }

//gotmpl:category flow

// default returns d when v is empty, else v.
//
//gotmpl:name default
func dflt(d, v any) any {
	if isEmpty(v) {
		return d
	}
	return v
}

// empty reports whether v is the zero value for its type.
func empty(v any) bool { return isEmpty(v) }

// coalesce returns the first non-empty argument, or nil if all are empty.
func coalesce(vals ...any) any {
	for _, v := range vals {
		if !isEmpty(v) {
			return v
		}
	}
	return nil
}

// ternary returns t when cond is true, else f.
func ternary(t, f any, cond bool) any {
	if cond {
		return t
	}
	return f
}

// until returns [0, 1, ..., n-1] for use as a range counter.
func until(n int) []any {
	if n < 0 {
		return nil
	}
	out := make([]any, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// untilStep returns [start, start+step, ...) stopping before stop. A zero or
// wrong-signed step yields an empty list rather than looping forever.
func untilStep(start, stop, step int) []any {
	var out []any
	switch {
	case step > 0:
		for i := start; i < stop; i += step {
			out = append(out, i)
		}
	case step < 0:
		for i := start; i > stop; i += step {
			out = append(out, i)
		}
	}
	return out
}

//gotmpl:category encoding

// fromJSON parses the JSON string s into a template value.
func fromJSON(s string) (any, error) {
	var v any
	err := json.Unmarshal([]byte(s), &v)
	return v, err
}

// toJSON returns the compact JSON encoding of v.
func toJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

// toPrettyJSON returns the indented JSON encoding of v.
func toPrettyJSON(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	return string(b), err
}

// b64enc returns the standard base64 encoding of s.
func b64enc(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// b64dec decodes the standard base64 string s.
func b64dec(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	return string(b), err
}

//gotmpl:category os

// env returns the value of the environment variable key, or "" if unset.
func env(key string) string { return os.Getenv(key) }

//gotmpl:category list

// list returns its arguments as a list.
func list(items ...any) []any { return items }

// first returns the first element of list, or nil if empty.
func first(list []any) any {
	if len(list) == 0 {
		return nil
	}
	return list[0]
}

// last returns the last element of list, or nil if empty.
func last(list []any) any {
	if len(list) == 0 {
		return nil
	}
	return list[len(list)-1]
}

// rest returns list without its first element.
func rest(list []any) []any {
	if len(list) == 0 {
		return nil
	}
	return list[1:]
}

// initial returns list without its last element.
func initial(list []any) []any {
	if len(list) == 0 {
		return nil
	}
	return list[:len(list)-1]
}

// reverse returns a copy of list in reverse order.
func reverse(list []any) []any {
	out := slices.Clone(list)
	slices.Reverse(out)
	return out
}

// uniq returns list with duplicate elements removed, keeping first occurrences.
func uniq(list []any) []any {
	seen := make(map[any]struct{}, len(list))
	out := make([]any, 0, len(list))
	for _, v := range list {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// append returns list with v added to the end.
//
//gotmpl:name append
func appendItem(v any, list []any) []any { return append(slices.Clone(list), v) }

// prepend returns list with v added to the front.
func prepend(v any, list []any) []any { return append([]any{v}, list...) }

// concat returns the concatenation of its lists.
func concat(lists ...[]any) []any { return slices.Concat(lists...) }

// has reports whether list contains v.
func has(v any, list []any) bool { return slices.Contains(list, v) }

// sortAlpha returns list sorted as strings, ascending.
func sortAlpha(list []any) []any {
	ss := toStrings(list)
	slices.Sort(ss)
	return list2any(ss)
}

//gotmpl:category dict

// dict builds a map from alternating key/value arguments.
func dict(pairs ...any) map[string]any {
	m := make(map[string]any, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		m[fmt.Sprint(pairs[i])] = pairs[i+1]
	}
	return m
}

// keys returns the keys of m, sorted.
func keys(m map[string]any) []string { return slices.Sorted(maps.Keys(m)) }

// values returns the values of m ordered by sorted key, so output is deterministic.
func values(m map[string]any) []any {
	out := make([]any, 0, len(m))
	for _, k := range keys(m) {
		out = append(out, m[k])
	}
	return out
}

// hasKey reports whether m contains key.
func hasKey(key string, m map[string]any) bool {
	_, ok := m[key]
	return ok
}

// get returns m[key], or nil if absent.
func get(key string, m map[string]any) any { return m[key] }
