package nocomment

import (
	"go/ast"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/rin2yh/go-rinlint/syntax"
)

func init() {
	Analyzer.Flags.BoolVar(&exported, "exported", false, "allow doc comments on packages and exported declarations outside _test.go files")
}

var exported bool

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
		var docs map[*ast.CommentGroup]bool
		if _, isTest := syntax.SourceOfTest(pass.Fset, f); exported && !isTest {
			docs = exportedDocs(f)
		}
		for _, g := range f.Comments {
			if docs[g] {
				continue
			}
			for _, c := range g.List {
				if !allowed(c.Text) {
					pass.Reportf(c.Pos(), "コメントは書かず、判断は docs/adr に残す")
				}
			}
		}
	}
	return nil, nil
}

func exportedDocs(f *ast.File) map[*ast.CommentGroup]bool {
	docs := map[*ast.CommentGroup]bool{f.Doc: true}
	ast.Inspect(f, func(n ast.Node) bool {
		var doc *ast.CommentGroup
		switch n := n.(type) {
		case *ast.FuncDecl:
			if isExportedFunc(n) {
				docs[n.Doc] = true
			}
			return false
		case *ast.FuncLit, *ast.FuncType:
			return false
		case *ast.GenDecl:
			if !slices.ContainsFunc(n.Specs, isExportedSpec) {
				return false
			}
			doc = n.Doc
		case *ast.TypeSpec:
			if !isExportedSpec(n) {
				return false
			}
			doc = n.Doc
		case *ast.ValueSpec:
			if !isExportedSpec(n) {
				return false
			}
			doc = n.Doc
		case *ast.Field:
			if !isExportedField(n) {
				return false
			}
			doc = n.Doc
		}
		docs[doc] = true
		return true
	})
	return docs
}

func isExportedFunc(fn *ast.FuncDecl) bool {
	return fn.Name.IsExported() && (fn.Recv == nil || ast.IsExported(syntax.TypeName(fn.Recv.List[0].Type)))
}

func isExportedSpec(s ast.Spec) bool {
	switch s := s.(type) {
	case *ast.TypeSpec:
		return s.Name.IsExported()
	case *ast.ValueSpec:
		return slices.ContainsFunc(s.Names, (*ast.Ident).IsExported)
	}
	return false
}

func isExportedField(f *ast.Field) bool {
	if len(f.Names) == 0 {
		return ast.IsExported(syntax.TypeName(f.Type))
	}
	return slices.ContainsFunc(f.Names, (*ast.Ident).IsExported)
}
