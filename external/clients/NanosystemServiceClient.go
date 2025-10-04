package clients

import (
	"SaxsSpot.ScatteringCalculationWorker/external/dtos"
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"context"
	"encoding/json"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"log"
	"time"
)

type NanosystemServiceClient interface {
	GetNanosystemCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) *dtos.ResultDto[dtos.NanosystemServiceCalculationParametersDto]
	GetSphereScatteringCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) *dtos.ResultDto[dtos.SphereScatteringCalculationParametersDto]
}

type NanosystemServiceClientImpl struct {
	client *resty.Client
}

func NewNanosystemServiceClient(options config.ClientOptions) NanosystemServiceClient {
	if options.UseMock {
		return &NanosystemServiceClientMock{}
	}
	client := resty.New().
		SetBaseURL(options.BaseURL).
		SetTimeout(time.Duration(options.Timeout)*time.Second).
		SetHeader("Accept", "application/json").
		SetHeader("User-Agent", "scattering-calculation-worker/1.0").
		SetAuthToken(options.APIKey).
		SetRetryCount(options.RetryCount).
		SetRetryWaitTime(1 * time.Second).
		SetRetryMaxWaitTime(5 * time.Second).
		AddRetryCondition(func(r *resty.Response, err error) bool {
			return r.StatusCode() >= 500 || err != nil
		})

	return &NanosystemServiceClientImpl{
		client: client,
	}
}

func (n *NanosystemServiceClientImpl) GetNanosystemCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) *dtos.ResultDto[dtos.NanosystemServiceCalculationParametersDto] {
	var result dtos.ResultDto[dtos.NanosystemServiceCalculationParametersDto]

	resp, err := n.client.R().
		SetContext(ctx).
		SetPathParam("nanosystemId", nanosystemID.String()).
		SetResult(&result).
		//SetError(&apiError).
		Get("/nanosystem/nanosystem-calculation-parameters?nanosystemId={nanosystemId}")

	if err != nil {
		log.Printf("failed to receive data from nanosystem-service: %v", err)
		result.IsSuccess = false
		return &result
	}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		log.Printf("failed to marshal data from nanosystem-service: %v", err)
		result.IsSuccess = false
		return &result
	}

	return &result
}

func (n *NanosystemServiceClientImpl) GetSphereScatteringCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) *dtos.ResultDto[dtos.SphereScatteringCalculationParametersDto] {
	var result dtos.ResultDto[dtos.SphereScatteringCalculationParametersDto]

	resp, err := n.client.R().
		SetContext(ctx).
		SetPathParam("nanosystemId", nanosystemID.String()).
		SetResult(&result).
		//SetError(&apiError).
		Get("/nanosystem/sphere-scattering-calculation-parameters?nanosystemId={nanosystemId}")

	if err != nil {
		log.Printf("failed to receive data from nanosystem-service: %v", err)
		result.IsSuccess = false
		return &result
	}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		log.Printf("failed to marshal data from nanosystem-service: %v", err)
		result.IsSuccess = false
		return &result
	}

	return &result
}

type NanosystemServiceClientMock struct {
}

func (n *NanosystemServiceClientMock) GetNanosystemCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) *dtos.ResultDto[dtos.NanosystemServiceCalculationParametersDto] {
	result := &dtos.NanosystemServiceCalculationParametersDto{
		ParticleVolumeSum: 100,
		SystemSize:        100000,
		Amplitudes: []dtos.Amplitude{
			{Vector: []float64{1.0, 2.0, 3.0}, Value: 1.0},
			{Vector: []float64{1.0, 2.0, 3.0}, Value: 2.0},
			{Vector: []float64{1.0, 2.0, 3.0}, Value: 3.0},
			{Vector: []float64{1.0, 2.0, 3.0}, Value: 4.0},
		},
	}
	return &dtos.ResultDto[dtos.NanosystemServiceCalculationParametersDto]{
		Result:    result,
		IsSuccess: true,
	}
}

func (n *NanosystemServiceClientMock) GetSphereScatteringCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) *dtos.ResultDto[dtos.SphereScatteringCalculationParametersDto] {
	spheres := []dtos.SphereParameter{
		{
			Sphere:     dtos.Sphere{Radius: 10.0, X: 0.0, Y: 0.0, Z: 0.0},
			SpTmpConst: 1.5,
			Volume:     4188.79,
		},
		{
			Sphere:     dtos.Sphere{Radius: 15.0, X: 20.0, Y: 10.0, Z: 5.0},
			SpTmpConst: 2.0,
			Volume:     14137.17,
		},
	}

	result := &dtos.SphereScatteringCalculationParametersDto{
		GlobalSize:         1000.0,
		Spheres:            spheres,
		SqrVolumeOfSpheres: 18325.96,
	}

	return &dtos.ResultDto[dtos.SphereScatteringCalculationParametersDto]{
		Result:    result,
		IsSuccess: true,
	}
}
