package main

import "os"

func Example_help() {
	run([]string{"-h"}, os.Stdout, os.Stdout)
	// Output:
	// greet v1.2.3: say hello, politely.
	//
	// Usage:
	//   greet [flags]
	//
	// Flags:
	//   -name string   who to greet (default "world")
	//   -times int     how many times (default 1)
	//   -h             show this help
	//
	// Examples:
	//   greet -name gopher
	//   greet -name gopher -times 3
}

func Example_greet() {
	run([]string{"-name", "gopher", "-times", "2"}, os.Stdout, os.Stdout)
	// Output:
	// Hello, gopher!
	// Hello, gopher!
}
