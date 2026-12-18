package mirror

import (
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/cylinder"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func (u *Mirror3DStageUpdater) ux_3d_mirror(stager *models.Stager) {
	mirror3dStage := stager.GetMirror3dStage()
	if mirror3dStage == nil {
		return
	}

	plant := stager.GetCurrentPlant()
	if plant == nil || plant.PlantType != models.Mirror || plant.MirrorAbstract == nil {
		mirror3dStage.Reset()
		mirror3dStage.Commit()
		return
	}

	var checkedDiagram *models.Mirror3DDiagram
	for _, d := range plant.Mirror3DDiagrams {
		if d.IsChecked {
			checkedDiagram = d
			break
		}
	}
	if checkedDiagram == nil && len(plant.Mirror3DDiagrams) > 0 {
		checkedDiagram = plant.Mirror3DDiagrams[0]
	}

	var rendered3D *models.Rendered3DShape
	if checkedDiagram != nil {
		rendered3D = checkedDiagram.Rendered3DShape
	}

	m := computeMirrorContours(plant)
	if m == nil {
		mirror3dStage.Reset()
		mirror3dStage.Commit()
		return
	}

	canvas := expogeom.SetupObjectCanvas(
		mirror3dStage,
		stager,
		"Mirror 3D Canvas",
		rendered3D,
		m.maxRadius,
		m.centerY,
		true,
	)

	opacity := math.Max(0.05, math.Min(1.0, 1.0-plant.MirrorAbstract.Transparency))
	coreGeom, petalsGeom, supportGeom, _ := buildMirrorGeometries(mirror3dStage, m, mirrorSupportPreviewGridRes)

	if checkedDiagram == nil || !checkedDiagram.IsHiddenMirrorSupport3DShape {
		if supportGeom != nil && len(supportGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Mirror Glazed Ceramic Support Mesh",
				BufferGeometry: supportGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Mirror Fired Clay Blue Glaze Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#1c5d99"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(mirror3dStage),
			}).Stage(mirror3dStage))
		}
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenMirrorCore3DShape {
		if len(coreGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Mirror Central Core Mesh",
				BufferGeometry: coreGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Mirror Central Core Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#d9eeff"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(mirror3dStage),
			}).Stage(mirror3dStage))
		}
	}

	petalColor := "#d9eeff"
	if plant.MirrorAbstract.UseDistinctPetalColor {
		petalColor = "#f2c6e2"
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenMirrorPetals3DShape {
		if len(petalsGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Mirror Petals Mesh",
				BufferGeometry: petalsGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Mirror Petals Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: petalColor},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(mirror3dStage),
			}).Stage(mirror3dStage))
		}
	}

	if checkedDiagram == nil || !checkedDiagram.IsHiddenTiledFloor3DShape {
		cylinder.AddFloorTiles(mirror3dStage, canvas, m.maxRadius, 0.0)
	}

	mirror3dStage.Commit()
}
