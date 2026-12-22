package main

import (
	"bufio"
	"bytes"
	"fmt"
)

func main() {
	var destino bytes.Buffer // o el archivo de os.Create
	w := bufio.NewWriter(&destino)
	for i := range 3 {
		fmt.Fprintf(w, "fila %d\n", i)
	}
	fmt.Println("antes de Flush:", destino.Len())
	if err := w.Flush(); err != nil {
		fmt.Println(err)
	}
	fmt.Println("después:", destino.Len())
}
