package main

import (
	"fmt"
	"os"
)

func main() {
	os.Setenv("PUERTO", "")
	v, ok := os.LookupEnv("PUERTO")
	_, otra := os.LookupEnv("NO_EXISTE_ESTA")
	fmt.Printf("%q %t %t\n", v, ok, otra)
}
