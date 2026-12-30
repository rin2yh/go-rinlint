package golangci

import (
	"fmt"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/rin2yh/go-rinlint"
)

func init() {
	for _, l := range rinlint.Linters() {
		Register(l)
	}
}

type plugin struct {
	linter rinlint.Linter
}

func Register(l rinlint.Linter) {
	name := l.Analyzer.Name
	register.Plugin(name, func(conf any) (register.LinterPlugin, error) {
		settings, err := register.DecodeSettings[map[string]any](conf)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for key, value := range settings {
			if err := l.Analyzer.Flags.Set(key, flagValue(value)); err != nil {
				return nil, fmt.Errorf("%s: settings.%s: %w", name, key, err)
			}
		}
		return plugin{linter: l}, nil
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
	return []*analysis.Analyzer{p.linter.Analyzer}, nil
}

func (p plugin) GetLoadMode() string {
	if p.linter.NeedsTypes {
		return register.LoadModeTypesInfo
	}
	return register.LoadModeSyntax
}
