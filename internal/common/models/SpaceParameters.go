package models

type SpaceMethods int

const (
	Linear SpaceMethods = iota // 0
	Log                        // 1
)

const (
	Step   ScaleMethods = iota // 0
	Length                     // 1
)

type ScaleMethods int

type SpaceParameters struct {
	SpaceMethod    SpaceMethods `json:"spaceMethod"`
	ScaleMethod    ScaleMethods `json:"scaleMethod"`
	SpaceParameter float32      `json:"spaceParameter"`
	Start          float32      `json:"start"`
	End            float32      `json:"end"`
}
