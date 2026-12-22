package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	votos := map[string]int{}
	for _, v := range []string{"ana", "", "beto"} {
		mu.Lock()
		if v == "" {
			continue
		}
		votos[v]++
		mu.Unlock()
	}
	fmt.Println(votos)
}
