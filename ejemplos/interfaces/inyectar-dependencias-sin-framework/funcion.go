package main

import "fmt"

func cobrar(monto int, avisar func(string)) {
	avisar(fmt.Sprint("cobrado ", monto))
}

func main() {
	cobrar(50, func(s string) { fmt.Println(s) })
}
