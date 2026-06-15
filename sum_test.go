package main

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
)

func TestSum(t *testing.T) {
	t.Run("2 and 3 should return 5", func(t *testing.T) {
		result := Sum(2, 3)
		assert.Equal(t, 5, result)
	})
	t.Run("5 and 10 should return 15", func(t *testing.T) {
		result := Sum(5, 10)
		assert.Equal(t, 17, result) // failed test because incorrect result
	})
}
