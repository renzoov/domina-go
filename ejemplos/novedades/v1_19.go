package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	//<
	var visitas atomic.Int64
	visitas.Add(1)
	fmt.Println(visitas.Load())
	//>
}
