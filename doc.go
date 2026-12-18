// Package heredoc turns indented raw string literals into here-documents.
//
// A Go raw string keeps the indentation of the code around it:
//
//	func usage() string {
//		return `
//			Usage: tool [flags]
//
//			Flags:
//			  -v  verbose
//		`
//	}
//
// returns "\n\t\tUsage: tool [flags]\n\n\t\tFlags:\n\t\t  -v  verbose\n\t". [Doc]
// removes what the code added, and keeps what the text meant:
//
//	heredoc.Doc(`
//		Usage: tool [flags]
//
//		Flags:
//		  -v  verbose
//	`)
//
// returns "Usage: tool [flags]\n\nFlags:\n  -v  verbose\n".
//
// # Compatibility
//
// The package is inspired by github.com/MakeNowJust/heredoc, and [Doc] and
// [Docf] return byte for byte what that package's v2 returns, for every
// input: replacing the import path is the whole migration. A fuzz test
// checks it against a copy of that implementation. Package
// github.com/slashdevops/heredoc/dot does the same for the dot package.
//
// # Performance
//
// [Doc] reads its input twice with no intermediate slices, returns a
// substring of it when nothing is removed, and otherwise makes one
// allocation of exactly the result's size. [AppendDoc] writes into a buffer
// the caller owns, and allocates nothing when the buffer is large enough.
// Every function is safe for concurrent use.
//
// # Margins
//
// [Margin], modelled on Kotlin's trimMargin, removes a margin the text marks
// with "|" instead of one inferred from the indentation, for a document
// whose every line starts with spaces, or that an editor re-indents:
//
//	heredoc.Margin(`
//		|  SELECT id
//		|    FROM users
//	`)
//
// returns "  SELECT id\n    FROM users".
//
// # Zero dependencies
//
// The module has zero external dependencies: the package, its tests and its
// examples use the Go standard library only, and CI keeps it that way.
// Adding it to a module adds no transitive requirement.
//
// # Installing
//
// The package needs Go 1.27 or newer:
//
//	go get github.com/slashdevops/heredoc@latest
//
// Update to the latest release with:
//
//	go get -u github.com/slashdevops/heredoc@latest
package heredoc
