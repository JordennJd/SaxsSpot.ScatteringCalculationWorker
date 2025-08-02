package dtos

type NanosystemServiceCalculationParametersDto struct {
	ParticleVolumeSum float32     `json:"particleVolumeSum"`
	Amplitudes        []Amplitude `json:"amplitudes"`
	SystemSize        float32     `json:"systemSize"`
}

type Amplitude struct {
	Vector []float32 `json:"vector"`
	Value  float32   `json:"value"`
}
