package dot_test

import (
	"fmt"
	"testing"

	. "github.com/slashdevops/heredoc/dot"
)

func TestShortNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"D", D("\n\t\tFoo\n\t\tBar\n\t"), "Foo\nBar\n"},
		{"Df", Df("\n\t\t%s: %d\n\t", "answer", 42), "answer: 42\n"},
		{"M", M("\n\t\t|  Foo\n\t\t|Bar\n\t"), "  Foo\nBar"},
		{"Mf", Mf("\n\t\t|%s\n\t", "Foo"), "Foo"},
	}

	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

func Example() {
	fmt.Printf(D(`
		GOOS:   %s
		GOARCH: %s
	`), "linux", "amd64")
	// Output:
	// GOOS:   linux
	// GOARCH: amd64
}
