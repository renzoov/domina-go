package main

import (
	"fmt"
	"runtime"
)

func main() {
	so := "plan9"
	switch so {
	case "windows":
		fmt.Println("C:\\datos")
	case "linux", "darwin":
		fmt.Println("/var/datos")
	default:
		fmt.Println("no sé:", so)
	}
	fmt.Println(runtime.GOOS != "")
}
