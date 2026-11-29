package lowtable

import (
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/cylinder"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func (u *Table3DStageUpdater) ux_3d_table(stager *models.Stager) {
	table3dStage := stager.GetTable3dStage()
	if table3dStage == nil {
		return
	}

	plant := stager.GetCurrentPlant()
	if plant == nil || plant.PlantType != models.Table || plant.TableAbstract == nil {
		table3dStage.Reset()
		table3dStage.Commit()
		return
	}

	var checkedDiagram *models.Table3DDiagram
	for _, d := range plant.Table3DDiagrams {
		if d.IsChecked {
			checkedDiagram = d
			break
		}
	}
	if checkedDiagram == nil && len(plant.Table3DDiagrams) > 0 {
		checkedDiagram = plant.Table3DDiagrams[0]
	}

	var rendered3D *models.Rendered3DShape
	if checkedDiagram != nil {
		rendered3D = checkedDiagram.Rendered3DShape
	}

	t := computeTableData(plant)
	if t == nil {
		table3dStage.Reset()
		table3dStage.Commit()
		return
	}

	canvas := expogeom.SetupObjectCanvas(
		table3dStage,
		stager,
		"Table 3D Canvas",
		rendered3D,
		t.maxRadius,
		t.topY*0.5,
		false,
	)

	opacity := math.Max(0.05, math.Min(1.0, 1.0-plant.TableAbstract.Transparency))
	innerGeom, extGeom, legsGeom := buildTableGeometries(table3dStage, t)

	if checkedDiagram == nil || !checkedDiagram.IsHiddenTableInner3DShape {
		if len(innerGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Table Inner Top Mesh",
				BufferGeometry: innerGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Table Inner Top Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#bfb069"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(table3dStage),
			}).Stage(table3dStage))
		}
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenTableExtensions3DShape {
		if len(extGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Table Extensions Top Mesh",
				BufferGeometry: extGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Table Extensions Top Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#ccb96e"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(table3dStage),
			}).Stage(table3dStage))
		}
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenTableLegs3DShape {
		if len(legsGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Table Legs Mesh",
				BufferGeometry: legsGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Table Legs Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#2a2822"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(table3dStage),
			}).Stage(table3dStage))
		}
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenTiledFloor3DShape {
		cylinder.AddFloorTiles(table3dStage, canvas, t.maxRadius, 0.0)
	}

	table3dStage.Commit()
}
