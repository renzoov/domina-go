package main

import "fmt"

func Marcar(apunta map[string][]string, raices ...string) []string {
	return nil
}

func main() {
	m := map[string][]string{"A": {"C"}, "B": {"C", "D"}, "D": {"B"}, "X": {"Y"}, "Y": {"X"}}
	fmt.Println(Marcar(m, "A"))
	fmt.Println(Marcar(m, "A", "B"))
}
