package main

import "fmt"

func largo(x any) int {
	return -1
}

func main() {
	fmt.Println(largo("hola"), largo(42), largo(""))
}
