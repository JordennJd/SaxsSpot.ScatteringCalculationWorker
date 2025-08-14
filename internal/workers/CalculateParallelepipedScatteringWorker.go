package workers

import (
	"SaxsSpot.ScatteringCalculationWorker/external/clients"
	"SaxsSpot.ScatteringCalculationWorker/internal/common/pkg"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	"context"
	"fmt"
	"github.com/chewxy/math32"
	"log"
	"runtime/debug"
	"sync"
)

type CalculateParallelepipedScatteringWorker struct {
	client   clients.NanosystemServiceClient
	requests chan models.CalculateScatteringRequest
	Results  chan *models.ScatteringResult
	ctx      context.Context
}

func NewCalculateParallelepipedScatteringWorker(
	client clients.NanosystemServiceClient, ctx context.Context,
	ch chan models.CalculateScatteringRequest) *CalculateParallelepipedScatteringWorker {
	requests := ch
	results := make(chan *models.ScatteringResult)

	return &CalculateParallelepipedScatteringWorker{
		client:   client,
		requests: requests,
		Results:  results,
		ctx:      ctx,
	}
}

func (w *CalculateParallelepipedScatteringWorker) Start() {
	defer close(w.Results)

	for {
		select {
		case <-w.ctx.Done():
			log.Println("CalculateParallelepipedScatteringWorker shut down")
			return

		case request, ok := <-w.requests:
			if !ok { // канал закрыт
				return
			}
			result, err := w.handle(request)
			if err != nil {
				log.Printf("Error handling request with requestID: %v: %v", request.RequestID, err)
			}
			w.Results <- result
		}
	}
}

func (w *CalculateParallelepipedScatteringWorker) handle(request models.CalculateScatteringRequest) (result *models.ScatteringResult, errorResult error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("panic: %v\nStack trace: %s", r, debug.Stack())
			err := fmt.Errorf("internal space error: %v", r)
			errorResult = err
		}
	}()

	spacedQ, err := pkg.Space(request.QVectorSpaceParameters)
	if err != nil {
		return nil, err
	}

	spacedTheta, err := pkg.Space(request.ThetaVectorSpaceParameters)
	if err != nil {
		return nil, err
	}
	spacedThetaLen := len(spacedTheta)

	spacedPhi, err := pkg.Space(request.PhiVectorSpaceParameters)
	if err != nil {
		return nil, err
	}
	spacedPhiLen := len(spacedPhi)

	systemParameters, err := w.client.GetNanosystemCalculationParameters(request.SystemID, w.ctx)
	if err != nil {
		return nil, err
	}

	var results []models.IntensityResult
	ch := make(chan models.IntensityResult)
	errCh := make(chan error)

	wg := &sync.WaitGroup{}

	for idx, q := range spacedQ {
		wg.Add(1)
		go func(idx int, q float32) {
			defer wg.Done()
			sum := float32(0.0)
			for _, theta := range spacedTheta {
				for _, phi := range spacedPhi {
					qVector := getScatVector(q, theta, phi)
					realPart := float32(0.0)
					imaginePart := float32(0.0)
					for _, amplitude := range systemParameters.Amplitudes {
						dotProduct, err := pkg.DotProduct(qVector, amplitude.Vector)
						if err != nil {
							errCh <- err
						}

						realPart = realPart + amplitude.Value*math32.Cos(dotProduct)
						imaginePart = imaginePart + amplitude.Value*math32.Sin(dotProduct)
					}

					realPart = realPart - systemParameters.ParticleVolumeSum*
						pkg.Sinc(qVector[0]*systemParameters.SystemSize)*
						pkg.Sinc(qVector[1]*systemParameters.SystemSize)*
						pkg.Sinc(qVector[2]*systemParameters.SystemSize)

					sum = sum + math32.Pow(realPart, 2) + math32.Pow(imaginePart, 2)
				}
			}
			i := sum / (float32(spacedThetaLen * spacedPhiLen)) / (systemParameters.ParticleVolumeSum * systemParameters.ParticleVolumeSum)
			ch <- models.IntensityResult{QVector: q, Intensity: i}
		}(idx, q)
	}

	go func() {
		wg.Wait()
		close(ch)
		close(errCh)
	}()

loop:
	for {
		select {
		case result, ok := <-ch:
			if !ok {
				break loop
			}
			results = append(results, result)
		case <-w.ctx.Done():
			return nil, fmt.Errorf("operation canceled")
		case err = <-errCh:
			return nil, err
		}
	}

	return &models.ScatteringResult{Request: request, Result: results}, nil
}
func getScatVector(q0 float32, theta float32, phi float32) []float32 {
	return []float32{q0 * math32.Cos(phi) * math32.Sin(theta),
		q0 * math32.Sin(phi) * math32.Sin(theta), q0 * math32.Cos(theta)}
}
