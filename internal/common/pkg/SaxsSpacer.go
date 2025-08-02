package pkg

import (
	"SaxsSpot.ScatteringCalculationWorker/internal/common/models"
	"fmt"
)
import "gonum.org/v1/gonum/floats"

func Space(parameters models.SpaceParameters) (spaced []float32, err error) {
	var result []float64
	if parameters.ScaleMethod == models.Length {
		result = make([]float64, int(parameters.SpaceParameter))
	}
	if parameters.ScaleMethod == models.Step {
		rng := parameters.End - parameters.Start
		count := rng / parameters.SpaceParameter
		result = make([]float64, int(count))
	}

	switch parameters.SpaceMethod {
	case models.Linear:
		return arrayFloat64ToFloat32(floats.Span(result, float64(parameters.Start), float64(parameters.End))), nil
	case models.Log:
		return arrayFloat64ToFloat32(floats.LogSpan(result, float64(parameters.Start), float64(parameters.End))), nil
	default:
		return nil, fmt.Errorf("invalid SpaceMethod: %d", parameters.SpaceMethod)
	}
}

func arrayFloat64ToFloat32(array []float64) []float32 {
	result := make([]float32, len(array))
	for i, v := range array {
		result[i] = float32(v)
	}

	return result
}
