package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"reflect"
)

func main() {
	const dia = 24 * 60 * 60
	f, _ := parser.ParseExpr("(1 + 2) * x")
	b := f.(*ast.BinaryExpr)
	fmt.Println(dia, b.Op, reflect.TypeOf(b.X).Elem().Name())
}
