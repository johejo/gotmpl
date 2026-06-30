// Command gendoc parses func.go and generates funcs_gen.go, which contains the
// template funcMap and the funcDocs table used by `gotmpl -funcs`. func.go is the
// single source of truth; run `go generate` after editing it.
package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"log"
	"os"
	"sort"
	"strings"
	"text/template"
)

// outTmpl is the gotmpl template used to render funcs_gen.go.
//
//go:embed funcs_gen.go.tmpl
var outTmpl string

const (
	srcFile = "func.go"
	outFile = "funcs_gen.go"
)

// entry describes one template function. The json tags name the keys the codegen
// template (funcs_gen.go.tmpl) reads, e.g. {{ .tmplName }}; render maps each entry
// to those keys before executing the template.
type entry struct {
	TmplName string `json:"tmplName"` // name used in templates and the funcMap key
	GoName   string `json:"goName"`   // Go identifier of the wrapper function
	Category string `json:"category"`
	Sig      string `json:"sig"`     // display signature, e.g. "repeat(count int, s string) string"
	Summary  string `json:"summary"` // first line of the doc comment
}

func main() {
	log.SetFlags(0)

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, srcFile, nil, parser.ParseComments)
	if err != nil {
		log.Fatalf("parse %s: %v", srcFile, err)
	}

	categories := collectCategories(f)

	var entries []entry
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil {
			continue
		}
		e := entry{
			GoName:   fn.Name.Name,
			TmplName: fn.Name.Name,
			Category: categoryFor(categories, fn.Pos()),
		}
		if e.Category == "" {
			// Helpers above the first category marker are not template funcs.
			continue
		}
		if override := nameDirective(fn.Doc); override != "" {
			e.TmplName = override
		}
		e.Summary = firstLine(docText(fn.Doc))
		e.Sig = signature(fset, e.TmplName, fn.Type)
		entries = append(entries, e)
	}

	out := render(entries)
	formatted, err := format.Source(out)
	if err != nil {
		log.Fatalf("format generated source: %v\n%s", err, out)
	}
	if err := os.WriteFile(outFile, formatted, 0o644); err != nil {
		log.Fatalf("write %s: %v", outFile, err)
	}
	fmt.Printf("wrote %s (%d functions)\n", outFile, len(entries))
}

type catMarker struct {
	pos  token.Pos
	name string
}

// collectCategories returns the //gotmpl:category markers in source order.
func collectCategories(f *ast.File) []catMarker {
	var markers []catMarker
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if name, ok := strings.CutPrefix(c.Text, "//gotmpl:category "); ok {
				markers = append(markers, catMarker{c.Pos(), strings.TrimSpace(name)})
			}
		}
	}
	sort.Slice(markers, func(i, j int) bool { return markers[i].pos < markers[j].pos })
	return markers
}

// categoryFor returns the category of the most recent marker before pos.
func categoryFor(markers []catMarker, pos token.Pos) string {
	cat := ""
	for _, m := range markers {
		if m.pos < pos {
			cat = m.name
		}
	}
	return cat
}

// nameDirective returns the template name from a //gotmpl:name directive, if any.
func nameDirective(doc *ast.CommentGroup) string {
	if doc == nil {
		return ""
	}
	for _, c := range doc.List {
		if name, ok := strings.CutPrefix(c.Text, "//gotmpl:name "); ok {
			return strings.TrimSpace(name)
		}
	}
	return ""
}

// docText returns the human-readable doc text. CommentGroup.Text already strips
// //gotmpl:* directive lines.
func docText(doc *ast.CommentGroup) string {
	if doc == nil {
		return ""
	}
	return doc.Text()
}

func firstLine(s string) string {
	for line := range strings.SplitSeq(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}

// signature renders the function type as "name(params) results" by printing the
// AST FuncType and swapping the leading "func" for the template name.
func signature(fset *token.FileSet, name string, ft *ast.FuncType) string {
	var b bytes.Buffer
	if err := printer.Fprint(&b, fset, ft); err != nil {
		log.Fatalf("print signature for %s: %v", name, err)
	}
	return name + strings.TrimPrefix(b.String(), "func")
}

// render produces funcs_gen.go by executing funcs_gen.go.tmpl against entries.
// The codegen template reads JSON-tagged keys (e.g. {{ .tmplName }}), so the
// FuncMap mirrors the gotmpl CLI's "quote" and entries are passed as a slice of
// maps keyed by those json tags — keeping the template identical to the one the
// CLI would render.
func render(entries []entry) []byte {
	funcs := template.FuncMap{
		"quote": func(s any) string { return fmt.Sprintf("%q", fmt.Sprint(s)) },
	}
	t, err := template.New("funcs_gen").Funcs(funcs).Parse(outTmpl)
	if err != nil {
		log.Fatalf("parse template: %v", err)
	}

	rows := make([]map[string]string, len(entries))
	for i, e := range entries {
		rows[i] = map[string]string{
			"tmplName": e.TmplName,
			"goName":   e.GoName,
			"category": e.Category,
			"sig":      e.Sig,
			"summary":  e.Summary,
		}
	}

	var b bytes.Buffer
	if err := t.Execute(&b, rows); err != nil {
		log.Fatalf("execute template: %v", err)
	}
	return b.Bytes()
}
