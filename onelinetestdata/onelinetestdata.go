package onelinetestdata

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/rin2yh/go-rinlint/plugin"
	"github.com/rin2yh/go-rinlint/syntax"
)

func init() {
	plugin.Register(Analyzer, register.LoadModeTypesInfo)
}

var Analyzer = &analysis.Analyzer{
	Name: "onelinetestdata",
	Doc:  "requires test data to be on one line, and each row of a table to be on one line (docs/adr/20261226013000-one-line-test-data.md)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	tables := findTables(pass)
	for _, f := range pass.Files {
		if _, isTest := syntax.SourceOfTest(pass.Fset, f); !isTest || ast.IsGenerated(f) {
			continue
		}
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
					row := value(e)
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

type assignment struct {
	name  ast.Expr
	value ast.Expr
}

func findTables(pass *analysis.Pass) map[ast.Expr]bool {
	tables := map[ast.Expr]bool{}
	ranged := map[types.Object]bool{}
	var assigned []assignment
	for _, f := range pass.Files {
		for n := range ast.Preorder(f) {
			switch n := n.(type) {
			case *ast.RangeStmt:
				tables[n.X] = true
				if id, ok := n.X.(*ast.Ident); ok {
					ranged[pass.TypesInfo.ObjectOf(id)] = true
				}
			case *ast.AssignStmt:
				if len(n.Lhs) != len(n.Rhs) {
					continue
				}
				for i, v := range n.Rhs {
					assigned = append(assigned, assignment{n.Lhs[i], v})
				}
			case *ast.ValueSpec:
				if len(n.Names) != len(n.Values) {
					continue
				}
				for i, v := range n.Values {
					assigned = append(assigned, assignment{n.Names[i], v})
				}
			}
		}
	}
	for _, a := range assigned {
		if id, ok := a.name.(*ast.Ident); ok && ranged[pass.TypesInfo.ObjectOf(id)] {
			tables[a.value] = true
		}
	}
	return tables
}

func value(e ast.Expr) ast.Expr {
	if kv, ok := e.(*ast.KeyValueExpr); ok {
		e = kv.Value
	}
	return e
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
				_, ok := pass.TypesInfo.TypeOf(value(e)).Underlying().(*types.Signature)
				return ok
			})
		}
		return !found
	})
	return found
}
