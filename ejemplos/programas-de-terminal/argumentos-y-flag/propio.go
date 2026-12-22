package main

import (
	"flag"
	"fmt"
	"io"
	"time"
)

func ejecutar(args []string) error {
	fs := flag.NewFlagSet("esperar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	d := fs.Duration("espera", time.Second, "cuánto espera")
	if err := fs.Parse(args); err != nil {
		return err
	}
	fmt.Println("esperaría", *d)
	return nil
}

func main() {
	fmt.Println(ejecutar([]string{"-espera", "250ms"}))
	fmt.Println(ejecutar([]string{"-espera", "mucho"}))
}
