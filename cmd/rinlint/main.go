package main

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/rin2yh/go-rinlint"
)

func main() {
	var analyzers []*analysis.Analyzer
	for _, l := range rinlint.Linters() {
		analyzers = append(analyzers, l.Analyzer)
	}
	multichecker.Main(analyzers...)
}
