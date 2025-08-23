package pkg

import (
	"fmt"
	"github.com/chewxy/math32"
)

func DotProduct(a, b []float32) (float32, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("lengths are not equal")
	}

	var sum float32 = 0
	for i := 0; i < len(a); i++ {
		sum += a[i] * b[i]
	}
	return sum, nil
}

func Sinc(x float32) float32 {
	if x == 0 {
		return 1
	}
	piX := math32.Pi * x
	return math32.Sin(piX) / piX
}

func PointwiseAcos(values []float32) []float32 {
	result := make([]float32, len(values))
	for i, v := range values {
		if v < -1.0 || v > 1.0 {
			result[i] = math32.NaN()
		} else {
			result[i] = math32.Acos(v)
		}
	}
	return result
}
