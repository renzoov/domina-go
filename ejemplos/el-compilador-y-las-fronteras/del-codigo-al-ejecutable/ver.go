package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"strings"
)

func main() {
	expr, err := parser.ParseExpr("a + b*2")
	if err != nil {
		panic(err)
	}
	hondo := 0
	ast.Inspect(expr, func(n ast.Node) bool {
		if n == nil {
			hondo--
			return true
		}
		sangria := strings.Repeat("  ", hondo)
		switch n := n.(type) {
		case *ast.BinaryExpr:
			fmt.Println(sangria+"operación", n.Op)
		case *ast.Ident:
			fmt.Println(sangria+"nombre", n.Name)
		case *ast.BasicLit:
			fmt.Println(sangria+"número", n.Value)
		}
		hondo++
		return true
	})
}
