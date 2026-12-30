package nofuncdata

import (
	"go/ast"
	"go/types"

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
	report := func(e ast.Expr) {
		pass.Reportf(e.Pos(), "table の要素に関数を入れず、値だけで書く")
		reported[e] = true
	}
	for _, row := range table.Elts {
		if v := syntax.Value(row); isFunc(pass.TypesInfo, v) {
			report(v)
		}
		ast.Inspect(row, func(n ast.Node) bool {
			if e, ok := n.(ast.Expr); ok && reported[e] {
				return false
			}
			switch n := n.(type) {
			case *ast.FuncLit:
				report(n)
				return false
			case *ast.CompositeLit:
				for _, e := range n.Elts {
					if v := syntax.Value(e); isFunc(pass.TypesInfo, v) {
						report(v)
					}
				}
			}
			return true
		})
	}
}

func isFunc(info *types.Info, e ast.Expr) bool {
	tv, ok := info.Types[e]
	if !ok || tv.IsNil() {
		return false
	}
	_, ok = tv.Type.Underlying().(*types.Signature)
	return ok
}
