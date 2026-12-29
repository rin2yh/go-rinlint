package plugin_test

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/rin2yh/go-rinlint/plugin"
)

func TestRegister(t *testing.T) {
	analyzer := &analysis.Analyzer{Name: "example"}
	plugin.Register(analyzer, register.LoadModeTypesInfo)

	newPlugin, err := register.GetPlugin("example")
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
	if got := p.GetLoadMode(); got != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode() = %q, want %q", got, register.LoadModeTypesInfo)
	}
}

func TestRegister_settings(t *testing.T) {
	analyzer := &analysis.Analyzer{Name: "configured"}
	text := analyzer.Flags.String("text", "", "")
	list := analyzer.Flags.String("list", "", "")
	plugin.Register(analyzer, register.LoadModeSyntax)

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
