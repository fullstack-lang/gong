package vase

import (
	"fmt"
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func voidLampWhiteHexColor(intensity float64) string {
	// Map intensity in [0.05 .. 5.0] to a soft-to-radiant opal white globe shade
	var r, g, b float64
	if intensity <= 1.0 {
		u := math.Pow(math.Max(0.0, math.Min(1.0, intensity)), 0.55)
		r = 0.72 + 0.25*u
		g = 0.71 + 0.25*u
		b = 0.68 + 0.26*u
	} else {
		u := math.Max(0.0, math.Min(1.0, (intensity-1.0)/3.0))
		r = 0.97 + 0.03*u
		g = 0.96 + 0.04*u
		b = 0.94 + 0.06*u
	}
	clampByte := func(v float64) int {
		return int(math.Round(math.Max(0.0, math.Min(1.0, v)) * 255.0))
	}
	return fmt.Sprintf("#%02x%02x%02x", clampByte(r), clampByte(g), clampByte(b))
}

func (u *ThreeJSStageUpdater) addTubeVaseVoidLamps(
	stager *models.Stager,
	plant *models.PlantAbstract,
	checkedDiagram *models.TubeVase3DDiagram,
	canvas *threejs.Canvas,
) {
	if plant == nil || plant.PlantType != models.Suspension || plant.TubeVaseAbstract == nil {
		return
	}
	if checkedDiagram != nil && checkedDiagram.IsHiddenVoidLamps3DShape {
		return
	}

	lamps := models.ComputeTubeVaseVoidLamps(plant, checkedDiagram)
	if len(lamps) == 0 {
		return
	}

	threejsStage := stager.GetThreejsStage()

	glassGeom := (&threejs.BufferGeometry{
		Name: fmt.Sprintf("%s Void Lamps Glass BufferGeometry", plant.Name),
	}).Stage(threejsStage)

	for idx, lamp := range lamps {
		meshData := models.BuildTubeVaseVoidLampMesh(lamp, 24)

		gBase := len(glassGeom.Vertices)
		for vi, v := range meshData.GlassVerts {
			glassGeom.Vertices = append(glassGeom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("%s VoidLamp %d Sphere V%d", plant.Name, idx, vi),
				X:    v[0], Y: v[1], Z: v[2],
			}).Stage(threejsStage))
		}
		for fi, f := range meshData.GlassFaces {
			glassGeom.Faces = append(glassGeom.Faces, (&threejs.Triangle{
				Name: fmt.Sprintf("%s VoidLamp %d Sphere F%d", plant.Name, idx, fi),
				V1:   gBase + f[0],
				V2:   gBase + f[1],
				V3:   gBase + f[2],
			}).Stage(threejsStage))
		}
	}

	intensity := plant.TubeVaseAbstract.VoidLampIntensity
	if intensity <= 0 {
		intensity = models.DefaultTubeVaseVoidLampIntensity
	}
	glassColor := voidLampWhiteHexColor(intensity)

	glassMesh := (&threejs.Mesh{
		Name:           fmt.Sprintf("%s Void Lamps Glass Mesh", plant.Name),
		BufferGeometry: glassGeom,
		MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
			Name:                 fmt.Sprintf("%s Void Lamps Glass Material", plant.Name),
			MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: glassColor},
			Transparent:          false,
			Opacity:              1.0,
		}).Stage(threejsStage),
	}).Stage(threejsStage)

	canvas.Meshs = append(canvas.Meshs, glassMesh)
}
