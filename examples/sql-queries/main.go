// Command sql-queries shows SQL kept readable in Go source: heredoc.Doc for
// queries whose indentation is the code's, and heredoc.Margin for one whose
// every line must keep its leading spaces.
//
//	go run ./examples/sql-queries
package main

import (
	"fmt"

	"github.com/slashdevops/heredoc"
)

// The queries are dedented once, when the package is initialised, so using
// them costs nothing.
var (
	// queryActiveUsers is indented with the code; Doc removes it and keeps
	// the alignment of the clauses.
	queryActiveUsers = heredoc.Doc(`
		SELECT id, name, email
		  FROM users
		 WHERE active = true
		   AND created_at > $1
		 ORDER BY name
	`)

	// queryInsertUser starts on the first line: Doc keeps it as written
	// and dedents the lines after it.
	queryInsertUser = heredoc.Doc(`INSERT INTO users (name, email)
		VALUES ($1, $2)
		RETURNING id
	`)

	// querySignups keeps two leading spaces on its first lines, which Doc
	// would remove as common indentation: the margin, marked with "|",
	// says exactly what to keep.
	querySignups = heredoc.Margin(`
		|  WITH recent AS (
		|    SELECT * FROM users WHERE created_at > now() - interval '7 days'
		|  )
		|SELECT date_trunc('day', created_at) AS day, count(*)
		|  FROM recent
		| GROUP BY day
	`)
)

func main() {
	for _, q := range []struct{ name, sql string }{
		{"active users", queryActiveUsers},
		{"insert user", queryInsertUser},
		{"sign-ups", querySignups},
	} {
		fmt.Printf("-- %s\n%s\n", q.name, q.sql)
	}
}
