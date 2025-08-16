package clients

import (
	"SaxsSpot.ScatteringCalculationWorker/external/dtos"
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"context"
	"encoding/json"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"time"
)

type NanosystemServiceClient interface {
	GetNanosystemCalculationParameters(nanosystemID uuid.UUID, ctx context.Context) *dtos.ResultDto[dtos.NanosystemServiceCalculationParametersDto]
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
	//var apiError APIError TODO

	resp, err := n.client.R().
		SetContext(ctx).
		SetPathParam("nanosystemId", nanosystemID.String()).
		SetResult(&result).
		//SetError(&apiError).
		Get("/nanosystem/nanosystem-calculation-parameters?nanosystemId={nanosystemId}")

	if err != nil {
		//c.logger.Error("request failed", zap.Error(err))
		return nil
	}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil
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
			{Vector: []float32{1.0, 2.0, 3.0}, Value: 1.0},
			{Vector: []float32{1.0, 2.0, 3.0}, Value: 2.0},
			{Vector: []float32{1.0, 2.0, 3.0}, Value: 3.0},
			{Vector: []float32{1.0, 2.0, 3.0}, Value: 4.0},
		},
	}
	return &dtos.ResultDto[dtos.NanosystemServiceCalculationParametersDto]{
		Result:    result,
		IsSuccess: true,
	}
}
