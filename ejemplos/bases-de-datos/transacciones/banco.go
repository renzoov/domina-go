package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

var ErrSaldo = errors.New("saldo insuficiente")

func transferir(ctx context.Context, db *sql.DB, de, a string, monto int) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no hace nada si ya hubo Commit

	r, err := tx.ExecContext(ctx,
		`UPDATE cuentas SET saldo = saldo - ? WHERE nombre = ? AND saldo >= ?`, monto, de, monto)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n == 0 {
		return errors.Join(ErrSaldo, err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE cuentas SET saldo = saldo + ? WHERE nombre = ?`, monto, a); err != nil {
		return err
	}
	return tx.Commit()
}

func main() {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.Exec(`CREATE TABLE cuentas (nombre TEXT, saldo INTEGER);
		INSERT INTO cuentas VALUES ('ana', 100), ('beto', 0)`)

	ctx := context.Background()
	fmt.Println(transferir(ctx, db, "ana", "beto", 70))
	fmt.Println(transferir(ctx, db, "ana", "beto", 70))
	var beto int
	db.QueryRow(`SELECT saldo FROM cuentas WHERE nombre = 'beto'`).Scan(&beto)
	fmt.Println("beto", beto)
}
