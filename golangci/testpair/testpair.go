package testpair

import (
	"github.com/rin2yh/go-rinlint/golangci"
	"github.com/rin2yh/go-rinlint/testpair"
)

func init() {
	golangci.Register(testpair.Analyzer, golangci.Syntax)
}
