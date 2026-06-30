package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRender(t *testing.T) {
	tests := []struct {
		name string
		tmpl string
		data any
		want string
	}{
		// string functions
		{name: "lower", tmpl: `{{ lower "HELLO" }}`, want: "hello"},
		{name: "upper", tmpl: `{{ upper "hello" }}`, want: "HELLO"},
		{name: "repeat", tmpl: `{{ repeat 3 "ab" }}`, want: "ababab"},
		{name: "trim", tmpl: `{{ trim "  hello  " }}`, want: "hello"},
		{name: "trimPrefix", tmpl: `{{ trimPrefix "foo" "foobar" }}`, want: "bar"},
		{name: "trimSuffix", tmpl: `{{ trimSuffix "bar" "foobar" }}`, want: "foo"},
		{name: "trimAll", tmpl: `{{ trimAll "$" "$5.00$" }}`, want: "5.00"},
		{name: "trimAll pipe", tmpl: `{{ "$5.00$" | trimAll "$" }}`, want: "5.00"},
		{name: "trimLeft", tmpl: `{{ trimLeft "$" "$5.00$" }}`, want: "5.00$"},
		{name: "trimRight", tmpl: `{{ trimRight "$" "$5.00$" }}`, want: "$5.00"},
		{name: "quote string", tmpl: `{{ quote "hello" }}`, want: `"hello"`},
		{name: "quote int", tmpl: `{{ quote 5 }}`, want: `"5"`},
		{name: "quote bool", tmpl: `{{ quote true }}`, want: `"true"`},
		{name: "nospace", tmpl: `{{ nospace "  a b  c " }}`, want: "abc"},
		{name: "cat", tmpl: `{{ cat "a" "" "b" "c" }}`, want: "a b c"},
		{name: "substr", tmpl: `{{ substr 1 4 "hello" }}`, want: "ell"},
		{name: "substr pipe", tmpl: `{{ "hello" | substr 0 3 }}`, want: "hel"},
		{name: "substr clamp", tmpl: `{{ substr 0 100 "hi" }}`, want: "hi"},
		{name: "trunc", tmpl: `{{ trunc 3 "hello" }}`, want: "hel"},
		{name: "trunc negative", tmpl: `{{ trunc -3 "hello" }}`, want: "llo"},
		{name: "trunc overflow", tmpl: `{{ trunc 100 "hi" }}`, want: "hi"},

		// substring predicates
		{name: "contains true", tmpl: `{{ contains "ell" "hello" }}`, want: "true"},
		{name: "contains false", tmpl: `{{ contains "xyz" "hello" }}`, want: "false"},
		{name: "hasPrefix true", tmpl: `{{ hasPrefix "he" "hello" }}`, want: "true"},
		{name: "hasPrefix false", tmpl: `{{ hasPrefix "lo" "hello" }}`, want: "false"},
		{name: "hasSuffix true", tmpl: `{{ hasSuffix "lo" "hello" }}`, want: "true"},
		{name: "hasSuffix false", tmpl: `{{ hasSuffix "he" "hello" }}`, want: "false"},

		{name: "count", tmpl: `{{ count "a" "banana" }}`, want: "3"},
		{name: "replace", tmpl: `{{ replace "a" "o" "banana" }}`, want: "bonono"},
		{name: "replace pipe", tmpl: `{{ "banana" | replace "a" "o" }}`, want: "bonono"},
		{name: "split", tmpl: `{{ split "," "a,b,c" }}`, want: "[a b c]"},
		{name: "split first", tmpl: `{{ "a,b,c" | split "," | first }}`, want: "a"},
		{name: "fields", tmpl: `{{ fields "  a  b c " }}`, want: "[a b c]"},
		{name: "join", tmpl: `{{ join "|" (list "a" "b" "c") }}`, want: "a|b|c"},
		{name: "split join", tmpl: `{{ split "," "a,b,c" | join "|" }}`, want: "a|b|c"},

		// strconv
		{name: "atoi", tmpl: `{{ atoi "42" }}`, want: "42"},

		// math
		{name: "add", tmpl: `{{ add 1 2 }}`, want: "3"},
		{name: "add variadic", tmpl: `{{ add 1 2 3 4 }}`, want: "10"},
		{name: "add float", tmpl: `{{ add 1.5 2 }}`, want: "3.5"},
		{name: "add data float64", tmpl: `{{ add .a .b }}`, data: map[string]any{"a": 1.0, "b": 2.0}, want: "3"},
		{name: "sub", tmpl: `{{ sub 10 3 }}`, want: "7"},
		{name: "mul", tmpl: `{{ mul 2 3 4 }}`, want: "24"},
		{name: "div", tmpl: `{{ div 7 2 }}`, want: "3.5"},
		{name: "mod", tmpl: `{{ mod 7 3 }}`, want: "1"},
		{name: "max", tmpl: `{{ max 3 7 2 }}`, want: "7"},
		{name: "min", tmpl: `{{ min 3 7 2 }}`, want: "2"},

		// filepath
		{name: "base", tmpl: `{{ base "/foo/bar/baz.txt" }}`, want: "baz.txt"},
		{name: "clean", tmpl: `{{ clean "/foo/../bar" }}`, want: "/bar"},
		{name: "dir", tmpl: `{{ dir "/foo/bar/baz.txt" }}`, want: "/foo/bar"},
		{name: "ext", tmpl: `{{ ext "/foo/bar/baz.txt" }}`, want: ".txt"},
		{name: "isAbs true", tmpl: `{{ isAbs "/foo/bar" }}`, want: "true"},
		{name: "isAbs false", tmpl: `{{ isAbs "foo/bar" }}`, want: "false"},

		// regexp
		{name: "regexMatch true", tmpl: `{{ regexMatch "^h.llo$" "hello" }}`, want: "true"},
		{name: "regexMatch false", tmpl: `{{ regexMatch "^x" "hello" }}`, want: "false"},
		{name: "regexFind", tmpl: `{{ regexFind "[0-9]+" "abc123def" }}`, want: "123"},
		{name: "regexReplaceAll", tmpl: `{{ regexReplaceAll "[0-9]" "_" "a1b2c3" }}`, want: "a_b_c_"},
		{name: "regexReplaceAll pipe", tmpl: `{{ "a1b2c3" | regexReplaceAll "[0-9]" "_" }}`, want: "a_b_c_"},
		{name: "regexQuoteMeta", tmpl: `{{ regexQuoteMeta "a.b" }}`, want: `a\.b`},

		// data access
		{name: "data field", tmpl: `{{ .foo }}`, data: map[string]any{"foo": "bar"}, want: "bar"},

		// list
		{name: "list", tmpl: `{{ list "a" "b" "c" }}`, want: "[a b c]"},
		{name: "first", tmpl: `{{ first (list "a" "b" "c") }}`, want: "a"},
		{name: "last", tmpl: `{{ last (list "a" "b" "c") }}`, want: "c"},
		{name: "rest", tmpl: `{{ rest (list "a" "b" "c") }}`, want: "[b c]"},
		{name: "initial", tmpl: `{{ initial (list "a" "b" "c") }}`, want: "[a b]"},
		{name: "reverse", tmpl: `{{ reverse (list "a" "b" "c") }}`, want: "[c b a]"},
		{name: "uniq", tmpl: `{{ uniq (list "a" "b" "a" "c" "b") }}`, want: "[a b c]"},
		{name: "append", tmpl: `{{ append "c" (list "a" "b") }}`, want: "[a b c]"},
		{name: "append pipe", tmpl: `{{ list "a" "b" | append "c" }}`, want: "[a b c]"},
		{name: "prepend", tmpl: `{{ prepend "a" (list "b" "c") }}`, want: "[a b c]"},
		{name: "concat", tmpl: `{{ concat (list "a" "b") (list "c" "d") }}`, want: "[a b c d]"},
		{name: "has true", tmpl: `{{ has "b" (list "a" "b" "c") }}`, want: "true"},
		{name: "has false", tmpl: `{{ has "z" (list "a" "b" "c") }}`, want: "false"},
		{name: "sortAlpha", tmpl: `{{ sortAlpha (list "c" "a" "b") }}`, want: "[a b c]"},
		{name: "sortAlpha pipe", tmpl: `{{ "c,a,b" | split "," | sortAlpha }}`, want: "[a b c]"},

		// dict
		{name: "dict", tmpl: `{{ dict "a" 1 "b" 2 }}`, want: "map[a:1 b:2]"},
		{name: "keys", tmpl: `{{ keys (dict "b" 2 "a" 1 "c" 3) }}`, want: "[a b c]"},
		{name: "values", tmpl: `{{ values (dict "b" 2 "a" 1 "c" 3) }}`, want: "[1 2 3]"},
		{name: "hasKey true", tmpl: `{{ hasKey "a" (dict "a" 1) }}`, want: "true"},
		{name: "hasKey false", tmpl: `{{ hasKey "z" (dict "a" 1) }}`, want: "false"},
		{name: "get", tmpl: `{{ get "a" (dict "a" 1 "b" 2) }}`, want: "1"},

		// indent / nindent
		{name: "indent", tmpl: `{{ indent 2 "a\nb" }}`, want: "  a\n  b"},
		{name: "indent pipe", tmpl: `{{ "a\nb" | indent 2 }}`, want: "  a\n  b"},
		{name: "nindent", tmpl: `{{ nindent 2 "a\nb" }}`, want: "\n  a\n  b"},

		// json
		{name: "toJSON", tmpl: `{{ toJSON (dict "a" 1) }}`, want: `{"a":1}`},
		{name: "toJSON list", tmpl: `{{ toJSON (list 1 2 3) }}`, want: `[1,2,3]`},
		{name: "fromJSON", tmpl: `{{ get "a" (fromJSON "{\"a\":\"b\"}") }}`, want: "b"},
		{name: "roundtrip", tmpl: `{{ "[1,2,3]" | fromJSON | toJSON }}`, want: `[1,2,3]`},
		{name: "toPrettyJSON", tmpl: `{{ toPrettyJSON (dict "a" 1) }}`, want: "{\n  \"a\": 1\n}"},

		// default
		{name: "default empty string", tmpl: `{{ default "x" "" }}`, want: "x"},
		{name: "default nonempty string", tmpl: `{{ default "x" "y" }}`, want: "y"},
		{name: "default pipe", tmpl: `{{ "" | default "x" }}`, want: "x"},
		{name: "default nil", tmpl: `{{ default "x" .missing }}`, want: "x"},
		{name: "default zero", tmpl: `{{ default "x" 0 }}`, want: "x"},
		{name: "default empty list", tmpl: `{{ default "x" (list) }}`, want: "x"},
		{name: "default false", tmpl: `{{ default "x" false }}`, want: "x"},

		// base64
		{name: "b64enc", tmpl: `{{ b64enc "hello" }}`, want: "aGVsbG8="},
		{name: "b64dec", tmpl: `{{ b64dec "aGVsbG8=" }}`, want: "hello"},
		{name: "b64 roundtrip", tmpl: `{{ "hello world" | b64enc | b64dec }}`, want: "hello world"},

		// empty / coalesce / ternary
		{name: "empty true", tmpl: `{{ empty "" }}`, want: "true"},
		{name: "empty false", tmpl: `{{ empty "x" }}`, want: "false"},
		{name: "coalesce", tmpl: `{{ coalesce "" 0 "x" "y" }}`, want: "x"},
		{name: "coalesce all empty", tmpl: `{{ coalesce "" 0 }}`, want: "<no value>"},
		{name: "ternary true", tmpl: `{{ ternary "yes" "no" true }}`, want: "yes"},
		{name: "ternary false", tmpl: `{{ ternary "yes" "no" false }}`, want: "no"},
		{name: "ternary pipe", tmpl: `{{ true | ternary "yes" "no" }}`, want: "yes"},

		// until / untilStep
		{name: "until", tmpl: `{{ until 4 }}`, want: "[0 1 2 3]"},
		{name: "until zero", tmpl: `{{ until 0 }}`, want: "[]"},
		{name: "until range", tmpl: `{{ range until 3 }}{{ . }},{{ end }}`, want: "0,1,2,"},
		{name: "untilStep", tmpl: `{{ untilStep 0 10 2 }}`, want: "[0 2 4 6 8]"},
		{name: "untilStep down", tmpl: `{{ untilStep 5 0 -2 }}`, want: "[5 3 1]"},
		{name: "untilStep zero step", tmpl: `{{ untilStep 0 10 0 }}`, want: "[]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sb strings.Builder
			if err := render(&sb, tt.tmpl, tt.data); err != nil {
				t.Fatalf("render() error = %v", err)
			}
			if got := sb.String(); got != tt.want {
				t.Errorf("render() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRenderSha256sum(t *testing.T) {
	var sb strings.Builder
	if err := render(&sb, `{{ sha256sum "hello" }}`, nil); err != nil {
		t.Fatalf("render() error = %v", err)
	}
	hash := sha256.Sum256([]byte("hello"))
	want := hex.EncodeToString(hash[:])
	if got := sb.String(); got != want {
		t.Errorf("render() = %q, want %q", got, want)
	}
}

func TestRenderEnv(t *testing.T) {
	t.Setenv("GOTMPL_TEST_ENV", "value123")
	var sb strings.Builder
	if err := render(&sb, `{{ env "GOTMPL_TEST_ENV" }}`, nil); err != nil {
		t.Fatalf("render() error = %v", err)
	}
	if got, want := sb.String(), "value123"; got != want {
		t.Errorf("render() = %q, want %q", got, want)
	}
}

// TestFuncDocsInSync guards the generated funcs_gen.go: every template function
// must have exactly one doc entry and vice versa. A mismatch means `go generate`
// is stale.
func TestFuncDocsInSync(t *testing.T) {
	if len(funcDocs) != len(funcMap) {
		t.Fatalf("funcDocs has %d entries, funcMap has %d; run `go generate`", len(funcDocs), len(funcMap))
	}
	for _, d := range funcDocs {
		if _, ok := funcMap[d.Name]; !ok {
			t.Errorf("funcDocs lists %q but funcMap has no such function", d.Name)
		}
		if d.Summary == "" {
			t.Errorf("function %q has no doc summary", d.Name)
		}
		if d.Category == "" {
			t.Errorf("function %q has no category", d.Name)
		}
	}
}

// TestBuildVersion checks that an ldflags-injected version wins over the
// embedded build info fallback.
func TestBuildVersion(t *testing.T) {
	orig := version
	t.Cleanup(func() { version = orig })

	version = "v1.2.3"
	if got, want := buildVersion(), "v1.2.3"; got != want {
		t.Errorf("buildVersion() = %q, want %q", got, want)
	}

	// With no injected version it falls back to build info, which is always
	// non-empty under `go test`.
	version = ""
	if got := buildVersion(); got == "" {
		t.Error("buildVersion() = empty, want non-empty fallback")
	}
}

func TestRenderNow(t *testing.T) {
	var sb strings.Builder
	if err := render(&sb, `{{ now.Year }}`, nil); err != nil {
		t.Fatalf("render() error = %v", err)
	}
	if got, want := sb.String(), strconv.Itoa(time.Now().Year()); got != want {
		t.Errorf("render() = %q, want %q", got, want)
	}
}
