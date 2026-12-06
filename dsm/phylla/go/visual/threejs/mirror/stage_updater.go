package mirror

import (
	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

type Mirror3DStageUpdater struct{}

func NewMirror3DStageUpdater() *Mirror3DStageUpdater {
	return &Mirror3DStageUpdater{}
}

func (u *Mirror3DStageUpdater) UpdateMirror3DStage(stager *models.Stager) {
	u.ux_3d_mirror(stager)
}

func (u *Mirror3DStageUpdater) GenerateMirrorOBJ(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateMirrorOBJ(stager, plant)
}

func (u *Mirror3DStageUpdater) GenerateMirrorSTL(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateMirrorSTL(stager, plant)
}

func (u *Mirror3DStageUpdater) GenerateMirror2DDXF(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateMirror2DDXF(stager, plant)
}

func (u *Mirror3DStageUpdater) GenerateMirrorMuseumBlenderPy(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateMirrorMuseumBlenderPy(stager, plant)
}
