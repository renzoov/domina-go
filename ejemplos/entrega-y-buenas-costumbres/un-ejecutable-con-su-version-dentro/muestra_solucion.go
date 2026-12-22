package main

import (
	"cmp"
	"fmt"
)

func texto(version, so, arq string) string {
	return fmt.Sprintf("%s (%s/%s)", cmp.Or(version, "desarrollo"), so, arq)
}

func main() {
	fmt.Println(texto("v1.4.0", "linux", "amd64"))
	fmt.Println(texto("", "windows", "arm64"))
}
