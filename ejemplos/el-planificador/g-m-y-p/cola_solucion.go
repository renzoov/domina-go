package main

import "fmt"

type P struct{ cola []string }

const sitio = 4 // en Go son 256

func (p *P) Meter(g string, global *[]string) {
	if len(p.cola) == sitio {
		*global = append(*global, p.cola[:sitio/2]...)
		p.cola = p.cola[sitio/2:]
	}
	p.cola = append(p.cola, g)
}

func main() {
	var p P
	var global []string
	for i := range 6 {
		p.Meter(fmt.Sprint("G", i), &global)
	}
	fmt.Println(p.cola, global)
}
