package models

import (
	"SaxsSpot.ScatteringCalculationWorker/internal/common/models"
	"github.com/google/uuid"
)

type CalculateScatteringRequest struct {
	RequestID                  string                 `json:"requestId"`
	QVectorSpaceParameters     models.SpaceParameters `json:"qVectorSpaceParameters"`
	ThetaVectorSpaceParameters models.SpaceParameters `json:"thetaVectorSpaceParameters"`
	PhiVectorSpaceParameters   models.SpaceParameters `json:"phiVectorSpaceParameters"`
	SystemID                   uuid.UUID              `json:"systemId"`
	ParticleKind               models.ParticleKind    `json:"particleKind"`
}
