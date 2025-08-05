// This package provides basic mathematical operations.
// It includes addition, subtraction, multiplication, division, and a constant for Pi.
package math

const Pi = 3.14159

func Add(a, b int) int {
	return a + b
}

func Subtract(a, b int) int {
	return a - b
}

func Multiply(a, b int) int {
	return a * b
}

func Divide(a, b int) float64 {
	if b == 0 {
		return 0 // Handle division by zero
	}
	return float64(a) / float64(b)
}
