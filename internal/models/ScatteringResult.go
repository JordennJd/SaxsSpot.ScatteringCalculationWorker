package models

type ScatteringResult struct {
	Result map[float32]float32 `json:"result"`
	Err    error
}
