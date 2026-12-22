package main

import "fmt"

func ver(x any) string {
	switch v := x.(type) {
	case int:
		return fmt.Sprint("entero ", v+1)
	case string:
		return "texto " + v
	default:
		return "otro"
	}
}

func main() {
	fmt.Println(ver(4), ver("a"), ver(2.5))
}
