package lowtable

import (
	"fmt"
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

type tableSectionPlacement struct {
	loop    []expogeom.Pt2D
	legPts  []expogeom.Pt2D
	yBottom float64 // bottom of legs
	ySlab0  float64 // bottom of tabletop
	ySlab1  float64 // top of tabletop
}

type tableBuiltData struct {
	innerSection tableSectionPlacement
	extSections  []tableSectionPlacement
	legRadius    float64
	maxRadius    float64
	topY         float64
}

type TableMeshesResult struct {
	InnerGeom *threejs.BufferGeometry
	ExtGeom   *threejs.BufferGeometry
	LegsGeom  *threejs.BufferGeometry
	LegRadius float64
	MaxRadius float64
	TopY      float64
	InnerLoop []expogeom.Pt2D
}

func ComputeTableMeshes(stage3d *threejs.Stage, plant *models.PlantAbstract) *TableMeshesResult {
	t := computeTableData(plant)
	if t == nil {
		return nil
	}
	if stage3d == nil {
		stage3d = threejs.NewStage("table_meshes")
	}
	innerG, extG, legsG := buildTableGeometries(stage3d, t)
	return &TableMeshesResult{
		InnerGeom: innerG,
		ExtGeom:   extG,
		LegsGeom:  legsG,
		LegRadius: t.legRadius,
		MaxRadius: t.maxRadius,
		TopY:      t.topY,
		InnerLoop: t.innerSection.loop,
	}
}

func smoothClosedTableLoop(loop []expogeom.Pt2D, passes int) []expogeom.Pt2D {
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

func transformPts2D(pts []expogeom.Pt2D, rotRad, dx, dy float64) []expogeom.Pt2D {
	c, s := math.Cos(rotRad), math.Sin(rotRad)
	out := make([]expogeom.Pt2D, len(pts))
	for i, p := range pts {
		out[i] = expogeom.Pt2D{
			X: p.X*c - p.Y*s + dx,
			Y: p.X*s + p.Y*c + dy,
		}
	}
	return out
}

func computeTableData(plant *models.PlantAbstract) *tableBuiltData {
	if plant == nil || plant.TableAbstract == nil {
		return nil
	}
	ta := plant.TableAbstract
	profile := expogeom.ExtractFrontLineProfile(plant, ta.RadialRepetitions, ta.IsReverseChirality)
	if profile == nil {
		return nil
	}

	scale := math.Max(ta.Scale, 50.0)
	topThick := math.Max(ta.TableThickness*scale, 4.0)
	legH := math.Max(ta.LegsHeight*scale, 40.0)
	legR := math.Max(ta.LegRadius*scale, 4.0)

	const zeroRad = 1.8401 * math.Pi

	// 1. Central inner table
	rawInner := profile.BuildClosedPolarLoop(240, 0.0, 1.0, zeroRad, scale, nil)
	rawInner = smoothClosedTableLoop(rawInner, 3)
	innerLoop := expogeom.OffsetClosedLoopInward(rawInner, math.Max(0.0, ta.GapOffset*scale))

	legRing := expogeom.OffsetClosedLoopInward(innerLoop, math.Max(legR*1.2, ta.InnerLegInset*scale))
	var innerLegPts []expogeom.Pt2D
	if len(legRing) >= 3 {
		closedRing := append(append([]expogeom.Pt2D{}, legRing...), legRing[0])
		sampled := expogeom.ResamplePolylineUniform(closedRing, 200)
		// Match expo.ghx #379 Divide=20 indices 2, 9, 16 -> 10%, 45%, 80%
		innerLegPts = []expogeom.Pt2D{sampled[20], sampled[90], sampled[160]}
	}

	innerSec := tableSectionPlacement{
		loop:    innerLoop,
		legPts:  innerLegPts,
		yBottom: 0.0,
		ySlab0:  legH,
		ySlab1:  legH + topThick,
	}

	// 2. Crescent extension sections
	extCount := max(ta.ExtensionCount, 1)
	var extSections []tableSectionPlacement
	maxR := 120.0
	maxTopY := legH + topThick

	updateMaxR := func(pts []expogeom.Pt2D) {
		for _, p := range pts {
			r := math.Hypot(p.X, p.Y)
			if r > maxR {
				maxR = r
			}
		}
	}
	updateMaxR(innerLoop)

	for k := range extCount {
		crescents := profile.ExtractCrescentPetals(
			k,
			math.Max(ta.FirstCurveScale, 1.0005),
			math.Max(0.0, ta.TipFilletRadius*scale),
			math.Max(0.0, ta.GapOffset*scale),
			zeroRad,
			scale,
			nil,
		)
		for _, c := range crescents {
			if len(c.Loop) < 3 {
				continue
			}
			baseLegPts := expogeom.SampleInnerArcLegPoints(c.InnerArc, math.Max(legR*1.15, ta.ExtLegInset*scale))

			var loopT, legsT []expogeom.Pt2D
			var yBot, yS0, yS1 float64

			if ta.IsStackedMode {
				// Rotate extension k back to align over sector 0 and stack vertically
				rotBack := -float64(k) * profile.DeltaThetaRep
				yStack := float64(k) * (topThick + 2.0 + math.Max(0.0, ta.ExplosionOffset)*0.20*scale)
				loopT = transformPts2D(c.Loop, rotBack, 0, 0)
				legsT = transformPts2D(baseLegPts, rotBack, 0, 0)
				yBot = yStack
				yS0 = legH + yStack
				yS1 = legH + topThick + yStack
			} else {
				var dx, dy float64
				if ta.ExplosionOffset > 1e-5 && len(c.InnerArc) > 0 {
					mid := c.InnerArc[len(c.InnerArc)/2]
					ml := math.Hypot(mid.X, mid.Y)
					if ml > 1e-6 {
						disp := float64(k+1) * ta.ExplosionOffset * 0.30 * scale
						dx = (mid.X / ml) * disp
						dy = (mid.Y / ml) * disp
					}
				}
				loopT = transformPts2D(c.Loop, 0, dx, dy)
				legsT = transformPts2D(baseLegPts, 0, dx, dy)
				yBot = 0.0
				yS0 = legH
				yS1 = legH + topThick
			}

			updateMaxR(loopT)
			if yS1 > maxTopY {
				maxTopY = yS1
			}

			extSections = append(extSections, tableSectionPlacement{
				loop:    loopT,
				legPts:  legsT,
				yBottom: yBot,
				ySlab0:  yS0,
				ySlab1:  yS1,
			})
		}
	}

	return &tableBuiltData{
		innerSection: innerSec,
		extSections:  extSections,
		legRadius:    legR,
		maxRadius:    maxR,
		topY:         maxTopY,
	}
}

func buildTableGeometries(stage3d *threejs.Stage, t *tableBuiltData) (innerGeom, extGeom, legsGeom *threejs.BufferGeometry) {
	innerGeom = (&threejs.BufferGeometry{Name: "Table Inner Top Geom"}).Stage(stage3d)
	extGeom = (&threejs.BufferGeometry{Name: "Table Extensions Top Geom"}).Stage(stage3d)
	legsGeom = (&threejs.BufferGeometry{Name: "Table Legs Geom"}).Stage(stage3d)

	expogeom.AppendExtrudedXZSlab(stage3d, innerGeom, "InnerTop", t.innerSection.loop, t.innerSection.ySlab0, t.innerSection.ySlab1)
	for j, lp := range t.innerSection.legPts {
		expogeom.AppendVerticalCylinder(stage3d, legsGeom, fmt.Sprintf("InnerLeg%d", j), lp.X, lp.Y, t.innerSection.yBottom, t.innerSection.ySlab0, t.legRadius, 28)
	}

	for i, sec := range t.extSections {
		expogeom.AppendExtrudedXZSlab(stage3d, extGeom, fmt.Sprintf("ExtTop%d", i), sec.loop, sec.ySlab0, sec.ySlab1)
		for j, lp := range sec.legPts {
			expogeom.AppendVerticalCylinder(stage3d, legsGeom, fmt.Sprintf("Ext%dLeg%d", i, j), lp.X, lp.Y, sec.yBottom, sec.ySlab0, t.legRadius, 28)
		}
	}
	return
}

func GenerateTableOBJ(_ *models.Stager, plant *models.PlantAbstract) string {
	t := computeTableData(plant)
	if t == nil {
		return ""
	}
	tmpStage := threejs.NewStage("")
	innerG, extG, legsG := buildTableGeometries(tmpStage, t)
	return expogeom.WriteOBJ(
		fmt.Sprintf("Low Table %s (units: mm)", plant.Name),
		[]expogeom.NamedGeomPart{
			{Name: "Table_Inner_Top", Geom: innerG},
			{Name: "Table_Extension_Tops", Geom: extG},
			{Name: "Table_Cylindrical_Legs", Geom: legsG},
		},
	)
}

func GenerateTableSTL(_ *models.Stager, plant *models.PlantAbstract) string {
	t := computeTableData(plant)
	if t == nil {
		return ""
	}
	tmpStage := threejs.NewStage("")
	innerG, extG, legsG := buildTableGeometries(tmpStage, t)
	return expogeom.WriteSTL("Phylla_Table", []*threejs.BufferGeometry{innerG, extG, legsG})
}

func GenerateTable2DDXF(_ *models.Stager, plant *models.PlantAbstract) string {
	t := computeTableData(plant)
	if t == nil {
		return ""
	}
	var extLoops [][]expogeom.Pt2D
	var legCircles [][]expogeom.Pt2D

	for _, lp := range t.innerSection.legPts {
		if c := expogeom.MakeCircleLoop(lp.X, lp.Y, t.legRadius, 32); len(c) >= 3 {
			legCircles = append(legCircles, c)
		}
	}
	for _, sec := range t.extSections {
		extLoops = append(extLoops, sec.loop)
		for _, lp := range sec.legPts {
			if c := expogeom.MakeCircleLoop(lp.X, lp.Y, t.legRadius, 32); len(c) >= 3 {
				legCircles = append(legCircles, c)
			}
		}
	}

	return expogeom.Write2DDXF([]expogeom.DXFLayerLoops{
		{LayerName: "TABLE_INNER_TOP", ColorACI: 2, Loops: [][]expogeom.Pt2D{t.innerSection.loop}},
		{LayerName: "TABLE_EXTENSION_TOPS", ColorACI: 3, Loops: extLoops},
		{LayerName: "TABLE_LEG_LOCATIONS", ColorACI: 1, Loops: legCircles},
	})
}
