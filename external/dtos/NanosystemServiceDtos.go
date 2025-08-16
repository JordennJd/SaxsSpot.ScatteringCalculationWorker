package dtos

type NanosystemServiceCalculationParametersDto struct {
	SqrParticleVolumeSum float32     `json:"sqrParticleVolumeSum"`
	ParticleVolumeSum    float32     `json:"particleVolumeSum"`
	Amplitudes           []Amplitude `json:"amplitudes"`
	SystemSize           float32     `json:"systemSize"`
}

type Amplitude struct {
	Vector []float32 `json:"vector"`
	Value  float32   `json:"value"`
}

type ErrorDto struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}

type ResultDto[T any] struct {
	Result    *T         `json:"result"`
	IsSuccess bool       `json:"isSuccess"`
	Errors    []ErrorDto `json:"errors"`
}
