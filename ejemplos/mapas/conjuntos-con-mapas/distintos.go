package main

import "fmt"

func main() {
	vistos := map[string]bool{}
	for _, l := range []string{"a", "b", "a", "a"} {
		vistos[l] = true
	}
	fmt.Println(len(vistos), vistos["z"])
}
