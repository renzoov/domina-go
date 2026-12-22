package main

import (
	"fmt"
	"html/template"
	"os"
)

type Perfil struct {
	Nombre string
	Web    string
	Notas  []int
}

func main() {
	t := template.Must(template.New("perfil").Parse(`<h1>{{.Nombre}}</h1>
<a href="{{.Web}}">web</a>
{{range .Notas}}<i>{{.}}</i>{{end}}
`))
	err := t.Execute(os.Stdout, Perfil{"Ana <3", "javascript:robar()", []int{18, 15}})
	if err != nil {
		fmt.Println(err)
	}
}
