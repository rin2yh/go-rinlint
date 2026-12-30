package nofuncdata

import (
	"github.com/rin2yh/go-rinlint/golangci"
	"github.com/rin2yh/go-rinlint/nofuncdata"
)

func init() {
	golangci.Register(nofuncdata.Analyzer, golangci.TypesInfo)
}
