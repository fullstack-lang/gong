package sofa

import "github.com/fullstack-lang/gong/dsm/phylla/go/models"

type Sofa3DStageUpdater struct{}

func NewSofa3DStageUpdater() *Sofa3DStageUpdater {
	return &Sofa3DStageUpdater{}
}

func (u *Sofa3DStageUpdater) UpdateSofa3DStage(stager *models.Stager) {
	u.ux_3d_sofa(stager)
}

func (u *Sofa3DStageUpdater) GenerateSofaOBJ(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateSofaOBJ(stager, plant)
}

func (u *Sofa3DStageUpdater) GenerateSofaSTL(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateSofaSTL(stager, plant)
}

func (u *Sofa3DStageUpdater) GenerateSofa2DDXF(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateSofa2DDXF(stager, plant)
}

func (u *Sofa3DStageUpdater) GenerateSofaMuseumBlenderPy(stager *models.Stager, plant *models.PlantAbstract) string {
	return GenerateSofaMuseumBlenderPy(stager, plant)
}
