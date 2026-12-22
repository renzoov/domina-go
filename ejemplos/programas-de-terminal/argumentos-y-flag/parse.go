package main

import (
	"flag"
	"fmt"
)

func main() {
	fs := flag.NewFlagSet("servidor", flag.ContinueOnError)
	puerto := fs.Int("puerto", 8080, "dónde escucha")
	fmt.Println("puerto", *puerto)
	fs.Parse([]string{"-puerto", "9000"})
}
