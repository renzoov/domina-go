package main

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ErrVacio = errors.New("carrito vacío")

func Total(precios []int) (int, error) {
	if len(precios) == 0 {
		return 0, ErrVacio
	}
	t := 0
	for _, p := range precios {
		t += p
	}
	return t, nil
}

func TestTotal(t *testing.T) {
	got, err := Total([]int{30, 12})
	require.NoError(t, err) // sin esto, lo demás no tiene sentido
	assert.Equal(t, 42, got)

	_, err = Total(nil)
	assert.ErrorIs(t, err, ErrVacio)
}
