package models

type ScatteringResult struct {
	Request CalculateScatteringRequest `json:"request"`
	Result  []IntensityResult          `json:"result"`
}

type IntensityResult struct {
	QVector   float32 `json:"qVector"`
	Intensity float32 `json:"intensity"`
}
