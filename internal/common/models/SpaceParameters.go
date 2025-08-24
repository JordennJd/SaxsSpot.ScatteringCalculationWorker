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
	SpaceParameter float64      `json:"spaceParameter"`
	Start          float64      `json:"start"`
	End            float64      `json:"end"`
}
