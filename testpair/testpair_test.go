package testpair_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/rin2yh/go-rinlint/testpair"
)

func Test_run(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), testpair.Analyzer, "a")
}
