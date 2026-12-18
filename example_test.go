package heredoc_test

import (
	"fmt"

	"github.com/slashdevops/heredoc"
)

func ExampleDoc() {
	fmt.Print(heredoc.Doc(`
		Usage: tool [flags] <file>

		Flags:
		  -o string  output file
		  -v         verbose
	`))
	// Output:
	// Usage: tool [flags] <file>
	//
	// Flags:
	//   -o string  output file
	//   -v         verbose
}

// The first line is kept as written when the literal does not start with a
// newline, and the indentation is measured on the lines after it.
func ExampleDoc_firstLine() {
	fmt.Print(heredoc.Doc(`Lorem ipsum dolor sit amet,
		consectetur adipiscing elit,
		  sed do eiusmod tempor.
	`))
	// Output:
	// Lorem ipsum dolor sit amet,
	// consectetur adipiscing elit,
	//   sed do eiusmod tempor.
}

func ExampleDocf() {
	fmt.Print(heredoc.Docf(`
		GOOS:   %s
		Answer: %d
	`, "linux", 42))
	// Output:
	// GOOS:   linux
	// Answer: 42
}

// AppendDoc writes into a buffer the caller owns: reused, it makes rendering
// free of allocations.
func ExampleAppendDoc() {
	buf := make([]byte, 0, 256)
	buf = append(buf, "# "...)
	buf = heredoc.AppendDoc(buf, `
		generated file, do not edit
	`)
	fmt.Print(string(buf))
	// Output:
	// # generated file, do not edit
}

// Margin keeps the leading spaces of every line, because the margin is
// marked rather than inferred.
func ExampleMargin() {
	fmt.Println(heredoc.Margin(`
		|  SELECT id, name
		|    FROM users
		|   WHERE id = $1
	`))
	// Output:
	//   SELECT id, name
	//     FROM users
	//    WHERE id = $1
}

func ExampleMarginf() {
	fmt.Println(heredoc.Marginf(`
		|name: %s
		|  id: %d
	`, "gopher", 7))
	// Output:
	// name: gopher
	//   id: 7
}

// MarginPrefix uses another prefix, for text whose lines start with "|", such
// as a Markdown table.
func ExampleMarginPrefix() {
	fmt.Println(heredoc.MarginPrefix(`
		>| name   | id |
		>|--------|----|
		>| gopher |  7 |
	`, ">"))
	// Output:
	// | name   | id |
	// |--------|----|
	// | gopher |  7 |
}
