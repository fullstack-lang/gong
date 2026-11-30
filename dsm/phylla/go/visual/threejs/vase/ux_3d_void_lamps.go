package vase

import (
	"fmt"
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func voidLampGlowHexColor(intensity float64) string {
	// Map intensity in [0.05 .. 5.0] to a warm ~2850K architectural glass glow
	t := math.Max(0.0, math.Min(1.0, intensity/2.0))
	// Interpolate from soft warm amber (intensity -> 0) to radiant warm white (intensity >= 2.0)
	var r, g, b float64
	if intensity <= 1.0 {
		u := math.Max(0.0, math.Min(1.0, intensity))
		u = math.Pow(u, 0.65)
		r = 0.42 + 0.58*u
		g = 0.28 + 0.59*u
		b = 0.16 + 0.50*u
	} else {
		u := math.Max(0.0, math.Min(1.0, (intensity-1.0)/3.0))
		_ = t
		r = 1.0
		g = 0.87 + 0.11*u
		b = 0.66 + 0.26*u
	}
	clampByte := func(v float64) int {
		iv := int(math.Round(math.Max(0.0, math.Min(1.0, v)) * 255.0))
		return iv
	}
	return fmt.Sprintf("#%02x%02x%02x", clampByte(r), clampByte(g), clampByte(b))
}

func (u *ThreeJSStageUpdater) addTubeVaseVoidLamps(
	stager *models.Stager,
	plant *models.PlantAbstract,
	checkedDiagram *models.TubeVase3DDiagram,
	canvas *threejs.Canvas,
) {
	if plant == nil || plant.PlantType != models.TubeVase || plant.TubeVaseAbstract == nil {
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
	housingGeom := (&threejs.BufferGeometry{
		Name: fmt.Sprintf("%s Void Lamps Housing BufferGeometry", plant.Name),
	}).Stage(threejsStage)

	for idx, lamp := range lamps {
		meshData := models.BuildTubeVaseVoidLampMesh(lamp, 24)

		gBase := len(glassGeom.Vertices)
		for vi, v := range meshData.GlassVerts {
			glassGeom.Vertices = append(glassGeom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("%s VoidLamp %d Glass V%d", plant.Name, idx, vi),
				X:    v[0], Y: v[1], Z: v[2],
			}).Stage(threejsStage))
		}
		for fi, f := range meshData.GlassFaces {
			glassGeom.Faces = append(glassGeom.Faces, (&threejs.Triangle{
				Name: fmt.Sprintf("%s VoidLamp %d Glass F%d", plant.Name, idx, fi),
				V1:   gBase + f[0],
				V2:   gBase + f[1],
				V3:   gBase + f[2],
			}).Stage(threejsStage))
		}

		hBase := len(housingGeom.Vertices)
		for vi, v := range meshData.HousingVerts {
			housingGeom.Vertices = append(housingGeom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("%s VoidLamp %d Housing V%d", plant.Name, idx, vi),
				X:    v[0], Y: v[1], Z: v[2],
			}).Stage(threejsStage))
		}
		for fi, f := range meshData.HousingFaces {
			housingGeom.Faces = append(housingGeom.Faces, (&threejs.Triangle{
				Name: fmt.Sprintf("%s VoidLamp %d Housing F%d", plant.Name, idx, fi),
				V1:   hBase + f[0],
				V2:   hBase + f[1],
				V3:   hBase + f[2],
			}).Stage(threejsStage))
		}
	}

	intensity := plant.TubeVaseAbstract.VoidLampIntensity
	if intensity <= 0 {
		intensity = models.DefaultTubeVaseVoidLampIntensity
	}
	glassColor := voidLampGlowHexColor(intensity)

	glassMesh := (&threejs.Mesh{
		Name:           fmt.Sprintf("%s Void Lamps Glass Mesh", plant.Name),
		BufferGeometry: glassGeom,
		MeshMaterialBasic: (&threejs.MeshMaterialBasic{
			Name:                 fmt.Sprintf("%s Void Lamps Glass Material", plant.Name),
			MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: glassColor},
		}).Stage(threejsStage),
	}).Stage(threejsStage)

	housingMesh := (&threejs.Mesh{
		Name:           fmt.Sprintf("%s Void Lamps Housing Mesh", plant.Name),
		BufferGeometry: housingGeom,
		MeshPhysicalMaterial: (&threejs.MeshPhysicalMaterial{
			Name:                 fmt.Sprintf("%s Void Lamps Housing Material", plant.Name),
			MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#3a322d"},
			Transparent:          false,
			Opacity:              1.0,
		}).Stage(threejsStage),
	}).Stage(threejsStage)

	canvas.Meshs = append(canvas.Meshs, housingMesh, glassMesh)
}
