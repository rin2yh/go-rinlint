package onetest

import (
	"github.com/rin2yh/go-rinlint/golangci"
	"github.com/rin2yh/go-rinlint/onetest"
)

func init() {
	golangci.Register(onetest.Analyzer, golangci.Syntax)
}
