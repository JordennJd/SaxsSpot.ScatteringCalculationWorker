package tests

import (
	"SaxsSpot.ScatteringCalculationWorker/external/clients"
	common "SaxsSpot.ScatteringCalculationWorker/internal/common/models"
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"SaxsSpot.ScatteringCalculationWorker/internal/workers"
	"context"
	"testing"
)

func TestCalculateParallelepipedScatteringWorkerShouldNotError(t *testing.T) {
	t.Parallel()
	requests := make(chan models.CalculateScatteringRequest)
	errs := make(chan models.ScatteringError)
	worker := workers.NewCalculateParallelepipedScatteringWorker(clients.NewNanosystemServiceClient(
		config.ClientOptions{UseMock: true}),
		context.Background(), requests, &errs)

	go worker.Start()
	requests <- models.CalculateScatteringRequest{
		QVectorSpaceParameters: common.SpaceParameters{
			SpaceMethod:    common.Linear,
			ScaleMethod:    common.Step,
			SpaceParameter: 0.01,
			Start:          0.02,
			End:            0.4,
		},
		PhiVectorSpaceParameters: common.SpaceParameters{
			SpaceMethod:    common.Linear,
			ScaleMethod:    common.Step,
			SpaceParameter: 0.01,
			Start:          0.02,
			End:            0.04,
		},
		ThetaVectorSpaceParameters: common.SpaceParameters{
			SpaceMethod:    common.Linear,
			ScaleMethod:    common.Step,
			SpaceParameter: 0.01,
			Start:          0.02,
			End:            0.04,
		},
		SystemID: uuid.New(),
	}
	result := <-worker.Results

	assert.True(t, len(result.Result) > 0)
}
