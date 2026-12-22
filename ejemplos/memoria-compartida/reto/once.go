package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var una sync.Once
	var n atomic.Int32
	for i := range 3 {
		una.Do(func() { n.Add(int32(i) + 5) })
		n.Add(1)
	}
	fmt.Println(n.Load())
}
