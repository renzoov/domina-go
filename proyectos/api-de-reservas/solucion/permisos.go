package main

import (
	"context"
	"crypto/sha256"
	"net/http"
	"strings"
)

type Usuario struct {
	Nombre string
	Admin  bool
}

// Claves relaciona la huella de cada clave con su usuario. La clave en sí no se guarda.
type Claves map[[32]byte]Usuario

func Huella(clave string) [32]byte { return sha256.Sum256([]byte(clave)) }

type llave struct{}

// Quien da el usuario de una petición que ya pasó por ConUsuario.
func Quien(ctx context.Context) Usuario {
	u, _ := ctx.Value(llave{}).(Usuario)
	return u
}

// ConUsuario lee «Authorization: Bearer CLAVE» y apunta el usuario en el contexto.
// Sin una clave buena responde 401 y no llama al siguiente.
func ConUsuario(claves Claves, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clave, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		u, existe := claves[Huella(clave)]
		if !ok || !existe {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "falta una clave válida", http.StatusUnauthorized)
			return
		}
		siguiente.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), llave{}, u)))
	})
}

// PuedeCancelar dice si el usuario puede borrar la reserva: la suya, o cualquiera si es admin.
func (u Usuario) PuedeCancelar(r Reserva) bool {
	return u.Admin || u.Nombre == r.Dueño
}
