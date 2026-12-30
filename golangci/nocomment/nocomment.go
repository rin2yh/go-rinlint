package nocomment

import (
	"github.com/rin2yh/go-rinlint/golangci"
	"github.com/rin2yh/go-rinlint/nocomment"
)

func init() {
	golangci.Register(nocomment.Analyzer, golangci.Syntax)
}
