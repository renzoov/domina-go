package main

import (
	"errors"
	"math"
	"strconv"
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
	v := valor{texto: texto}
	if dura > 0 {
		v.caduca = time.Now().Add(dura)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.datos[clave] = v
}

// Leer da un valor. Si ha caducado, es como si no estuviera, y además lo borra.
func (a *Almacen) Leer(clave string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.vigente(clave)
	return v.texto, ok
}

// Borrar quita una clave y dice si estaba.
func (a *Almacen) Borrar(clave string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.vigente(clave)
	delete(a.datos, clave)
	return ok
}

// Sumar añade uno al número guardado y da el resultado. Si no había nada, empieza en 0.
// Conserva cuándo caduca.
func (a *Almacen) Sumar(clave string) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.vigente(clave)
	if !ok {
		v = valor{texto: "0"}
	}
	n, err := strconv.ParseInt(v.texto, 10, 64)
	if err != nil || n == math.MaxInt64 {
		return 0, ErrNumero
	}
	v.texto = strconv.FormatInt(n+1, 10)
	a.datos[clave] = v
	return n + 1, nil
}
