package dtos

type NanosystemServiceCalculationParametersDto struct {
	SqrParticleVolumeSum float64     `json:"sqrParticleVolumeSum"`
	ParticleVolumeSum    float64     `json:"particleVolumeSum"`
	Amplitudes           []Amplitude `json:"amplitudes"`
	SystemSize           float64     `json:"systemSize"`
}

type Amplitude struct {
	Vector []float64 `json:"vector"`
	Value  float64   `json:"value"`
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

type Sphere struct {
	Radius float32 `json:"radius"`
	X      float32 `json:"x"`
	Y      float32 `json:"y"`
	Z      float32 `json:"z"`
}

// SphereParameter содержит параметры сферы
type SphereParameter struct {
	Sphere     Sphere  `json:"sphere"`
	SpTmpConst float32 `json:"spTmpConst"`
	Volume     float64 `json:"volume"`
}

type SphereScatteringCalculationParametersDto struct {
	GlobalSize             float64           `json:"globalSize"`
	Spheres                []SphereParameter `json:"spheres"`
	SqrVolumeOfSpheres     float64           `json:"sqrVolumeOfSpheres"`
	NumericalConcentration float64           `json:"numericalConcentration"`
}
