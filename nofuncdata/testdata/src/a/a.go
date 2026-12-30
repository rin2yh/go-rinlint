package a

type entry struct {
	name string
}

type mock struct {
	run func() int
}

type spec struct {
	name   string
	change func(*entry)
	mock   mock
	want   int
}

var defaults = []spec{{name: "a", change: rename}}

func rename(e *entry) { e.name = "z" }

func one() int { return 1 }

func changes() {
	for range defaults {
	}
}
