package main

import (
	"context"
	"fmt"
	"reflect"
	"runtime"
	"runtime/pprof"
	"strings"
	"sync"
	"sync/atomic"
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

func TestPaso1(t *testing.T) {
	tras := func(d time.Duration, s string) Fuente {
		return func(context.Context) string { time.Sleep(d); return s }
	}
	t.Run("da la primera respuesta", func(t *testing.T) {
		r, err := MasRapida(t.Context(), []Fuente{tras(200*time.Millisecond, "lenta"), tras(0, "rápida")})
		if r != "rápida" || err != nil {
			t.Errorf("dio %q, %v", r, err)
		}
	})
	t.Run("no deja ninguna goroutine atascada", func(t *testing.T) {
		for range 10 {
			MasRapida(t.Context(), []Fuente{tras(0, "a"), tras(5*time.Millisecond, "b"), tras(10*time.Millisecond, "c")})
		}
		time.Sleep(400 * time.Millisecond) // de sobra para que acaben todas
		var b strings.Builder
		perfil := pprof.Lookup("goroutineleak")
		perfil.WriteTo(&b, 1)
		if n := perfil.Count(); n > 0 {
			t.Errorf("quedan %d para siempre. Esto dice el perfil goroutineleak:\n%s", n, b.String())
		}
	})
	t.Run("avisa a las que ya no hacen falta", func(t *testing.T) {
		avisada := make(chan bool, 1)
		MasRapida(t.Context(), []Fuente{tras(0, "a"), func(ctx context.Context) string {
			<-ctx.Done()
			avisada <- true
			return ""
		}})
		select {
		case <-avisada:
		case <-time.After(2 * time.Second):
			t.Error("la segunda sigue trabajando 2 segundos después de tener la respuesta")
		}
	})
	t.Run("si se cancela, da el error", func(t *testing.T) {
		ctx, cancelar := context.WithTimeout(t.Context(), 20*time.Millisecond)
		defer cancelar()
		if _, err := MasRapida(ctx, []Fuente{tras(time.Second, "tarde")}); err != context.DeadlineExceeded {
			t.Errorf("dio %v", err)
		}
	})
}

func memoria() int {
	var m runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&m)
	return int(m.HeapAlloc)
}

func TestPaso2(t *testing.T) {
	t.Run("da los 64 primeros bytes", func(t *testing.T) {
		datos := []byte(strings.Repeat("ab", 50))
		igual(t, string(Portada(datos)), strings.Repeat("ab", 32))
		igual(t, string(Portada([]byte("corto"))), "corto")
	})
	t.Run("40 portadas no ocupan 40 megas", func(t *testing.T) {
		antes := memoria()
		var portadas [][]byte
		for range 40 {
			portadas = append(portadas, Portada(make([]byte, 1<<20)))
		}
		if mb := (memoria() - antes) >> 20; mb > 4 {
			t.Errorf("guardas 40 portadas de 64 bytes y ocupan %d MB", mb)
		}
		runtime.KeepAlive(portadas)
	})
}

func TestPaso3(t *testing.T) {
	t.Run("cuenta las de los últimos 5 segundos", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			v := NuevasVisitas()
			var dio []int
			for range 7 {
				dio = append(dio, v.Apuntar("a"))
				time.Sleep(time.Second)
			}
			igual(t, dio, []int{1, 2, 3, 4, 5, 5, 5})
			igual(t, v.Apuntar("b"), 1)
		})
	})
	t.Run("olvida a quien ya no viene", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			v := NuevasVisitas()
			for i := range 20000 {
				v.Apuntar(fmt.Sprint("ip", i))
			}
			for range 15 { // sigue viniendo una sola dirección
				time.Sleep(time.Second)
				v.Apuntar("fiel")
			}
			if n := len(v.porIP); n > 10 {
				t.Errorf("15 segundos después, recuerda %d direcciones y solo una sigue viniendo", n)
			}
		})
	})
	t.Run("no olvida a quien acaba de venir", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			v := NuevasVisitas()
			v.Apuntar("vieja")
			time.Sleep(4 * time.Second)
			v.Apuntar("a")
			time.Sleep(3 * time.Second)
			v.Apuntar("b")
			igual(t, v.Apuntar("a"), 2)
		})
	})
}

func TestPaso4(t *testing.T) {
	t.Run("el informe dice lo mismo que antes", func(t *testing.T) {
		igual(t, Informe([]Venta{{"ABC-1234", 5}, {"mal", 100}, {"XYZ-0001", 7}, {"ABC-12345", 9}}), "ABC-1234 5\nXYZ-0001 7\nTotal 12\n")
		igual(t, Informe(nil), "Total 0\n")
	})
	ventas := make([]Venta, 2000)
	for i := range ventas {
		ventas[i] = Venta{fmt.Sprintf("ABC-%04d", i), i}
	}
	t.Run("no prepara lo mismo en cada venta", func(t *testing.T) {
		if n := testing.AllocsPerRun(3, func() { Informe(ventas) }) / 2000; n > 5 {
			t.Errorf("hace %.0f reservas de memoria por venta; esperaba 5 como mucho", n)
		}
	})
	t.Run("no copia el texto entero en cada vuelta", func(t *testing.T) {
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		texto := Informe(ventas)
		runtime.ReadMemStats(&b)
		if usa := (b.TotalAlloc - a.TotalAlloc) >> 10; usa > 1024 {
			t.Errorf("para escribir %d KB ha pedido %d KB", len(texto)>>10, usa)
		}
	})
}

func TestPaso5(t *testing.T) {
	t.Run("recuerda lo que ya preguntó", func(t *testing.T) {
		var veces atomic.Int32
		p := NuevosPrecios(func(s string) int { veces.Add(1); return len(s) })
		igual(t, []int{p.Dar("pan"), p.Dar("pan"), p.Dar("queso")}, []int{3, 3, 5})
		igual(t, veces.Load(), int32(2))
	})
	t.Run("20 productos lentos no hacen cola", func(t *testing.T) {
		p := NuevosPrecios(func(s string) int { time.Sleep(100 * time.Millisecond); return 1 })
		inicio := time.Now()
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() { p.Dar(fmt.Sprint(i)) })
		}
		wg.Wait()
		if d := time.Since(inicio); d > time.Second {
			t.Errorf("tardaron %v; de uno en uno son 2 s, y a la vez, 0,1 s", d.Round(10*time.Millisecond))
		}
		igual(t, len(p.sabe), 20)
	})
}
