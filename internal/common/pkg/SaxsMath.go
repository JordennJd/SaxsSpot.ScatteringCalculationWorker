package pkg

import (
	"fmt"
	"math"
)

func DotProduct(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("lengths are not equal")
	}

	var sum float64 = 0
	for i := 0; i < len(a); i++ {
		sum += a[i] * b[i]
	}
	return sum, nil
}

func Sinc(x float64) float64 {
	if x == 0 {
		return 1
	}
	piX := math.Pi * x
	return math.Sin(piX) / piX
}

func PointwiseAcos(values []float64) []float64 {
	result := make([]float64, len(values))
	for i, v := range values {
		if v < -1.0 || v > 1.0 {
			result[i] = math.NaN()
		} else {
			result[i] = math.Acos(v)
		}
	}
	return result
}
