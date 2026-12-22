package main

import "fmt"

func inicial(s string) string {
	return string([]rune(s)[0])
}

func main() {
	fmt.Println(inicial("ana"), inicial("ñandú"), inicial("éxito"))
}
