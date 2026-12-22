package main

import (
	"fmt"
	"io/fs"
	"path"
	"testing/fstest"
)

func pesoFotos(raiz fs.FS) (int64, error) {
	var total int64
	err := fs.WalkDir(raiz, ".", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || path.Ext(ruta) != ".jpg" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return nil
	})
	return total, err
}

func main() {
	fmt.Println(pesoFotos(fstest.MapFS{
		"playa.jpg":        {Data: make([]byte, 300)},
		"viaje/monte.jpg":  {Data: make([]byte, 200)},
		"viaje/gastos.txt": {Data: make([]byte, 999)},
	}))
}
