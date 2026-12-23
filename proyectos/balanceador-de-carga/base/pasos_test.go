package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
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

func grupo(t *testing.T, direcciones ...string) *Grupo {
	t.Helper()
	g, err := NuevoGrupo(direcciones...)
	sin(t, err)
	return g
}

func TestPaso1(t *testing.T) {
	quienes := func(g *Grupo, n int) (s string) {
		for range n {
			if e := g.Elegir(); e != nil {
				s += e.URL.Host
			} else {
				s += "-"
			}
		}
		return s
	}
	t.Run("va por turnos y vuelve a empezar", func(t *testing.T) {
		igual(t, quienes(grupo(t, "http://a", "http://b", "http://c"), 7), "abcabca")
	})
	t.Run("se salta a los caídos", func(t *testing.T) {
		g := grupo(t, "http://a", "http://b", "http://c")
		g.servidores[1].Vivo.Store(false)
		if s := quienes(g, 6); strings.ContainsAny(s, "b-") || !strings.Contains(s, "a") || !strings.Contains(s, "c") {
			t.Errorf("eligió %s", s)
		}
	})
	t.Run("si no queda nadie, da nil", func(t *testing.T) {
		g := grupo(t, "http://a")
		g.servidores[0].Vivo.Store(false)
		igual(t, quienes(g, 2), "--")
		igual(t, quienes(&Grupo{}, 1), "-")
	})
	t.Run("300 a la vez se reparten a partes iguales", func(t *testing.T) {
		g := grupo(t, "http://a", "http://b", "http://c")
		var m sync.Mutex
		cuenta := map[string]int{}
		var wg sync.WaitGroup
		for range 300 {
			wg.Go(func() {
				if s := g.Elegir(); s != nil {
					m.Lock()
					cuenta[s.URL.Host]++
					m.Unlock()
				}
			})
		}
		wg.Wait()
		igual(t, cuenta, map[string]int{"a": 100, "b": 100, "c": 100})
	})
}

// red es una red de mentira: los servidores de la lista no responden.
type red struct {
	rotos string
	visto []string
}

func (f *red) RoundTrip(r *http.Request) (*http.Response, error) {
	f.visto = append(f.visto, r.Method+" "+r.URL.String())
	if strings.Contains(f.rotos, r.URL.Host) {
		return nil, errors.New("conexión rechazada")
	}
	return &http.Response{StatusCode: 200, Body: http.NoBody, Request: r}, nil
}

func TestPaso2(t *testing.T) {
	manda := func(g *Grupo, f *red, metodo, cuerpo string) error {
		var b io.Reader
		if cuerpo != "" {
			b = strings.NewReader(cuerpo)
		}
		r, err := http.NewRequestWithContext(t.Context(), metodo, "http://fuera/precios?a=1", b)
		if err != nil {
			return err
		}
		if _, err = (&Repartidor{g, f}).RoundTrip(r); r.URL.Host != "fuera" {
			t.Error("cambiaste la petición original: trabaja con una copia")
		}
		return err
	}
	t.Run("envía al servidor elegido con la misma ruta", func(t *testing.T) {
		f := &red{}
		sin(t, manda(grupo(t, "http://a"), f, "GET", ""))
		igual(t, f.visto, []string{"GET http://a/precios?a=1"})
	})
	t.Run("si uno no responde, prueba con el siguiente", func(t *testing.T) {
		g, f := grupo(t, "http://a", "http://b"), &red{rotos: "a"}
		sin(t, manda(g, f, "GET", ""))
		igual(t, f.visto, []string{"GET http://a/precios?a=1", "GET http://b/precios?a=1"})
		igual(t, []bool{g.servidores[0].Vivo.Load(), g.servidores[1].Vivo.Load()}, []bool{false, true})
	})
	t.Run("no repite un POST", func(t *testing.T) {
		g, f := grupo(t, "http://a", "http://b"), &red{rotos: "a"}
		if err := manda(g, f, "POST", "pago"); err == nil || len(f.visto) != 1 {
			t.Errorf("hizo %d viajes y dio %v: podría cobrar dos veces", len(f.visto), err)
		}
	})
	t.Run("si caen todos, da ErrNadie", func(t *testing.T) {
		if err := manda(grupo(t, "http://a", "http://b"), &red{rotos: "ab"}, "GET", ""); !errors.Is(err, ErrNadie) {
			t.Errorf("dio %v", err)
		}
	})
	t.Run("si se va el cliente, el servidor no tiene la culpa", func(t *testing.T) {
		g := grupo(t, "http://a")
		ctx, cancelar := context.WithCancel(t.Context())
		cancelar()
		r, _ := http.NewRequestWithContext(ctx, "GET", "http://fuera/", nil)
		if _, err := (&Repartidor{g, &red{rotos: "a"}}).RoundTrip(r); err == nil || !g.servidores[0].Vivo.Load() {
			t.Errorf("dio %v y vivo = %v", err, g.servidores[0].Vivo.Load())
		}
	})
}

func pide(t *testing.T, dir string) (int, string) {
	t.Helper()
	r, err := http.Get(dir)
	sin(t, err)
	defer r.Body.Close()
	b, err := io.ReadAll(r.Body)
	sin(t, err)
	return r.StatusCode, string(b)
}

func TestPaso3(t *testing.T) {
	hace := func(nombre string) *httptest.Server {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/quien" {
				io.WriteString(w, r.Header.Get("X-Forwarded-For"))
				return
			}
			if r.URL.Path == "/error" {
				w.WriteHeader(500)
			}
			io.WriteString(w, nombre)
		}))
		t.Cleanup(s.Close)
		return s
	}
	a, b := hace("a"), hace("b")
	g := grupo(t, a.URL, b.URL)
	fuera := httptest.NewServer(Balanceador(g))
	defer fuera.Close()
	t.Run("reparte peticiones de verdad", func(t *testing.T) {
		todo := ""
		for range 4 {
			_, s := pide(t, fuera.URL+"/")
			todo += s
		}
		igual(t, todo, "abab")
	})
	t.Run("cuenta al servidor quién pregunta", func(t *testing.T) {
		_, s := pide(t, fuera.URL+"/quien")
		igual(t, s, "127.0.0.1")
	})
	t.Run("un 500 pasa tal cual: el servidor sí respondió", func(t *testing.T) {
		codigo, _ := pide(t, fuera.URL+"/error")
		igual(t, codigo, 500)
		igual(t, g.servidores[0].Vivo.Load() && g.servidores[1].Vivo.Load(), true)
	})
	t.Run("cae uno y nadie lo nota; caen los dos y da 503", func(t *testing.T) {
		a.Close()
		for range 4 {
			if codigo, s := pide(t, fuera.URL+"/"); codigo != 200 || s != "b" {
				t.Fatalf("dio %d %q", codigo, s)
			}
		}
		b.Close()
		codigo, _ := pide(t, fuera.URL+"/")
		igual(t, codigo, 503)
	})
}

func TestPaso4(t *testing.T) {
	var sano atomic.Bool
	sano.Store(true)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/salud" || !sano.Load() {
			w.WriteHeader(500)
		}
	}))
	defer s.Close()
	g := grupo(t, s.URL, "http://127.0.0.1:1")
	g.servidores[0].Vivo.Store(false)
	ctx, cancelar := context.WithCancel(t.Context())
	defer cancelar()
	fin := make(chan struct{})
	go func() { g.Vigilar(ctx, 20*time.Millisecond); close(fin) }()
	espera := func(t *testing.T, i int, vivo bool) {
		t.Helper()
		for limite := time.Now().Add(5 * time.Second); g.servidores[i].Vivo.Load() != vivo; time.Sleep(5 * time.Millisecond) {
			if time.Now().After(limite) {
				t.Fatalf("5 segundos después, el servidor %d sigue con vivo = %v", i, !vivo)
			}
		}
	}
	t.Run("descubre a uno que ha vuelto", func(t *testing.T) { espera(t, 0, true) })
	t.Run("descubre a uno que no responde", func(t *testing.T) { espera(t, 1, false) })
	t.Run("responder con un error no es estar sano", func(t *testing.T) {
		sano.Store(false)
		espera(t, 0, false)
	})
	t.Run("se para al cancelar, sin dar por muerto a nadie", func(t *testing.T) {
		sano.Store(true)
		espera(t, 0, true)
		cancelar()
		select {
		case <-fin:
		case <-time.After(3 * time.Second):
			t.Fatal("sigue vigilando 3 segundos después de cancelar")
		}
		igual(t, g.servidores[0].Vivo.Load(), true)
	})
}
