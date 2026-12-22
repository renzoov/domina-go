package main

import "fmt"

type Celsius float64

func (c Celsius) Fahrenheit() float64 {
	return float64(c)*9/5 + 32
}

type Lista []int

func (l Lista) Suma() int {
	total := 0
	for _, n := range l {
		total += n
	}
	return total
}

func main() {
	fmt.Println(Celsius(100).Fahrenheit())
	fmt.Println(Lista{1, 2, 3}.Suma())
}
