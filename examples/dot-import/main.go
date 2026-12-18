// Command dot-import shows package github.com/slashdevops/heredoc/dot, whose
// short names read closest to a here-document. A dot import hides where a
// name comes from: keep it to tests, scripts and small programs.
//
//	go run ./examples/dot-import
package main

import (
	"fmt"

	. "github.com/slashdevops/heredoc/dot" //nolint:staticcheck // a dot import is what this example shows
)

func main() {
	fmt.Print(D(`
		D  is heredoc.Doc
		Df is heredoc.Docf
		M  is heredoc.Margin
		Mf is heredoc.Marginf
	`))

	fmt.Print(Df(`
		Hello, %s! You are %d.
	`, "gopher", 16))

	fmt.Println(M(`
		|  kept: two leading spaces
	`))
}
