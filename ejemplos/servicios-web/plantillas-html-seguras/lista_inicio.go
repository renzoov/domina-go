package main

import (
	"html/template"
	"os"
)

var pagina = template.Must(template.New("").Parse(`<ul></ul>
`))

func main() {
	pagina.Execute(os.Stdout, []string{"pan", "té & miel"})
	pagina.Execute(os.Stdout, nil)
}
