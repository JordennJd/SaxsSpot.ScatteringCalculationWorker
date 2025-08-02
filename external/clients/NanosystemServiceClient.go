package clients

import (
	"SaxsSpot.ScatteringCalculationWorker/external/dtos"
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"time"
)

type NanosystemServiceClient interface {
	GetNanosystemCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) (*dtos.NanosystemServiceCalculationParametersDto, error)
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

func (n *NanosystemServiceClientImpl) GetNanosystemCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) (*dtos.NanosystemServiceCalculationParametersDto, error) {
	var result dtos.NanosystemServiceCalculationParametersDto
	//var apiError APIError TODO

	resp, err := n.client.R().
		SetContext(ctx).
		SetPathParam("nanosystemId", nanosystemID.String()).
		SetResult(&result).
		//SetError(&apiError).
		Get("/nanosystem/nanosystem-calculation-parameters?nanosystemId={nanosystemId}")

	if err != nil {
		//c.logger.Error("request failed", zap.Error(err))
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		//c.logger.Warn("API returned error",
		//	zap.Int("status", resp.StatusCode()),
		//	zap.Any("error", apiError))
		//return nil, &apiError
	}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("unmarshal failed: %w", err)
	}
	return &result, nil
}

type NanosystemServiceClientMock struct {
}

func (n *NanosystemServiceClientMock) GetNanosystemCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) (*dtos.NanosystemServiceCalculationParametersDto, error) {
	return &dtos.NanosystemServiceCalculationParametersDto{
		ParticleVolumeSum: 100,
		SystemSize:        100000,
		Amplitudes: []dtos.Amplitude{
			{Vector: []float32{1.0, 2.0, 3.0}, Value: 1.0},
			{Vector: []float32{1.0, 2.0, 3.0}, Value: 2.0},
			{Vector: []float32{1.0, 2.0, 3.0}, Value: 3.0},
			{Vector: []float32{1.0, 2.0, 3.0}, Value: 4.0},
		},
	}, nil
}
