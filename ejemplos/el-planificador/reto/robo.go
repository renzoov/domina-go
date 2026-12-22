package main

import "fmt"

type P struct{ cola []int }

func Robar(ladron, victima *P) {
	n := len(victima.cola) / 2
	ladron.cola = victima.cola[:n]
	victima.cola = victima.cola[n:]
}

func main() {
	a, b := &P{[]int{1, 2, 3, 4}}, &P{[]int{9}}
	Robar(b, a)
	fmt.Println(len(a.cola) + len(b.cola))
}
