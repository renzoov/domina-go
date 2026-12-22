package main

import "fmt"

func texto(version, so, arq string) string {
	return version
}

func main() {
	fmt.Println(texto("v1.4.0", "linux", "amd64"))
	fmt.Println(texto("", "windows", "arm64"))
}
