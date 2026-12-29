package funcname_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/rin2yh/go-rinlint/funcname"
)

func Test_run(t *testing.T) {
	if err := funcname.Analyzer.Flags.Set("verbs", "archive, Swap"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), funcname.Analyzer, "a")
}
