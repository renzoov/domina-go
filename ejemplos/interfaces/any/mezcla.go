package main

import "fmt"

func main() {
	cosas := []any{1, "dos", true, nil}
	fmt.Println(len(cosas), cosas[1])
}
