package main

import "fmt"

type Metros int
type Segundos int

func main() {
	var pista Metros = 400
	var marca Segundos = 50
	fmt.Println(int(pista)/int(marca), "metros por segundo")
}
