package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	pb "pedidos/existencias/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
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
	nuevo := func() *Almacen { return NuevoAlmacen(map[string]int{"teclado": 10}) }
	t.Run("aparta y dice cuántas quedan", func(t *testing.T) {
		a := nuevo()
		n, err := a.Reservar("p1", "teclado", 4)
		sin(t, err)
		igual(t, n, 6)
		n, err = a.Reservar("p2", "teclado", 6)
		sin(t, err)
		igual(t, n, 0)
	})
	t.Run("repetir un pedido no aparta dos veces", func(t *testing.T) {
		a := nuevo()
		a.Reservar("p1", "teclado", 4)
		a.Reservar("p2", "teclado", 1)
		n, err := a.Reservar("p1", "teclado", 4)
		sin(t, err)
		igual(t, n, 6) // lo mismo que la primera vez
		igual(t, a.quedan["teclado"], 5)
	})
	t.Run("si no hay bastantes, no toca nada", func(t *testing.T) {
		a := nuevo()
		_, uno := a.Reservar("p1", "teclado", 11)
		_, dos := a.Reservar("p2", "nube", 1)
		if !errors.Is(uno, ErrNoHay) || !errors.Is(dos, ErrNoExiste) {
			t.Errorf("dio %v y %v", uno, dos)
		}
		igual(t, a.quedan, map[string]int{"teclado": 10})
		if _, err := a.Reservar("p1", "teclado", 1); err != nil {
			t.Errorf("un pedido que falló se puede volver a intentar, y dio %v", err)
		}
	})
	t.Run("30 a la vez: solo entran 10", func(t *testing.T) {
		a := nuevo()
		var bien atomic.Int32
		var wg sync.WaitGroup
		for i := range 30 {
			wg.Go(func() {
				if _, err := a.Reservar(fmt.Sprint(i), "teclado", 1); err == nil {
					bien.Add(1)
				}
			})
		}
		wg.Wait()
		igual(t, []int{int(bien.Load()), a.quedan["teclado"]}, []int{10, 0})
	})
	t.Run("avisa a quien vigila ese producto", func(t *testing.T) {
		a := nuevo()
		cambios, dejar := a.Atender("teclado")
		defer dejar()
		otro, dejarOtro := a.Atender("raton")
		defer dejarOtro()
		a.Reservar("p1", "teclado", 1)
		igual(t, []int{len(cambios), len(otro)}, []int{1, 0})
	})
}

// conecta arranca el servidor en memoria, sin puertos, y da un cliente.
func conecta(t *testing.T, a *Almacen) pb.ExistenciasClient {
	t.Helper()
	l := bufconn.Listen(1 << 16)
	s := grpc.NewServer()
	pb.RegisterExistenciasServer(s, &Servidor{almacen: a})
	go s.Serve(l)
	t.Cleanup(s.Stop)
	return cliente(t, l)
}

func cliente(t *testing.T, l *bufconn.Listener) pb.ExistenciasClient {
	t.Helper()
	con, err := grpc.NewClient("passthrough:///memoria", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return l.DialContext(ctx) }))
	sin(t, err)
	t.Cleanup(func() { con.Close() })
	return pb.NewExistenciasClient(con)
}

func TestPaso2(t *testing.T) {
	c := conecta(t, NuevoAlmacen(map[string]int{"teclado": 10}))
	ctx, cancelar := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancelar()
	t.Run("reserva a través de la red", func(t *testing.T) {
		r, err := c.Reservar(ctx, &pb.ReservarRequest{Pedido: "p1", Producto: "teclado", Cantidad: 3})
		sin(t, err)
		igual(t, r.GetQuedan(), int32(7))
	})
	falla := func(t *testing.T, r *pb.ReservarRequest, espera codes.Code) {
		t.Helper()
		if _, err := c.Reservar(ctx, r); status.Code(err) != espera {
			t.Errorf("con %v dio %v; esperaba %v", r, status.Code(err), espera)
		}
	}
	t.Run("si falta algo, InvalidArgument", func(t *testing.T) {
		falla(t, &pb.ReservarRequest{Producto: "teclado", Cantidad: 1}, codes.InvalidArgument)
		falla(t, &pb.ReservarRequest{Pedido: "p2", Cantidad: 1}, codes.InvalidArgument)
		falla(t, &pb.ReservarRequest{Pedido: "p2", Producto: "teclado"}, codes.InvalidArgument)
		falla(t, &pb.ReservarRequest{Pedido: "p2", Producto: "teclado", Cantidad: -5}, codes.InvalidArgument)
	})
	t.Run("NotFound si no existe, FailedPrecondition si no quedan", func(t *testing.T) {
		falla(t, &pb.ReservarRequest{Pedido: "p2", Producto: "nube", Cantidad: 1}, codes.NotFound)
		falla(t, &pb.ReservarRequest{Pedido: "p2", Producto: "teclado", Cantidad: 99}, codes.FailedPrecondition)
	})
}

func TestPaso3(t *testing.T) {
	a := NuevoAlmacen(map[string]int{"teclado": 10, "raton": 5})
	c := conecta(t, a)
	ctx, cancelar := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancelar()
	recibe := func(t *testing.T, f pb.Existencias_VigilarClient) int {
		t.Helper()
		r, err := f.Recv()
		sin(t, err)
		return int(r.GetQuedan())
	}
	t.Run("envía cuántas quedan, y cada cambio", func(t *testing.T) {
		f, err := c.Vigilar(ctx, &pb.VigilarRequest{Producto: "teclado"})
		sin(t, err)
		dio := []int{recibe(t, f)}
		a.Reservar("p1", "teclado", 1)
		dio = append(dio, recibe(t, f))
		a.Reservar("p2", "raton", 1) // de este no debe avisar
		a.Reservar("p3", "teclado", 2)
		dio = append(dio, recibe(t, f))
		igual(t, dio, []int{10, 9, 7})
	})
	t.Run("si no existe, NotFound", func(t *testing.T) {
		f, err := c.Vigilar(ctx, &pb.VigilarRequest{Producto: "nube"})
		sin(t, err)
		if _, err := f.Recv(); status.Code(err) != codes.NotFound {
			t.Errorf("dio %v", err)
		}
	})
	t.Run("cuando el cliente se va, deja de vigilar", func(t *testing.T) {
		suyo, irse := context.WithCancel(ctx)
		f, err := c.Vigilar(suyo, &pb.VigilarRequest{Producto: "raton"})
		sin(t, err)
		recibe(t, f)
		irse()
		for fin := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			a.mu.Lock()
			quedan := 0
			for _, producto := range a.atentos {
				if producto == "raton" {
					quedan++
				}
			}
			a.mu.Unlock()
			if quedan == 0 {
				return
			}
			if time.Now().After(fin) {
				t.Fatal("el cliente se fue hace 3 segundos y el servidor sigue vigilando para él")
			}
		}
	})
}

// falso hace de servicio de existencias: cada llamada responde lo siguiente de la lista.
type falso struct {
	pb.ExistenciasClient
	responde []func(ctx context.Context) error
	pedidos  []string
}

func (f *falso) Reservar(ctx context.Context, r *pb.ReservarRequest, _ ...grpc.CallOption) (*pb.ReservarResponse, error) {
	i := len(f.pedidos)
	f.pedidos = append(f.pedidos, fmt.Sprintf("%s %s %d", r.GetPedido(), r.GetProducto(), r.GetCantidad()))
	if err := f.responde[min(i, len(f.responde)-1)](ctx); err != nil {
		return nil, err
	}
	return &pb.ReservarResponse{}, nil
}

func bien(context.Context) error { return nil }

func da(c codes.Code) func(context.Context) error {
	return func(context.Context) error { return status.Error(c, "prueba") }
}

func cuelga(ctx context.Context) error {
	<-ctx.Done()
	return status.FromContextError(ctx.Err()).Err()
}

func TestPaso4(t *testing.T) {
	compra := func(ctx context.Context, responde ...func(context.Context) error) (veces int, tarda time.Duration, err error) {
		f, inicio := &falso{responde: responde}, time.Now()
		err = (&Pedidos{f}).Comprar(ctx, "p1", "teclado", 2)
		for _, p := range f.pedidos {
			if p != "p1 teclado 2" {
				t.Errorf("mandó %q; en todos los intentos debe ir lo mismo", p)
			}
		}
		return len(f.pedidos), time.Since(inicio), err
	}
	t.Run("si va bien, llama una vez", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			if n, d, err := compra(t.Context(), bien); n != 1 || d != 0 || err != nil {
				t.Errorf("llamó %d veces, tardó %v y dio %v", n, d, err)
			}
		})
	})
	t.Run("si el servicio se cuelga, no espera más de medio segundo", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancelar := context.WithTimeout(t.Context(), time.Minute)
			defer cancelar()
			if n, d, err := compra(ctx, cuelga, bien); n != 2 || d != 600*time.Millisecond || err != nil {
				t.Errorf("llamó %d veces, tardó %v y dio %v; esperaba 2 veces y 600 ms", n, d, err)
			}
		})
	})
	t.Run("se rinde al tercer intento", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			if n, d, err := compra(t.Context(), da(codes.Unavailable)); n != 3 || d != 200*time.Millisecond || status.Code(err) != codes.Unavailable {
				t.Errorf("llamó %d veces, tardó %v y dio %v", n, d, err)
			}
		})
	})
	t.Run("no repite lo que no tiene arreglo", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			for _, c := range []codes.Code{codes.NotFound, codes.FailedPrecondition, codes.InvalidArgument} {
				if n, _, err := compra(t.Context(), da(c)); n != 1 || status.Code(err) != c {
					t.Errorf("con %v llamó %d veces y dio %v", c, n, err)
				}
			}
		})
	})
	t.Run("respeta el tiempo de quien llama", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancelar := context.WithTimeout(t.Context(), 550*time.Millisecond)
			defer cancelar()
			if n, d, err := compra(ctx, cuelga); n != 1 || d != 550*time.Millisecond || err == nil {
				t.Errorf("llamó %d veces, tardó %v y dio %v", n, d, err)
			}
		})
	})
}

// lento tarda en reservar; vigilar no termina hasta que se va el cliente.
type lento struct {
	pb.UnimplementedExistenciasServer
	dentro chan struct{}
}

func (l lento) Reservar(context.Context, *pb.ReservarRequest) (*pb.ReservarResponse, error) {
	l.dentro <- struct{}{}
	time.Sleep(300 * time.Millisecond)
	return &pb.ReservarResponse{Quedan: 1}, nil
}

func (l lento) Vigilar(_ *pb.VigilarRequest, f pb.Existencias_VigilarServer) error {
	l.dentro <- struct{}{}
	<-f.Context().Done()
	return nil
}

func TestPaso5(t *testing.T) {
	arranca := func(t *testing.T, espera time.Duration) (c pb.ExistenciasClient, dentro chan struct{}, cancelar func(), fin chan error) {
		l := bufconn.Listen(1 << 16)
		dentro, fin = make(chan struct{}, 5), make(chan error, 1)
		s := grpc.NewServer()
		pb.RegisterExistenciasServer(s, lento{dentro: dentro})
		t.Cleanup(s.Stop)
		ctx, cancelar := context.WithCancel(t.Context())
		t.Cleanup(cancelar)
		go func() { fin <- Servir(ctx, l, s, espera) }()
		return cliente(t, l), dentro, cancelar, fin
	}
	entra := func(t *testing.T, dentro chan struct{}) {
		t.Helper()
		select {
		case <-dentro:
		case <-time.After(3 * time.Second):
			t.Fatal("el servidor no atendió la llamada")
		}
	}
	acaba := func(t *testing.T, fin chan error) {
		t.Helper()
		select {
		case err := <-fin:
			sin(t, err)
		case <-time.After(3 * time.Second):
			t.Fatal("no se cerró en 3 segundos")
		}
	}
	t.Run("deja acabar la llamada en curso", func(t *testing.T) {
		c, dentro, cancelar, fin := arranca(t, 5*time.Second)
		hecho := make(chan error, 1)
		go func() { _, err := c.Reservar(t.Context(), &pb.ReservarRequest{}); hecho <- err }()
		entra(t, dentro)
		cancelar()
		acaba(t, fin)
		sin(t, <-hecho)
	})
	t.Run("corta los flujos que no acaban", func(t *testing.T) {
		c, dentro, cancelar, fin := arranca(t, 100*time.Millisecond)
		f, err := c.Vigilar(t.Context(), &pb.VigilarRequest{})
		sin(t, err)
		entra(t, dentro)
		cancelar()
		acaba(t, fin)
		if _, err := f.Recv(); err == nil {
			t.Error("el flujo sigue abierto")
		}
	})
}
