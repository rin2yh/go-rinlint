package a

import "strings"

func tables() {
	for range []struct {
		name   string
		change func(*entry)
		want   bool
	}{
		{"name", func(e *entry) { e.name = "z" }, false}, // want `^table の要素に関数を入れず、値だけで書く$`
		{"lines", func(e *entry) { // want `^table の要素に関数を入れず`
			*e = entry{name: "z"}
		}, false},
		{"declared", rename, false}, // want `^table の要素に関数を入れず`
		{"nil", nil, true},
	} {
	}
	cases := []*spec{
		{name: "a", want: one()},
		{name: "type argument", want: len(make([]func(), 1))},
		{name: "pointer", want: size(new(func() int))},
		{name: "keyed", change: rename},                              // want `^table の要素に関数を入れず`
		{name: "nested", mock: mock{run: one}},                       // want `^table の要素に関数を入れず`
		{name: "called", want: func() int { return 1 }()},            // want `^table の要素に関数を入れず`
		{name: strings.Map(func(r rune) rune { return r + 1 }, "a")}, // want `^table の要素に関数を入れず`
		{change: rename, mock: mock{run: one}},                       // want `^table の要素に関数を入れず` `^table の要素に関数を入れず`
		{name: strings.Map(next, "a")},                               // want `^table の要素に関数を入れず`
	}
	for range cases {
	}
	for range map[string]func() int{
		"declared": one,                     // want `^table の要素に関数を入れず`
		"package":  mock{run: one}.run,      // want `^table の要素に関数を入れず`
		"literal":  func() int { return 1 }, // want `^table の要素に関数を入れず`
	} {
	}
}

func size(f *func() int) int { return 1 }

func next(r rune) rune { return r + 1 }

func outsideTables() []any {
	m := mock{run: one}
	fs := []func() int{one, func() int { return 1 }}
	return []any{m, fs, spec{change: rename}}
}
