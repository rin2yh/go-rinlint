package onetest_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/rin2yh/go-rinlint/onetest"
)

func Test_run(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), onetest.Analyzer, "a")
}
