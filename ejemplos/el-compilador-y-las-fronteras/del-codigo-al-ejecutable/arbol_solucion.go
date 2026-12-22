package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func Exportadas(codigo string) ([]string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", codigo, 0)
	if err != nil {
		return nil, err
	}
	var r []string
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.IsExported() {
			r = append(r, fn.Name.Name)
		}
	}
	return r, nil
}

func main() {
	fmt.Println(Exportadas("package x\nfunc Abrir() {}\nfunc cerrar() {}\nvar X = 1\nfunc Leer() {}"))
	_, err := Exportadas("package x\nfunc {")
	fmt.Println(err != nil)
}
