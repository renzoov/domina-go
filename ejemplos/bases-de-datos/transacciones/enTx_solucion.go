package main

import (
	"errors"
	"fmt"
)

type Tx interface {
	Commit() error
	Rollback() error
}

func enTx(empezar func() (Tx, error), f func(Tx) error) error {
	tx, err := empezar()
	if err != nil {
		return err
	}
	if err := f(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

type falsa struct{}

func (falsa) Commit() error   { fmt.Println("confirmo"); return nil }
func (falsa) Rollback() error { fmt.Println("deshago"); return nil }

func main() {
	empezar := func() (Tx, error) { return falsa{}, nil }
	fmt.Println(enTx(empezar, func(Tx) error { return nil }))
	fmt.Println(enTx(empezar, func(Tx) error { return errors.New("sin saldo") }))
}
