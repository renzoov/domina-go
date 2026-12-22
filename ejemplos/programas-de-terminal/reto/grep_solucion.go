package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func ejecutar(args []string, entrada io.Reader, salida io.Writer) int {
	fs := flag.NewFlagSet("buscar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	ignora := fs.Bool("i", false, "ignora mayúsculas")
	numera := fs.Bool("n", false, "numera las líneas")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		return 2
	}
	busca := fs.Arg(0)
	if *ignora {
		busca = strings.ToLower(busca)
	}
	encontradas := 0
	s := bufio.NewScanner(entrada)
	for i := 1; s.Scan(); i++ {
		linea := s.Text()
		if *ignora {
			linea = strings.ToLower(linea)
		}
		if !strings.Contains(linea, busca) {
			continue
		}
		encontradas++
		if *numera {
			fmt.Fprintf(salida, "%d: ", i)
		}
		fmt.Fprintln(salida, s.Text())
	}
	if encontradas == 0 {
		return 1
	}
	return 0
}

func main() {
	texto := "Pan\nté\npan duro\n"
	fmt.Println(ejecutar([]string{"-i", "-n", "PAN"}, strings.NewReader(texto), os.Stdout))
	fmt.Println(ejecutar([]string{"pan"}, strings.NewReader(texto), os.Stdout))
	fmt.Println(ejecutar([]string{"sal"}, strings.NewReader(texto), os.Stdout))
	fmt.Println(ejecutar(nil, strings.NewReader(texto), os.Stdout))
}
