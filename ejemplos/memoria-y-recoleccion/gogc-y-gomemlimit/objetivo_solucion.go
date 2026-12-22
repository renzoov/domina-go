package main

import "fmt"

func Objetivo(vivoMB, gogc, limiteMB int) int {
	if gogc < 0 {
		return limiteMB
	}
	o := vivoMB + vivoMB*gogc/100
	if limiteMB > 0 {
		o = min(o, limiteMB)
	}
	return o
}

func main() {
	fmt.Println(Objetivo(50, 100, 0), Objetivo(50, 400, 0))
	fmt.Println(Objetivo(300, 100, 460), Objetivo(50, -1, 460))
}
