package main

import "fmt"

func inicial(s string) string {
	return s[:1]
}

func main() {
	fmt.Println(inicial("ana"), inicial("ñandú"), inicial("éxito"))
}
