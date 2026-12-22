package main

import (
	"context"
	"database/sql"
	"fmt"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"

	"ejemplos/tienda" // el cliente generado
	"ejemplos/tienda/libro"
)

func main() {
	db, _ := sql.Open("sqlite", "file:x?mode=memory&_pragma=foreign_keys(1)")
	db.SetMaxOpenConns(1)
	c := tienda.NewClient(tienda.Driver(entsql.OpenDB(dialect.SQLite, db)))
	defer c.Close()
	ctx := context.Background()
	if err := c.Schema.Create(ctx); err != nil {
		fmt.Println(err)
		return
	}

	julio := c.Autor.Create().SetNombre("Julio").SaveX(ctx)
	c.Libro.Create().SetTitulo("Rayuela").SetPrecio(280).SetAutor(julio).SaveX(ctx)
	c.Libro.Create().SetTitulo("Bestiario").SetPrecio(900).SetAutor(julio).SaveX(ctx)

	baratos, err := c.Libro.Query().
		Where(libro.PrecioLTE(300)).
		Order(libro.ByPrecio()).
		WithAutor(). // como Preload
		All(ctx)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, l := range baratos {
		fmt.Println(l.Titulo, l.Precio, l.Edges.Autor.Nombre)
	}
	_, err = c.Libro.Create().SetTitulo("Gratis").SetPrecio(-1).Save(ctx)
	fmt.Println(err != nil)
}
