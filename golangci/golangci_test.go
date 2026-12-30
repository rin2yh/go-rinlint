package golangci_test

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"github.com/rin2yh/go-rinlint/golangci"
	"golang.org/x/tools/go/analysis"
)

func TestRegister(t *testing.T) {
	tests := []struct {
		name     string
		loadMode string
		want     string
	}{
		{name: "syntaxonly", loadMode: golangci.Syntax, want: register.LoadModeSyntax},
		{name: "typed", loadMode: golangci.TypesInfo, want: register.LoadModeTypesInfo},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analyzer := &analysis.Analyzer{Name: tt.name}
			golangci.Register(analyzer, tt.loadMode)

			newPlugin, err := register.GetPlugin(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			p, err := newPlugin(nil)
			if err != nil {
				t.Fatal(err)
			}
			analyzers, err := p.BuildAnalyzers()
			if err != nil {
				t.Fatal(err)
			}
			if len(analyzers) != 1 || analyzers[0] != analyzer {
				t.Errorf("BuildAnalyzers() = %v, want only %v", analyzers, analyzer)
			}
			if got := p.GetLoadMode(); got != tt.want {
				t.Errorf("GetLoadMode() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRegister_settings(t *testing.T) {
	analyzer := &analysis.Analyzer{Name: "configured"}
	text := analyzer.Flags.String("text", "", "")
	list := analyzer.Flags.String("list", "", "")
	golangci.Register(analyzer, golangci.Syntax)

	newPlugin, err := register.GetPlugin("configured")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newPlugin(map[string]any{"text": "a", "list": []any{"b", "c"}}); err != nil {
		t.Fatal(err)
	}
	if *text != "a" || *list != "b,c" {
		t.Errorf("flags = %q, %q, want %q, %q", *text, *list, "a", "b,c")
	}
	if _, err := newPlugin(map[string]any{"unknown": "x"}); err == nil {
		t.Error("newPlugin() with an unknown setting returned no error")
	}
}
