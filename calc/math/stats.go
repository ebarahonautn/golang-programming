// It includes an Avg function to calculate the average of a slice of float64 values.
package math

func Avg(vals []float64) float64 {
	total := 0.0
	for _, val := range vals {
		total += val
	}
	return total / float64(len(vals))
}
