package main

import "fmt"

const codigo = `
sea n = 3
mientras n > 0 {
  di n
  n = n - 1
}
di "¡Despegue!"

sea nota = 7
si nota >= 5 {
  di "aprobado con " + "ganas"
} sino {
  di "a repasar"
}
di (nota + 2) * 5
di nada
`

func main() {
	dicho, err := Correr(codigo)
	for _, linea := range dicho {
		fmt.Println(linea)
	}
	if err != nil {
		fmt.Println("Error:", err)
	}
}
