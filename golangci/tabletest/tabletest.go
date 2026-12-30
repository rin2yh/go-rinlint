package tabletest

import (
	"github.com/rin2yh/go-rinlint/golangci"
	"github.com/rin2yh/go-rinlint/tabletest"
)

func init() {
	golangci.Register(tabletest.Analyzer, golangci.Syntax)
}
