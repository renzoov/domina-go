package main

import "fmt"

func main() {
	dias := []string{"lun", "mar", "mié", "jue", "vie"}

	fmt.Println(dias[0:2])
	fmt.Println(dias[:2])
	fmt.Println(dias[3:])
	fmt.Println(dias[len(dias)-1])
}
