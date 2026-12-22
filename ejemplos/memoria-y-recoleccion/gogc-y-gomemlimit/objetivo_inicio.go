package main

import "fmt"

func Objetivo(vivoMB, gogc, limiteMB int) int {
	return vivoMB
}

func main() {
	fmt.Println(Objetivo(50, 100, 0), Objetivo(50, 400, 0))
	fmt.Println(Objetivo(300, 100, 460), Objetivo(50, -1, 460))
}
