package sofa

import (
	"fmt"
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/cylinder"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func (u *Sofa3DStageUpdater) ux_3d_sofa(stager *models.Stager) {
	sofa3dStage := stager.GetSofa3dStage()
	if sofa3dStage == nil {
		return
	}

	plant := stager.GetCurrentPlant()
	if plant == nil || plant.PlantType != models.Sofa || plant.SofaAbstract == nil {
		sofa3dStage.Reset()
		sofa3dStage.Commit()
		return
	}

	var checkedDiagram *models.Sofa3DDiagram
	for _, d := range plant.Sofa3DDiagrams {
		if d.IsChecked {
			checkedDiagram = d
			break
		}
	}
	if checkedDiagram == nil && len(plant.Sofa3DDiagrams) > 0 {
		checkedDiagram = plant.Sofa3DDiagrams[0]
	}

	var rendered3D *models.Rendered3DShape
	if checkedDiagram != nil {
		rendered3D = checkedDiagram.Rendered3DShape
	}

	sa := plant.SofaAbstract
	res := ComputeSofaMeshes(sofa3dStage, plant)
	if res == nil {
		sofa3dStage.Reset()
		sofa3dStage.Commit()
		return
	}

	// Re-stage FlatBodyGeom, RaysGeom, and WireframeGeom into sofa3dStage after SetupObjectCanvas resets sofa3dStage
	canvas := expogeom.SetupObjectCanvas(
		sofa3dStage,
		stager,
		"Sofa 3D Canvas",
		rendered3D,
		math.Max(res.MaxRadius, 1200.0),
		res.TopY*0.45,
		false,
	)

	// Recompute geometries on freshly reset sofa3dStage
	res = ComputeSofaMeshes(sofa3dStage, plant)

	if sa.IsViewFromRightEye && canvas.Camera != nil {
		canvas.Camera.X = res.RightEye.X
		canvas.Camera.Y = res.RightEye.Y
		canvas.Camera.Z = res.RightEye.Z
		canvas.Camera.TargetX = 0.0
		canvas.Camera.TargetY = res.BaseCorners[14].Y * 0.48
		canvas.Camera.TargetZ = 0.0
		canvas.Camera.Fov = 38.0
		// Do not overwrite user's free-orbit camera state while snapped to right eye
		canvas.Camera.OnUpdate = nil
	}

	opacity := math.Max(0.05, math.Min(1.0, 1.0-sa.Transparency))

	// 1. Sofa 20-corner body mesh + crisp architectural edge outline
	if checkedDiagram == nil || !checkedDiagram.IsHiddenSofaBody3DShape {
		if len(res.FlatBodyGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Sofa Body Mesh",
				BufferGeometry: res.FlatBodyGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Sofa Boucle Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#dfd6c7"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(sofa3dStage),
			}).Stage(sofa3dStage))
		}

		// Subtle dark architectural crease edges along the 30 deformed edges for visual clarity
		edgeGeom := (&threejs.BufferGeometry{Name: "Sofa Deformed Architectural Edges"}).Stage(sofa3dStage)
		for eIdx, edge := range sofaArchitecturalEdges {
			appendRodSegment(sofa3dStage, edgeGeom, fmt.Sprintf("DefEdge%02d", eIdx), res.DeformedCorners[edge[0]], res.DeformedCorners[edge[1]], 2.0, 5)
		}
		if len(edgeGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Sofa Architectural Edges Mesh",
				BufferGeometry: edgeGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Sofa Edge Outline Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#5c5346"},
					Transparent:          opacity < 0.999,
					Opacity:              opacity,
				}).Stage(sofa3dStage),
			}).Stage(sofa3dStage))
		}
	}

	// 2. Spectator Right Eye sphere & 20 perspective sightlines (hidden automatically when viewing directly from the right eye so it doesn't block the lens)
	if !sa.IsViewFromRightEye && (checkedDiagram == nil || !checkedDiagram.IsHiddenSofaSpectatorRays3DShape) {
		if len(res.RaysGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Spectator Right Eye Sightlines Mesh",
				BufferGeometry: res.RaysGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Spectator Sightlines Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#d97706"},
					Transparent:          true,
					Opacity:              0.42,
				}).Stage(sofa3dStage),
			}).Stage(sofa3dStage))
		}

		// Right eye marker sphere at (32 mm, ~1610 mm, zFront + 3000 mm)
		eyeSphere := (&threejs.Mesh{
			Name: "Spectator Right Eye Marker",
			Position: threejs.Position{
				X: res.RightEye.X,
				Y: res.RightEye.Y,
				Z: res.RightEye.Z,
			},
			SphereGeometry: (&threejs.SphereGeometry{
				Name:   "Spectator Right Eye SphereGeom",
				Radius: 24.0,
			}).Stage(sofa3dStage),
			MeshMaterialBasic: (&threejs.MeshMaterialBasic{
				Name:                 "Spectator Right Eye SphereMat",
				MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#0284c7"},
			}).Stage(sofa3dStage),
		}).Stage(sofa3dStage)
		canvas.Meshs = append(canvas.Meshs, eyeSphere)
	}

	// 3. Optional classical undeformed 2-seater sofa wireframe
	if checkedDiagram != nil && !checkedDiagram.IsHiddenSofaClassicalWireframe3DShape {
		if len(res.WireframeGeom.Faces) > 0 {
			canvas.Meshs = append(canvas.Meshs, (&threejs.Mesh{
				Name:           "Sofa Classical Undeformed Wireframe Mesh",
				BufferGeometry: res.WireframeGeom,
				MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
					Name:                 "Sofa Classical Wireframe Material",
					MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#0f766e"},
					Transparent:          true,
					Opacity:              0.55,
				}).Stage(sofa3dStage),
			}).Stage(sofa3dStage))
		}
	}

	// 4. 3D Tiled Floor
	if checkedDiagram == nil || !checkedDiagram.IsHiddenTiledFloor3DShape {
		cylinder.AddFloorTiles(sofa3dStage, canvas, math.Max(res.MaxRadius, 1400.0), res.MinY)
	}

	sofa3dStage.Commit()
}
