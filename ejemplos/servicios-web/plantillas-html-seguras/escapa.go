package main

import (
	"html/template"
	"os"
)

func main() {
	t := template.Must(template.New("").Parse("<p>{{.}}</p>"))
	t.Execute(os.Stdout, "<b>hola</b>")
}
