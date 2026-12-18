// Command golden-test renders a table; its test, main_test.go, shows the
// expected output written as a here-document instead of a string of "\n"
// and padding.
//
//	go run ./examples/golden-test
//	go test ./examples/golden-test
package main

import (
	"fmt"
	"strings"
)

// row is one line of the table.
type row struct {
	Name  string
	Count int
}

// render draws rows as a box-drawn table.
func render(rows []row) string {
	width := len("name")
	for _, r := range rows {
		width = max(width, len(r.Name))
	}

	var b strings.Builder
	line := func(l, m, r string) {
		fmt.Fprintf(&b, "%s%s%s%s%s\n", l, strings.Repeat("─", width+2), m, strings.Repeat("─", 7), r)
	}

	line("┌", "┬", "┐")
	fmt.Fprintf(&b, "│ %-*s │ %5s │\n", width, "name", "count")
	line("├", "┼", "┤")
	for _, r := range rows {
		fmt.Fprintf(&b, "│ %-*s │ %5d │\n", width, r.Name, r.Count)
	}
	line("└", "┴", "┘")

	return b.String()
}

func main() {
	fmt.Print(render([]row{{"apples", 3}, {"kiwis", 12}}))
}
