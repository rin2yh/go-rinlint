package funcname

import (
	"github.com/rin2yh/go-rinlint/funcname"
	"github.com/rin2yh/go-rinlint/golangci"
)

func init() {
	golangci.Register(funcname.Analyzer, golangci.Syntax)
}
