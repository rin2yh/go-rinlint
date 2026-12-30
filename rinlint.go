package rinlint

import (
	"golang.org/x/tools/go/analysis"

	"github.com/rin2yh/go-rinlint/funcname"
	"github.com/rin2yh/go-rinlint/mimicmock"
	"github.com/rin2yh/go-rinlint/nocomment"
	"github.com/rin2yh/go-rinlint/onelinetestdata"
	"github.com/rin2yh/go-rinlint/onetest"
	"github.com/rin2yh/go-rinlint/structsize"
	"github.com/rin2yh/go-rinlint/tabletest"
	"github.com/rin2yh/go-rinlint/testpair"
)

type Linter struct {
	Analyzer   *analysis.Analyzer
	NeedsTypes bool
}

func Linters() []Linter {
	return []Linter{
		{Analyzer: funcname.Analyzer},
		{Analyzer: mimicmock.Analyzer, NeedsTypes: true},
		{Analyzer: nocomment.Analyzer},
		{Analyzer: onelinetestdata.Analyzer, NeedsTypes: true},
		{Analyzer: onetest.Analyzer},
		{Analyzer: structsize.Analyzer},
		{Analyzer: tabletest.Analyzer},
		{Analyzer: testpair.Analyzer},
	}
}
