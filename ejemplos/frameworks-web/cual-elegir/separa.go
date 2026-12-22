package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
)

// La lógica: no importa net/http ni ningún framework.
func Descuento(total int, socio bool) (int, error) {
	if total < 0 {
		return 0, errors.New("total negativo")
	}
	if socio {
		return total * 90 / 100, nil
	}
	return total, nil
}

// La ruta: solo traduce.
func rutaDescuento(w http.ResponseWriter, r *http.Request) {
	total, err := strconv.Atoi(r.FormValue("total"))
	if err != nil {
		http.Error(w, "total no válido", http.StatusBadRequest)
		return
	}
	final, err := Descuento(total, r.FormValue("socio") == "si")
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	fmt.Fprint(w, final)
}

func main() {
	w := httptest.NewRecorder()
	rutaDescuento(w, httptest.NewRequest("GET", "/descuento?total=200&socio=si", nil))
	fmt.Println(w.Code, w.Body)
}
