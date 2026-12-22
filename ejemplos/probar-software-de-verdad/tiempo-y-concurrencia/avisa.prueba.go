package main

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestCancelar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancelar := context.WithCancel(t.Context())
		avisada := false
		context.AfterFunc(ctx, func() { avisada = true })

		synctest.Wait() // todas quietas
		if avisada {
			t.Error("avisó antes de tiempo")
		}
		cancelar()
		synctest.Wait()
		if !avisada {
			t.Error("no avisó")
		}
	})
}
