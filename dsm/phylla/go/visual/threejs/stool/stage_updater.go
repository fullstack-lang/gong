package stool

import (
	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

type Stool3DStageUpdater struct{}

func NewStool3DStageUpdater() *Stool3DStageUpdater {
	return &Stool3DStageUpdater{}
}

func (u *Stool3DStageUpdater) UpdateStool3DStage(stager *models.Stager) {
	u.ux_3d_stool(stager)
}

func (u *Stool3DStageUpdater) GenerateStoolOBJ(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateStoolOBJ(stager, plant)
}

func (u *Stool3DStageUpdater) GenerateStoolSTL(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateStoolSTL(stager, plant)
}

func (u *Stool3DStageUpdater) GenerateStoolCNCStackOBJ(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateStoolCNCStackOBJ(stager, plant)
}

func (u *Stool3DStageUpdater) GenerateStoolCNCStackSTL(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateStoolCNCStackSTL(stager, plant)
}

func (u *Stool3DStageUpdater) ComputeStoolCNCInsights(stager *models.Stager, plant *models.PlantAbstract) (models.StoolCNCInsights, bool) {
	return ComputeStoolCNCInsights(stager, plant)
}

func (u *Stool3DStageUpdater) GenerateStool2DDWG(stager *models.Stager, plant *models.PlantAbstract) []byte {
	return GenerateStool2DDWG(stager, plant)
}

func (u *Stool3DStageUpdater) GenerateStool3DDWG(stager *models.Stager, plant *models.PlantAbstract) []byte {
	return GenerateStool3DDWG(stager, plant)
}

func (u *Stool3DStageUpdater) GenerateStoolHaussmannBlenderPy(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateStoolHaussmannBlenderPy(stager, plant)
}

func (u *Stool3DStageUpdater) GenerateStoolManufacturingPDF(stager *models.Stager, plant *models.PlantAbstract) []byte {
	return GenerateStoolManufacturingPDF(stager, plant)
}
