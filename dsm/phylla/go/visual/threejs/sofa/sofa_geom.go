package sofa

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

const (
	NumSofaCorners = 20
	mmPerMeter     = 1000.0

	// Anthropometric proportions for a standing spectator facing the sofa (-Z):
	// Eye height is ~93.6% of total stature (~1.61 m for a 1.72 m person),
	// and the right eye is offset by half the interpupillary distance (+32 mm along +X).
	spectatorEyeHeightRatio = 1.61 / 1.72
	spectatorRightEyeXMM    = 32.0
)

type Vec3 struct {
	X, Y, Z float64
}

func (a Vec3) Sub(b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Add(b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Mul(s float64) Vec3 {
	return Vec3{a.X * s, a.Y * s, a.Z * s}
}
func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		X: a.Y*b.Z - a.Z*b.Y,
		Y: a.Z*b.X - a.X*b.Z,
		Z: a.X*b.Y - a.Y*b.X,
	}
}
func (a Vec3) Len() float64 { return math.Sqrt(a.Dot(a)) }

// Canonical 36 outward-oriented triangles over the 20 sofa corners:
//   - 0..7:   8 corners on the Front face (z = zFront)
//   - 8..15:  8 corners on the Intermediate backrest-front face (z = zMid)
//   - 16..19: 4 corners on the Rear face (z = zBack)
var sofaManifoldTriangles = [][3]int{
	// 1. Front U-shaped 8-corner face (+Z)
	{0, 1, 4}, {0, 4, 5}, {0, 5, 6}, {0, 6, 7}, {1, 2, 3}, {1, 3, 4},
	// 2. Intermediate backrest-front 8-corner face (+Z)
	{8, 9, 15}, {9, 12, 15}, {12, 14, 15}, {12, 13, 14}, {9, 10, 11}, {9, 11, 12},
	// 3. Rear 4-corner face (-Z)
	{16, 19, 18}, {16, 18, 17},
	// 4. Bottom 4-corner face (-Y)
	{0, 16, 17}, {0, 17, 1},
	// 5. Seat top face (+Y)
	{5, 4, 11}, {5, 11, 10},
	// 6. Left armrest top face (+Y)
	{7, 6, 9}, {7, 9, 8},
	// 7. Right armrest top face (+Y)
	{3, 2, 13}, {3, 13, 12},
	// 8. Backrest top face (+Y)
	{15, 14, 18}, {15, 18, 19},
	// 9. Left armrest inner vertical face (+X)
	{5, 10, 9}, {5, 9, 6},
	// 10. Right armrest inner vertical face (-X)
	{4, 3, 12}, {4, 12, 11},
	// 11. Left outer L-shaped 6-corner side face (-X)
	{16, 0, 7}, {16, 7, 8}, {16, 8, 15}, {16, 15, 19},
	// 12. Right outer L-shaped 6-corner side face (+X)
	{17, 2, 1}, {17, 13, 2}, {17, 14, 13}, {17, 18, 14},
}

// 30 architectural boundary edges of the 12 polygonal faces of the sofa.
var sofaArchitecturalEdges = [][2]int{
	// Front 8-gon
	{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 7}, {7, 0},
	// Intermediate backrest-front 8-gon
	{8, 9}, {9, 10}, {10, 11}, {11, 12}, {12, 13}, {13, 14}, {14, 15}, {15, 8},
	// Rear 4-gon
	{16, 17}, {17, 18}, {18, 19}, {19, 16},
	// Connecting depth edges (front -> mid, front -> back, mid -> back)
	{7, 8}, {6, 9}, {5, 10}, {4, 11}, {3, 12}, {2, 13},
	{0, 16}, {1, 17}, {14, 18}, {15, 19},
}

type SofaMeshesResult struct {
	FlatBodyGeom  *threejs.BufferGeometry
	WeldedGeom    *threejs.BufferGeometry
	RaysGeom      *threejs.BufferGeometry
	WireframeGeom *threejs.BufferGeometry

	BaseCorners     [NumSofaCorners]Vec3
	DeformedCorners [NumSofaCorners]Vec3
	RightEye        Vec3
	MaxRadius       float64
	TopY            float64
	MinY            float64
	Deformation     float64
}

func rayTriangleHitParam(orig, dir, v0, v1, v2 Vec3) (t float64, hit bool) {
	const eps = 1e-7
	e1 := v1.Sub(v0)
	e2 := v2.Sub(v0)
	h := dir.Cross(e2)
	a := e1.Dot(h)
	if math.Abs(a) < eps {
		return 0, false
	}
	f := 1.0 / a
	s := orig.Sub(v0)
	u := f * s.Dot(h)
	if u < -1e-5 || u > 1.0+1e-5 {
		return 0, false
	}
	q := s.Cross(e1)
	v := f * dir.Dot(q)
	if v < -1e-5 || u+v > 1.0+1e-5 {
		return 0, false
	}
	t = f * e2.Dot(q)
	if t > eps {
		return t, true
	}
	return 0, false
}

func ComputeSofaData(plant *models.PlantAbstract) *SofaMeshesResult {
	if plant == nil || plant.SofaAbstract == nil {
		return nil
	}
	sa := plant.SofaAbstract

	width := math.Max(sa.Width, 0.80) * mmPerMeter
	depth := math.Max(sa.Depth, 0.45) * mmPerMeter
	seatH := math.Max(sa.SeatHeight, 0.15) * mmPerMeter
	armH := math.Max(sa.ArmrestHeight, seatH+30.0)
	if sa.ArmrestHeight*mmPerMeter > seatH+30.0 {
		armH = sa.ArmrestHeight * mmPerMeter
	}
	backH := math.Max(sa.BackrestHeight*mmPerMeter, armH+30.0)

	armW := math.Min(math.Max(sa.ArmrestWidth*mmPerMeter, 40.0), width*0.38)
	backT := math.Min(math.Max(sa.BackrestThickness*mmPerMeter, 50.0), depth*0.70)

	xLeft := -0.5 * width
	xRight := 0.5 * width
	xArmInnerLeft := xLeft + armW
	xArmInnerRight := xRight - armW

	zFront := 0.5 * depth
	zBack := -0.5 * depth
	zMid := zBack + backT

	specDist := math.Max(sa.SpectatorDistance, 0.80) * mmPerMeter
	specHeight := math.Max(sa.SpectatorHeight, 0.80) * mmPerMeter

	rightEye := Vec3{
		X: spectatorRightEyeXMM,
		Y: specHeight * spectatorEyeHeightRatio,
		Z: zFront + specDist,
	}

	var base [NumSofaCorners]Vec3
	// 8 corners on the Front face (z = zFront)
	base[0] = Vec3{xLeft, 0, zFront}
	base[1] = Vec3{xRight, 0, zFront}
	base[2] = Vec3{xRight, armH, zFront}
	base[3] = Vec3{xArmInnerRight, armH, zFront}
	base[4] = Vec3{xArmInnerRight, seatH, zFront}
	base[5] = Vec3{xArmInnerLeft, seatH, zFront}
	base[6] = Vec3{xArmInnerLeft, armH, zFront}
	base[7] = Vec3{xLeft, armH, zFront}

	// 8 corners on the Intermediate backrest-front face (z = zMid)
	base[8] = Vec3{xLeft, armH, zMid}
	base[9] = Vec3{xArmInnerLeft, armH, zMid}
	base[10] = Vec3{xArmInnerLeft, seatH, zMid}
	base[11] = Vec3{xArmInnerRight, seatH, zMid}
	base[12] = Vec3{xArmInnerRight, armH, zMid}
	base[13] = Vec3{xRight, armH, zMid}
	base[14] = Vec3{xRight, backH, zMid}
	base[15] = Vec3{xLeft, backH, zMid}

	// 4 corners on the Rear face (z = zBack)
	base[16] = Vec3{xLeft, 0, zBack}
	base[17] = Vec3{xRight, 0, zBack}
	base[18] = Vec3{xRight, backH, zBack}
	base[19] = Vec3{xLeft, backH, zBack}

	alpha := math.Max(0.0, sa.Deformation)
	seed := uint64(max(sa.RandomSeed, 1))
	rng := rand.New(rand.NewPCG(seed^0x9e3779b97f4a7c15, seed*0xbf58476d1ce4e5b9+1))

	// Compute safe per-corner random ray scale offsets delta_i so that:
	//   P'_i = E + (1 + alpha * delta_i) * (P_i - E)
	// moves every corner randomly along its exact right-eye sightline while keeping
	// front < mid < rear depth ordering and Y' >= 0 (never sinking below the floor).
	dzFront := rightEye.Z - zFront
	dzMid := rightEye.Z - zMid

	// Safe positive upper bound for upper corners so Y' stays above floor at alpha <= 1
	maxPosUpper := func(y0 float64, capVal float64) float64 {
		if rightEye.Y <= y0+10.0 {
			return capVal
		}
		// Ensure Y' = E_y - (1 + delta)*(E_y - y0) >= 25 mm at alpha = 1
		lim := (y0 - 25.0) / (rightEye.Y - y0)
		return math.Max(0.0, math.Min(capVal, lim))
	}

	var deltas [NumSofaCorners]float64

	// Front bottom corners (0, 1): move toward spectator along eye ray so Y' >= 0
	for _, idx := range []int{0, 1} {
		deltas[idx] = -0.02 - rng.Float64()*0.28 // [-0.30, -0.02]
	}

	// Front upper corners (2..7): bidirectional random displacement along eye ray
	maxFrontPos := math.Min(0.06, 0.35*(dzMid-dzFront)/math.Max(dzFront, 1.0))
	for idx := 2; idx <= 7; idx++ {
		hi := maxPosUpper(base[idx].Y, maxFrontPos)
		lo := -0.30
		deltas[idx] = lo + rng.Float64()*(hi-lo)
	}

	// Ensure intermediate plane stays strictly behind deformed front plane
	maxFrontScale := 1.0
	for idx := 0; idx <= 7; idx++ {
		maxFrontScale = math.Max(maxFrontScale, 1.0+math.Max(0.0, deltas[idx]))
	}
	minMidScale := (maxFrontScale*dzFront + 80.0) / math.Max(dzMid, 1.0)
	minMidDelta := math.Max(-0.08, minMidScale-1.0)

	// Intermediate backrest-front corners (8..15): bidirectional random displacement
	for idx := 8; idx <= 15; idx++ {
		hi := maxPosUpper(base[idx].Y, 0.24)
		lo := math.Min(minMidDelta, hi-0.02)
		deltas[idx] = lo + rng.Float64()*(hi-lo)
	}

	// Rear top corners (18, 19): random displacement keeping backrest thickness positive
	for _, pair := range [][2]int{{18, 14}, {19, 15}} {
		rearIdx, midIdx := pair[0], pair[1]
		lo := math.Max(0.01, deltas[midIdx]+0.02)
		hi := math.Max(lo+0.04, maxPosUpper(base[rearIdx].Y, 0.34))
		deltas[rearIdx] = lo + rng.Float64()*(hi-lo)
	}

	// Rear bottom corners (16, 17): initially negative/zero so Y' >= 0 (above floor),
	// then verified via exact raycast against deformed front-facing triangles so they never poke through!
	for _, idx := range []int{16, 17} {
		deltas[idx] = -0.01 - rng.Float64()*0.14 // [-0.15, -0.01]
	}

	var deformed [NumSofaCorners]Vec3
	applyDeformation := func() {
		for i := range NumSofaCorners {
			if alpha == 0.0 {
				deformed[i] = base[i]
			} else {
				scale := math.Max(0.08, 1.0+alpha*deltas[i])
				deformed[i] = rightEye.Add(base[i].Sub(rightEye).Mul(scale))
			}
		}
	}
	applyDeformation()

	if alpha > 0.0 {
		// Verify that hidden rear-bottom corners (16, 17) stay strictly behind all front-facing triangles along their sightline from E
		frontFaceTriCount := 24 // triangles 0..23 are the front, backrest-front, bottom/top/seat/armrest caps; check front-facing ones
		_ = frontFaceTriCount
		adjusted := false
		for _, rearIdx := range []int{16, 17} {
			rayDir := base[rearIdx].Sub(rightEye) // t = 1 at base[rearIdx], t = s_rear at deformed[rearIdx]
			minFrontHitT := math.MaxFloat64
			for _, tri := range sofaManifoldTriangles {
				if tri[0] == rearIdx || tri[1] == rearIdx || tri[2] == rearIdx {
					continue
				}
				a, b, c := deformed[tri[0]], deformed[tri[1]], deformed[tri[2]]
				n := b.Sub(a).Cross(c.Sub(a))
				// Front-facing relative to spectator's right eye
				if rightEye.Sub(a).Dot(n) <= 0 {
					continue
				}
				if tHit, ok := rayTriangleHitParam(rightEye, rayDir, a, b, c); ok {
					if tHit < minFrontHitT {
						minFrontHitT = tHit
					}
				}
			}
			curScale := 1.0 + alpha*deltas[rearIdx]
			if minFrontHitT < math.MaxFloat64 && curScale < minFrontHitT+0.04 {
				safeScale := minFrontHitT + 0.04
				deformed[rearIdx] = rightEye.Add(rayDir.Mul(safeScale))
				adjusted = true
			}
		}
		_ = adjusted
	}

	maxR := 400.0
	topY := backH
	minY := 0.0
	for i := range NumSofaCorners {
		p := deformed[i]
		r := math.Hypot(p.X, p.Z)
		if r > maxR {
			maxR = r
		}
		if p.Y > topY {
			topY = p.Y
		}
		if p.Y < minY {
			minY = p.Y
		}
	}

	return &SofaMeshesResult{
		BaseCorners:     base,
		DeformedCorners: deformed,
		RightEye:        rightEye,
		MaxRadius:       maxR,
		TopY:            topY,
		MinY:            minY,
		Deformation:     alpha,
	}
}

func appendRodSegment(stage *threejs.Stage, geom *threejs.BufferGeometry, name string, p0, p1 Vec3, radius float64, sides int) {
	d := p1.Sub(p0)
	length := d.Len()
	if length < 1e-4 {
		return
	}
	dir := d.Mul(1.0 / length)
	up := Vec3{0, 1, 0}
	if math.Abs(dir.Y) > 0.92 {
		up = Vec3{1, 0, 0}
	}
	u := dir.Cross(up)
	u = u.Mul(1.0 / u.Len())
	v := dir.Cross(u)
	v = v.Mul(1.0 / v.Len())

	n := max(sides, 4)
	b0 := len(geom.Vertices)
	for i := range n {
		ang := float64(i) * 2.0 * math.Pi / float64(n)
		off := u.Mul(radius * math.Cos(ang)).Add(v.Mul(radius * math.Sin(ang)))
		pt := p0.Add(off)
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s A%d", name, i),
			X:    pt.X, Y: pt.Y, Z: pt.Z,
		}).Stage(stage))
	}
	b1 := len(geom.Vertices)
	for i := range n {
		ang := float64(i) * 2.0 * math.Pi / float64(n)
		off := u.Mul(radius * math.Cos(ang)).Add(v.Mul(radius * math.Sin(ang)))
		pt := p1.Add(off)
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s B%d", name, i),
			X:    pt.X, Y: pt.Y, Z: pt.Z,
		}).Stage(stage))
	}
	for i := range n {
		ni := (i + 1) % n
		geom.Faces = append(geom.Faces,
			(&threejs.Triangle{Name: fmt.Sprintf("%s F1_%d", name, i), V1: b0 + i, V2: b0 + ni, V3: b1 + ni}).Stage(stage),
			(&threejs.Triangle{Name: fmt.Sprintf("%s F2_%d", name, i), V1: b0 + i, V2: b1 + ni, V3: b1 + i}).Stage(stage),
		)
	}
}

func ComputeSofaMeshes(stage3d *threejs.Stage, plant *models.PlantAbstract) *SofaMeshesResult {
	res := ComputeSofaData(plant)
	if res == nil {
		return nil
	}
	if stage3d == nil {
		stage3d = threejs.NewStage("sofa_meshes")
	}

	// 1. Flat-shaded BufferGeometry (per-triangle vertices for crisp facet shading in Three.js)
	flatGeom := (&threejs.BufferGeometry{Name: "Sofa Flat Body Geom"}).Stage(stage3d)
	for tIdx, tri := range sofaManifoldTriangles {
		vBase := len(flatGeom.Vertices)
		for k := range 3 {
			c := res.DeformedCorners[tri[k]]
			flatGeom.Vertices = append(flatGeom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("SofaTri%d_V%d", tIdx, k),
				X:    c.X, Y: c.Y, Z: c.Z,
			}).Stage(stage3d))
		}
		flatGeom.Faces = append(flatGeom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("SofaTri%d", tIdx),
			V1:   vBase, V2: vBase + 1, V3: vBase + 2,
		}).Stage(stage3d))
	}

	// 2. Watertight welded 20-vertex BufferGeometry (exact 20 corners & 36 manifold triangles for Blender / STL / OBJ)
	weldedStage := threejs.NewStage("sofa_welded")
	weldedGeom := (&threejs.BufferGeometry{Name: "Sofa Welded 20-Corner Geom"}).Stage(weldedStage)
	for i, c := range res.DeformedCorners {
		weldedGeom.Vertices = append(weldedGeom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("SofaCorner%02d", i),
			X:    c.X, Y: c.Y, Z: c.Z,
		}).Stage(weldedStage))
	}
	for tIdx, tri := range sofaManifoldTriangles {
		weldedGeom.Faces = append(weldedGeom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("SofaWeldedTri%02d", tIdx),
			V1:   tri[0], V2: tri[1], V3: tri[2],
		}).Stage(weldedStage))
	}

	// 3. 20 Sightlines from Spectator Right Eye through each Sofa corner (extended slightly past the corner to show ray continuation)
	raysGeom := (&threejs.BufferGeometry{Name: "Sofa Spectator Sightlines Geom"}).Stage(stage3d)
	for i := range NumSofaCorners {
		baseEnd := res.BaseCorners[i]
		defEnd := res.DeformedCorners[i]
		// Extend ray from rightEye to whichever of baseEnd or defEnd is further from rightEye (+8% visual tail)
		dBase := baseEnd.Sub(res.RightEye)
		dDef := defEnd.Sub(res.RightEye)
		farVec := dBase
		if dDef.Len() > dBase.Len() {
			farVec = dDef
		}
		rayTip := res.RightEye.Add(farVec.Mul(1.06))
		appendRodSegment(stage3d, raysGeom, fmt.Sprintf("Ray%02d", i), res.RightEye, rayTip, 2.2, 5)
	}

	// 4. Classical undeformed 30-edge wireframe for side-by-side optical comparison
	wireGeom := (&threejs.BufferGeometry{Name: "Sofa Classical Wireframe Geom"}).Stage(stage3d)
	for eIdx, edge := range sofaArchitecturalEdges {
		appendRodSegment(stage3d, wireGeom, fmt.Sprintf("BaseEdge%02d", eIdx), res.BaseCorners[edge[0]], res.BaseCorners[edge[1]], 3.2, 6)
	}

	res.FlatBodyGeom = flatGeom
	res.WeldedGeom = weldedGeom
	res.RaysGeom = raysGeom
	res.WireframeGeom = wireGeom
	return res
}

func GenerateSofaOBJ(_ *models.Stager, plant *models.PlantAbstract) string {
	res := ComputeSofaMeshes(nil, plant)
	if res == nil {
		return ""
	}
	return expogeom.WriteOBJ(
		fmt.Sprintf("Anamorphic Sofa %s (units: mm)", plant.Name),
		[]expogeom.NamedGeomPart{
			{Name: "Sofa_20Corner_Body", Geom: res.WeldedGeom},
		},
	)
}

func GenerateSofaSTL(_ *models.Stager, plant *models.PlantAbstract) string {
	res := ComputeSofaMeshes(nil, plant)
	if res == nil {
		return ""
	}
	return expogeom.WriteSTL("Phylla_Sofa", []*threejs.BufferGeometry{res.WeldedGeom})
}

func GenerateSofa2DDXF(_ *models.Stager, plant *models.PlantAbstract) string {
	res := ComputeSofaData(plant)
	if res == nil {
		return ""
	}
	// Export front 8-corner profile, intermediate backrest 8-corner profile, and rear 4-corner profile (XY in mm)
	frontLoop := make([]expogeom.Pt2D, 8)
	for i := range 8 {
		frontLoop[i] = expogeom.Pt2D{X: res.DeformedCorners[i].X, Y: res.DeformedCorners[i].Y}
	}
	midLoop := make([]expogeom.Pt2D, 8)
	for i := range 8 {
		midLoop[i] = expogeom.Pt2D{X: res.DeformedCorners[8+i].X, Y: res.DeformedCorners[8+i].Y}
	}
	backLoop := make([]expogeom.Pt2D, 4)
	for i := range 4 {
		backLoop[i] = expogeom.Pt2D{X: res.DeformedCorners[16+i].X, Y: res.DeformedCorners[16+i].Y}
	}
	return expogeom.Write2DDXF([]expogeom.DXFLayerLoops{
		{LayerName: "SOFA_FRONT_8_CORNERS", ColorACI: 2, Loops: [][]expogeom.Pt2D{frontLoop}},
		{LayerName: "SOFA_BACKREST_8_CORNERS", ColorACI: 3, Loops: [][]expogeom.Pt2D{midLoop}},
		{LayerName: "SOFA_REAR_4_CORNERS", ColorACI: 1, Loops: [][]expogeom.Pt2D{backLoop}},
	})
}
