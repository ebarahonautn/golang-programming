package calc_test

import (
	"testing"

	"example.local/testing/calc"
)

func TestSubTable(t *testing.T) {
	data := []struct {
		a, b, expected int
	}{
		{a: 5, b: 2, expected: 3},
		{a: 5, b: 5, expected: 0},
		{a: 2, b: 3, expected: -1},
	}

	for _, val := range data {
		result := calc.Sub(val.a, val.b)
		if result != val.expected {
			t.Errorf("Expected %d - %d = %d, but got %d", val.a, val.b, val.expected, result)
		}
	}
}

func TestAddTable(t *testing.T) {
	data := []struct {
		a, b, expected int
	}{
		{a: 5, b: 2, expected: 7},
		{a: 5, b: 5, expected: 10},
		{a: 2, b: 3, expected: 5},
	}

	for _, val := range data {
		result := calc.Add(val.a, val.b)
		if result != val.expected {
			t.Errorf("Expected %d + %d = %d, but got %d", val.a, val.b, val.expected, result)
		}
	}
}
