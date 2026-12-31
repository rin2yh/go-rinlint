package nocomment_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/rin2yh/go-rinlint/nocomment"
)

func Test_run(t *testing.T) {
	tests := []struct {
		pkg      string
		exported string
	}{
		{pkg: "a", exported: "false"},
		{pkg: "exported", exported: "true"},
	}
	for _, tt := range tests {
		t.Run(tt.pkg, func(t *testing.T) {
			if err := nocomment.Analyzer.Flags.Set("exported", tt.exported); err != nil {
				t.Fatal(err)
			}
			analysistest.Run(t, analysistest.TestData(), nocomment.Analyzer, tt.pkg)
		})
	}
}
