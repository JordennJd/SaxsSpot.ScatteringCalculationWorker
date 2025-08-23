package workers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"SaxsSpot.ScatteringCalculationWorker/external/clients"
	"SaxsSpot.ScatteringCalculationWorker/internal/common/pkg"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	"github.com/chewxy/math32"
)

type CalculateParallelepipedScatteringWorker struct {
	client   clients.NanosystemServiceClient
	requests chan models.CalculateScatteringRequest
	Results  chan *models.ScatteringResult
	errs     chan models.ScatteringError
	ctx      context.Context
}

func NewCalculateParallelepipedScatteringWorker(
	client clients.NanosystemServiceClient, ctx context.Context,
	ch chan models.CalculateScatteringRequest, errCh *chan models.ScatteringError) *CalculateParallelepipedScatteringWorker {
	requests := ch
	results := make(chan *models.ScatteringResult)

	return &CalculateParallelepipedScatteringWorker{
		client:   client,
		requests: requests,
		Results:  results,
		ctx:      ctx,
		errs:     *errCh,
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
				w.errs <- models.ScatteringError{Err: err, RequestId: request.RequestID}
				continue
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
	start := time.Now()
	spacedQ, err := pkg.Space(request.QVectorSpaceParameters)
	if err != nil {
		return nil, err
	}

	spacedTheta, err := pkg.Space(request.ThetaVectorSpaceParameters)
	spacedTheta = pkg.PointwiseAcos(spacedTheta)
	if err != nil {
		return nil, err
	}
	spacedThetaLen := len(spacedTheta)

	spacedPhi, err := pkg.Space(request.PhiVectorSpaceParameters)
	if err != nil {
		return nil, err
	}
	spacedPhiLen := len(spacedPhi)

	response := w.client.GetNanosystemCalculationParameters(request.SystemID, w.ctx)
	if !response.IsSuccess {
		if len(response.Errors) > 0 {
			return nil, errors.New(response.Errors[0].Message)
		}
		return nil, errors.New("no response received")
	}
	systemParameters := response.Result
	if err != nil {
		return nil, err
	}

	var results []models.IntensityResult
	ch := make(chan models.IntensityResult)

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
							w.errs <- models.ScatteringError{Err: err, RequestId: request.RequestID}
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
			i := (sum / float32(spacedThetaLen*spacedPhiLen)) / (systemParameters.SqrParticleVolumeSum)
			ch <- models.IntensityResult{QVector: q, Intensity: i}
		}(idx, q)
	}

	go func() {
		wg.Wait()
		close(ch)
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
		}
	}
	end := time.Now()

	return &models.ScatteringResult{Request: request, Result: results, Start: start, End: end}, nil
}
func getScatVector(q0 float32, theta float32, phi float32) []float32 {
	return []float32{q0 * math32.Cos(phi) * math32.Sin(theta),
		q0 * math32.Sin(phi) * math32.Sin(theta), q0 * math32.Cos(theta)}
}
