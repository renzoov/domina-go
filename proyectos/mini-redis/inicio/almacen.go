package main

import (
	"errors"
	"sync"
	"time"
)

var ErrNumero = errors.New("el valor no es un número entero")

type valor struct {
	texto  string
	caduca time.Time // cero si no caduca nunca
}

// Almacen guarda textos en memoria. Lo usan muchas conexiones a la vez.
type Almacen struct {
	mu    sync.Mutex
	datos map[string]valor
}

func NuevoAlmacen() *Almacen { return &Almacen{datos: map[string]valor{}} }

// vigente da un valor que no ha caducado. Hay que llamarla con el candado cogido.
func (a *Almacen) vigente(clave string) (valor, bool) {
	v, ok := a.datos[clave]
	if ok && !v.caduca.IsZero() && !time.Now().Before(v.caduca) {
		delete(a.datos, clave)
		return valor{}, false
	}
	return v, ok
}

// Poner guarda un valor. Si dura es mayor que cero, caduca pasado ese tiempo.
func (a *Almacen) Poner(clave, texto string, dura time.Duration) {
	// Paso 2: escribe aquí
}

// Leer da un valor. Si ha caducado, es como si no estuviera, y además lo borra.
func (a *Almacen) Leer(clave string) (string, bool) {
	// Paso 2: escribe aquí
	return "", false
}

// Borrar quita una clave y dice si estaba.
func (a *Almacen) Borrar(clave string) bool {
	// Paso 2: escribe aquí
	return false
}

// Sumar añade uno al número guardado y da el resultado. Si no había nada, empieza en 0.
// Conserva cuándo caduca.
func (a *Almacen) Sumar(clave string) (int64, error) {
	// Paso 3: escribe aquí
	return 0, nil
}
