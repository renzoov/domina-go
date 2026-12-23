package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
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

func TestPaso1(t *testing.T) {
	lee := func(s string) ([]string, error) { return LeerOrden(bufio.NewReader(strings.NewReader(s))) }
	t.Run("lee una orden", func(t *testing.T) {
		o, err := lee("*2\r\n$3\r\nGET\r\n$1\r\na\r\n")
		sin(t, err)
		igual(t, o, []string{"GET", "a"})
	})
	t.Run("lee varias seguidas y acaba con io.EOF", func(t *testing.T) {
		r := bufio.NewReader(strings.NewReader("*1\r\n$4\r\nPING\r\n*1\r\n$1\r\nx\r\n"))
		for _, espera := range []string{"PING", "x"} {
			o, err := LeerOrden(r)
			sin(t, err)
			igual(t, o, []string{espera})
		}
		if _, err := LeerOrden(r); err != io.EOF {
			t.Errorf("al final dio %v", err)
		}
	})
	t.Run("el texto puede llevar saltos de línea y eñes", func(t *testing.T) {
		o, err := lee("*2\r\n$4\r\na\r\nb\r\n$2\r\nñ\r\n")
		sin(t, err)
		igual(t, o, []string{"a\r\nb", "ñ"})
	})
	t.Run("rechaza lo que no es una orden", func(t *testing.T) {
		for _, s := range []string{"GET / HTTP/1.1\r\n", "\r\n", "*x\r\n", "*-1\r\n", "*1\n$1\na\n", "*1\r\n$1\r\nabc\r\n", "*9999999\r\n", "*1\r\n$999999999999\r\n"} {
			if _, err := lee(s); !errors.Is(err, ErrProtocolo) {
				t.Errorf("con %q dio %v", s, err)
			}
		}
	})
	t.Run("si se corta a la mitad, no es un final normal", func(t *testing.T) {
		for _, s := range []string{"*2", "*2\r\n", "*2\r\n$3\r\nGE", "*2\r\n$3\r\nGET\r\n"} {
			if _, err := lee(s); err == nil || err == io.EOF {
				t.Errorf("con %q dio %v", s, err)
			}
		}
	})
}

func TestPaso2(t *testing.T) {
	lee := func(t *testing.T, a *Almacen, clave, espera string, esta bool) {
		t.Helper()
		if v, ok := a.Leer(clave); v != espera || ok != esta {
			t.Errorf("Leer(%q) dio %q, %v; esperaba %q, %v", clave, v, ok, espera, esta)
		}
	}
	t.Run("guarda, lee y cambia", func(t *testing.T) {
		a := NuevoAlmacen()
		lee(t, a, "a", "", false)
		a.Poner("a", "1", 0)
		a.Poner("a", "2", 0)
		lee(t, a, "a", "2", true)
	})
	t.Run("borra y dice si estaba", func(t *testing.T) {
		a := NuevoAlmacen()
		a.Poner("a", "1", 0)
		igual(t, []bool{a.Borrar("a"), a.Borrar("a")}, []bool{true, false})
		lee(t, a, "a", "", false)
	})
	t.Run("caduca a su hora, ni antes ni después", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			a := NuevoAlmacen()
			a.Poner("a", "1", 10*time.Second)
			a.Poner("b", "1", 10*time.Second)
			a.Poner("siempre", "1", 0)
			time.Sleep(9 * time.Second)
			lee(t, a, "a", "1", true)
			time.Sleep(time.Second)
			lee(t, a, "a", "", false)
			igual(t, a.Borrar("b"), false)
			time.Sleep(1000 * time.Hour)
			lee(t, a, "siempre", "1", true)
			igual(t, len(a.datos), 1)
		})
	})
	t.Run("aguanta muchas conexiones a la vez", func(t *testing.T) {
		a := NuevoAlmacen()
		var wg sync.WaitGroup
		for i := range 50 {
			wg.Go(func() {
				for j := range 100 {
					k := fmt.Sprint(i, "-", j)
					a.Poner(k, k, 0)
					if v, _ := a.Leer(k); v != k {
						t.Errorf("guardó %q y leyó %q", k, v)
					}
				}
			})
		}
		wg.Wait()
	})
}

func TestPaso3(t *testing.T) {
	t.Run("suma, y empieza en 0", func(t *testing.T) {
		a := NuevoAlmacen()
		a.datos["a"] = valor{texto: "41"}
		uno, err1 := a.Sumar("a")
		dos, err2 := a.Sumar("nueva")
		igual(t, []any{uno, err1, dos, err2, a.datos["a"].texto}, []any{int64(42), nil, int64(1), nil, "42"})
	})
	t.Run("mil a la vez suman mil", func(t *testing.T) {
		a := NuevoAlmacen()
		var wg sync.WaitGroup
		for range 1000 {
			wg.Go(func() { a.Sumar("visitas") })
		}
		wg.Wait()
		igual(t, a.datos["visitas"].texto, "1000")
	})
	t.Run("si no es un número, lo deja como estaba", func(t *testing.T) {
		a := NuevoAlmacen()
		for _, texto := range []string{"hola", "", "1.5", "9223372036854775807"} {
			a.datos["a"] = valor{texto: texto}
			if _, err := a.Sumar("a"); !errors.Is(err, ErrNumero) || a.datos["a"].texto != texto {
				t.Errorf("con %q dio %v y dejó %q", texto, err, a.datos["a"].texto)
			}
		}
	})
	t.Run("conserva cuándo caduca", func(t *testing.T) {
		a, hora := NuevoAlmacen(), time.Now().Add(time.Hour)
		a.datos["a"] = valor{"1", hora}
		a.Sumar("a")
		if !a.datos["a"].caduca.Equal(hora) {
			t.Error("al sumar, la clave dejó de caducar a su hora")
		}
	})
}

func TestPaso4(t *testing.T) {
	a := NuevoAlmacen()
	di := func(t *testing.T, espera string, orden ...string) {
		t.Helper()
		var b strings.Builder
		w := bufio.NewWriter(&b)
		Responder(w, a, orden)
		w.Flush()
		if b.String() != espera {
			t.Errorf("%q respondió %q; esperaba %q", orden, b.String(), espera)
		}
	}
	t.Run("PING, SET y GET", func(t *testing.T) {
		di(t, "+PONG\r\n", "ping")
		di(t, "$-1\r\n", "GET", "a")
		di(t, "+OK\r\n", "Set", "a", "año")
		di(t, "$4\r\naño\r\n", "GET", "a")
	})
	t.Run("DEL e INCR", func(t *testing.T) {
		di(t, ":1\r\n", "DEL", "a")
		di(t, ":0\r\n", "DEL", "a")
		di(t, ":1\r\n", "INCR", "n")
		di(t, ":2\r\n", "INCR", "n")
	})
	t.Run("SET con EX caduca", func(t *testing.T) {
		di(t, "+OK\r\n", "SET", "corta", "1", "ex", "60")
		if d := time.Until(a.datos["corta"].caduca); d < 50*time.Second || d > 60*time.Second {
			t.Errorf("caduca en %v; esperaba 60 s", d)
		}
	})
	t.Run("lo que no entiende da -ERR en una sola línea", func(t *testing.T) {
		a.Poner("texto", "hola", 0)
		for _, o := range [][]string{{}, {"VOLAR"}, {"GET"}, {"SET", "a"}, {"SET", "a", "1", "EX", "x"}, {"SET", "a", "1", "EX", "-5"}, {"SET", "a", "1", "ZZ", "5"}, {"INCR", "texto"}} {
			var b strings.Builder
			w := bufio.NewWriter(&b)
			Responder(w, a, o)
			w.Flush()
			if s := b.String(); !strings.HasPrefix(s, "-ERR ") || !strings.HasSuffix(s, "\r\n") || strings.Count(s, "\n") != 1 {
				t.Errorf("%q respondió %q", o, s)
			}
		}
	})
}

func TestPaso5(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	sin(t, err)
	ctx, cancelar := context.WithCancel(t.Context())
	defer cancelar()
	fin := make(chan error, 1)
	go func() { fin <- Servir(ctx, l, NuevoAlmacen()) }()
	conecta := func(t *testing.T) net.Conn {
		t.Helper()
		con, err := net.DialTimeout("tcp", l.Addr().String(), 3*time.Second)
		sin(t, err)
		t.Cleanup(func() { con.Close() })
		con.SetDeadline(time.Now().Add(5 * time.Second))
		return con
	}
	espera := func(t *testing.T, con net.Conn, manda, espera string) {
		t.Helper()
		io.WriteString(con, manda)
		b := make([]byte, len(espera))
		n, err := io.ReadFull(con, b)
		if string(b) != espera {
			t.Errorf("respondió %q (%v); esperaba %q", b[:n], err, espera)
		}
	}
	const get, set = "*2\r\n$3\r\nGET\r\n$1\r\na\r\n", "*3\r\n$3\r\nSET\r\n$1\r\na\r\n$1\r\n7\r\n"
	t.Run("dos conexiones comparten los datos", func(t *testing.T) {
		a, b := conecta(t), conecta(t) // las dos abiertas a la vez
		espera(t, b, set, "+OK\r\n")
		espera(t, a, get, "$1\r\n7\r\n")
	})
	t.Run("varias órdenes de golpe, varias respuestas", func(t *testing.T) {
		espera(t, conecta(t), set+get+get, "+OK\r\n$1\r\n7\r\n$1\r\n7\r\n")
	})
	t.Run("si le hablan mal, avisa y cuelga", func(t *testing.T) {
		con := conecta(t)
		io.WriteString(con, "GET / HTTP/1.1\r\n")
		b, err := io.ReadAll(con)
		if !strings.HasPrefix(string(b), "-ERR") {
			t.Errorf("respondió %q (%v)", b, err)
		}
	})
	t.Run("al cancelar cierra todo y termina", func(t *testing.T) {
		con := conecta(t)
		espera(t, con, get, "$1\r\n7\r\n")
		cancelar()
		select {
		case err := <-fin:
			sin(t, err)
		case <-time.After(3 * time.Second):
			t.Fatal("sigue en marcha 3 segundos después de cancelar")
		}
		if _, err := con.Read(make([]byte, 1)); err == nil {
			t.Error("la conexión sigue abierta")
		}
	})
}
