package clocklegacy

import "github.com/fullstack-lang/gong/dsm/phylla/go/models"

type ClockLegacy3DStageUpdater struct{}

func NewClockLegacy3DStageUpdater() *ClockLegacy3DStageUpdater {
	return &ClockLegacy3DStageUpdater{}
}

func (u *ClockLegacy3DStageUpdater) UpdateClockLegacy3DStage(stager *models.Stager) {
	u.ux_3d_clock_legacy(stager)
}
