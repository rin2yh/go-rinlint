package rinlint_test

import (
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/rin2yh/go-rinlint"
)

func TestLinters(t *testing.T) {
	var analyzers []*analysis.Analyzer
	for _, l := range rinlint.Linters() {
		analyzers = append(analyzers, l.Analyzer)
	}
	if len(analyzers) != 8 {
		t.Errorf("len(Linters()) = %d, want 8", len(analyzers))
	}
	if err := analysis.Validate(analyzers); err != nil {
		t.Error(err)
	}
}
