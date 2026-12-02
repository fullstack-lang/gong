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

// IsFixedSofaCorner reports whether corner idx lies on the floor (Y = 0: corners 0, 1, 16, 17)
// or in the back of the sofa (Z = zBack: corners 16, 17, 18, 19).
// Floor and rear corners cannot be moved during anamorphic deformation.
func IsFixedSofaCorner(idx int) bool {
	switch idx {
	case 0, 1, 16, 17, 18, 19:
		return true
	default:
		return false
	}
}

var sofaAllMeshEdges = func() [][2]int {
	seen := make(map[[2]int]bool, 54)
	var edges [][2]int
	for _, tri := range sofaManifoldTriangles {
		for k := range 3 {
			u, v := tri[k], tri[(k+1)%3]
			if u > v {
				u, v = v, u
			}
			key := [2]int{u, v}
			if !seen[key] {
				seen[key] = true
				edges = append(edges, key)
			}
		}
	}
	return edges
}()

func segmentIntersectsTriangle(p0, p1, a, b, c Vec3) bool {
	const eps = 1e-5
	minSegX, maxSegX := math.Min(p0.X, p1.X)-eps, math.Max(p0.X, p1.X)+eps
	if math.Max(a.X, math.Max(b.X, c.X)) < minSegX || math.Min(a.X, math.Min(b.X, c.X)) > maxSegX {
		return false
	}
	minSegY, maxSegY := math.Min(p0.Y, p1.Y)-eps, math.Max(p0.Y, p1.Y)+eps
	if math.Max(a.Y, math.Max(b.Y, c.Y)) < minSegY || math.Min(a.Y, math.Min(b.Y, c.Y)) > maxSegY {
		return false
	}
	minSegZ, maxSegZ := math.Min(p0.Z, p1.Z)-eps, math.Max(p0.Z, p1.Z)+eps
	if math.Max(a.Z, math.Max(b.Z, c.Z)) < minSegZ || math.Min(a.Z, math.Min(b.Z, c.Z)) > maxSegZ {
		return false
	}

	dir := p1.Sub(p0)
	e1 := b.Sub(a)
	e2 := c.Sub(a)
	h := dir.Cross(e2)
	det := e1.Dot(h)
	if math.Abs(det) < 1e-9 {
		return false
	}
	invDet := 1.0 / det
	s := p0.Sub(a)
	u := invDet * s.Dot(h)
	if u < -1e-5 || u > 1.0+1e-5 {
		return false
	}
	q := s.Cross(e1)
	v := invDet * dir.Dot(q)
	if v < -1e-5 || u+v > 1.0+1e-5 {
		return false
	}
	t := invDet * e2.Dot(q)
	return t >= -1e-5 && t <= 1.0+1e-5
}

func meshHasSelfIntersection(pts [NumSofaCorners]Vec3) bool {
	vol6 := 0.0
	for _, tri := range sofaManifoldTriangles {
		a, b, c := pts[tri[0]], pts[tri[1]], pts[tri[2]]
		vol6 += a.Dot(b.Cross(c))
	}
	if vol6 <= 1e3 {
		return true
	}
	for _, e := range sofaAllMeshEdges {
		u, v := e[0], e[1]
		p0, p1 := pts[u], pts[v]
		for _, tri := range sofaManifoldTriangles {
			if u == tri[0] || u == tri[1] || u == tri[2] || v == tri[0] || v == tri[1] || v == tri[2] {
				continue
			}
			if segmentIntersectsTriangle(p0, p1, pts[tri[0]], pts[tri[1]], pts[tri[2]]) {
				return true
			}
		}
	}
	return false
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

	// Compute safe per-corner random ray scale offsets delta_i for the 14 movable corners (2..15) so that:
	//   P'_i = E + (1 + alpha * delta_i) * (P_i - E)
	// moves each movable corner along its exact right-eye sightline while keeping:
	//   - Floor corners (0, 1, 16, 17) and Rear corners (16, 17, 18, 19) strictly fixed (delta_i = 0)
	//   - Front < Mid < Rear depth ordering and Y' >= 0 (never sinking below the floor or poking behind zBack)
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

	nudgeNonZero := func(val, lo, hi float64) float64 {
		if math.Abs(val) >= 0.015 {
			return val
		}
		if -lo >= hi && lo <= -0.018 {
			return -0.018
		}
		if hi >= 0.018 {
			return 0.018
		}
		return val
	}

	var deltas [NumSofaCorners]float64
	// Floor corners (0, 1, 16, 17) and rear corners (16, 17, 18, 19) stay at deltas = 0.

	// Front upper inner corners (3, 4, 5, 6): bidirectional random displacement along eye ray
	maxFrontPos := math.Min(0.06, 0.35*(dzMid-dzFront)/math.Max(dzFront, 1.0))
	for _, idx := range []int{3, 4, 5, 6} {
		hi := maxPosUpper(base[idx].Y, maxFrontPos)
		lo := -0.26
		deltas[idx] = nudgeNonZero(lo+rng.Float64()*(hi-lo), lo, hi)
	}

	// Ensure intermediate plane (8..15) stays strictly behind front corners (0..7)
	// and strictly in front of the fixed rear plane (16..19 at z = zBack).
	maxFrontScale := 1.0
	for _, idx := range []int{0, 1, 3, 4, 5, 6} {
		maxFrontScale = math.Max(maxFrontScale, 1.0+deltas[idx])
	}
	seatClearance := math.Min(70.0, 0.30*(dzMid-dzFront))
	minMidScale := (maxFrontScale*dzFront + seatClearance) / math.Max(dzMid, 1.0)
	minMidDelta := math.Max(-0.20, minMidScale-1.0)

	minBackMargin := math.Min(40.0, 0.35*backT)
	maxMidPos := math.Max(0.0, (backT-minBackMargin)/math.Max(dzMid, 1.0))

	// Intermediate backrest-front inner corners (9, 10, 11, 12)
	for _, idx := range []int{9, 10, 11, 12} {
		hi := maxPosUpper(base[idx].Y, maxMidPos)
		lo := math.Min(minMidDelta, hi-0.02)
		deltas[idx] = nudgeNonZero(lo+rng.Float64()*(hi-lo), lo, hi)
	}

	// Compute minimum ray scale for outer armrest corners {7, 8} (left) and {2, 13} (right)
	// so outer L-shaped side walls maintain positive armrest width outside inner walls {5,6,9,10} and {3,4,11,12}.
	minArmMargin := math.Min(45.0, 0.35*armW)
	minDeltaOuterLeft := -0.26
	if rightEye.X-xArmInnerLeft > 10.0 {
		maxScaleInnerLeft := 0.0
		for _, idx := range []int{5, 6, 9, 10} {
			maxScaleInnerLeft = math.Max(maxScaleInnerLeft, 1.0+deltas[idx])
		}
		minScaleOuterLeft := (maxScaleInnerLeft*(rightEye.X-xArmInnerLeft) + minArmMargin) / (rightEye.X - xLeft)
		minDeltaOuterLeft = math.Max(-0.26, minScaleOuterLeft-1.0)
	}
	minDeltaOuterRight := -0.26
	if xArmInnerRight-rightEye.X > 10.0 {
		maxScaleInnerRight := 0.0
		for _, idx := range []int{3, 4, 11, 12} {
			maxScaleInnerRight = math.Max(maxScaleInnerRight, 1.0+deltas[idx])
		}
		minScaleOuterRight := (maxScaleInnerRight*(xArmInnerRight-rightEye.X) + minArmMargin) / (xRight - rightEye.X)
		minDeltaOuterRight = math.Max(-0.26, minScaleOuterRight-1.0)
	}

	// Intermediate backrest top corners (15 left, 14 right): keep >= outer armrest lower bound
	// so outer corners (8 left, 13 right) can stay <= (15, 14) without folding side diagonals 16-15 and 17-14
	{
		hi15 := maxPosUpper(base[15].Y, maxMidPos)
		lo15 := math.Min(hi15-0.02, math.Max(minMidDelta, minDeltaOuterLeft+0.02))
		deltas[15] = nudgeNonZero(lo15+rng.Float64()*(hi15-lo15), lo15, hi15)

		hi14 := maxPosUpper(base[14].Y, maxMidPos)
		lo14 := math.Min(hi14-0.02, math.Max(minMidDelta, minDeltaOuterRight+0.02))
		deltas[14] = nudgeNonZero(lo14+rng.Float64()*(hi14-lo14), lo14, hi14)
	}

	// Front outer armrest corners (7 left, 2 right), capped by maxFrontScale-1 so minMidScale stays valid
	frontOuterCap := math.Min(maxFrontPos, maxFrontScale-1.0)
	{
		hi7 := maxPosUpper(base[7].Y, frontOuterCap)
		lo7 := math.Min(hi7-0.02, minDeltaOuterLeft)
		deltas[7] = nudgeNonZero(lo7+rng.Float64()*(hi7-lo7), lo7, hi7)

		hi2 := maxPosUpper(base[2].Y, frontOuterCap)
		lo2 := math.Min(hi2-0.02, minDeltaOuterRight)
		deltas[2] = nudgeNonZero(lo2+rng.Float64()*(hi2-lo2), lo2, hi2)
	}

	// Intermediate outer armrest corners (8 left <= deltas[15], 13 right <= deltas[14])
	{
		hi8 := math.Min(maxPosUpper(base[8].Y, maxMidPos), deltas[15])
		lo8 := math.Min(hi8-0.015, math.Max(minMidDelta, minDeltaOuterLeft))
		deltas[8] = nudgeNonZero(lo8+rng.Float64()*(hi8-lo8), lo8, hi8)

		hi13 := math.Min(maxPosUpper(base[13].Y, maxMidPos), deltas[14])
		lo13 := math.Min(hi13-0.015, math.Max(minMidDelta, minDeltaOuterRight))
		deltas[13] = nudgeNonZero(lo13+rng.Float64()*(hi13-lo13), lo13, hi13)
	}

	evalAt := func(a float64) (pts [NumSofaCorners]Vec3) {
		for i := range NumSofaCorners {
			if a == 0.0 || IsFixedSofaCorner(i) {
				pts[i] = base[i]
			} else {
				scale := math.Max(0.08, 1.0+a*deltas[i])
				pts[i] = rightEye.Add(base[i].Sub(rightEye).Mul(scale))
			}
		}
		return pts
	}

	// Ensure self-intersection-free manifold across [0, 1] independent of alpha so deformation is purely linear in alpha
	for range 16 {
		if !meshHasSelfIntersection(evalAt(0.5)) && !meshHasSelfIntersection(evalAt(1.0)) && !meshHasSelfIntersection(evalAt(1.05)) {
			break
		}
		for i := range NumSofaCorners {
			if !IsFixedSofaCorner(i) {
				deltas[i] *= 0.85
			}
		}
	}

	deformed := evalAt(alpha)
	if alpha > 1.0 {
		curAlpha := alpha
		for range 16 {
			if !meshHasSelfIntersection(deformed) {
				break
			}
			curAlpha *= 0.85
			deformed = evalAt(curAlpha)
		}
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
