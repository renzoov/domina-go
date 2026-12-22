package main

import "fmt"

func main() {
	edad := 17
	conPermiso := true

	fmt.Println(edad == 17, edad != 17, edad < 18)
	fmt.Println(edad >= 18 || conPermiso)
	fmt.Println(!conPermiso)
}
