package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func main() {
	w := csv.NewWriter(os.Stdout)
	w.Write([]string{"nombre", "comentario"})
	w.Write([]string{"Ana", "dijo \"hola\", y salió"})
	w.Flush()
	fmt.Println(w.Error())
}
