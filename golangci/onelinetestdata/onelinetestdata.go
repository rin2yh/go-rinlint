package onelinetestdata

import (
	"github.com/rin2yh/go-rinlint/golangci"
	"github.com/rin2yh/go-rinlint/onelinetestdata"
)

func init() {
	golangci.Register(onelinetestdata.Analyzer, golangci.TypesInfo)
}
