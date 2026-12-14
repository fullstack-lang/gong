package stool

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	abstract_stool "github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/stool"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/cylinder"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

const (
	cncTetonCircleSegments = 24
	cncTetonAnglePhaseRad  = 0.0173
)

// StoolCNCStackResult holds the complete multi-stool CNC trunk carving assembly,
// with each stool's seat caps topologically perforated and stitched to the vertical
// sacrificial solidarity tétons so the stacked assembly is a true watertight 2-manifold.
type StoolCNCStackResult struct {
	StoolCount       int
	RadialReps       int
	SingleStoolRes   *StoolGeometriesResult
	SeatGeoms        []*threejs.BufferGeometry
	LegsGeoms        []*threejs.BufferGeometry
	BaseStoolGeom    *threejs.BufferGeometry
	UpperStoolsGeom  *threejs.BufferGeometry
	TetonsGeom       *threejs.BufferGeometry
	CombinedStackGeom *threejs.BufferGeometry

	CarvingPitchYMM     float64
	DryStackPitchYMM    float64
	CarvingGapYMM       float64
	GrowthThetaStepRad  float64
	TetonRadiusMM       float64
	TetonHeightMM       float64
	HasActiveTetons     bool
	MaxFinishedRadiusMM float64
	RawTrunkRadiusMM    float64
	TotalCarvedHeightMM float64

	Insights models.StoolCNCInsights
}

func rotPt2D(p pt2D, angleRad float64) pt2D {
	c, s := math.Cos(angleRad), math.Sin(angleRad)
	return pt2D{
		X: p.X*c - p.Z*s,
		Z: p.X*s + p.Z*c,
	}
}

func rotLoop2D(loop []pt2D, angleRad float64) []pt2D {
	c, s := math.Cos(angleRad), math.Sin(angleRad)
	out := make([]pt2D, len(loop))
	for i, p := range loop {
		out[i] = pt2D{
			X: p.X*c - p.Z*s,
			Z: p.X*s + p.Z*c,
		}
	}
	return out
}

// crossUV computes the 2D cross product (b - a) x (c - a) in right-handed horizontal plane
// coordinates (u = X, v = -Z), whose +normal in Three.js (X, Y, Z) is +Y (up).
func crossUV(a, b, c pt2D) float64 {
	abU, abV := b.X-a.X, (-b.Z)-(-a.Z)
	acU, acV := c.X-a.X, (-c.Z)-(-a.Z)
	return abU*acV - abV*acU
}

func signedAreaUV(loop []pt2D) float64 {
	n := len(loop)
	if n < 3 {
		return 0
	}
	var sum float64
	for i := range n {
		nxt := loop[(i+1)%n]
		u0, v0 := loop[i].X, -loop[i].Z
		u1, v1 := nxt.X, -nxt.Z
		sum += u0*v1 - v0*u1
	}
	return 0.5 * sum
}

func pointInTriangleUV(p, a, b, c pt2D) bool {
	c1 := crossUV(a, b, p)
	c2 := crossUV(b, c, p)
	c3 := crossUV(c, a, p)
	const eps = -1e-9
	return c1 >= eps && c2 >= eps && c3 >= eps
}

func pointInPolyXZ(q pt2D, poly []pt2D) bool {
	n := len(poly)
	if n < 3 {
		return false
	}
	inside := false
	j := n - 1
	for i := range n {
		pi, pj := poly[i], poly[j]
		if ((pi.Z > q.Z) != (pj.Z > q.Z)) &&
			(q.X < (pj.X-pi.X)*(q.Z-pi.Z)/(pj.Z-pi.Z)+pi.X) {
			inside = !inside
		}
		j = i
	}
	return inside
}

func minDistToPolyEdgesXZ(q pt2D, poly []pt2D) float64 {
	n := len(poly)
	if n == 0 {
		return 0
	}
	best := math.MaxFloat64
	for i := range n {
		a := poly[i]
		b := poly[(i+1)%n]
		dx, dz := b.X-a.X, b.Z-a.Z
		lSq := dx*dx + dz*dz
		t := 0.0
		if lSq > 1e-18 {
			t = math.Max(0.0, math.Min(1.0, ((q.X-a.X)*dx+(q.Z-a.Z)*dz)/lSq))
		}
		d := math.Hypot(q.X-(a.X+t*dx), q.Z-(a.Z+t*dz))
		if d < best {
			best = d
		}
	}
	return best
}

func signedClearanceInsidePolyXZ(q pt2D, poly []pt2D) float64 {
	d := minDistToPolyEdgesXZ(q, poly)
	if pointInPolyXZ(q, poly) {
		return d
	}
	return -d
}

func signedClearanceOutsidePolyXZ(q pt2D, poly []pt2D) float64 {
	if len(poly) < 3 {
		return math.MaxFloat64
	}
	d := minDistToPolyEdgesXZ(q, poly)
	if !pointInPolyXZ(q, poly) {
		return d
	}
	return -d
}

func dedupClosedLoopXZ(pts []pt2D) []pt2D {
	out := make([]pt2D, 0, len(pts))
	for _, p := range pts {
		if len(out) == 0 || dist2D(out[len(out)-1], p) > 1e-5 {
			out = append(out, p)
		}
	}
	if len(out) > 2 && dist2D(out[0], out[len(out)-1]) <= 1e-5 {
		out = out[:len(out)-1]
	}
	return out
}

// makeTetonCircleCCWUV builds a regular S-gon circle centered at (cx, cz) with radius r,
// oriented strictly CCW in (u = X, v = -Z).
func makeTetonCircleCCWUV(center pt2D, radius float64, segments int) []pt2D {
	if radius <= 1e-6 || segments < 8 {
		return nil
	}
	pts := make([]pt2D, segments)
	for j := range segments {
		alpha := cncTetonAnglePhaseRad + float64(j)*2.0*math.Pi/float64(segments)
		pts[j] = pt2D{
			X: center.X + radius*math.Cos(alpha),
			Z: center.Z - radius*math.Sin(alpha),
		}
	}
	return pts
}

// earClipSimpleCCWUV ear-clips a strictly simple (hole-free, duplicate-free) CCW polygon in (u=X, v=-Z)
// into exactly len(poly)-2 positive-area triangles without dropping or altering any vertex.
func earClipSimpleCCWUV(poly []pt2D) [][3]int {
	n := len(poly)
	if n < 3 {
		return nil
	}
	idxList := make([]int, n)
	for i := range n {
		idxList[i] = i
	}

	tris := make([][3]int, 0, n-2)
	guard := 0
	maxGuard := n * n * 2

	for len(idxList) > 3 && guard < maxGuard {
		guard++
		m := len(idxList)
		earFound := false

		for pass := range 2 {
			areaEps := 1e-9
			if pass == 1 {
				areaEps = 1e-13
			}
			for k := range m {
				iPrev := idxList[(k+m-1)%m]
				iCurr := idxList[k]
				iNext := idxList[(k+1)%m]
				a, b, c := poly[iPrev], poly[iCurr], poly[iNext]

				if crossUV(a, b, c) <= areaEps {
					continue
				}

				hasInside := false
				for j := range m {
					ij := idxList[j]
					if ij == iPrev || ij == iCurr || ij == iNext {
						continue
					}
					if pointInTriangleUV(poly[ij], a, b, c) {
						hasInside = true
						break
					}
				}
				if !hasInside {
					tris = append(tris, [3]int{iPrev, iCurr, iNext})
					idxList = append(idxList[:k], idxList[k+1:]...)
					earFound = true
					break
				}
			}
			if earFound {
				break
			}
		}

		if !earFound {
			bestK := 0
			bestArea := -math.MaxFloat64
			for k := range m {
				iPrev := idxList[(k+m-1)%m]
				iCurr := idxList[k]
				iNext := idxList[(k+1)%m]
				if ar := crossUV(poly[iPrev], poly[iCurr], poly[iNext]); ar > bestArea {
					bestArea = ar
					bestK = k
				}
			}
			iPrev := idxList[(bestK+m-1)%m]
			iCurr := idxList[bestK]
			iNext := idxList[(bestK+1)%m]
			tris = append(tris, [3]int{iPrev, iCurr, iNext})
			idxList = append(idxList[:bestK], idxList[bestK+1:]...)
		}
	}

	if len(idxList) == 3 {
		tris = append(tris, [3]int{idxList[0], idxList[1], idxList[2]})
	}
	return tris
}

// triangulateCapWithHolesExact triangulates an outer planar seat ring with K circular téton hole loops
// via duplicate-free radial sector wedges around the seat center, preserving exact bitwise-identical
// pt2D coordinates on every outer and hole vertex and guaranteeing count==1 on every directed half-edge.
func triangulateCapWithHolesExact(outer []pt2D, holesCCW [][]pt2D) ([]pt2D, [][3]int) {
	if len(outer) < 3 {
		return nil, nil
	}
	outerCCW := make([]pt2D, len(outer))
	if signedAreaUV(outer) >= 0 {
		copy(outerCCW, outer)
	} else {
		for i := range outer {
			outerCCW[i] = outer[len(outer)-1-i]
		}
	}

	if len(holesCCW) == 0 {
		return outerCCW, earClipSimpleCCWUV(outerCCW)
	}

	var sumX, sumZ float64
	for _, p := range outerCCW {
		sumX += p.X
		sumZ += p.Z
	}
	ctr := pt2D{X: sumX / float64(len(outerCCW)), Z: sumZ / float64(len(outerCCW))}

	type sectorHole struct {
		loop   []pt2D // strictly CCW in (u=X, v=-Z)
		angUV  float64
		jIn    int
		jOut   int
		iOuter int
	}

	N := len(outerCCW)
	sholes := make([]sectorHole, 0, len(holesCCW))
	for _, h := range holesCCW {
		if len(h) < 4 {
			continue
		}
		hLoop := make([]pt2D, len(h))
		if signedAreaUV(h) >= 0 {
			copy(hLoop, h)
		} else {
			for i := range h {
				hLoop[i] = h[len(h)-1-i]
			}
		}
		var hx, hz float64
		for _, p := range hLoop {
			hx += p.X
			hz += p.Z
		}
		hx /= float64(len(hLoop))
		hz /= float64(len(hLoop))
		ang := math.Atan2(-(hz - ctr.Z), hx-ctr.X)
		if ang < 0 {
			ang += 2.0 * math.Pi
		}

		S := len(hLoop)
		jIn := 0
		bestInD := math.MaxFloat64
		for j, p := range hLoop {
			if d := dist2D(p, ctr); d < bestInD {
				bestInD = d
				jIn = j
			}
		}
		jOut := (jIn + S/2) % S

		iBest := 0
		bestOutD := math.MaxFloat64
		for i, op := range outerCCW {
			if d := dist2D(op, hLoop[jOut]); d < bestOutD {
				bestOutD = d
				iBest = i
			}
		}

		sholes = append(sholes, sectorHole{
			loop:   hLoop,
			angUV:  ang,
			jIn:    jIn,
			jOut:   jOut,
			iOuter: iBest,
		})
	}

	if len(sholes) == 0 {
		return outerCCW, earClipSimpleCCWUV(outerCCW)
	}

	sort.Slice(sholes, func(a, b int) bool { return sholes[a].angUV < sholes[b].angUV })

	// Accumulate a single shared vertex pool + triangle list across all radial wedges.
	var allPts []pt2D
	var allTris [][3]int

	emitWedge := func(wedge []pt2D) {
		wTris := earClipSimpleCCWUV(wedge)
		base := len(allPts)
		allPts = append(allPts, wedge...)
		for _, t := range wTris {
			allTris = append(allTris, [3]int{base + t[0], base + t[1], base + t[2]})
		}
	}

	K := len(sholes)
	if K == 1 {
		sh := sholes[0]
		S := len(sh.loop)
		iOpp := (sh.iOuter + N/2) % N

		// Wedge 0: ctr -> jIn -> (decreasing to jOut) -> iOuter -> (increasing to iOpp)
		var w0 []pt2D
		w0 = append(w0, ctr)
		for j := sh.jIn; ; j = (j - 1 + S) % S {
			w0 = append(w0, sh.loop[j])
			if j == sh.jOut {
				break
			}
		}
		for i := sh.iOuter; ; i = (i + 1) % N {
			w0 = append(w0, outerCCW[i])
			if i == iOpp {
				break
			}
		}
		emitWedge(w0)

		// Wedge 1: ctr -> iOpp -> (increasing to iOuter) -> jOut -> (decreasing to jIn)
		var w1 []pt2D
		w1 = append(w1, ctr)
		for i := iOpp; ; i = (i + 1) % N {
			w1 = append(w1, outerCCW[i])
			if i == sh.iOuter {
				break
			}
		}
		for j := sh.jOut; ; j = (j - 1 + S) % S {
			w1 = append(w1, sh.loop[j])
			if j == sh.jIn {
				break
			}
		}
		emitWedge(w1)
		return allPts, allTris
	}

	for k := range K {
		shA := sholes[k]
		shB := sholes[(k+1)%K]
		SA := len(shA.loop)
		SB := len(shB.loop)

		var w []pt2D
		w = append(w, ctr)
		for j := shA.jIn; ; j = (j - 1 + SA) % SA {
			w = append(w, shA.loop[j])
			if j == shA.jOut {
				break
			}
		}
		for i := shA.iOuter; ; i = (i + 1) % N {
			w = append(w, outerCCW[i])
			if i == shB.iOuter {
				break
			}
		}
		for j := shB.jOut; ; j = (j - 1 + SB) % SB {
			w = append(w, shB.loop[j])
			if j == shB.jIn {
				break
			}
		}
		emitWedge(w)
	}

	return allPts, allTris
}

// buildGrasshopperSeatSmoothRows computes the smooth outer rows [0 .. numSmoothRows-1] of a Grasshopper seat,
// where row 0 lies on topY (flat top perimeter inside top fillet) and the last row lies on botY (SeatBottomRing).
func buildGrasshopperSeatSmoothRows(
	res *grasshopperContoursResult,
	deltaTheta float64,
	deltaY float64,
) (rows [][]pt2D, rowYs []float64) {
	if res == nil || len(res.SeatTopRing) < 3 || len(res.SeatTopRing) != len(res.SeatBottomRing) {
		return nil, nil
	}

	N := len(res.SeatTopRing)
	cosO, sinO := math.Cos(deltaTheta), math.Sin(deltaTheta)
	topRing := make([]pt2D, N)
	botRing := make([]pt2D, N)
	minTopR := math.MaxFloat64
	for i := range N {
		tp := res.SeatTopRing[i]
		bp := res.SeatBottomRing[i]
		topRing[i] = pt2D{X: tp.X*cosO - tp.Z*sinO, Z: tp.X*sinO + tp.Z*cosO}
		botRing[i] = pt2D{X: bp.X*cosO - bp.Z*sinO, Z: bp.X*sinO + bp.Z*cosO}
		if r := math.Hypot(topRing[i].X, topRing[i].Z); r < minTopR {
			minTopR = r
		}
	}

	topY := res.StoolTopHeight + deltaY
	botY := res.SeatBottomY + deltaY
	seatH := topY - botY
	if seatH <= 1e-6 {
		return nil, nil
	}

	normals2D := polylineNormalsOutward(topRing, pt2D{}, false)
	for _, idx := range []int{0, N - 1} {
		prev := (idx - 1 + N) % N
		next := (idx + 1) % N
		tx := topRing[next].X - topRing[prev].X
		tz := topRing[next].Z - topRing[prev].Z
		if l := math.Hypot(tx, tz); l > 1e-12 {
			nx, nz := tz/l, -tx/l
			if nx*topRing[idx].X+nz*topRing[idx].Z < 0 {
				nx, nz = -nx, -nz
			}
			normals2D[idx] = pt2D{X: nx, Z: nz}
		}
	}

	rf := math.Max(0.0, res.SeatFilletR)
	rf = math.Min(rf, 0.42*seatH)
	rf = math.Min(rf, 0.25*minTopR)

	numFilletRows := 0
	if rf > 1e-4 {
		numFilletRows = ghSeatFilletRows
	}

	if numFilletRows == 0 {
		rows = append(rows, topRing, botRing)
		rowYs = append(rowYs, topY, botY)
		return rows, rowYs
	}

	gammas := make([]float64, N)
	tanBetas := make([]float64, N)
	dInsets := make([]float64, N)
	maxRatio := 1.0
	for i := range N {
		dx := botRing[i].X - topRing[i].X
		dz := botRing[i].Z - topRing[i].Z
		w := dx*normals2D[i].X + dz*normals2D[i].Z
		tb := w / seatH
		beta := math.Atan(tb)
		gamma := 0.5*math.Pi - beta
		if gamma < 0.05 {
			gamma = 0.05
		}
		if gamma > math.Pi-0.05 {
			gamma = math.Pi - 0.05
		}
		gammas[i] = gamma
		tanBetas[i] = tb
		dInsets[i] = rf * math.Tan(0.5*gamma)
		drop := rf * (1.0 - math.Cos(gamma))
		if drop > 0.45*seatH {
			if r := (0.45 * seatH) / drop; r < maxRatio {
				maxRatio = r
			}
		}
	}
	if maxRatio < 1.0 {
		rf *= maxRatio
		for i := range N {
			dInsets[i] *= maxRatio
		}
	}

	// Row s=0 has constant Y = topY; intermediate fillet rows s=1..numFilletRows can vary slightly in Y per vertex i,
	// so we also support per-vertex Y via appendGrasshopperSeatWithTetonHoles below!
	_ = gammas
	_ = tanBetas

	// Note: for s >= 1, dropY = rf*(1 - cos(frac*gammas[i])) depends on i!
	// Therefore only row 0 (frac == 0 -> dropY == 0 -> Y == topY) and the bottom row (Y == botY) are planar.
	// Return row 0 (flat top cap boundary) and botRing (flat bottom cap boundary) here for exact hole placement.
	row0 := make([]pt2D, N)
	for i := range N {
		row0[i] = pt2D{
			X: topRing[i].X - dInsets[i]*normals2D[i].X,
			Z: topRing[i].Z - dInsets[i]*normals2D[i].Z,
		}
	}
	return [][]pt2D{row0, botRing}, []float64{topY, botY}
}

func appendPlanarSeatCap(
	stage *threejs.Stage,
	geom *threejs.BufferGeometry,
	capName string,
	ring []pt2D,
	yPlane float64,
	holesCCW [][]pt2D,
	facingUp bool,
) {
	N := len(ring)
	if N < 3 {
		return
	}

	if len(holesCCW) == 0 {
		baseIdx := len(geom.Vertices)
		var sumX, sumZ float64
		for i, p := range ring {
			geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("%s V %d", capName, i),
				X:    p.X, Y: yPlane, Z: p.Z,
			}).Stage(stage))
			sumX += p.X
			sumZ += p.Z
		}
		ctrIdx := len(geom.Vertices)
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s Center", capName),
			X:    sumX / float64(N), Y: yPlane, Z: sumZ / float64(N),
		}).Stage(stage))

		// Check whether ring is CW in (u=X, v=-Z) (standard increasing polar angle in Three.js XZ).
		isStandardIncreasingTheta := signedAreaUV(ring) < 0
		for i := range N {
			nextI := (i + 1) % N
			vA, vB := baseIdx+nextI, baseIdx+i
			if !isStandardIncreasingTheta {
				vA, vB = baseIdx+i, baseIdx+nextI
			}
			if !facingUp {
				vA, vB = vB, vA
			}
			geom.Faces = append(geom.Faces, (&threejs.Triangle{
				Name: fmt.Sprintf("%s Face %d", capName, i),
				V1:   ctrIdx, V2: vA, V3: vB,
			}).Stage(stage))
		}
		return
	}

	capPts, capTris := triangulateCapWithHolesExact(ring, holesCCW)
	if len(capPts) < 3 || len(capTris) == 0 {
		return
	}
	baseIdx := len(geom.Vertices)
	for i, p := range capPts {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s HoleCap V %d", capName, i),
			X:    p.X, Y: yPlane, Z: p.Z,
		}).Stage(stage))
	}
	for i, tri := range capTris {
		v1, v2, v3 := baseIdx+tri[0], baseIdx+tri[1], baseIdx+tri[2]
		if !facingUp {
			v2, v3 = v3, v2
		}
		geom.Faces = append(geom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("%s HoleCap Face %d", capName, i),
			V1:   v1, V2: v2, V3: v3,
		}).Stage(stage))
	}
}

// appendGrasshopperSeatWithTetonHoles appends a single Grasshopper seat whose top flat cap and/or bottom flat cap
// are perforated with topHolesCCW and botHolesCCW so vertical téton cylinders stitch cleanly with zero internal caps.
func appendGrasshopperSeatWithTetonHoles(
	stage *threejs.Stage,
	geom *threejs.BufferGeometry,
	geomName string,
	res *grasshopperContoursResult,
	deltaTheta float64,
	deltaY float64,
	topHolesCCW [][]pt2D,
	botHolesCCW [][]pt2D,
) {
	if res == nil || len(res.SeatTopRing) < 3 || len(res.SeatTopRing) != len(res.SeatBottomRing) {
		return
	}
	if len(topHolesCCW) == 0 && len(botHolesCCW) == 0 {
		appendGrasshopperSeatToGeom(stage, geom, geomName, res, deltaTheta, deltaY)
		return
	}

	N := len(res.SeatTopRing)
	cosO, sinO := math.Cos(deltaTheta), math.Sin(deltaTheta)
	topRing := make([]pt2D, N)
	botRing := make([]pt2D, N)
	minTopR := math.MaxFloat64
	for i := range N {
		tp := res.SeatTopRing[i]
		bp := res.SeatBottomRing[i]
		topRing[i] = pt2D{X: tp.X*cosO - tp.Z*sinO, Z: tp.X*sinO + tp.Z*cosO}
		botRing[i] = pt2D{X: bp.X*cosO - bp.Z*sinO, Z: bp.X*sinO + bp.Z*cosO}
		if r := math.Hypot(topRing[i].X, topRing[i].Z); r < minTopR {
			minTopR = r
		}
	}

	topY := res.StoolTopHeight + deltaY
	botY := res.SeatBottomY + deltaY
	seatH := topY - botY
	if seatH <= 1e-6 {
		return
	}

	normals2D := polylineNormalsOutward(topRing, pt2D{}, false)
	for _, idx := range []int{0, N - 1} {
		prev := (idx - 1 + N) % N
		next := (idx + 1) % N
		tx := topRing[next].X - topRing[prev].X
		tz := topRing[next].Z - topRing[prev].Z
		if l := math.Hypot(tx, tz); l > 1e-12 {
			nx, nz := tz/l, -tx/l
			if nx*topRing[idx].X+nz*topRing[idx].Z < 0 {
				nx, nz = -nx, -nz
			}
			normals2D[idx] = pt2D{X: nx, Z: nz}
		}
	}

	rf := math.Max(0.0, res.SeatFilletR)
	rf = math.Min(rf, 0.42*seatH)
	rf = math.Min(rf, 0.25*minTopR)

	numFilletRows := 0
	if rf > 1e-4 {
		numFilletRows = ghSeatFilletRows
	}

	numSmoothRows := numFilletRows + 2
	smoothBaseIdx := len(geom.Vertices)
	topFlatRow := make([]pt2D, N)

	if numFilletRows == 0 {
		copy(topFlatRow, topRing)
		for i := range N {
			geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("%s Seat Top %d", geomName, i),
				X:    topRing[i].X, Y: topY, Z: topRing[i].Z,
			}).Stage(stage))
		}
	} else {
		gammas := make([]float64, N)
		tanBetas := make([]float64, N)
		dInsets := make([]float64, N)
		maxRatio := 1.0
		for i := range N {
			dx := botRing[i].X - topRing[i].X
			dz := botRing[i].Z - topRing[i].Z
			w := dx*normals2D[i].X + dz*normals2D[i].Z
			tb := w / seatH
			beta := math.Atan(tb)
			gamma := 0.5*math.Pi - beta
			if gamma < 0.05 {
				gamma = 0.05
			}
			if gamma > math.Pi-0.05 {
				gamma = math.Pi - 0.05
			}
			gammas[i] = gamma
			tanBetas[i] = tb
			dInsets[i] = rf * math.Tan(0.5*gamma)
			drop := rf * (1.0 - math.Cos(gamma))
			if drop > 0.45*seatH {
				if r := (0.45 * seatH) / drop; r < maxRatio {
					maxRatio = r
				}
			}
		}
		if maxRatio < 1.0 {
			rf *= maxRatio
			for i := range N {
				dInsets[i] *= maxRatio
			}
		}

		for s := 0; s <= numFilletRows; s++ {
			frac := float64(s) / float64(numFilletRows)
			for i := range N {
				psi := frac * gammas[i]
				dropY := rf * (1.0 - math.Cos(psi))
				uWall := dropY / seatH
				wx := topRing[i].X + uWall*(botRing[i].X-topRing[i].X)
				wz := topRing[i].Z + uWall*(botRing[i].Z-topRing[i].Z)
				inwardShift := dInsets[i] - rf*math.Sin(psi) + dropY*tanBetas[i]
				if s == numFilletRows {
					inwardShift = 0.0
				}
				px := wx - inwardShift*normals2D[i].X
				pz := wz - inwardShift*normals2D[i].Z
				if s == 0 {
					topFlatRow[i] = pt2D{X: px, Z: pz}
				}
				geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
					Name: fmt.Sprintf("%s Seat Fillet r%d %d", geomName, s, i),
					X:    px,
					Y:    topY - dropY,
					Z:    pz,
				}).Stage(stage))
			}
		}
	}

	// Bottom row of outer sloped wall (at botY).
	for i := range N {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s Seat Wall Bot %d", geomName, i),
			X:    botRing[i].X, Y: botY, Z: botRing[i].Z,
		}).Stage(stage))
	}

	// Fillet strips + sloped outer wall quads across consecutive rows r -> r+1.
	for r := range numSmoothRows - 1 {
		rowTop := smoothBaseIdx + r*N
		rowBot := smoothBaseIdx + (r+1)*N
		for i := range N {
			nextI := (i + 1) % N
			tI := rowTop + i
			tNext := rowTop + nextI
			bI := rowBot + i
			bNext := rowBot + nextI

			geom.Faces = append(geom.Faces,
				(&threejs.Triangle{
					Name: fmt.Sprintf("%s Seat Strip r%d T1 %d", geomName, r, i),
					V1:   bI, V2: tI, V3: tNext,
				}).Stage(stage),
				(&threejs.Triangle{
					Name: fmt.Sprintf("%s Seat Strip r%d T2 %d", geomName, r, i),
					V1:   bI, V2: tNext, V3: bNext,
				}).Stage(stage),
			)
		}
	}

	// Top & Bottom flat caps (sharing exact bitwise coordinates of topFlatRow and botRing).
	appendPlanarSeatCap(stage, geom, geomName+" TopCap", topFlatRow, topY, topHolesCCW, true)
	appendPlanarSeatCap(stage, geom, geomName+" BotCap", botRing, botY, botHolesCCW, false)
}

func appendLegacySeatWithTetonHoles(
	stage *threejs.Stage,
	geom *threejs.BufferGeometry,
	geomName string,
	baseTopRing []pt2D,
	baseBotRing []pt2D,
	stoolTopHeight float64,
	seatBottomHeight float64,
	deltaTheta float64,
	deltaY float64,
	topHolesCCW [][]pt2D,
	botHolesCCW [][]pt2D,
) {
	N := len(baseTopRing)
	if N < 3 || len(baseBotRing) != N {
		return
	}
	topRing := rotLoop2D(baseTopRing, deltaTheta)
	botRing := rotLoop2D(baseBotRing, deltaTheta)
	topY := stoolTopHeight + deltaY
	botY := seatBottomHeight + deltaY

	wallBase := len(geom.Vertices)
	for i, p := range topRing {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s Seat Wall Top %d", geomName, i),
			X:    p.X, Y: topY, Z: p.Z,
		}).Stage(stage))
	}
	for i, p := range botRing {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s Seat Wall Bot %d", geomName, i),
			X:    p.X, Y: botY, Z: p.Z,
		}).Stage(stage))
	}
	for i := range N {
		nextI := (i + 1) % N
		tI := wallBase + i
		tNext := wallBase + nextI
		bI := wallBase + N + i
		bNext := wallBase + N + nextI
		geom.Faces = append(geom.Faces,
			(&threejs.Triangle{Name: fmt.Sprintf("%s Seat Wall T1 %d", geomName, i), V1: bI, V2: tI, V3: tNext}).Stage(stage),
			(&threejs.Triangle{Name: fmt.Sprintf("%s Seat Wall T2 %d", geomName, i), V1: bI, V2: tNext, V3: bNext}).Stage(stage),
		)
	}

	appendPlanarSeatCap(stage, geom, geomName+" TopCap", topRing, topY, topHolesCCW, true)
	appendPlanarSeatCap(stage, geom, geomName+" BotCap", botRing, botY, botHolesCCW, false)
}

func appendSimpleEarClippedCap(
	stage *threejs.Stage,
	geom *threejs.BufferGeometry,
	capName string,
	ring []pt2D,
	yPlane float64,
	facingUp bool,
) {
	capPts, capTris := triangulateCapWithHolesExact(ring, nil)
	if len(capPts) < 3 || len(capTris) == 0 {
		return
	}
	baseIdx := len(geom.Vertices)
	for i, p := range capPts {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s V %d", capName, i),
			X:    p.X, Y: yPlane, Z: p.Z,
		}).Stage(stage))
	}
	for i, tri := range capTris {
		v1, v2, v3 := baseIdx+tri[0], baseIdx+tri[1], baseIdx+tri[2]
		if !facingUp {
			v2, v3 = v3, v2
		}
		geom.Faces = append(geom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("%s Face %d", capName, i),
			V1:   v1, V2: v2, V3: v3,
		}).Stage(stage))
	}
}

// appendTetonOpenCylinderWall appends the open cylindrical side wall of one sacrificial solidarity téton
// spanning vertically from yBot (lower stool top cap) to yTop (upper stool bottom cap), using the exact
// bitwise-identical holeCCW slice passed to both adjacent seat caps.
// When includeEndCaps is true (used ONLY for standalone 3D preview meshes when toggling tétons independently),
// top and bottom circular caps are also added.
func appendTetonCylinder(
	stage *threejs.Stage,
	geom *threejs.BufferGeometry,
	tetonName string,
	holeCCW []pt2D,
	yBot, yTop float64,
	includeEndCaps bool,
) {
	S := len(holeCCW)
	if S < 3 || yTop <= yBot+1e-6 {
		return
	}

	botBase := len(geom.Vertices)
	for j, p := range holeCCW {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s Bot %d", tetonName, j),
			X:    p.X, Y: yBot, Z: p.Z,
		}).Stage(stage))
	}
	topBase := len(geom.Vertices)
	for j, p := range holeCCW {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s Top %d", tetonName, j),
			X:    p.X, Y: yTop, Z: p.Z,
		}).Stage(stage))
	}

	// holeCCW is CCW in (u = X, v = -Z).
	// Quad (B_j, B_{j+1}, T_{j+1}, T_j):
	//   - Tri1 = (B_j, B_{j+1}, T_{j+1}) has outward radial normal and bottom edge B_j -> B_{j+1},
	//     which pairs with lower TopCap's holeCW edge B_{j+1} -> B_j!
	//   - Tri2 = (B_j, T_{j+1}, T_j) has outward radial normal and top edge T_{j+1} -> T_j,
	//     which pairs with upper BotCap's reversed holeCW edge T_j -> T_{j+1}!
	for j := range S {
		nextJ := (j + 1) % S
		b0, b1 := botBase+j, botBase+nextJ
		t0, t1 := topBase+j, topBase+nextJ
		geom.Faces = append(geom.Faces,
			(&threejs.Triangle{
				Name: fmt.Sprintf("%s Wall T1 %d", tetonName, j),
				V1:   b0, V2: b1, V3: t1,
			}).Stage(stage),
			(&threejs.Triangle{
				Name: fmt.Sprintf("%s Wall T2 %d", tetonName, j),
				V1:   b0, V2: t1, V3: t0,
			}).Stage(stage),
		)
	}

	if includeEndCaps {
		appendSimpleEarClippedCap(stage, geom, tetonName+" TopCap", holeCCW, yTop, true)
		appendSimpleEarClippedCap(stage, geom, tetonName+" BotCap", holeCCW, yBot, false)
	}
}

func appendBufferGeomCopy(stage *threejs.Stage, dst *threejs.BufferGeometry, src *threejs.BufferGeometry) {
	if dst == nil || src == nil || len(src.Faces) == 0 {
		return
	}
	base := len(dst.Vertices)
	for _, v := range src.Vertices {
		dst.Vertices = append(dst.Vertices, (&threejs.Vector3{
			Name: v.Name,
			X:    v.X, Y: v.Y, Z: v.Z,
		}).Stage(stage))
	}
	for _, f := range src.Faces {
		dst.Faces = append(dst.Faces, (&threejs.Triangle{
			Name: f.Name,
			V1:   base + f.V1,
			V2:   base + f.V2,
			V3:   base + f.V3,
		}).Stage(stage))
	}
}

// computeTetonBaseCenterAndRadius locates the optimal center (cx, cz) and radius r for téton k=0
// on interface (stool 0 -> stool 1), placed as close as possible to leg 0's root while keeping
// the entire circular footprint strictly inside stool 0's flat seat top cap, strictly inside
// stool 1's flat seat bottom cap, and strictly clear of all leg top contours.
func computeTetonBaseCenterAndRadius(
	topFlatRing0 []pt2D,
	botRing0 []pt2D,
	legTopLoop0 []pt2D,
	radialReps int,
	growthThetaStep float64,
	seatHeightMM float64,
	tetonDiamRatio float64,
	checkLowerLegTop bool,
) (bestCenter pt2D, appliedRadius float64, ok bool) {
	if len(topFlatRing0) < 3 || len(botRing0) < 3 || seatHeightMM <= 1e-4 {
		return pt2D{}, 0, false
	}
	reps := max(radialReps, 1)
	if tetonDiamRatio <= 0 {
		tetonDiamRatio = abstract_stool.DefaultTetonDiameterRatio
	}
	reqRadius := 0.5 * tetonDiamRatio * seatHeightMM
	if reqRadius < 1.0 {
		reqRadius = 1.0
	}

	botRing1 := rotLoop2D(botRing0, growthThetaStep)

	var upperLegLoops [][]pt2D
	var lowerLegLoops [][]pt2D
	if len(legTopLoop0) >= 3 {
		for m := range reps {
			baseAng := float64(m) * 2.0 * math.Pi / float64(reps)
			upperLegLoops = append(upperLegLoops, rotLoop2D(legTopLoop0, baseAng+growthThetaStep))
			if checkLowerLegTop {
				lowerLegLoops = append(lowerLegLoops, rotLoop2D(legTopLoop0, baseAng))
			}
		}
	}

	// Reference leg 0 root anchor (average of exterior & interior midpoint or loop centroid).
	var legRef pt2D
	if len(legTopLoop0) >= 6 {
		var sx, sz float64
		for _, p := range legTopLoop0 {
			sx += p.X
			sz += p.Z
		}
		legRef = pt2D{X: sx / float64(len(legTopLoop0)), Z: sz / float64(len(legTopLoop0))}
	} else {
		legRef = topFlatRing0[0]
	}
	thetaRef := math.Atan2(legRef.Z, legRef.X)

	maxTopR := 0.0
	for _, p := range topFlatRing0 {
		if r := math.Hypot(p.X, p.Z); r > maxTopR {
			maxTopR = r
		}
	}
	if maxTopR <= 2.0 {
		return pt2D{}, 0, false
	}

	marginMM := math.Max(1.5, 0.025*seatHeightMM)
	halfSector := math.Pi / float64(reps)
	sinHalfSector := 1.0
	if reps >= 2 {
		sinHalfSector = math.Sin(halfSector)
	}

	evalMaxSafeRadius := func(q pt2D) float64 {
		cTop := signedClearanceInsidePolyXZ(q, topFlatRing0)
		if cTop <= marginMM {
			return -1
		}
		cBot := signedClearanceInsidePolyXZ(q, botRing1)
		if cBot <= marginMM {
			return -1
		}
		minClear := math.Min(cTop, cBot)
		for _, ul := range upperLegLoops {
			cLeg := signedClearanceOutsidePolyXZ(q, ul)
			if cLeg < minClear {
				minClear = cLeg
			}
		}
		for _, ll := range lowerLegLoops {
			cLeg := signedClearanceOutsidePolyXZ(q, ll)
			if cLeg < minClear {
				minClear = cLeg
			}
		}
		safeR := minClear - marginMM
		if reps >= 2 {
			rq := math.Hypot(q.X, q.Z)
			siblingCap := rq*sinHalfSector - marginMM
			if siblingCap < safeR {
				safeR = siblingCap
			}
		}
		return safeR
	}

	const numAngleSteps = 29
	const numRadialSteps = 52

	foundSatisfying := false
	bestDistToLeg := math.MaxFloat64
	var bestSatPt pt2D

	maxAvailR := -1.0
	var maxAvailPt pt2D

	for ai := range numAngleSteps {
		uA := (float64(ai)/float64(numAngleSteps-1))*2.0 - 1.0 // [-1, +1]
		ang := thetaRef + uA*0.78*halfSector
		ca, sa := math.Cos(ang), math.Sin(ang)
		for ri := range numRadialSteps {
			uR := 0.94 - (float64(ri)/float64(numRadialSteps-1))*0.76 // 0.94 .. 0.18
			r := uR * maxTopR
			q := pt2D{X: r * ca, Z: r * sa}
			safeR := evalMaxSafeRadius(q)
			if safeR > maxAvailR {
				maxAvailR = safeR
				maxAvailPt = q
			}
			if safeR >= reqRadius {
				dLeg := dist2D(q, legRef)
				if !foundSatisfying || dLeg < bestDistToLeg {
					foundSatisfying = true
					bestDistToLeg = dLeg
					bestSatPt = q
				}
			}
		}
	}

	if foundSatisfying {
		return bestSatPt, reqRadius, true
	}
	if maxAvailR >= 1.0 {
		return maxAvailPt, maxAvailR, true
	}
	return pt2D{}, 0, false
}

// ComputeStoolCNCStack computes the multi-stool CNC trunk stack (StackHeight rotated stools separated
// by CarvingSeparationRatio * SeatHeight and linked by sacrificial solidarity tétons near each leg)
// along with complete wood-utilization and trunk-sizing CNC insights.
func ComputeStoolCNCStack(
	stage *threejs.Stage,
	stager *models.Stager,
	plant *models.PlantAbstract,
) *StoolCNCStackResult {
	if plant == nil || plant.PlantType != models.Stool || plant.StoolAbstract == nil {
		return nil
	}
	if stage == nil {
		stage = threejs.NewStage("stool_cnc_stack")
	}

	sa := plant.StoolAbstract
	stoolCount := max(plant.StackHeight, 1)
	radialReps := max(sa.RadialRepetitions, 1)

	params := cylinder.Cylinder3DParams{
		NamePrefix:            "Stool",
		CanvasName:            "Stool 3D Canvas",
		RadialRepetitions:     radialReps,
		Transparency:          sa.Transparency,
		RelativeTubeDiameter:  sa.RelativeTubeDiameter,
		RelativeHeight3DTorus: sa.RelativeHeight3DTorus,
		VerticalScale:         sa.StoolTorusVerticalScale,
		RelativeHeight:        sa.RelativeHeight,
		ProjectionAngle:       sa.ProjectionAngle,
		HasRotatedShapes:      true,
	}

	base := cylinder.RenderCylinder3DBase(stage, stager, plant, params)
	if base == nil || base.ResampledBaseCurve == nil || plant.StartArcShapeGrid == nil || len(plant.StartArcShapeGrid.StartArcShapes) == 0 {
		return nil
	}

	singleRes := ComputeStoolGeometries(stage, stager, plant)
	if singleRes == nil || singleRes.SeatGeom == nil || singleRes.LegsGeom == nil {
		return nil
	}

	stoolTopHeight := singleRes.StoolTopHeight
	seatBottomHeight := singleRes.SeatBottomHeight
	seatHeight := stoolTopHeight - seatBottomHeight
	if seatHeight <= 1e-4 {
		return nil
	}

	sepRatio := math.Max(0.0, sa.CarvingSeparationRatio)
	carvingGapY := sepRatio * seatHeight
	dryPitchY := math.Max(singleRes.GrowthYStep, seatHeight)
	carvingPitchY := dryPitchY + carvingGapY
	thetaStep := singleRes.GrowthThetaStep

	// Extract base stool (s=0) planar rings for exact téton hole placement.
	var topFlatRing0, botRing0, legTopLoop0, legBotLoop0 []pt2D
	var ghRes *grasshopperContoursResult
	var innerLegOffsetMM float64

	if sa.IsGrasshopperMode && singleRes.GrasshopperContours != nil {
		ghRes = singleRes.GrasshopperContours
		rows0, _ := buildGrasshopperSeatSmoothRows(ghRes, 0, 0)
		if len(rows0) >= 2 {
			topFlatRing0 = rows0[0]
			botRing0 = rows0[len(rows0)-1]
		}
		if ghRes.LegTopContour != nil {
			legTopLoop0 = ghRes.LegTopContour.Loop
			innerLegOffsetMM = ghRes.LegTopContour.AppliedOffsetMM
		}
		if ghRes.LegBotContour != nil {
			legBotLoop0 = ghRes.LegBotContour.Loop
		}
	} else {
		legacy := computeLegacyStoolCurves(stage, plant, base)
		if legacy == nil {
			return nil
		}
		vecsToPt2D := func(vs []*threejs.Vector3) []pt2D {
			raw := make([]pt2D, len(vs))
			for i, v := range vs {
				raw[i] = pt2D{X: v.X, Z: v.Z}
			}
			return dedupClosedLoopXZ(raw)
		}
		topFlatRing0 = vecsToPt2D(base.RotTopPoints)
		botRing0 = vecsToPt2D(legacy.rotSeatBottomPoints)
		// Resample legacy eye loops to identical count if needed
		lt := vecsToPt2D(legacy.projSeatBottomEyePoints)
		lb := vecsToPt2D(legacy.projStoolBottomEyePoints)
		mMin := min(len(lt), len(lb))
		if mMin >= 3 {
			legTopLoop0 = lt[:mMin]
			legBotLoop0 = lb[:mMin]
		}
	}

	hasActiveTetons := false
	var tetonCenter0 pt2D
	var tetonRadiusMM float64
	if stoolCount >= 2 && sa.HasCarvingTetons && carvingGapY > 1e-4 {
		checkLowerLegs := sa.IsGrasshopperMode && sa.IsLegsReachTop
		if ctr, rad, ok := computeTetonBaseCenterAndRadius(
			topFlatRing0, botRing0, legTopLoop0,
			radialReps, thetaStep, seatHeight, sa.TetonDiameterRatio, checkLowerLegs,
		); ok {
			hasActiveTetons = true
			tetonCenter0 = ctr
			tetonRadiusMM = rad
		}
	}

	// Precompute world-space circular hole slices ONCE per interface s = 0 .. stoolCount-2
	// so Lower Seat TopCap, Téton Wall, and Upper Seat BotCap share bitwise-identical float64 vertices!
	interfaceHoles := make([][][]pt2D, max(stoolCount-1, 0))
	if hasActiveTetons {
		for s := range stoolCount - 1 {
			holesAtS := make([][]pt2D, radialReps)
			for k := range radialReps {
				ang := float64(k)*2.0*math.Pi/float64(radialReps) + float64(s)*thetaStep
				worldCtr := rotPt2D(tetonCenter0, ang)
				holesAtS[k] = makeTetonCircleCCWUV(worldCtr, tetonRadiusMM, cncTetonCircleSegments)
			}
			interfaceHoles[s] = holesAtS
		}
	}

	seatGeoms := make([]*threejs.BufferGeometry, stoolCount)
	legsGeoms := make([]*threejs.BufferGeometry, stoolCount)
	tetonsOpenGeom := (&threejs.BufferGeometry{Name: "CNC Solidarity Tetons"}).Stage(stage)
	combinedGeom := (&threejs.BufferGeometry{Name: "CNC Stacked Stools and Tetons"}).Stage(stage)
	baseStoolGeom := (&threejs.BufferGeometry{Name: "CNC Base Stool"}).Stage(stage)
	upperStoolsGeom := (&threejs.BufferGeometry{Name: "CNC Upper Stacked Stools"}).Stage(stage)

	for s := range stoolCount {
		dTheta := float64(s) * thetaStep
		dY := float64(s) * carvingPitchY

		var topHoles, botHoles [][]pt2D
		if hasActiveTetons {
			if s < stoolCount-1 {
				topHoles = interfaceHoles[s]
			}
			if s > 0 {
				botHoles = interfaceHoles[s-1]
			}
		}

		seatG := (&threejs.BufferGeometry{Name: fmt.Sprintf("CNC Stool %d Seat", s+1)}).Stage(stage)
		legsG := (&threejs.BufferGeometry{Name: fmt.Sprintf("CNC Stool %d Legs", s+1)}).Stage(stage)

		if ghRes != nil {
			appendGrasshopperSeatWithTetonHoles(stage, seatG, fmt.Sprintf("Stool_%02d", s+1), ghRes, dTheta, dY, topHoles, botHoles)
			appendGrasshopperLegsToGeom(stage, legsG, fmt.Sprintf("Stool_%02d", s+1), ghRes, dTheta, dY)
		} else {
			appendLegacySeatWithTetonHoles(
				stage, seatG, fmt.Sprintf("Stool_%02d", s+1),
				topFlatRing0, botRing0, stoolTopHeight, seatBottomHeight,
				dTheta, dY, topHoles, botHoles,
			)
			if len(legTopLoop0) >= 3 && len(legBotLoop0) == len(legTopLoop0) {
				M := len(legTopLoop0)
				isTopCW := signedAreaUV(legTopLoop0) < 0
				for k := range radialReps {
					rot := float64(k)*2.0*math.Pi/float64(radialReps) + dTheta
					topPts := rotLoop2D(legTopLoop0, rot)
					botPts := rotLoop2D(legBotLoop0, rot)
					wBase := len(legsG.Vertices)
					for i, p := range topPts {
						legsG.Vertices = append(legsG.Vertices, (&threejs.Vector3{
							Name: fmt.Sprintf("Stool_%02d Leg Top k%d %d", s+1, k, i),
							X:    p.X, Y: seatBottomHeight + dY, Z: p.Z,
						}).Stage(stage))
					}
					for i, p := range botPts {
						legsG.Vertices = append(legsG.Vertices, (&threejs.Vector3{
							Name: fmt.Sprintf("Stool_%02d Leg Bot k%d %d", s+1, k, i),
							X:    p.X, Y: dY, Z: p.Z,
						}).Stage(stage))
					}
					for i := range M {
						nextI := (i + 1) % M
						tI, tNext := wBase+i, wBase+nextI
						bI, bNext := wBase+M+i, wBase+M+nextI
						if isTopCW {
							legsG.Faces = append(legsG.Faces,
								(&threejs.Triangle{Name: "LegWT1", V1: bI, V2: tI, V3: tNext}).Stage(stage),
								(&threejs.Triangle{Name: "LegWT2", V1: bI, V2: tNext, V3: bNext}).Stage(stage),
							)
						} else {
							legsG.Faces = append(legsG.Faces,
								(&threejs.Triangle{Name: "LegWT1", V1: bI, V2: tNext, V3: tI}).Stage(stage),
								(&threejs.Triangle{Name: "LegWT2", V1: bI, V2: bNext, V3: tNext}).Stage(stage),
							)
						}
					}
					appendSimpleEarClippedCap(stage, legsG, fmt.Sprintf("Stool_%02d LegTopCap k%d", s+1, k), topPts, seatBottomHeight+dY, true)
					appendSimpleEarClippedCap(stage, legsG, fmt.Sprintf("Stool_%02d LegBotCap k%d", s+1, k), botPts, dY, false)
				}
			}
		}

		seatGeoms[s] = seatG
		legsGeoms[s] = legsG

		appendBufferGeomCopy(stage, combinedGeom, seatG)
		appendBufferGeomCopy(stage, combinedGeom, legsG)
		if s == 0 {
			appendBufferGeomCopy(stage, baseStoolGeom, seatG)
			appendBufferGeomCopy(stage, baseStoolGeom, legsG)
		} else {
			appendBufferGeomCopy(stage, upperStoolsGeom, seatG)
			appendBufferGeomCopy(stage, upperStoolsGeom, legsG)
		}
	}

	tetonHeightMM := 0.0
	if hasActiveTetons {
		for s := range stoolCount - 1 {
			yBot := stoolTopHeight + float64(s)*carvingPitchY
			yTop := seatBottomHeight + float64(s+1)*carvingPitchY
			tetonHeightMM = yTop - yBot
			for k, holeCCW := range interfaceHoles[s] {
				appendTetonCylinder(
					stage, tetonsOpenGeom,
					fmt.Sprintf("Teton_S%d_to_S%d_Leg%d", s+1, s+2, k+1),
					holeCCW, yBot, yTop, false,
				)
			}
		}
		appendBufferGeomCopy(stage, combinedGeom, tetonsOpenGeom)
	}

	// Compute bounding trunk cylinder & exact solid volumes for CNC insights.
	maxR := 0.0
	for _, v := range singleRes.SeatGeom.Vertices {
		if r := math.Hypot(v.X, v.Z); r > maxR {
			maxR = r
		}
	}
	for _, v := range singleRes.LegsGeom.Vertices {
		if r := math.Hypot(v.X, v.Z); r > maxR {
			maxR = r
		}
	}

	seatVolMM3, _ := computeGeomVolumeAndArea(singleRes.SeatGeom)
	legsVolMM3, _ := computeGeomVolumeAndArea(singleRes.LegsGeom)
	singleNetVolMM3 := seatVolMM3 + legsVolMM3
	singleNetVolCM3 := singleNetVolMM3 * 1e-3

	totalCarvedHeightMM := stoolTopHeight + float64(stoolCount-1)*carvingPitchY
	rawTrunkRadiusMM := maxR + roughBlankAllowanceMM
	rawTrunkDiamMM := 2.0 * rawTrunkRadiusMM
	rawTrunkLengthMM := totalCarvedHeightMM + 2.0*roughBlankAllowanceMM
	rawTrunkVolMM3 := math.Pi * rawTrunkRadiusMM * rawTrunkRadiusMM * rawTrunkLengthMM
	rawTrunkVolDM3 := rawTrunkVolMM3 * 1e-6

	singleSliceLengthMM := stoolTopHeight + 2.0*roughBlankAllowanceMM
	singleSliceVolMM3 := math.Pi * rawTrunkRadiusMM * rawTrunkRadiusMM * singleSliceLengthMM

	var singleTetonAreaMM2 float64
	if hasActiveTetons && len(interfaceHoles) > 0 && len(interfaceHoles[0]) > 0 {
		singleTetonAreaMM2 = math.Abs(signedAreaUV(interfaceHoles[0][0]))
	}
	totalTetonCount := 0
	tetonsPerLevel := 0
	if hasActiveTetons {
		tetonsPerLevel = radialReps
		totalTetonCount = (stoolCount - 1) * radialReps
	}
	allTetonsVolMM3 := float64(totalTetonCount) * singleTetonAreaMM2 * tetonHeightMM

	allStoolsNetVolDM3 := (float64(stoolCount) * singleNetVolMM3) * 1e-6
	totalCarvedSolidVolDM3 := (float64(stoolCount)*singleNetVolMM3 + allTetonsVolMM3) * 1e-6

	axialSeatUtilPct := 100.0
	if seatHeight+carvingGapY > 1e-6 {
		axialSeatUtilPct = 100.0 * seatHeight / (seatHeight + carvingGapY)
	}
	trunkVolYieldPct := 0.0
	if rawTrunkVolDM3 > 1e-6 {
		trunkVolYieldPct = 100.0 * allStoolsNetVolDM3 / rawTrunkVolDM3
	}
	singleTrunkYieldPct := 0.0
	if singleSliceVolMM3 > 1e-6 {
		singleTrunkYieldPct = 100.0 * singleNetVolMM3 / singleSliceVolMM3
	}

	separateTrunksLengthMM := float64(stoolCount) * singleSliceLengthMM
	trunkLengthSavedPct := 0.0
	if separateTrunksLengthMM > 1e-6 && stoolCount >= 2 {
		trunkLengthSavedPct = math.Max(0.0, 100.0*(1.0-rawTrunkLengthMM/separateTrunksLengthMM))
	}

	projRad := math.Abs(sa.ProjectionAngle) * math.Pi / 180.0
	radialConicalClearMM := carvingGapY*math.Tan(projRad) + innerLegOffsetMM
	normalConicalClearMM := carvingGapY*math.Sin(projRad) + innerLegOffsetMM*math.Cos(projRad)

	insights := models.StoolCNCInsights{
		PlantName:                   plant.Name,
		StoolCount:                  stoolCount,
		RadialReps:                  radialReps,
		IsGrasshopper:               sa.IsGrasshopperMode,
		SingleStoolHeightMM:         stoolTopHeight,
		SeatHeightMM:                seatHeight,
		CarvingSeparationRatio:      sepRatio,
		CarvingSeparationMM:         carvingGapY,
		DryStackPitchMM:             dryPitchY,
		CarvingPitchMM:              carvingPitchY,
		StackTwistDeg:               thetaStep * 180.0 / math.Pi,
		RadialConicalClearanceMM:    radialConicalClearMM,
		NormalConicalClearanceMM:    normalConicalClearMM,
		HasCarvingTetons:            hasActiveTetons,
		TetonPerLevelCount:          tetonsPerLevel,
		TotalTetonCount:             totalTetonCount,
		TetonDiameterMM:             2.0 * tetonRadiusMM,
		TetonHeightMM:               tetonHeightMM,
		TetonRadialPosMM:            math.Hypot(tetonCenter0.X, tetonCenter0.Z),
		MaxFinishedRadiusMM:         maxR,
		MaxFinishedDiamMM:           2.0 * maxR,
		TotalCarvedHeightMM:         totalCarvedHeightMM,
		RawTrunkDiamMM:              rawTrunkDiamMM,
		RawTrunkLengthMM:            rawTrunkLengthMM,
		RawTrunkVolumeDM3:           rawTrunkVolDM3,
		SingleStoolNetVolCM3:        singleNetVolCM3,
		AllStoolsNetVolDM3:          allStoolsNetVolDM3,
		AllTetonsVolCM3:             allTetonsVolMM3 * 1e-3,
		TotalCarvedSolidVolDM3:      totalCarvedSolidVolDM3,
		AxialSeatUtilizationPct:     axialSeatUtilPct,
		TrunkVolumetricYieldPct:     trunkVolYieldPct,
		SingleTrunkYieldPct:         singleTrunkYieldPct,
		TrunkLengthSavedVsSinglePct: trunkLengthSavedPct,
		SingleStoolOakMassKg:        (singleNetVolCM3 * 1e-6) * densityEuropeanOakKgM3,
		RawTrunkOakMassKg:           (rawTrunkVolDM3 * 1e-3) * densityEuropeanOakKgM3,
	}

	return &StoolCNCStackResult{
		StoolCount:          stoolCount,
		RadialReps:          radialReps,
		SingleStoolRes:      singleRes,
		SeatGeoms:           seatGeoms,
		LegsGeoms:           legsGeoms,
		BaseStoolGeom:       baseStoolGeom,
		UpperStoolsGeom:     upperStoolsGeom,
		TetonsGeom:          tetonsOpenGeom,
		CombinedStackGeom:   combinedGeom,
		CarvingPitchYMM:     carvingPitchY,
		DryStackPitchYMM:    dryPitchY,
		CarvingGapYMM:       carvingGapY,
		GrowthThetaStepRad:  thetaStep,
		TetonRadiusMM:       tetonRadiusMM,
		TetonHeightMM:       tetonHeightMM,
		HasActiveTetons:     hasActiveTetons,
		MaxFinishedRadiusMM: maxR,
		RawTrunkRadiusMM:    rawTrunkRadiusMM,
		TotalCarvedHeightMM: totalCarvedHeightMM,
		Insights:            insights,
	}
}

func ComputeStoolCNCInsights(stager *models.Stager, plant *models.PlantAbstract) (models.StoolCNCInsights, bool) {
	res := ComputeStoolCNCStack(nil, stager, plant)
	if res == nil {
		return models.StoolCNCInsights{}, false
	}
	return res.Insights, true
}

// GenerateStoolCNCStackOBJ exports the full N-stool carved trunk assembly (with sacrificial solidarity
// tétons stitched into adjacent seat caps) in Wavefront OBJ format (units: mm) prefixed by a CNC
// Workshop Setup & Wood-Utilization Header Sheet.
func GenerateStoolCNCStackOBJ(stager *models.Stager, plant *models.PlantAbstract) string {
	stackRes := ComputeStoolCNCStack(nil, stager, plant)
	if stackRes == nil || stackRes.CombinedStackGeom == nil || len(stackRes.CombinedStackGeom.Faces) == 0 {
		return ""
	}

	in := stackRes.Insights
	var sb strings.Builder
	sb.WriteString("# ==============================================================================\n")
	sb.WriteString("# PHYLLA CNC WORKSHOP STACKED TRUNK CARVING FILE (Wavefront OBJ — Units: mm)\n")
	sb.WriteString("# ==============================================================================\n")
	sb.WriteString(fmt.Sprintf("# Specimen:                  %s (N=%d, M=%d, Angle=%.1f deg, Side=%.1f mm)\n",
		plant.Name, plant.N, plant.M, plant.RhombusInsideAngle, plant.RhombusSideLength))
	sb.WriteString(fmt.Sprintf("# Stools in Single Trunk:    %d rotated monolithic stools (%d legs each, draft %.1f deg)\n",
		in.StoolCount, in.RadialReps, plant.StoolAbstract.ProjectionAngle))
	sb.WriteString(fmt.Sprintf("# Single Stool / Seat H:     %.2f mm overall  |  %.2f mm seat thickness\n",
		in.SingleStoolHeightMM, in.SeatHeightMM))
	sb.WriteString(fmt.Sprintf("# CNC Carving Separation:    %.1f%% of seat height (%.2f mm vertical kerf slot)\n",
		in.CarvingSeparationRatio*100.0, in.CarvingSeparationMM))
	sb.WriteString(fmt.Sprintf("# Stacking Carving Pitch:    +%.2f mm / stool  |  Twist %.2f deg / stool\n",
		in.CarvingPitchMM, in.StackTwistDeg))
	sb.WriteString(fmt.Sprintf("# Conical Leg Clearance:     %.2f mm radial  |  %.2f mm perpendicular to wall\n",
		in.RadialConicalClearanceMM, in.NormalConicalClearanceMM))
	if in.HasCarvingTetons {
		sb.WriteString(fmt.Sprintf("# Solidarity Tetons:         %d total (%d per level near leg roots @ R=%.1f mm)\n",
			in.TotalTetonCount, in.TetonPerLevelCount, in.TetonRadialPosMM))
		sb.WriteString(fmt.Sprintf("# Teton Dimensions:          diam %.2f mm x height %.2f mm (parallel to trunk grain; saw & sand flush post-CNC)\n",
			in.TetonDiameterMM, in.TetonHeightMM))
	} else {
		sb.WriteString("# Solidarity Tetons:         none (0 bridges)\n")
	}
	sb.WriteString(fmt.Sprintf("# Recommended Raw Trunk:     diam %.1f mm x length %.1f mm (+%.0f mm allowance -> %.2f dm3)\n",
		in.RawTrunkDiamMM, in.RawTrunkLengthMM, roughBlankAllowanceMM, in.RawTrunkVolumeDM3))
	sb.WriteString(fmt.Sprintf("# CNC Wood Utilization:      %.1f%% axial seat-column efficiency  |  %.1f%% net trunk solid recovery\n",
		in.AxialSeatUtilizationPct, in.TrunkVolumetricYieldPct))
	if in.StoolCount >= 2 {
		sb.WriteString(fmt.Sprintf("# Trunk Length Savings:      %.1f%% less trunk length vs %d separate monolithic blocks\n",
			in.TrunkLengthSavedVsSinglePct, in.StoolCount))
	}
	sb.WriteString("# ==============================================================================\n\n")

	vertexOffset := 0
	writeGeom := func(objectName string, geom *threejs.BufferGeometry) {
		if geom == nil || len(geom.Vertices) == 0 || len(geom.Faces) == 0 {
			return
		}
		sb.WriteString(fmt.Sprintf("o %s\n", objectName))
		for _, v := range geom.Vertices {
			sb.WriteString(fmt.Sprintf("v %.6f %.6f %.6f\n", v.X, v.Y, v.Z))
		}
		for _, f := range geom.Faces {
			if f.V1 < len(geom.Vertices) && f.V2 < len(geom.Vertices) && f.V3 < len(geom.Vertices) {
				sb.WriteString(fmt.Sprintf("f %d %d %d\n", f.V1+vertexOffset+1, f.V2+vertexOffset+1, f.V3+vertexOffset+1))
			}
		}
		vertexOffset += len(geom.Vertices)
		sb.WriteString("\n")
	}

	for s := range stackRes.StoolCount {
		writeGeom(fmt.Sprintf("Stool_%02d_Seat", s+1), stackRes.SeatGeoms[s])
		writeGeom(fmt.Sprintf("Stool_%02d_Legs", s+1), stackRes.LegsGeoms[s])
	}
	if stackRes.HasActiveTetons {
		writeGeom("CNC_Solidarity_Tetons", stackRes.TetonsGeom)
	}

	return sb.String()
}

// GenerateStoolCNCStackSTL exports the full N-stool carved trunk assembly (including the stitched
// sacrificial solidarity tétons) as a single watertight 2-manifold ASCII STL file (units: mm)
// ready for 5-axis CNC / robotic CAM toolpath generation.
func GenerateStoolCNCStackSTL(stager *models.Stager, plant *models.PlantAbstract) string {
	stackRes := ComputeStoolCNCStack(nil, stager, plant)
	if stackRes == nil || stackRes.CombinedStackGeom == nil || len(stackRes.CombinedStackGeom.Faces) == 0 {
		return ""
	}

	geom := stackRes.CombinedStackGeom
	solidName := fmt.Sprintf("%s_CNC_Stack_%dx", sanitizeStoolSlug(plant.Name), stackRes.StoolCount)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("solid %s\n", solidName))

	for _, f := range geom.Faces {
		if f.V1 >= len(geom.Vertices) || f.V2 >= len(geom.Vertices) || f.V3 >= len(geom.Vertices) {
			continue
		}
		v1, v2, v3 := geom.Vertices[f.V1], geom.Vertices[f.V2], geom.Vertices[f.V3]
		e1x, e1y, e1z := v2.X-v1.X, v2.Y-v1.Y, v2.Z-v1.Z
		e2x, e2y, e2z := v3.X-v1.X, v3.Y-v1.Y, v3.Z-v1.Z

		nx := e1y*e2z - e1z*e2y
		ny := e1z*e2x - e1x*e2z
		nz := e1x*e2y - e1y*e2x
		if l := math.Sqrt(nx*nx + ny*ny + nz*nz); l > 0 {
			nx, ny, nz = nx/l, ny/l, nz/l
		}

		sb.WriteString(fmt.Sprintf("  facet normal %e %e %e\n", nx, ny, nz))
		sb.WriteString("    outer loop\n")
		sb.WriteString(fmt.Sprintf("      vertex %e %e %e\n", v1.X, v1.Y, v1.Z))
		sb.WriteString(fmt.Sprintf("      vertex %e %e %e\n", v2.X, v2.Y, v2.Z))
		sb.WriteString(fmt.Sprintf("      vertex %e %e %e\n", v3.X, v3.Y, v3.Z))
		sb.WriteString("    endloop\n")
		sb.WriteString("  endfacet\n")
	}

	sb.WriteString(fmt.Sprintf("endsolid %s\n", solidName))
	return sb.String()
}
