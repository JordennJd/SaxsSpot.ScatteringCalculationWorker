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
