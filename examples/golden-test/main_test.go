package main

import (
	"testing"

	"github.com/slashdevops/heredoc"
)

func TestRender(t *testing.T) {
	tests := []struct {
		name string
		rows []row
		want string
	}{
		{
			name: "two rows",
			rows: []row{{"apples", 3}, {"kiwis", 12}},
			// The expected output, exactly as it prints.
			want: heredoc.Doc(`
				┌────────┬───────┐
				│ name   │ count │
				├────────┼───────┤
				│ apples │     3 │
				│ kiwis  │    12 │
				└────────┴───────┘
			`),
		},
		{
			name: "no rows",
			want: heredoc.Doc(`
				┌──────┬───────┐
				│ name │ count │
				├──────┼───────┤
				└──────┴───────┘
			`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(tt.rows); got != tt.want {
				t.Errorf("render() =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func Example() {
	main()
	// Output:
	// ┌────────┬───────┐
	// │ name   │ count │
	// ├────────┼───────┤
	// │ apples │     3 │
	// │ kiwis  │    12 │
	// └────────┴───────┘
}
