package lowtable

import (
	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

type Table3DStageUpdater struct{}

func NewTable3DStageUpdater() *Table3DStageUpdater {
	return &Table3DStageUpdater{}
}

func (u *Table3DStageUpdater) UpdateTable3DStage(stager *models.Stager) {
	u.ux_3d_table(stager)
}

func (u *Table3DStageUpdater) GenerateTableOBJ(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateTableOBJ(stager, plant)
}

func (u *Table3DStageUpdater) GenerateTableSTL(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateTableSTL(stager, plant)
}

func (u *Table3DStageUpdater) GenerateTable2DDXF(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateTable2DDXF(stager, plant)
}

func (u *Table3DStageUpdater) GenerateTableMuseumBlenderPy(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateTableMuseumBlenderPy(stager, plant)
}

func (u *Table3DStageUpdater) GenerateTableStoolsDetachedBlenderPy(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateTableStoolsDetachedBlenderPy(stager, plant)
}
