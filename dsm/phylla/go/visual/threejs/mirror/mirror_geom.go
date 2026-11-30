package mirror

import (
	"fmt"
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

type mirrorBuiltContours struct {
	coreLoop   []expogeom.Pt2D
	petalLoops [][]expogeom.Pt2D
	thickness  float64
	yLift      float64
	centerY    float64
	maxRadius  float64
}

type MirrorMeshesResult struct {
	CoreGeom              *threejs.BufferGeometry
	PetalsGeom            *threejs.BufferGeometry
	Thickness             float64
	YLift                 float64
	CenterY               float64
	MaxRadius             float64
	PetalCount            int
	UseDistinctPetalColor bool
}

func ComputeMirrorMeshes(stage3d *threejs.Stage, plant *models.PlantAbstract) *MirrorMeshesResult {
	m := computeMirrorContours(plant)
	if m == nil {
		return nil
	}
	if stage3d == nil {
		stage3d = threejs.NewStage("mirror_meshes")
	}
	coreG, petalsG := buildMirrorGeometries(stage3d, m)
	return &MirrorMeshesResult{
		CoreGeom:              coreG,
		PetalsGeom:            petalsG,
		Thickness:             m.thickness,
		YLift:                 m.yLift,
		CenterY:               m.centerY,
		MaxRadius:             m.maxRadius,
		PetalCount:            len(m.petalLoops),
		UseDistinctPetalColor: plant.MirrorAbstract.UseDistinctPetalColor,
	}
}

func smoothClosedLoop(loop []expogeom.Pt2D, passes int) []expogeom.Pt2D {
	n := len(loop)
	if n < 6 || passes <= 0 {
		return loop
	}
	curr := make([]expogeom.Pt2D, n)
	copy(curr, loop)
	next := make([]expogeom.Pt2D, n)
	for range passes {
		for i := range n {
			prev := curr[(i+n-1)%n]
			p := curr[i]
			nxt := curr[(i+1)%n]
			next[i] = expogeom.Pt2D{
				X: 0.25*prev.X + 0.50*p.X + 0.25*nxt.X,
				Y: 0.25*prev.Y + 0.50*p.Y + 0.25*nxt.Y,
			}
		}
		curr, next = next, curr
	}
	return expogeom.EnsureCCW(curr)
}

func computeMirrorContours(plant *models.PlantAbstract) *mirrorBuiltContours {
	if plant == nil || plant.MirrorAbstract == nil {
		return nil
	}
	ma := plant.MirrorAbstract
	profile := expogeom.ExtractFrontLineProfile(plant, ma.RadialRepetitions, ma.IsReverseChirality)
	if profile == nil {
		return nil
	}

	scale := math.Max(ma.Scale, 15.0)
	logA := math.Max(ma.LogScaleA, 0.1)
	logB := math.Max(ma.LogScaleB, 0.1)

	mapR := func(yNorm float64) float64 {
		v := logB*yNorm + 1.0
		if v <= 1e-6 {
			return 0.0
		}
		return logA * math.Log(v)
	}

	const zeroRad = 1.8401 * math.Pi
	rawCore := profile.BuildClosedPolarLoop(240, 0.0, 1.0, zeroRad, scale, mapR)
	rawCore = smoothClosedLoop(rawCore, 4)
	coreLoop := expogeom.OffsetClosedLoopInward(rawCore, math.Max(0.0, ma.GapOffset*scale))

	petalCount := max(ma.PetalCount, 1)
	var petalLoops [][]expogeom.Pt2D
	for k := range petalCount {
		crescents := profile.ExtractCrescentPetals(
			k,
			math.Max(ma.FirstCurveScale, 1.001),
			math.Max(0.0, ma.TipFilletRadius*scale),
			math.Max(0.0, ma.GapOffset*scale),
			zeroRad,
			scale,
			mapR,
		)
		for _, c := range crescents {
			if len(c.Loop) >= 3 {
				petalLoops = append(petalLoops, c.Loop)
			}
		}
	}

	minY := math.MaxFloat64
	maxY := -math.MaxFloat64
	maxR := 80.0
	updateBounds := func(pts []expogeom.Pt2D) {
		for _, p := range pts {
			if p.Y < minY {
				minY = p.Y
			}
			if p.Y > maxY {
				maxY = p.Y
			}
			r := math.Hypot(p.X, p.Y)
			if r > maxR {
				maxR = r
			}
		}
	}
	updateBounds(coreLoop)
	for _, pl := range petalLoops {
		updateBounds(pl)
	}
	if minY == math.MaxFloat64 {
		minY, maxY = -100, 100
	}
	yLift := 35.0 - minY
	centerY := yLift + 0.5*(minY+maxY)

	return &mirrorBuiltContours{
		coreLoop:   coreLoop,
		petalLoops: petalLoops,
		thickness:  math.Max(ma.Thickness*scale, 1.0),
		yLift:      yLift,
		centerY:    centerY,
		maxRadius:  maxR,
	}
}

func buildMirrorGeometries(stage3d *threejs.Stage, m *mirrorBuiltContours) (coreGeom, petalsGeom *threejs.BufferGeometry) {
	coreGeom = (&threejs.BufferGeometry{Name: "Mirror Core Geom"}).Stage(stage3d)
	petalsGeom = (&threejs.BufferGeometry{Name: "Mirror Petals Geom"}).Stage(stage3d)

	expogeom.AppendExtrudedXYPlate(stage3d, coreGeom, "MirrorCore", m.coreLoop, nil, 0.0, m.thickness, m.yLift)
	for i, pl := range m.petalLoops {
		expogeom.AppendExtrudedXYPlate(stage3d, petalsGeom, fmt.Sprintf("MirrorPetal%d", i), pl, nil, 0.0, m.thickness, m.yLift)
	}
	return
}

func GenerateMirrorOBJ(_ *models.Stager, plant *models.PlantAbstract) string {
	m := computeMirrorContours(plant)
	if m == nil {
		return ""
	}
	tmpStage := threejs.NewStage("")
	coreG, petalsG := buildMirrorGeometries(tmpStage, m)
	return expogeom.WriteOBJ(
		fmt.Sprintf("Mirror %s (units: mm)", plant.Name),
		[]expogeom.NamedGeomPart{
			{Name: "Mirror_Central_Core", Geom: coreG},
			{Name: "Mirror_Crescent_Petals", Geom: petalsG},
		},
	)
}

func GenerateMirrorSTL(_ *models.Stager, plant *models.PlantAbstract) string {
	m := computeMirrorContours(plant)
	if m == nil {
		return ""
	}
	tmpStage := threejs.NewStage("")
	coreG, petalsG := buildMirrorGeometries(tmpStage, m)
	return expogeom.WriteSTL("Phylla_Mirror", []*threejs.BufferGeometry{coreG, petalsG})
}

func GenerateMirror2DDXF(_ *models.Stager, plant *models.PlantAbstract) string {
	m := computeMirrorContours(plant)
	if m == nil {
		return ""
	}
	return expogeom.Write2DDXF([]expogeom.DXFLayerLoops{
		{LayerName: "MIRROR_CORE", ColorACI: 4, Loops: [][]expogeom.Pt2D{m.coreLoop}},
		{LayerName: "MIRROR_PETALS", ColorACI: 6, Loops: m.petalLoops},
	})
}
