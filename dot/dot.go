// Package dot holds short names for package heredoc, for a dot import:
//
//	import . "github.com/slashdevops/heredoc/dot"
//
//	fmt.Print(D(`
//		Usage: tool [flags]
//	`))
//
// It is a drop-in replacement for github.com/MakeNowJust/heredoc/v2/dot. A
// dot import hides where a name comes from, so keep it to tests and small
// programs, and prefer package heredoc elsewhere.
package dot

import "github.com/slashdevops/heredoc"

// D returns the here-document of raw. It is [heredoc.Doc].
func D(raw string) string {
	return heredoc.Doc(raw)
}

// Df returns the here-document of raw formatted with args. It is
// [heredoc.Docf].
func Df(raw string, args ...any) string {
	return heredoc.Docf(raw, args...)
}

// M returns raw with its margin removed. It is [heredoc.Margin].
func M(raw string) string {
	return heredoc.Margin(raw)
}

// Mf returns raw with its margin removed, formatted with args. It is
// [heredoc.Marginf].
func Mf(raw string, args ...any) string {
	return heredoc.Marginf(raw, args...)
}
