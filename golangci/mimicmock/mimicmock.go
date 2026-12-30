package mimicmock

import (
	"github.com/rin2yh/go-rinlint/golangci"
	"github.com/rin2yh/go-rinlint/mimicmock"
)

func init() {
	golangci.Register(mimicmock.Analyzer, golangci.TypesInfo)
}
