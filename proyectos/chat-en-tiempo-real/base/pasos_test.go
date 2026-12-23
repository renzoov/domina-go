package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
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

// recibe da lo que hay ahora mismo en la salida de alguien, sin esperar.
func recibe(c *Cliente) (textos []string) {
	for {
		select {
		case m, ok := <-c.Salida:
			if !ok {
				return append(textos, "CERRADA")
			}
			textos = append(textos, m.Texto)
		default:
			return textos
		}
	}
}

func entra(t *testing.T, s *Sala, nombre string) *Cliente {
	t.Helper()
	c, err := s.Entrar(nombre)
	sin(t, err)
	return c
}

func TestPaso1(t *testing.T) {
	t.Run("quita los espacios de las puntas", func(t *testing.T) {
		s, err := Limpiar("  hola a todos \n")
		sin(t, err)
		igual(t, s, "hola a todos")
	})
	t.Run("rechaza un mensaje vacío", func(t *testing.T) {
		if _, err := Limpiar(" \n "); !errors.Is(err, ErrMensaje) {
			t.Errorf("dio %v", err)
		}
	})
	t.Run("cuenta letras, no bytes", func(t *testing.T) {
		if _, err := Limpiar(strings.Repeat("ñ", 500)); err != nil {
			t.Error("500 eñes caben, y dio ", err)
		}
		if _, err := Limpiar(strings.Repeat("a", 501)); !errors.Is(err, ErrMensaje) {
			t.Errorf("con 501 letras dio %v", err)
		}
	})
}

func TestPaso2(t *testing.T) {
	t.Run("no admite dos con el mismo nombre", func(t *testing.T) {
		s := NuevaSala()
		ana := entra(t, s, "Ana")
		entra(t, s, "Beto")
		if _, err := s.Entrar("Ana"); !errors.Is(err, ErrNombre) {
			t.Errorf("dio %v", err)
		}
		s.Salir(ana)
		entra(t, s, "Ana") // al salir, el nombre queda libre
	})
	t.Run("rechaza nombres vacíos o muy largos", func(t *testing.T) {
		for _, n := range []string{"", strings.Repeat("a", 21)} {
			if _, err := NuevaSala().Entrar(n); !errors.Is(err, ErrNombre) {
				t.Errorf("con %q dio %v", n, err)
			}
		}
	})
	t.Run("quien entra ve los últimos mensajes", func(t *testing.T) {
		s := NuevaSala()
		s.ultimos = []Mensaje{{"Beto", "uno"}, {"Beto", "dos"}}
		igual(t, recibe(entra(t, s, "Ana")), []string{"uno", "dos"})
	})
	t.Run("salir cierra su canal, y dos veces no rompe", func(t *testing.T) {
		s := NuevaSala()
		c := entra(t, s, "Ana")
		s.Salir(c)
		s.Salir(c)
		igual(t, recibe(c), []string{"CERRADA"})
	})
}

func TestPaso3(t *testing.T) {
	t.Run("llega a todos, también a quien escribe", func(t *testing.T) {
		s := NuevaSala()
		a, b := entra(t, s, "Ana"), entra(t, s, "Beto")
		s.Difundir(Mensaje{"Ana", "hola"})
		igual(t, [][]string{recibe(a), recibe(b)}, [][]string{{"hola"}, {"hola"}})
	})
	t.Run("recuerda solo los 20 últimos", func(t *testing.T) {
		s := NuevaSala()
		for i := range 25 {
			s.Difundir(Mensaje{"Ana", fmt.Sprint(i)})
		}
		v := recibe(entra(t, s, "Beto"))
		if len(v) != 20 || v[0] != "5" || v[19] != "24" {
			t.Errorf("dio %v", v)
		}
	})
	t.Run("quien no lee no frena a los demás", func(t *testing.T) {
		s := NuevaSala()
		lento, bien := entra(t, s, "Lento"), entra(t, s, "Ana")
		hecho := make(chan int)
		go func() {
			n := 0
			for i := range 40 {
				s.Difundir(Mensaje{"x", fmt.Sprint(i)})
				n += len(recibe(bien))
			}
			hecho <- n
		}()
		select {
		case n := <-hecho:
			igual(t, n, 40)
		case <-time.After(3 * time.Second):
			t.Fatal("la sala se quedó esperando a quien no lee")
		}
		v := recibe(lento)
		if len(v) != 33 || v[32] != "CERRADA" {
			t.Errorf("quien no lee debía quedar fuera tras 32 mensajes, y recibió %d", len(v))
		}
		s.Salir(lento)
	})
	t.Run("entrar, salir y hablar a la vez no rompe nada", func(t *testing.T) {
		s := NuevaSala()
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() {
				for range 50 {
					if c, err := s.Entrar(fmt.Sprint(i)); err == nil {
						s.Difundir(Mensaje{c.Nombre, "hola"})
						s.Salir(c)
					}
				}
			})
		}
		wg.Wait()
		if len(s.clientes) != 0 || len(s.ultimos) != 20 {
			t.Errorf("quedan %d dentro y %d mensajes", len(s.clientes), len(s.ultimos))
		}
	})
}

func TestPaso4(t *testing.T) {
	ctx, cancelar := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancelar()
	s := NuevaSala()
	web := httptest.NewServer(Atender(s))
	defer web.Close()
	conecta := func(t *testing.T, nombre string) *websocket.Conn {
		t.Helper()
		con, _, err := websocket.Dial(ctx, web.URL+"/chat?nombre="+nombre, nil)
		sin(t, err)
		t.Cleanup(func() { con.CloseNow() })
		return con
	}
	lee := func(t *testing.T, con *websocket.Conn) (m Mensaje) {
		t.Helper()
		plazo, cancelar := context.WithTimeout(ctx, 3*time.Second)
		defer cancelar()
		sin(t, wsjson.Read(plazo, con, &m))
		return m
	}
	t.Run("lo que escribe una persona les llega a las dos", func(t *testing.T) {
		a, b := conecta(t, "Ana"), conecta(t, "Beto")
		sin(t, wsjson.Write(ctx, a, Mensaje{Texto: " hola "}))
		igual(t, lee(t, a), Mensaje{"Ana", "hola"})
		igual(t, lee(t, b), Mensaje{"Ana", "hola"})
	})
	t.Run("nadie puede hacerse pasar por otra persona", func(t *testing.T) {
		c := conecta(t, "Caro")
		lee(t, c) // el «hola» de antes
		sin(t, wsjson.Write(ctx, c, Mensaje{Texto: "   "}))
		sin(t, wsjson.Write(ctx, c, Mensaje{De: "Ana", Texto: "soy yo"}))
		igual(t, lee(t, c), Mensaje{"Caro", "soy yo"})
	})
	t.Run("un nombre repetido recibe un 409", func(t *testing.T) {
		conecta(t, "Dani")
		_, r, err := websocket.Dial(ctx, web.URL+"/chat?nombre=Dani", nil)
		if err == nil || r == nil || r.StatusCode != http.StatusConflict {
			t.Errorf("dio %v", err)
		}
	})
	t.Run("al desconectarse, deja la sala", func(t *testing.T) {
		con := conecta(t, "Eva")
		con.CloseNow()
		for fin := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			s.mu.Lock()
			dentro := false
			for c := range s.clientes {
				dentro = dentro || c.Nombre == "Eva"
			}
			s.mu.Unlock()
			if !dentro {
				return
			}
			if time.Now().After(fin) {
				t.Fatal("Eva se fue hace 3 segundos y sigue en la sala")
			}
		}
	})
}
