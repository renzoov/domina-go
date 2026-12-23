package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Cargar lee la lista de un archivo. Si todavía no existe, da una lista vacía.
func Cargar(ruta string) (Lista, error) {
	datos, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return Lista{}, nil
	}
	if err != nil {
		return Lista{}, err
	}
	var l Lista
	if err := json.Unmarshal(datos, &l); err != nil {
		return Lista{}, fmt.Errorf("%s está dañado: %w", ruta, err)
	}
	return l, nil
}

// Guardar escribe la lista entera, sin dejar nunca el archivo a medias.
func Guardar(ruta string, l Lista) error {
	datos, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	// Primero en otro archivo: si se va la luz, el bueno sigue entero
	nuevo := ruta + ".nuevo"
	if err := os.WriteFile(nuevo, datos, 0o600); err != nil {
		return err
	}
	return os.Rename(nuevo, ruta)
}
