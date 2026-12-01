package clock

import (
	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

type Clock3DStageUpdater struct{}

func NewClock3DStageUpdater() *Clock3DStageUpdater {
	return &Clock3DStageUpdater{}
}

func (u *Clock3DStageUpdater) UpdateClock3DStage(stager *models.Stager) {
	u.ux_3d_clock(stager)
}

func (u *Clock3DStageUpdater) GenerateClockOBJ(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateClockOBJ(stager, plant)
}

func (u *Clock3DStageUpdater) GenerateClockSTL(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateClockSTL(stager, plant)
}

func (u *Clock3DStageUpdater) GenerateClock2DDXF(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateClock2DDXF(stager, plant)
}

func (u *Clock3DStageUpdater) GenerateClockMuseumBlenderPy(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateClockMuseumBlenderPy(stager, plant)
}
