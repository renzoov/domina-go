package main

import "fmt"

func medir(area, ancho int) (alto, sobra int) {
	return area / ancho, area % ancho
}

func main() {
	alto, sobra := medir(50, 8)
	fmt.Println("alto", alto, "sobra", sobra)
}
