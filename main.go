package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"runtime/debug"
	"text/template"
)

// readme is the embedded README, shown by -h/-help so the usage text and the
// documentation share a single source.
//
//go:embed README.txt
var readme string

// version is the build version, meant to be set at build time via
// -ldflags "-X main.version=...".
var version string

var (
	dataFlg    string
	funcsFlg   bool
	versionFlg bool
)

func main() {
	flag.Usage = usage
	flag.StringVar(&dataFlg, "data", "", "data for template, file path or json string")
	flag.BoolVar(&funcsFlg, "funcs", false, "list available template functions and exit")
	flag.BoolVar(&versionFlg, "version", false, "print version and exit")
	flag.Parse()

	if versionFlg {
		fmt.Println("gotmpl " + buildVersion())
		return
	}

	if funcsFlg {
		printFuncs(os.Stdout)
		return
	}

	var data any
	dataBytes := []byte(dataFlg)
	if !json.Valid(dataBytes) {
		b, err := os.ReadFile(dataFlg)
		if err != nil {
			log.Fatal(err)
		}
		dataBytes = b
	}
	if err := json.Unmarshal(dataBytes, &data); err != nil {
		log.Fatal(err)
	}

	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}

	if err := render(os.Stdout, string(b), data); err != nil {
		log.Fatal(err)
	}
}

func usage() {
	w := flag.CommandLine.Output()
	fmt.Fprintln(w, readme)
	fmt.Fprintln(w, "Flags:")
	flag.PrintDefaults()
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}

func render(w io.Writer, tmpl string, data any) error {
	t, err := template.New("stdin").Funcs(funcMap).Parse(tmpl)
	if err != nil {
		return err
	}

	if err := t.Execute(w, data); err != nil {
		return err
	}
	return nil
}

// funcDoc describes a single template function for the -funcs listing. The
// values are generated from func.go by internal/gendoc (see funcs_gen.go).
type funcDoc struct {
	Name      string
	Category  string
	Signature string
	Summary   string
}

// printFuncs writes the available template functions grouped by category, in the
// order they appear in func.go. Within each category the signatures are padded to
// a common width so the summaries line up.
func printFuncs(w io.Writer) {
	for i := 0; i < len(funcDocs); {
		// Find the run of entries sharing this category, then size the column
		// to its widest signature.
		cat := funcDocs[i].Category
		j, width := i, 0
		for ; j < len(funcDocs) && funcDocs[j].Category == cat; j++ {
			if len(funcDocs[j].Signature) > width {
				width = len(funcDocs[j].Signature)
			}
		}

		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "%s:\n", cat)
		for _, d := range funcDocs[i:j] {
			fmt.Fprintf(w, "  %-*s  %s\n", width, d.Signature, d.Summary)
		}
		i = j
	}
}
