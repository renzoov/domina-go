package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"testing"
	"time"
)

// Este archivo está escrito a propósito para Go 1.17: así funciona antes y después de tus cambios.

func igual(t *testing.T, dio, espera interface{}) {
	t.Helper()
	if !reflect.DeepEqual(dio, espera) {
		t.Errorf("\nesperaba %v\ny dio    %v", espera, dio)
	}
}

func sin(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// mira recorre el código de un archivo.
func mira(t *testing.T, archivo string, f func(ast.Node)) {
	t.Helper()
	a, err := parser.ParseFile(token.NewFileSet(), archivo, nil, 0)
	sin(t, err)
	ast.Inspect(a, func(n ast.Node) bool { f(n); return true })
}

func TestPaso1(t *testing.T) {
	t.Run("pide Go 1.27 o más nuevo", func(t *testing.T) {
		b, err := os.ReadFile("go.mod")
		sin(t, err)
		m := regexp.MustCompile(`(?m)^go 1\.(\d+)`).FindSubmatch(b)
		if m == nil {
			t.Fatal("go.mod no dice la versión")
		}
		if n, _ := strconv.Atoi(string(m[1])); n < 27 {
			t.Errorf("pide Go 1.%d", n)
		}
	})
	t.Run("cada aviso lleva su nombre", func(t *testing.T) {
		var dio []string
		for _, aviso := range Avisos([]string{"Ana", "Beto", "Caro"}) {
			dio = append(dio, aviso())
		}
		igual(t, dio, []string{"Hola, Ana", "Hola, Beto", "Hola, Caro"})
	})
}

func TestPaso2(t *testing.T) {
	t.Run("ya no usa io/ioutil ni sort", func(t *testing.T) {
		mira(t, "viejo.go", func(n ast.Node) {
			if i, ok := n.(*ast.ImportSpec); ok && (i.Path.Value == `"io/ioutil"` || i.Path.Value == `"sort"`) {
				t.Errorf("todavía importa %s", i.Path.Value)
			}
		})
	})
	t.Run("ya no dice interface{} ni cuenta con i++", func(t *testing.T) {
		mira(t, "viejo.go", func(n ast.Node) {
			switch n := n.(type) {
			case *ast.InterfaceType:
				if len(n.Methods.List) == 0 {
					t.Error("queda un interface{}: hoy se escribe any")
				}
			case *ast.ForStmt:
				t.Error("queda un for con contador")
			}
		})
	})
	t.Run("lee y parte igual que antes", func(t *testing.T) {
		ruta := filepath.Join(t.TempDir(), "pedidos.txt")
		sin(t, os.WriteFile(ruta, []byte("Ana=25\nBeto=1=2\nCaro\n"), 0o600))
		lineas, err := Leer(ruta)
		sin(t, err)
		var dio []string
		for _, l := range lineas {
			c, n := Partir(l)
			dio = append(dio, c+"/"+n)
		}
		igual(t, dio, []string{"Ana/25", "Beto/1=2", "Caro/"})
		if _, err := Leer(ruta + "x"); !os.IsNotExist(err) {
			t.Errorf("sin archivo dio %v", err)
		}
	})
	t.Run("ordena, busca y descuenta igual que antes", func(t *testing.T) {
		ps := []Pedido{{"a", 5}, {"b", 9}, {"c", 7}}
		Ordenar(ps)
		igual(t, ps, []Pedido{{"b", 9}, {"c", 7}, {"a", 5}})
		igual(t, []bool{Contiene([]string{"x", "y"}, "y"), Contiene(nil, "y")}, []bool{true, false})
		igual(t, []int{Descuento(90), Descuento(9000)}, []int{9, 50})
		igual(t, Ficha(map[string]interface{}{"b": 2, "a": "uno"}), "a: uno\nb: 2\n")
	})
}

func TestPaso3(t *testing.T) {
	t.Run("los bucles viven en dos funciones genéricas", func(t *testing.T) {
		genericas := 0
		mira(t, "filtros.go", func(n ast.Node) {
			f, ok := n.(*ast.FuncDecl)
			if !ok {
				return
			}
			if f.Type.TypeParams != nil {
				genericas++
				return
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if _, ok := n.(*ast.RangeStmt); ok {
					t.Errorf("%s todavía tiene su propio bucle", f.Name.Name)
				}
				return true
			})
		})
		if genericas != 2 {
			t.Errorf("hay %d funciones genéricas; esperaba 2", genericas)
		}
	})
	t.Run("los resultados son los de siempre", func(t *testing.T) {
		ps := []Pedido{{"Ana", 5}, {"Íñigo", 90}, {"Caro", 40}}
		igual(t, Caros(ps, 40), []Pedido{{"Íñigo", 90}, {"Caro", 40}})
		igual(t, Cortos([]string{"Ana", "Íñigo", "Maximiliano"}, 5), []string{"Ana", "Íñigo"})
		igual(t, Totales(ps), []int{5, 90, 40})
		igual(t, Clientes(ps), []string{"Ana", "Íñigo", "Caro"})
	})
}

func TestPaso4(t *testing.T) {
	sinCliente, total := Revisar(1, Pedido{"", 5}), Revisar(2, Pedido{"Ana", -5})
	t.Run("explica los errores de Revisar", func(t *testing.T) {
		igual(t, Explicar(sinCliente), "Escribe un nombre")
		igual(t, Explicar(total), "Cambia el -5 por un número mayor que cero")
	})
	t.Run("aunque los envuelvan otra vez", func(t *testing.T) {
		igual(t, Explicar(fmt.Errorf("lunes: %w", total)), "Cambia el -5 por un número mayor que cero")
	})
	t.Run("conserva el número del pedido", func(t *testing.T) {
		igual(t, sinCliente.Error(), "pedido 1: falta el cliente")
		igual(t, total.Error(), "pedido 2: el total -5 no vale")
		igual(t, Revisar(3, Pedido{"Ana", 5}), nil)
		igual(t, Explicar(os.ErrClosed), "No sé qué ha pasado")
	})
}

func TestPaso5(t *testing.T) {
	inicio := time.Now()
	t.Run("tu prueba pasa", TestReintentar)
	tarda := time.Since(inicio)
	t.Run("y no espera de verdad", func(t *testing.T) {
		if tarda > time.Second {
			t.Errorf("TestReintentar tarda %v", tarda.Round(100*time.Millisecond))
		}
	})
	t.Run("sigue comprobando las esperas", func(t *testing.T) {
		pide := false
		mira(t, "reintentar_test.go", func(n ast.Node) {
			if s, ok := n.(*ast.SelectorExpr); ok && s.Sel.Name == "Since" {
				pide = true
			}
		})
		if !pide {
			t.Error("la prueba ya no mira cuánto se esperó")
		}
	})
}
