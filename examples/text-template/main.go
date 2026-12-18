// Command text-template shows heredoc.Doc dedenting the source of a
// text/template once, before it is parsed. The rendered output keeps the
// template's own layout.
//
//	go run ./examples/text-template
package main

import (
	"os"
	"text/template"

	"github.com/slashdevops/heredoc"
)

// report is parsed once; Doc runs once, at initialisation.
var report = template.Must(template.New("report").Parse(heredoc.Doc(`
	Deployment report: {{.Service}} {{.Version}}
	============================================
	{{range .Regions}}
	  - {{printf "%-10s" .Name}} {{if .Healthy}}✅ healthy{{else}}❌ failing{{end}}{{end}}
	{{with .Notes}}
	Notes:
	  {{.}}
	{{end -}}
`)))

type region struct {
	Name    string
	Healthy bool
}

func main() {
	data := struct {
		Service, Version, Notes string
		Regions                 []region
	}{
		Service: "checkout",
		Version: "v2.4.0",
		Regions: []region{{"eu-west-1", true}, {"us-east-1", true}, {"ap-south-1", false}},
		Notes:   "ap-south-1 rolled back automatically.",
	}

	if err := report.Execute(os.Stdout, data); err != nil {
		panic(err)
	}
}
