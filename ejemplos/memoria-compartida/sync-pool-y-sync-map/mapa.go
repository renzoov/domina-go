package main

import (
	"fmt"
	"sync"
)

func main() {
	var m sync.Map
	m.Store("ana", 18)
	v, ok := m.Load("ana")
	fmt.Println(v, ok)
	_, estaba := m.LoadOrStore("ana", 99)
	fmt.Println(estaba)
}
