package syntax_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"

	"github.com/rin2yh/go-rinlint/syntax"
)

func parse(t *testing.T, fset *token.FileSet, name, src string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestSourceOfTest(t *testing.T) {
	tests := []struct {
		name   string
		source string
		isTest bool
	}{
		{"dir/a_test.go", "dir/a.go", true},
		{"dir/a.go", "", false},
		{"dir/atest.go", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			source, isTest := syntax.SourceOfTest(fset, parse(t, fset, tt.name, "package a"))
			if source != tt.source || isTest != tt.isTest {
				t.Errorf("SourceOfTest() = %q, %v, want %q, %v", source, isTest, tt.source, tt.isTest)
			}
		})
	}
}

func TestFuncs(t *testing.T) {
	f := parse(t, token.NewFileSet(), "a.go", "package a\nfunc one() {}\nvar x = func() {}\nfunc (T) two() {}\ntype T int\nfunc three() {}")
	var got []string
	for fn := range syntax.Funcs(f) {
		got = append(got, fn.Name.Name)
	}
	if want := []string{"one", "two", "three"}; !slices.Equal(got, want) {
		t.Errorf("Funcs() = %v, want %v", got, want)
	}
	for fn := range syntax.Funcs(f) {
		if fn.Name.Name != "one" {
			t.Errorf("first = %s, want one", fn.Name.Name)
		}
		break
	}
}

func TestTakesT(t *testing.T) {
	tests := []struct {
		params string
		want   bool
	}{
		{"t *testing.T", true},
		{"b *testing.B", false},
		{"t testing.T", false},
		{"t *T", false},
		{"", false},
		{"t *testing.T, n int", false},
	}
	for _, tt := range tests {
		t.Run(tt.params, func(t *testing.T) {
			f := parse(t, token.NewFileSet(), "a.go", "package a\nfunc f("+tt.params+") {}")
			if got := syntax.TakesT(f.Decls[0].(*ast.FuncDecl).Type); got != tt.want {
				t.Errorf("TakesT() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTables(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"direct", "for range []int{1} {}", 1},
		{"assigned", "a := []int{1}; for range a {}", 1},
		{"declared", "var a = []int{1}; for range a {}", 1},
		{"unused", "a := []int{1}; _ = a", 0},
		{"shadowed", "a := []int{1}; _ = a; { a := []int{2}; for range a {} }", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			files := []*ast.File{parse(t, fset, "a.go", "package a\nfunc f() { "+tt.body+" }")}
			info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
			if _, err := new(types.Config).Check("a", fset, files, info); err != nil {
				t.Fatal(err)
			}
			if got := len(syntax.Tables(info, files)); got != tt.want {
				t.Errorf("Tables() has %d literals, want %d", got, tt.want)
			}
		})
	}
}

func TestValue(t *testing.T) {
	v := ast.NewIdent("v")
	tests := []struct {
		name string
		elt  ast.Expr
	}{
		{"pair", &ast.KeyValueExpr{Key: ast.NewIdent("k"), Value: v}},
		{"value", v},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := syntax.Value(tt.elt); got != v {
				t.Errorf("Value() = %v, want %v", got, v)
			}
		})
	}
}

func TestIsFunc(t *testing.T) {
	tests := []struct {
		arg  string
		want bool
	}{
		{"g(f)", true},
		{"g(func() {})", true},
		{"g(nil)", false},
		{"new(func())", false},
		{"len(s)", false},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			fset := token.NewFileSet()
			file := parse(t, fset, "a.go", "package a\nvar _ = "+tt.arg+"\nvar s string\nfunc f() {}\nfunc g(func()) int { return 1 }")
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
			if _, err := new(types.Config).Check("a", fset, []*ast.File{file}, info); err != nil {
				t.Fatal(err)
			}
			call := file.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0].(*ast.CallExpr)
			if got := syntax.IsFunc(info, call.Args[0]); got != tt.want {
				t.Errorf("IsFunc() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTypeName(t *testing.T) {
	tests := []struct {
		expr string
		want string
	}{
		{expr: "T", want: "T"},
		{expr: "*T", want: "T"},
		{expr: "(*T)", want: "T"},
		{expr: "pkg.T", want: "T"},
		{expr: "*T[K]", want: "T"},
		{expr: "T[K, V]", want: "T"},
		{expr: "[]T", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			e, err := parser.ParseExpr(tt.expr)
			if err != nil {
				t.Fatal(err)
			}
			if got := syntax.TypeName(e); got != tt.want {
				t.Errorf("TypeName(%s) = %q, want %q", tt.expr, got, tt.want)
			}
		})
	}
}
