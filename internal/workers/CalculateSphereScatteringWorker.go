package workers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"runtime/debug"
	"sync"
	"time"

	"SaxsSpot.ScatteringCalculationWorker/external/clients"
	"SaxsSpot.ScatteringCalculationWorker/internal/common/pkg"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
)

type CalculateSphereScatteringWorker struct {
	client   clients.NanosystemServiceClient
	requests chan models.CalculateScatteringRequest
	Results  chan *models.ScatteringResult
	errs     chan models.ScatteringError
	ctx      context.Context
}

func NewCalculateSphereScatteringWorker(
	client clients.NanosystemServiceClient, ctx context.Context,
	ch chan models.CalculateScatteringRequest, errCh *chan models.ScatteringError) *CalculateSphereScatteringWorker {
	requests := ch
	results := make(chan *models.ScatteringResult)

	return &CalculateSphereScatteringWorker{
		client:   client,
		requests: requests,
		Results:  results,
		ctx:      ctx,
		errs:     *errCh,
	}
}

func (w *CalculateSphereScatteringWorker) Start() {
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

func (w *CalculateSphereScatteringWorker) handle(request models.CalculateScatteringRequest) (result *models.ScatteringResult, errorResult error) {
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

	response := w.client.GetSphereScatteringCalculationParameters(request.SystemID, w.ctx)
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
	cnt := len(systemParameters.Spheres)
	for idx, q := range spacedQ {
		wg.Add(1)
		go func(idx int, q float64) {
			defer wg.Done()
			spFirstSummand := 0.0
			spGlobal := pkg.SpFactor(systemParameters.GlobalSize, q) * 4.0 / 3.0 * math.Pi * math.Pow(systemParameters.GlobalSize, 3)
			s2 := 0.0
			SpFactors := 0.0

			for j := 0; j < cnt; j++ {
				if math.Abs(q-0.02) <= 0.0005 {
					fmt.Println(SpFactors, spFirstSummand, s2)
				}
				sphere := systemParameters.Spheres[j]

				sphereSp := pkg.SpFactor(float64(sphere.Sphere.Radius), q)

				tmp := q * float64(sphere.SpTmpConst)
				spFirstSummand += sphere.Volume * sphereSp * pkg.Sinc(tmp)
				s2 += math.Pow(sphere.Volume*sphereSp, 2)

				if j != cnt-1 {
					for i := j + 1; i < cnt; i++ {
						sphereI := systemParameters.Spheres[i]
						mlt := q * pkg.TmpMatrix(sphere.Sphere.X, sphereI.Sphere.X, sphere.Sphere.Y, sphereI.Sphere.Y, sphere.Sphere.Z, sphereI.Sphere.Z)
						SpFactors += sphereI.Volume * sphere.Volume *
							sphereSp *
							pkg.SpFactor(float64(sphereI.Sphere.Radius), q) *
							pkg.Sinc(mlt)
					}
				}
			}

			numericalConcentration := systemParameters.NumericalConcentration
			sqrOfSphereVolume := systemParameters.SqrVolumeOfSpheres

			i := (s2 + 2*SpFactors + math.Pow(numericalConcentration, 2)*math.Pow(spGlobal, 2) -
				2*numericalConcentration*spFirstSummand*spGlobal) / sqrOfSphereVolume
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
