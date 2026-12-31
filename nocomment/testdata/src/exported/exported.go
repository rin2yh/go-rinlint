// Package exported has a package doc
package exported

// imports // want "コメントは書かず"
import "io"

// detached // want "コメントは書かず"

// Render has a doc
// of two lines
func Render() {
	// inside // want "コメントは書かず"
	type Local struct {
		// Name is local // want "コメントは書かず"
		Name string
	}
}

// find is unexported // want "コメントは書かず"
func find() {}

// List has a doc
type List[T any] struct {
	// Name has a doc
	Name string // want "コメントは書かず"

	// size is unexported // want "コメントは書かず"
	size int

	// Reader is embedded
	io.Reader

	// hidden is embedded // want "コメントは書かず"
	*hidden

	// Nested has a doc
	Nested struct {
		// Deep has a doc
		Deep int
		// low is unexported // want "コメントは書かず"
		low int
	}
}

// Add has a doc
func (l *List[T]) Add() {}

// add is unexported // want "コメントは書かず"
func (l *List[T]) add() {}

// hidden is unexported // want "コメントは書かず"
type hidden struct {
	// Name belongs to an unexported type // want "コメントは書かず"
	Name string
}

// Show belongs to an unexported type // want "コメントは書かず"
func (hidden) Show() {}

// Shower has a doc
type Shower interface {
	// Show has a doc
	Show()
	// hide is unexported // want "コメントは書かず"
	hide()
}

// Mixed group has a doc
const (
	// One has a doc
	One = 1
	// two is unexported // want "コメントは書かず"
	two = 2
)

// unexported group // want "コメントは書かず"
var (
	// three is unexported // want "コメントは書かず"
	three = 3
)

// Handler has a doc
var Handler = func() {
	// inside // want "コメントは書かず"
}
