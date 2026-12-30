package golangci

import (
	"fmt"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

const (
	Syntax    = register.LoadModeSyntax
	TypesInfo = register.LoadModeTypesInfo
)

type plugin struct {
	analyzer *analysis.Analyzer
	loadMode string
}

func Register(analyzer *analysis.Analyzer, loadMode string) {
	name := analyzer.Name
	register.Plugin(name, func(conf any) (register.LinterPlugin, error) {
		settings, err := register.DecodeSettings[map[string]any](conf)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for key, value := range settings {
			if err := analyzer.Flags.Set(key, flagValue(value)); err != nil {
				return nil, fmt.Errorf("%s: settings.%s: %w", name, key, err)
			}
		}
		return plugin{analyzer: analyzer, loadMode: loadMode}, nil
	})
}

func flagValue(value any) string {
	list, ok := value.([]any)
	if !ok {
		return fmt.Sprint(value)
	}
	items := make([]string, len(list))
	for i, item := range list {
		items[i] = fmt.Sprint(item)
	}
	return strings.Join(items, ",")
}

func (p plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{p.analyzer}, nil
}

func (p plugin) GetLoadMode() string {
	return p.loadMode
}
