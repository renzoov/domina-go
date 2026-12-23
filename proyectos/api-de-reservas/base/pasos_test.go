package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func igual(t *testing.T, dio, espera any) {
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

var lunes = time.Date(2040, 1, 2, 0, 0, 0, 0, time.UTC)

// de crea una reserva del lunes, con las horas en punto.
func de(sala string, inicio, fin int) Reserva {
	return Reserva{Sala: sala, Dueño: "ana", Inicio: lunes.Add(time.Duration(inicio) * time.Hour), Fin: lunes.Add(time.Duration(fin) * time.Hour)}
}

func abre(t *testing.T) *Almacen {
	t.Helper()
	a, err := Abrir(filepath.Join(t.TempDir(), "prueba.db"))
	sin(t, err)
	t.Cleanup(func() { a.Cerrar() })
	return a
}

func cuantas(t *testing.T, a *Almacen) (n int) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancelar()
	if err := a.db.QueryRowContext(ctx, `SELECT count(*) FROM reservas`).Scan(&n); err != nil {
		t.Fatal("la base no responde: ¿quedó una transacción sin cerrar? ", err)
	}
	return n
}

func TestPaso1(t *testing.T) {
	t.Run("acepta un horario normal", func(t *testing.T) {
		sin(t, de("norte", 9, 11).Validar(lunes))
		sin(t, de("norte", 9, 13).Validar(lunes))
	})
	t.Run("rechaza horarios imposibles", func(t *testing.T) {
		for nombre, r := range map[string]Reserva{"acaba antes de empezar": de("norte", 11, 9), "no dura nada": de("norte", 9, 9), "dura 5 horas": de("norte", 9, 14), "no dice la sala": de("", 9, 10), "sin horas": {Sala: "norte"}} {
			if err := r.Validar(lunes); !errors.Is(err, ErrDatos) {
				t.Errorf("%s: dio %v", nombre, err)
			}
		}
	})
	t.Run("rechaza el pasado", func(t *testing.T) {
		if err := de("norte", 9, 10).Validar(lunes.Add(9*time.Hour + time.Minute)); !errors.Is(err, ErrDatos) {
			t.Errorf("dio %v", err)
		}
	})
}

func TestPaso2(t *testing.T) {
	t.Run("guarda y da un número", func(t *testing.T) {
		a := abre(t)
		r, err := a.Reservar(t.Context(), de("norte", 9, 10))
		sin(t, err)
		guardada, err := a.Buscar(t.Context(), r.ID)
		sin(t, err)
		igual(t, guardada, Reserva{r.ID, "norte", "ana", lunes.Add(9 * time.Hour), lunes.Add(10 * time.Hour)})
	})
	t.Run("detecta todos los choques", func(t *testing.T) {
		a := abre(t)
		_, err := a.Reservar(t.Context(), de("norte", 10, 13))
		sin(t, err)
		for _, h := range [][2]int{{10, 13}, {9, 11}, {12, 14}, {11, 12}, {9, 14}} {
			ctx, cancelar := context.WithTimeout(t.Context(), 3*time.Second)
			if _, err := a.Reservar(ctx, de("norte", h[0], h[1])); !errors.Is(err, ErrOcupada) {
				t.Errorf("de %d a %d dio %v", h[0], h[1], err)
			}
			cancelar()
		}
		igual(t, cuantas(t, a), 1)
	})
	t.Run("justo después u otra sala no es un choque", func(t *testing.T) {
		a := abre(t)
		for _, r := range []Reserva{de("norte", 10, 12), de("norte", 12, 13), de("norte", 9, 10), de("sur", 10, 12)} {
			_, err := a.Reservar(t.Context(), r)
			sin(t, err)
		}
		igual(t, cuantas(t, a), 4)
	})
	t.Run("de 20 a la vez, solo entra una", func(t *testing.T) {
		a := abre(t)
		var bien, ocupadas atomic.Int32
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				ctx, cancelar := context.WithTimeout(t.Context(), 10*time.Second)
				defer cancelar()
				switch _, err := a.Reservar(ctx, de("norte", 9, 10)); {
				case err == nil:
					bien.Add(1)
				case errors.Is(err, ErrOcupada):
					ocupadas.Add(1)
				}
			})
		}
		wg.Wait()
		igual(t, []int32{bien.Load(), ocupadas.Load()}, []int32{1, 19})
		igual(t, cuantas(t, a), 1)
	})
}

var claves = Claves{Huella("a1"): {Nombre: "ana"}, Huella("b1"): {Nombre: "beto"}, Huella("j1"): {Nombre: "jefa", Admin: true}}

func TestPaso3(t *testing.T) {
	entra := func(cabecera string) (int, string) {
		quien := "nadie"
		h := ConUsuario(claves, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { quien = Quien(r.Context()).Nombre }))
		r, w := httptest.NewRequest("GET", "/", nil), httptest.NewRecorder()
		if cabecera != "" {
			r.Header.Set("Authorization", cabecera)
		}
		h.ServeHTTP(w, r)
		return w.Code, quien
	}
	t.Run("con una clave buena sabe quién eres", func(t *testing.T) {
		codigo, quien := entra("Bearer a1")
		igual(t, codigo, 200)
		igual(t, quien, "ana")
	})
	t.Run("sin ella responde 401 y no sigue", func(t *testing.T) {
		for _, c := range []string{"", "Bearer ", "Bearer zz", "a1", "Basic a1"} {
			if codigo, quien := entra(c); codigo != 401 || quien != "nadie" {
				t.Errorf("con %q dio %d y entró %s", c, codigo, quien)
			}
		}
	})
	t.Run("cancela quien reservó o un admin", func(t *testing.T) {
		r := de("norte", 9, 10)
		igual(t, []bool{Usuario{Nombre: "ana"}.PuedeCancelar(r), Usuario{Nombre: "beto"}.PuedeCancelar(r), Usuario{"jefa", true}.PuedeCancelar(r)}, []bool{true, false, true})
	})
}

func TestPaso4(t *testing.T) {
	a := abre(t)
	api := ConUsuario(claves, Rutas(a))
	pide := func(clave, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
		r, w := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo)), httptest.NewRecorder()
		r.Header.Set("Authorization", "Bearer "+clave)
		api.ServeHTTP(w, r)
		return w
	}
	const nueve = `{"sala": "norte", "dueño": "beto", "inicio": "2040-01-02T09:00:00Z", "fin": "2040-01-02T10:00:00Z"}`
	w := pide("a1", "POST", "/reservas", nueve)
	var r Reserva
	json.Unmarshal(w.Body.Bytes(), &r)
	t.Run("crea la reserva a nombre de quien la pide", func(t *testing.T) {
		if w.Code != 201 || r.ID == 0 || r.Dueño != "ana" {
			t.Errorf("dio %d %s", w.Code, w.Body)
		}
	})
	t.Run("si está ocupada, responde 409", func(t *testing.T) { igual(t, pide("b1", "POST", "/reservas", nueve).Code, 409) })
	t.Run("los datos malos dan 400", func(t *testing.T) {
		for _, c := range []string{``, `{"sala"`, `{"sala": "norte"}`, `{"sala": "norte", "inicio": "2020-01-02T09:00:00Z", "fin": "2020-01-02T10:00:00Z"}`} {
			if w := pide("a1", "POST", "/reservas", c); w.Code != 400 {
				t.Errorf("con %q dio %d", c, w.Code)
			}
		}
	})
	t.Run("nadie cancela la de otra persona", func(t *testing.T) {
		igual(t, pide("b1", "DELETE", fmt.Sprint("/reservas/", r.ID), "").Code, 403)
		igual(t, cuantas(t, a), 1)
	})
	t.Run("cancelar libera la sala", func(t *testing.T) {
		igual(t, pide("a1", "DELETE", fmt.Sprint("/reservas/", r.ID), "").Code, 204)
		igual(t, pide("a1", "DELETE", fmt.Sprint("/reservas/", r.ID), "").Code, 404)
		igual(t, pide("a1", "DELETE", "/reservas/x", "").Code, 404)
		igual(t, pide("b1", "POST", "/reservas", nueve).Code, 201)
	})
}

func TestPaso5(t *testing.T) {
	// lanza un servidor cuya petición tarda lo que se le diga y da cómo terminó cada cosa
	lanza := func(t *testing.T, tarda, espera time.Duration) (texto string, peticion, cierre error, dir string) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		sin(t, err)
		dentro := make(chan struct{})
		h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(dentro)
			time.Sleep(tarda)
			io.WriteString(w, "listo")
		})
		ctx, cancelar := context.WithCancel(t.Context())
		defer cancelar()
		fin, hecho := make(chan error, 1), make(chan struct{})
		go func() { fin <- Servir(ctx, l, h, espera) }()
		dir = "http://" + l.Addr().String()
		go func() {
			defer close(hecho)
			var r *http.Response
			if r, peticion = http.Get(dir); peticion == nil {
				b, _ := io.ReadAll(r.Body)
				r.Body.Close()
				texto = string(b)
			}
		}()
		select {
		case <-dentro:
		case <-time.After(3 * time.Second):
			t.Fatal("el servidor no atendió la petición")
		}
		cancelar() // como pulsar Ctrl+C con una petición a medias
		select {
		case cierre = <-fin:
		case <-time.After(5 * time.Second):
			t.Fatal("no se cerró en 5 segundos")
		}
		<-hecho
		return
	}
	t.Run("deja acabar la petición en curso", func(t *testing.T) {
		texto, peticion, cierre, dir := lanza(t, 300*time.Millisecond, 5*time.Second)
		if texto != "listo" || peticion != nil || cierre != nil {
			t.Errorf("la petición dio %q (%v) y el cierre, %v", texto, peticion, cierre)
		}
		if _, err := http.Get(dir); err == nil {
			t.Error("después de cerrar sigue atendiendo")
		}
	})
	t.Run("no espera para siempre", func(t *testing.T) {
		inicio := time.Now()
		_, _, cierre, _ := lanza(t, 2*time.Second, 100*time.Millisecond)
		if !errors.Is(cierre, context.DeadlineExceeded) || time.Since(inicio) > 1500*time.Millisecond {
			t.Errorf("tardó %v y dio %v", time.Since(inicio).Round(time.Millisecond), cierre)
		}
	})
}
