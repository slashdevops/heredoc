// Command margin shows heredoc.Margin and heredoc.MarginPrefix: the margin of
// every line is marked, not inferred, so leading spaces survive and an
// editor that re-indents the code cannot change the text.
//
//	go run ./examples/margin
package main

import (
	"fmt"

	"github.com/slashdevops/heredoc"
)

func main() {
	// YAML where the first lines are indented on purpose: Doc would remove
	// those two spaces as common indentation, Margin keeps them.
	fmt.Println(heredoc.Margin(`
		|  # nested under the caller's key
		|  replicas: 3
		|  image: nginx:1.27
	`))
	fmt.Println()

	// A Markdown table starts every line with "|", so mark the margin with
	// another prefix.
	fmt.Println(heredoc.MarginPrefix(`
		>| Function | Allocations |
		>|----------|-------------|
		>| Doc      | 0 or 1      |
		>| Margin   | 0 or 1      |
	`, ">"))
	fmt.Println()

	// Marginf formats after removing the margin, so arguments are inserted
	// as they are.
	fmt.Println(heredoc.Marginf(`
		|%-8s %5s
		|%-8s %5d
	`, "service", "port", "api", 8080))
}
