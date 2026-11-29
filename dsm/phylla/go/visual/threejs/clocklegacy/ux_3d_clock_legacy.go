package clocklegacy

import (
	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/cylinder"
)

func (u *ClockLegacy3DStageUpdater) ux_3d_clock_legacy(stager *models.Stager) {
	clockLegacy3dStage := stager.GetClockLegacy3dStage()
	if clockLegacy3dStage == nil {
		return
	}

	plant := stager.GetCurrentPlant()
	if plant == nil || plant.PlantType != models.ClockLegacy || plant.ClockLegacyAbstract == nil {
		clockLegacy3dStage.Reset()
		clockLegacy3dStage.Commit()
		return
	}

	var checkedDiagram *models.ClockLegacy3DDiagram
	for _, d := range plant.ClockLegacy3DDiagrams {
		if d.IsChecked {
			checkedDiagram = d
			break
		}
	}
	if checkedDiagram == nil && len(plant.ClockLegacy3DDiagrams) > 0 {
		checkedDiagram = plant.ClockLegacy3DDiagrams[0]
	}

	params := cylinder.Cylinder3DParams{
		NamePrefix:            "Clock Legacy",
		CanvasName:            "Clock Legacy 3D Canvas",
		RadialRepetitions:     plant.ClockLegacyAbstract.RadialRepetitions,
		Transparency:          plant.ClockLegacyAbstract.Transparency,
		RelativeTubeDiameter:  plant.ClockLegacyAbstract.RelativeTubeDiameter,
		RelativeHeight3DTorus: plant.ClockLegacyAbstract.RelativeHeight3DTorus,
		VerticalScale:         plant.ClockLegacyAbstract.ClockTorusVerticalScale,
		RelativeHeight:        plant.ClockLegacyAbstract.RelativeHeight,
		ProjectionAngle:       plant.ClockLegacyAbstract.ProjectionAngle,
		HasRotatedShapes:      false,
	}

	if checkedDiagram != nil {
		params.Rendered3DShape = checkedDiagram.Rendered3DShape
		params.IsHiddenTorus3DShape = checkedDiagram.IsHiddenTorus3DShape
		params.IsHiddenTopCurveShape = checkedDiagram.IsHiddenClockTopCurveShape
		params.IsHiddenSampledPoints3DShape = checkedDiagram.IsHiddenSampledPoints3DShape
	}

	base := cylinder.RenderCylinder3DBase(clockLegacy3dStage, stager, plant, params)
	if base != nil && base.Canvas != nil {
		if checkedDiagram == nil || !checkedDiagram.IsHiddenTiledFloor3DShape {
			cylinder.AddFloorTiles(clockLegacy3dStage, base.Canvas, base.GlobalR, base.FloorMinY)
		}
	}

	clockLegacy3dStage.Commit()
}
