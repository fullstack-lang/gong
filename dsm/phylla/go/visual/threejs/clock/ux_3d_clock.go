package clock

import (
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/cylinder"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func (u *Clock3DStageUpdater) ux_3d_clock(stager *models.Stager) {
	clock3dStage := stager.GetClock3dStage()
	if clock3dStage == nil {
		return
	}

	plant := stager.GetCurrentPlant()
	if plant == nil || plant.PlantType != models.Clock || plant.ClockAbstract == nil {
		clock3dStage.Reset()
		clock3dStage.Commit()
		return
	}

	var checkedDiagram *models.Clock3DDiagram
	for _, d := range plant.Clock3DDiagrams {
		if d.IsChecked {
			checkedDiagram = d
			break
		}
	}
	if checkedDiagram == nil && len(plant.Clock3DDiagrams) > 0 {
		checkedDiagram = plant.Clock3DDiagrams[0]
	}

	var rendered3D *models.Rendered3DShape
	if checkedDiagram != nil {
		rendered3D = checkedDiagram.Rendered3DShape
	}

	c := computeClockContours(plant)
	if c == nil {
		clock3dStage.Reset()
		clock3dStage.Commit()
		return
	}

	canvas := expogeom.SetupObjectCanvas(
		clock3dStage,
		stager,
		"Clock 3D Canvas",
		rendered3D,
		c.maxRadius,
		c.yLift,
		true,
	)

	opacity := math.Max(0.05, math.Min(1.0, 1.0-plant.ClockAbstract.Transparency))
	outerGeom, minutesGeom, hoursGeom := buildClockGeometries(clock3dStage, c)

	if checkedDiagram == nil || !checkedDiagram.IsHiddenClockOuterDisc3DShape {
		if len(outerGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Clock Outer Disc Mesh",
				BufferGeometry: outerGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Clock Outer Disc Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#dbb548"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(clock3dStage),
			}).Stage(clock3dStage))
		}
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenClockMinutesDisc3DShape {
		if len(minutesGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Clock Minutes Disc Mesh",
				BufferGeometry: minutesGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Clock Minutes Disc Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#adb5c2"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(clock3dStage),
			}).Stage(clock3dStage))
		}
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenClockHoursDisc3DShape {
		if len(hoursGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Clock Hours Disc Mesh",
				BufferGeometry: hoursGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Clock Hours Disc Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#f3ebd9"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(clock3dStage),
			}).Stage(clock3dStage))
		}
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenTiledFloor3DShape {
		cylinder.AddFloorTiles(clock3dStage, canvas, c.maxRadius, 0.0)
	}

	clock3dStage.Commit()
}
