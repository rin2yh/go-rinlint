package structsize

import (
	"github.com/rin2yh/go-rinlint/golangci"
	"github.com/rin2yh/go-rinlint/structsize"
)

func init() {
	golangci.Register(structsize.Analyzer, golangci.Syntax)
}
