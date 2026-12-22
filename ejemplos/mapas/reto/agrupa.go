package main

import "fmt"

func main() {
	grupos := map[int][]string{}
	for _, p := range []string{"sol", "mar", "luna"} {
		grupos[len(p)] = append(grupos[len(p)], p)
	}
	fmt.Println(grupos)
}
