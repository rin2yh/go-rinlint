package mimicmock_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/rin2yh/go-rinlint/mimicmock"
)

func Test_run(t *testing.T) {
	if err := mimicmock.Analyzer.Flags.Set("module", "github.com/gopherconjp/assie"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), mimicmock.Analyzer, "github.com/gopherconjp/assie/a")
}
