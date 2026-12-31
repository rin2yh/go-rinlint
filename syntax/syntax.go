package syntax

import (
	"go/ast"
	"go/token"
	"go/types"
	"iter"
	"strings"
)

func SourceOfTest(fset *token.FileSet, f *ast.File) (source string, isTest bool) {
	base, isTest := strings.CutSuffix(fset.File(f.Package).Name(), "_test.go")
	if !isTest {
		return "", false
	}
	return base + ".go", true
}

func WrittenTests(fset *token.FileSet, files []*ast.File) []*ast.File {
	var tests []*ast.File
	for _, f := range files {
		if _, isTest := SourceOfTest(fset, f); isTest && !ast.IsGenerated(f) {
			tests = append(tests, f)
		}
	}
	return tests
}

func Funcs(f *ast.File) iter.Seq[*ast.FuncDecl] {
	return func(yield func(*ast.FuncDecl) bool) {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && !yield(fn) {
				return
			}
		}
	}
}

func TakesT(fn *ast.FuncType) bool {
	if len(fn.Params.List) != 1 {
		return false
	}
	star, ok := fn.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "T"
}

type assignment struct {
	name  ast.Expr
	value ast.Expr
}

func Tables(info *types.Info, files []*ast.File) map[*ast.CompositeLit]bool {
	tables := map[*ast.CompositeLit]bool{}
	ranged := map[types.Object]bool{}
	var assigned []assignment
	for _, f := range files {
		for n := range ast.Preorder(f) {
			switch n := n.(type) {
			case *ast.RangeStmt:
				switch x := n.X.(type) {
				case *ast.CompositeLit:
					tables[x] = true
				case *ast.Ident:
					ranged[info.ObjectOf(x)] = true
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
		id, isIdent := a.name.(*ast.Ident)
		lit, isLit := a.value.(*ast.CompositeLit)
		if isIdent && isLit && ranged[info.ObjectOf(id)] {
			tables[lit] = true
		}
	}
	return tables
}

func Value(e ast.Expr) ast.Expr {
	if kv, ok := e.(*ast.KeyValueExpr); ok {
		e = kv.Value
	}
	return e
}

func IsFunc(info *types.Info, e ast.Expr) bool {
	tv := info.Types[e]
	if !tv.IsValue() {
		return false
	}
	_, ok := tv.Type.Underlying().(*types.Signature)
	return ok
}

func TypeName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.StarExpr:
		return TypeName(e.X)
	case *ast.ParenExpr:
		return TypeName(e.X)
	case *ast.IndexExpr:
		return TypeName(e.X)
	case *ast.IndexListExpr:
		return TypeName(e.X)
	}
	return ""
}
