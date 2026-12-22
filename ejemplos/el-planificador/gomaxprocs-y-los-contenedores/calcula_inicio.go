package main

import "fmt"

func Procs(nucleos int, limite float64) int {
	return nucleos
}

func main() {
	fmt.Println(Procs(64, 0), Procs(64, 2.5), Procs(64, 0.5), Procs(1, 0.5), Procs(4, 8))
}
