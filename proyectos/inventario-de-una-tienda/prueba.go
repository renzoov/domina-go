package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// La web cambia este número por el paso en el que vas: también se repiten los anteriores.
const hasta = 6

func caso(paso int, nombre string, f func() string) {
	if paso > hasta {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("§%d|no|%s|El programa se detuvo: %v\n", paso, nombre, r)
		}
	}()
	if m := f(); m != "" {
		fmt.Printf("§%d|no|%s|%s\n", paso, nombre, strings.ReplaceAll(m, "\n", " ⏎ "))
		return
	}
	fmt.Printf("§%d|si|%s|\n", paso, nombre)
}

func igual(dio, espera any) string {
	if fmt.Sprint(dio) == fmt.Sprint(espera) {
		return ""
	}
	return fmt.Sprintf("Esperaba «%v» y dio «%v».", espera, dio)
}

func esErr(dio, espera error) string {
	if errors.Is(dio, espera) {
		return ""
	}
	return fmt.Sprintf("Esperaba el error «%v» y dio «%v».", espera, dio)
}

func (a *Almacen) quedan(nombre string) int {
	if p, ok := a.productos[nombre]; ok {
		return p.Unidades
	}
	return -1
}

func surtida() *Almacen {
	a := Nuevo()
	a.Agregar("té", 320, 3)
	a.Agregar("café", 450, 5)
	a.Agregar("pan", 110, 4)
	return a
}

func main() {
	caso(1, "3 cafés de 4,50 € valen 13,50 €", func() string { return igual(Producto{"café", 450, 3}.Valor(), 1350) })
	caso(1, "7 panes de 1,10 € valen 7,70 €", func() string { return igual(Producto{"pan", 110, 7}.Valor(), 770) })

	caso(2, "Un producto nuevo entra", func() string { return igual(surtida().quedan("café"), 5) })
	caso(2, "Si ya estaba, suma", func() string {
		a := surtida()
		a.Agregar("café", 450, 2)
		return igual(a.quedan("café"), 7)
	})
	caso(2, "Y se queda con el precio nuevo", func() string {
		a := surtida()
		a.Agregar("café", 480, 2)
		if a.productos["café"] == nil {
			return "El café no está en el almacén."
		}
		return igual(a.productos["café"].Precio, 480)
	})
	caso(2, "Meter 0 da ErrCantidad", func() string { return esErr(surtida().Agregar("té", 320, 0), ErrCantidad) })

	caso(3, "Vender 2 de 5 deja 3", func() string {
		a := surtida()
		if err := a.Vender("café", 2); err != nil {
			return fmt.Sprintf("No debía fallar, y dio «%v».", err)
		}
		return igual(a.quedan("café"), 3)
	})
	caso(3, "Se puede vender hasta la última", func() string {
		a := surtida()
		if err := a.Vender("pan", 4); err != nil {
			return fmt.Sprintf("No debía fallar, y dio «%v».", err)
		}
		return igual(a.quedan("pan"), 0)
	})
	caso(3, "Vender leche da ErrNoExiste", func() string { return esErr(surtida().Vender("leche", 1), ErrNoExiste) })
	caso(3, "Pedir 9 panes da ErrSinUnidades y no toca nada", func() string {
		a := surtida()
		if m := esErr(a.Vender("pan", 9), ErrSinUnidades); m != "" {
			return m
		}
		return igual(a.quedan("pan"), 4)
	})
	caso(3, "Vender -3 da ErrCantidad", func() string { return esErr(surtida().Vender("pan", -3), ErrCantidad) })

	caso(4, "Con menos de 5: pan y té, en orden", func() string {
		// Varias veces: un mapa cambia de orden al recorrerlo
		for range 20 {
			if dio := surtida().Pocos(5); !slices.Equal(dio, []string{"pan", "té"}) {
				return igual(dio, "[pan té]")
			}
		}
		return ""
	})
	caso(4, "Justo en el mínimo no avisa", func() string {
		if m := igual(surtida().Pocos(3), "[]"); m != "" {
			return m
		}
		return igual(surtida().Pocos(4), "[té]")
	})

	caso(5, "Una línea por producto y el total", func() string {
		for range 20 {
			if m := igual(surtida().Resumen(), "café: 5 = 22.50 €\npan: 4 = 4.40 €\nté: 3 = 9.60 €\nTotal: 36.50 €"); m != "" {
				return m
			}
		}
		return ""
	})
	caso(5, "Un almacén vacío vale 0", func() string { return igual(Nuevo().Resumen(), "Total: 0.00 €") })

	pedidos := []Pedido{{"café", 2}, {"leche", 1}, {"té", 2}, {"pan", 9}}
	caso(6, "Cobra solo lo que vende: 15,40 €", func() string {
		dio, _ := surtida().Atender(pedidos)
		return igual(dio, 1540)
	})
	caso(6, "Junta los dos fallos", func() string {
		_, err := surtida().Atender(pedidos)
		if m := esErr(err, ErrNoExiste); m != "" {
			return m
		}
		return esErr(err, ErrSinUnidades)
	})
	caso(6, "Dice qué pedido falló", func() string {
		_, err := surtida().Atender(pedidos)
		if err == nil || !strings.Contains(err.Error(), "pedido 2, leche: ") {
			return fmt.Sprintf("Esperaba «pedido 2, leche: …» y dio «%v».", err)
		}
		return ""
	})
	caso(6, "Sin fallos, el error es nil", func() string {
		dio, err := surtida().Atender(pedidos[:1])
		if err != nil {
			return fmt.Sprintf("No debía fallar, y dio «%v».", err)
		}
		return igual(dio, 900)
	})
}
