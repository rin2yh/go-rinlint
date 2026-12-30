package nocomment

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "nocomment",
	Doc:  "forbids comments except //go: directives and //nolint (docs/adr/20261222210619-no-code-comments.md)",
	Run:  run,
}

func allowed(text string) bool {
	return strings.HasPrefix(text, "//go:") || strings.HasPrefix(text, "//nolint")
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		for _, g := range f.Comments {
			for _, c := range g.List {
				if !allowed(c.Text) {
					pass.Reportf(c.Pos(), "コメントは書かず、判断は docs/adr に残す")
				}
			}
		}
	}
	return nil, nil
}
