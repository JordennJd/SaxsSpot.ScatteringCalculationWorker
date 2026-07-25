package pkg

import (
	"fmt"
	"github.com/chewxy/math32"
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

func VolumeFormFactor(qMag, systemSize float64) float64 {
	qr := qMag * systemSize
	if qr == 0 {
		return 1.0 / 3.0
	}
	return (math.Sin(qr) - qr*math.Cos(qr)) / math.Pow(qr, 3)
}

func SpFactor(radius, q float64) float64 {
	x := radius * q
	//if math.Abs(x) < 1e-10 { // избегаем деления на ноль для малых x
	//	return 1.0
	//}
	return 3.0 * ((math.Sin(x) - x*math.Cos(x)) / math.Pow(x, 3))
}

func SpFactor32(radius, q float32) float32 {
	x := radius * q
	//if math32.Abs(x) < 1e-10 { // избегаем деления на ноль для малых x
	//	return 1.0
	//}
	return 3.0 * ((math32.Sin(x) - x*math32.Cos(x)) / math32.Pow(x, 3))
}

func TmpMatrix(x, x0, y, y0, z, z0 float32) float64 {
	// Конвертируем float32 в float64 для математических операций
	dx := float64(x - x0)
	dy := float64(y - y0)
	dz := float64(z - z0)
	return math.Sqrt(dx*dx+dy*dy+dz*dz) / math.Pi
}

func TmpMatrix64(x, x0, y, y0, z, z0 float64) float64 {
	dx := x - x0
	dy := y - y0
	dz := z - z0
	return math.Sqrt(dx*dx+dy*dy+dz*dz) / math.Pi
}
