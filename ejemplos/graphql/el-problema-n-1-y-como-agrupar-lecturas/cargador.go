package main

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/vikstrous/dataloadgen"
)

func leerAutores(_ context.Context, ids []int) ([]string, []error) {
	fmt.Println("consulta:", slices.Sorted(slices.Values(ids)))
	nombres := map[int]string{3: "Jorge", 7: "Julio"} // WHERE id IN (…)
	r := make([]string, len(ids))
	for i, id := range ids {
		r[i] = nombres[id] // mismo orden que ids
	}
	return r, nil
}

func main() {
	cargador := dataloadgen.NewLoader(leerAutores, dataloadgen.WithWait(50*time.Millisecond))
	var wg sync.WaitGroup
	r := make([]string, 3)
	for i, id := range []int{7, 3, 7} { // tres resolvers a la vez
		wg.Go(func() { r[i], _ = cargador.Load(context.Background(), id) })
	}
	wg.Wait()
	fmt.Println(r)
}
