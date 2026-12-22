package main

import (
	"flag"
	"fmt"
)

func main() {
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	n := fs.Int("n", 5, "")
	v := fs.Bool("v", false, "")
	fs.Parse([]string{"-v", "a.txt", "-n", "9"})
	fmt.Println(*n, *v, fs.NArg())
}
