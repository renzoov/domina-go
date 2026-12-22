package main

import "fmt"

func Acciones(quiero, hay []string) []string {
	return nil
}

func main() {
	fmt.Println(Acciones([]string{"web-1", "web-2", "web-3"}, []string{"web-1", "web-9"}))
	fmt.Println(len(Acciones([]string{"web-1"}, []string{"web-1"})))
}
