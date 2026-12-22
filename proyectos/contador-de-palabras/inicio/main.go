package main

import "fmt"

const texto = `El gato mira la luna. La luna mira al gato.
¿Qué ve el gato en la luna? Otro gato, dice el ratón.
Y el ratón, que no mira la luna, corre.`

func main() {
	fmt.Println(Informe(texto, 5))
}
