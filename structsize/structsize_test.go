package structsize_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/rin2yh/go-rinlint/structsize"
)

func Test_run(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), structsize.Analyzer, "a")
}
