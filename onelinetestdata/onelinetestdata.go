package onelinetestdata

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/rin2yh/go-rinlint/syntax"
)

var Analyzer = &analysis.Analyzer{
	Name: "onelinetestdata",
	Doc:  "requires test data to be on one line, and each row of a table to be on one line (docs/adr/20261226013000-one-line-test-data.md)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	tests := syntax.WrittenTests(pass.Fset, pass.Files)
	if len(tests) == 0 {
		return nil, nil
	}
	tables := syntax.Tables(pass.TypesInfo, pass.Files)
	for _, f := range tests {
		reported := map[ast.Expr]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			if e, ok := n.(ast.Expr); ok && reported[e] {
				return false
			}
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if tables[lit] {
				for _, e := range lit.Elts {
					row := syntax.Value(e)
					if ref, ok := row.(*ast.UnaryExpr); ok {
						row = ref.X
					}
					if isSplit(pass, row.Pos(), row.End()) && !needsLines(pass, row) {
						pass.Reportf(e.Pos(), "table の 1 要素は 1 行で書く")
						reported[row] = true
					}
				}
				return true
			}
			if isSplit(pass, lit.Lbrace, lit.Rbrace) && !needsLines(pass, lit) {
				pass.Reportf(lit.Pos(), "テストデータは composite literal 全体を 1 行で書く")
				return false
			}
			return true
		})
	}
	return nil, nil
}

func isSplit(pass *analysis.Pass, from, to token.Pos) bool {
	return pass.Fset.Position(from).Line != pass.Fset.Position(to).Line
}

func needsLines(pass *analysis.Pass, e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit, *ast.BasicLit:
			found = found || isSplit(pass, n.Pos(), n.End())
		case *ast.CompositeLit:
			found = found || slices.ContainsFunc(n.Elts, func(e ast.Expr) bool {
				_, ok := pass.TypesInfo.TypeOf(syntax.Value(e)).Underlying().(*types.Signature)
				return ok
			})
		}
		return !found
	})
	return found
}
