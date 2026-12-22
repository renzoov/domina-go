package main

import "fmt"

type Celsius float64

func main() {
	hoy := Celsius(21.5)
	fmt.Println(float64(hoy) + 1)
}
