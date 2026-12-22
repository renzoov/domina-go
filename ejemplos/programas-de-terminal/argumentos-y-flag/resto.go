package main

import (
	"flag"
	"fmt"
)

func main() {
	fs := flag.NewFlagSet("saludar", flag.ContinueOnError)
	veces := fs.Int("veces", 1, "cuántas veces")
	fs.Parse([]string{"-veces", "3", "Ana", "Beto"})
	fmt.Println(*veces, fs.Args())
}
