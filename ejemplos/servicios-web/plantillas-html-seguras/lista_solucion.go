package main

import (
	"html/template"
	"os"
)

var pagina = template.Must(template.New("").Parse(`<ul>{{range .}}<li>{{.}}</li>{{else}}nada{{end}}</ul>
`))

func main() {
	pagina.Execute(os.Stdout, []string{"pan", "té & miel"})
	pagina.Execute(os.Stdout, nil)
}
