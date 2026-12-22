package main

import "fmt"

type Asiento struct {
	Fila  int
	Letra string
}

func main() {
	ocupado := map[Asiento]string{
		{12, "A"}: "Ana",
		{12, "B"}: "Beto",
	}
	fmt.Println(ocupado[Asiento{12, "B"}])
	fmt.Println(ocupado[Asiento{30, "F"}] == "")
}
