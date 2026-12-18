// Command cli-usage shows heredoc.Docf building the help text of a command-line
// tool, indented with the code that prints it.
//
//	go run ./examples/cli-usage -h
//	go run ./examples/cli-usage -name gopher -times 2
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/slashdevops/heredoc"
)

const (
	program = "greet"
	version = "v1.2.3"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the process: it parses args, writes to stdout and
// stderr, and returns the exit code, so the example can be tested.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(program, flag.ContinueOnError)
	flags.SetOutput(stderr)

	name := flags.String("name", "world", "who to greet")
	times := flags.Int("times", 1, "how many times")

	// The help text reads as it prints: no "\n\t" sequences, no lines
	// pushed to column 0 to keep the indentation out of the output.
	flags.Usage = func() {
		fmt.Fprint(flags.Output(), heredoc.Docf(`
			%[1]s %[2]s: say hello, politely.

			Usage:
			  %[1]s [flags]

			Flags:
			  -name string   who to greet (default "world")
			  -times int     how many times (default 1)
			  -h             show this help

			Examples:
			  %[1]s -name gopher
			  %[1]s -name gopher -times 3
		`, program, version))
	}

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}

		return 2
	}

	for range *times {
		fmt.Fprintf(stdout, "Hello, %s!\n", *name)
	}

	return 0
}
