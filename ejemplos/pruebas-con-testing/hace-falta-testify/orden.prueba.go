package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Doble(n int) (int, error) { return n * 2, nil }

func TestDoble(t *testing.T) {
	got, err := Doble(4)
	require.NoError(t, err)
	assert.Equal(t, got, 8)
	assert.Positive(t, got)
}
