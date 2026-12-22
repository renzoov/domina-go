package main

import "fmt"

func main() {
	var a any = 5
	var b any = 5
	var c any = 5.0
	fmt.Println(a == b, a == c)
}
