package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

func compilar(e ast.Expr) []string {
	switch e := e.(type) {
	case *ast.BasicLit:
		return []string{"PUSH " + e.Value}
	case *ast.Ident:
		return []string{"LOAD " + e.Name}
	case *ast.ParenExpr:
		return compilar(e.X)
	case *ast.BinaryExpr:
		op := "ADD"
		if e.Op == token.MUL {
			op = "MUL"
		}
		codigo := append(compilar(e.X), compilar(e.Y)...)
		codigo = append(codigo, op)
		if len(codigo) == 3 && strings.HasPrefix(codigo[0], "PUSH") && strings.HasPrefix(codigo[1], "PUSH") {
			return []string{"PUSH " + strconv.Itoa(Ejecutar(codigo, nil))}
		}
		return codigo
	}
	return nil
}

func Compilar(texto string) []string {
	e, err := parser.ParseExpr(texto)
	if err != nil {
		return []string{"error"}
	}
	return compilar(e)
}

func Ejecutar(codigo []string, vars map[string]int) int {
	pila := []int{}
	saca := func() int { v := pila[len(pila)-1]; pila = pila[:len(pila)-1]; return v }
	for _, c := range codigo {
		op, arg, _ := strings.Cut(c, " ")
		switch op {
		case "PUSH":
			n, _ := strconv.Atoi(arg)
			pila = append(pila, n)
		case "LOAD":
			pila = append(pila, vars[arg])
		case "ADD":
			pila = append(pila, saca()+saca())
		case "MUL":
			pila = append(pila, saca()*saca())
		}
	}
	if len(pila) == 0 {
		return 0
	}
	return saca()
}

func main() {
	vars := map[string]int{"a": 5, "b": 3}
	for _, t := range []string{"a + b*2", "(a + b) * 2", "a + 60*60", "2*3 + 4"} {
		c := Compilar(t)
		fmt.Println(strings.Join(c, ", "), "=", Ejecutar(c, vars))
	}
}
