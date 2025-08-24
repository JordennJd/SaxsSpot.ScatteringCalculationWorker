package pkg

import (
	"SaxsSpot.ScatteringCalculationWorker/internal/common/models"
	"fmt"
)
import "gonum.org/v1/gonum/floats"

func Space(parameters models.SpaceParameters) (spaced []float64, err error) {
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
		return floats.Span(result, parameters.Start, parameters.End), nil
	case models.Log:
		return floats.LogSpan(result, parameters.Start, parameters.End), nil
	default:
		return nil, fmt.Errorf("invalid SpaceMethod: %d", parameters.SpaceMethod)
	}
}
