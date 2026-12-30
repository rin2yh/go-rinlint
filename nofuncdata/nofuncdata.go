package nofuncdata

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/rin2yh/go-rinlint/syntax"
)

var Analyzer = &analysis.Analyzer{
	Name: "nofuncdata",
	Doc:  "forbids functions in the rows of a test table",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	tests := syntax.WrittenTests(pass.Fset, pass.Files)
	if len(tests) == 0 {
		return nil, nil
	}
	tables := syntax.Tables(pass.TypesInfo, pass.Files)
	for _, f := range tests {
		for n := range ast.Preorder(f) {
			if lit, ok := n.(*ast.CompositeLit); ok && tables[lit] {
				reportFuncs(pass, lit)
			}
		}
	}
	return nil, nil
}

func reportFuncs(pass *analysis.Pass, table *ast.CompositeLit) {
	reported := map[ast.Expr]bool{}
	report := func(values ...ast.Expr) {
		for _, e := range values {
			if v := syntax.Value(e); syntax.IsFunc(pass.TypesInfo, v) {
				pass.Reportf(v.Pos(), "table の要素に関数を入れず、値だけで書く")
				reported[v] = true
			}
		}
	}
	ast.Inspect(table, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && reported[e] {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			report(n)
			return false
		case *ast.CompositeLit:
			report(n.Elts...)
		case *ast.CallExpr:
			report(n.Args...)
		}
		return true
	})
}
