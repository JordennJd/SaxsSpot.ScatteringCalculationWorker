package models

import "time"

type ScatteringResult struct {
	Request CalculateScatteringRequest `json:"request"`
	Result  []IntensityResult          `json:"result"`
	Start   time.Time                  `json:"start"`
	End     time.Time                  `json:"end"`
}

type IntensityResult struct {
	QVector   float64 `json:"qVector"`
	Intensity float64 `json:"intensity"`
}
