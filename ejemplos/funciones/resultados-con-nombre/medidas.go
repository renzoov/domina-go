package main

import "fmt"

func medir(area, ancho int) (alto, sobra int) {
	alto = area / ancho
	sobra = area % ancho
	return
}

func main() {
	fmt.Println(medir(50, 8))
}
