package mirror

import (
	"fmt"
	"math"
	"sort"

	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

const (
	// Grid resolutions for the watertight iso-contour round-disc support builder.
	mirrorSupportPreviewGridRes = 144
	mirrorSupportExportGridRes  = 240

	// Thin adhesive film clearance (mm) so mirror glass back caps (z = mirrorGlueFilmOffsetMM)
	// never Z-fight coplanarly with the support's flat glue beds (z = 0).
	mirrorGlueFilmOffsetMM = 0.02
)

type subChainBox struct {
	minX, maxX float64
	minY, maxY float64
	start, end int
}

type mirrorPolySDF struct {
	pts        []expogeom.Pt2D
	minX, maxX float64
	minY, maxY float64
	boxes      []subChainBox
}

// convexHull2D computes the CCW 2D convex hull of pts via Andrew's monotone chain.
func convexHull2D(pts []expogeom.Pt2D) []expogeom.Pt2D {
	if len(pts) <= 2 {
		out := make([]expogeom.Pt2D, len(pts))
		copy(out, pts)
		return out
	}
	sorted := make([]expogeom.Pt2D, len(pts))
	copy(sorted, pts)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].X != sorted[j].X {
			return sorted[i].X < sorted[j].X
		}
		return sorted[i].Y < sorted[j].Y
	})

	dedup := make([]expogeom.Pt2D, 0, len(sorted))
	for _, p := range sorted {
		if len(dedup) == 0 || expogeom.Dist2D(dedup[len(dedup)-1], p) > 1e-7 {
			dedup = append(dedup, p)
		}
	}
	if len(dedup) <= 2 {
		return dedup
	}

	hull := make([]expogeom.Pt2D, 0, 2*len(dedup))
	for _, p := range dedup {
		for len(hull) >= 2 && suppCross2D(hull[len(hull)-2], hull[len(hull)-1], p) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, p)
	}
	lowerLen := len(hull)
	for i := len(dedup) - 2; i >= 0; i-- {
		p := dedup[i]
		for len(hull) > lowerLen && suppCross2D(hull[len(hull)-2], hull[len(hull)-1], p) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, p)
	}
	return hull[:len(hull)-1]
}

func circleFrom2Pts(a, b expogeom.Pt2D) (expogeom.Pt2D, float64) {
	c := expogeom.Pt2D{X: 0.5 * (a.X + b.X), Y: 0.5 * (a.Y + b.Y)}
	return c, 0.5 * expogeom.Dist2D(a, b)
}

func circleFrom3Pts(a, b, c expogeom.Pt2D) (expogeom.Pt2D, float64) {
	d := 2.0 * (a.X*(b.Y-c.Y) + b.X*(c.Y-a.Y) + c.X*(a.Y-b.Y))
	if math.Abs(d) < 1e-9 {
		dab := expogeom.Dist2D(a, b)
		dbc := expogeom.Dist2D(b, c)
		dca := expogeom.Dist2D(c, a)
		if dab >= dbc && dab >= dca {
			return circleFrom2Pts(a, b)
		}
		if dbc >= dca {
			return circleFrom2Pts(b, c)
		}
		return circleFrom2Pts(c, a)
	}
	a2 := a.X*a.X + a.Y*a.Y
	b2 := b.X*b.X + b.Y*b.Y
	c2 := c.X*c.X + c.Y*c.Y
	ux := (a2*(b.Y-c.Y) + b2*(c.Y-a.Y) + c2*(a.Y-b.Y)) / d
	uy := (a2*(c.X-b.X) + b2*(a.X-c.X) + c2*(b.X-a.X)) / d
	center := expogeom.Pt2D{X: ux, Y: uy}
	return center, expogeom.Dist2D(center, a)
}

func welzlMEC(pts []expogeom.Pt2D, n int, boundary [3]expogeom.Pt2D, nB int) (expogeom.Pt2D, float64) {
	if n == 0 || nB == 3 {
		switch nB {
		case 0:
			return expogeom.Pt2D{}, 0
		case 1:
			return boundary[0], 0
		case 2:
			return circleFrom2Pts(boundary[0], boundary[1])
		default:
			return circleFrom3Pts(boundary[0], boundary[1], boundary[2])
		}
	}
	p := pts[n-1]
	c, r := welzlMEC(pts, n-1, boundary, nB)
	if expogeom.Dist2D(p, c) <= r+1e-7 {
		return c, r
	}
	boundary[nB] = p
	return welzlMEC(pts, n-1, boundary, nB+1)
}

// computeMinEnclosingCircle computes the exact deterministic Minimum Enclosing Circle
// of a 2D point cloud by reducing to its 2D convex hull and solving via Welzl's algorithm.
func computeMinEnclosingCircle(allPts []expogeom.Pt2D) (expogeom.Pt2D, float64) {
	if len(allPts) == 0 {
		return expogeom.Pt2D{}, 100.0
	}
	hull := convexHull2D(allPts)
	m := len(hull)
	if m == 1 {
		return hull[0], 0
	}
	if m == 2 {
		return circleFrom2Pts(hull[0], hull[1])
	}

	// Deterministic low-discrepancy permutation of convex hull vertices for linear-time Welzl
	perm := make([]expogeom.Pt2D, m)
	copy(perm, hull)
	var state uint64 = 0x9e3779b97f4a7c15
	for i := m - 1; i > 0; i-- {
		state = state*6364136223846793005 + 1442695040888963407
		j := int(state>>33) % (i + 1)
		perm[i], perm[j] = perm[j], perm[i]
	}

	var b [3]expogeom.Pt2D
	center, radius := welzlMEC(perm, m, b, 0)
	for _, p := range allPts {
		if d := expogeom.Dist2D(p, center); d > radius {
			radius = d
		}
	}
	return center, radius
}

func newMirrorPolySDF(loop []expogeom.Pt2D) *mirrorPolySDF {
	ccw := expogeom.EnsureCCW(loop)
	cleaned := make([]expogeom.Pt2D, 0, len(ccw))
	for _, p := range ccw {
		if len(cleaned) == 0 || expogeom.Dist2D(cleaned[len(cleaned)-1], p) > 1e-5 {
			cleaned = append(cleaned, p)
		}
	}
	if len(cleaned) > 1 && expogeom.Dist2D(cleaned[0], cleaned[len(cleaned)-1]) <= 1e-5 {
		cleaned = cleaned[:len(cleaned)-1]
	}
	n := len(cleaned)
	if n < 3 {
		return nil
	}

	minX, minY := math.MaxFloat64, math.MaxFloat64
	maxX, maxY := -math.MaxFloat64, -math.MaxFloat64
	for _, p := range cleaned {
		if p.X < minX {
			minX = p.X
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}

	const chunkSize = 16
	var boxes []subChainBox
	for s := 0; s < n; s += chunkSize {
		e := min(s+chunkSize, n)
		bMinX, bMinY := math.MaxFloat64, math.MaxFloat64
		bMaxX, bMaxY := -math.MaxFloat64, -math.MaxFloat64
		for k := s; k <= e; k++ {
			pt := cleaned[k%n]
			if pt.X < bMinX {
				bMinX = pt.X
			}
			if pt.X > bMaxX {
				bMaxX = pt.X
			}
			if pt.Y < bMinY {
				bMinY = pt.Y
			}
			if pt.Y > bMaxY {
				bMaxY = pt.Y
			}
		}
		boxes = append(boxes, subChainBox{
			minX: bMinX, maxX: bMaxX,
			minY: bMinY, maxY: bMaxY,
			start: s, end: e,
		})
	}

	return &mirrorPolySDF{
		pts:   cleaned,
		minX:  minX,
		maxX:  maxX,
		minY:  minY,
		maxY:  maxY,
		boxes: boxes,
	}
}

func boxLowerBoundDistSq(qx, qy, minX, maxX, minY, maxY float64) float64 {
	var dx, dy float64
	if qx < minX {
		dx = minX - qx
	} else if qx > maxX {
		dx = qx - maxX
	}
	if qy < minY {
		dy = minY - qy
	} else if qy > maxY {
		dy = qy - maxY
	}
	return dx*dx + dy*dy
}

func (p *mirrorPolySDF) contains(q expogeom.Pt2D) bool {
	if q.X < p.minX || q.X > p.maxX || q.Y < p.minY || q.Y > p.maxY {
		return false
	}
	return expogeom.PointInPolygon(q, p.pts)
}

func (p *mirrorPolySDF) unsignedDistWithBound(q expogeom.Pt2D, upperBound float64) float64 {
	bestSq := upperBound * upperBound
	if upperBound >= 1e15 {
		bestSq = math.MaxFloat64
	}
	if boxLowerBoundDistSq(q.X, q.Y, p.minX, p.maxX, p.minY, p.maxY) >= bestSq {
		return upperBound
	}
	n := len(p.pts)
	for _, b := range p.boxes {
		if boxLowerBoundDistSq(q.X, q.Y, b.minX, b.maxX, b.minY, b.maxY) >= bestSq {
			continue
		}
		for k := b.start; k < b.end; k++ {
			a := p.pts[k]
			c := p.pts[(k+1)%n]
			dx, dy := c.X-a.X, c.Y-a.Y
			lSq := dx*dx + dy*dy
			t := 0.0
			if lSq > 1e-18 {
				t = ((q.X-a.X)*dx + (q.Y-a.Y)*dy) / lSq
				if t < 0.0 {
					t = 0.0
				} else if t > 1.0 {
					t = 1.0
				}
			}
			px := a.X + t*dx - q.X
			py := a.Y + t*dy - q.Y
			dSq := px*px + py*py
			if dSq < bestSq {
				bestSq = dSq
			}
		}
	}
	return math.Sqrt(bestSq)
}

func (p *mirrorPolySDF) signedDist(q expogeom.Pt2D) float64 {
	d := p.unsignedDistWithBound(q, math.MaxFloat64)
	if p.contains(q) {
		return -d
	}
	return d
}

type suppVert struct {
	x, y    float64
	z       float64
	dOmega  float64
	dMirror float64
}

func suppCross2D(a, b, c expogeom.Pt2D) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func suppSignedAreaIndexed(verts []suppVert, ring []int) float64 {
	n := len(ring)
	if n < 3 {
		return 0
	}
	sum := 0.0
	for i := range n {
		a := verts[ring[i]]
		b := verts[ring[(i+1)%n]]
		sum += a.x*b.y - b.x*a.y
	}
	return 0.5 * sum
}

func suppPointInTri2D(p, a, b, c expogeom.Pt2D) bool {
	c1 := suppCross2D(a, b, p)
	c2 := suppCross2D(b, c, p)
	c3 := suppCross2D(c, a, p)
	const eps = -1e-9
	return c1 >= eps && c2 >= eps && c3 >= eps
}

// triangulateIndexedLoop ear-clips a closed CCW vertex index ring WITHOUT ever dropping
// any ring index or skipping degenerate boundary triangles, guaranteeing 100% half-edge
// watertightness with the adjacent boundary triangles.
func triangulateIndexedLoop(verts []suppVert, ring []int) [][3]int {
	n := len(ring)
	if n < 3 {
		return nil
	}
	idx := make([]int, n)
	copy(idx, ring)

	tris := make([][3]int, 0, n-2)
	guard := 0
	maxGuard := n * n * 3

	for len(idx) > 3 && guard < maxGuard {
		guard++
		m := len(idx)
		earFound := false

		for pass := range 2 {
			areaEps := 1e-9
			if pass == 1 {
				areaEps = -1e-8
			}
			for k := range m {
				iPrev := idx[(k+m-1)%m]
				iCurr := idx[k]
				iNext := idx[(k+1)%m]
				a := expogeom.Pt2D{X: verts[iPrev].x, Y: verts[iPrev].y}
				b := expogeom.Pt2D{X: verts[iCurr].x, Y: verts[iCurr].y}
				c := expogeom.Pt2D{X: verts[iNext].x, Y: verts[iNext].y}

				if suppCross2D(a, b, c) <= areaEps {
					continue
				}

				hasInside := false
				for j := range m {
					ij := idx[j]
					if ij == iPrev || ij == iCurr || ij == iNext {
						continue
					}
					p := expogeom.Pt2D{X: verts[ij].x, Y: verts[ij].y}
					if expogeom.Dist2D(p, a) < 1e-7 || expogeom.Dist2D(p, b) < 1e-7 || expogeom.Dist2D(p, c) < 1e-7 {
						continue
					}
					if suppPointInTri2D(p, a, b, c) {
						hasInside = true
						break
					}
				}
				if !hasInside {
					tris = append(tris, [3]int{iPrev, iCurr, iNext})
					idx = append(idx[:k], idx[k+1:]...)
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
			bestCross := -math.MaxFloat64
			for k := range m {
				iPrev := idx[(k+m-1)%m]
				iCurr := idx[k]
				iNext := idx[(k+1)%m]
				a := expogeom.Pt2D{X: verts[iPrev].x, Y: verts[iPrev].y}
				b := expogeom.Pt2D{X: verts[iCurr].x, Y: verts[iCurr].y}
				c := expogeom.Pt2D{X: verts[iNext].x, Y: verts[iNext].y}
				cr := suppCross2D(a, b, c)
				if cr > bestCross {
					bestCross = cr
					bestK = k
				}
			}
			iPrev := idx[(bestK+m-1)%m]
			iCurr := idx[bestK]
			iNext := idx[(bestK+1)%m]
			tris = append(tris, [3]int{iPrev, iCurr, iNext})
			idx = append(idx[:bestK], idx[bestK+1:]...)
		}
	}

	if len(idx) == 3 {
		tris = append(tris, [3]int{idx[0], idx[1], idx[2]})
	}
	return tris
}

// chainDirectedRings chains directed boundary segments (u -> v) where every boundary vertex
// has in-degree 1 and out-degree 1 into closed vertex index rings.
func chainDirectedRings(segs [][2]int) ([][]int, bool) {
	if len(segs) == 0 {
		return nil, true
	}
	nextMap := make(map[int]int, len(segs))
	inDeg := make(map[int]int, len(segs))
	for _, s := range segs {
		if s[0] == s[1] {
			continue
		}
		if _, exists := nextMap[s[0]]; exists {
			return nil, false
		}
		nextMap[s[0]] = s[1]
		inDeg[s[1]]++
	}
	for u := range nextMap {
		if inDeg[u] != 1 {
			return nil, false
		}
	}

	visited := make(map[int]bool, len(nextMap))
	var rings [][]int
	for _, s := range segs {
		start := s[0]
		if visited[start] {
			continue
		}
		if _, ok := nextMap[start]; !ok {
			continue
		}
		var ring []int
		curr := start
		for !visited[curr] {
			visited[curr] = true
			ring = append(ring, curr)
			nxt, ok := nextMap[curr]
			if !ok {
				return nil, false
			}
			curr = nxt
		}
		if curr != start || len(ring) < 3 {
			return nil, false
		}
		rings = append(rings, ring)
	}
	if len(visited) != len(nextMap) {
		return nil, false
	}
	return rings, true
}

// computeGlazeHeightValue evaluates the smooth glazed-ceramic surface height z in [0, altitude]:
//   - Rises smoothly from z = 0 at every mirror edge (dm = 0) and at the circular outer rim (dOut = 0)
//   - Reaches exact SupportAltitude along every narrow channel between mirror pieces (s1 == s2)
//   - Smoothly saturates over rampWidth to a serene full-altitude ceramic plateau across the wider
//     crescent zones of the round disc, rounding down in a classic bullnose at the circular perimeter.
func computeGlazeHeightValue(dm, d2, dOut float64, hasMultiplePieces bool, rampWidth, altitude float64) float64 {
	if dm <= 0.0 || dOut <= 0.0 || altitude <= 1e-6 {
		return 0.0
	}
	s1 := math.Min(dm, dOut)
	s2 := math.Max(dm, dOut)
	if hasMultiplePieces && d2 > 0.0 && d2 < s2 {
		s2 = d2
	}
	ts1 := rampWidth * math.Tanh(s1/rampWidth)
	ts2 := rampWidth * math.Tanh(s2/rampWidth)
	denom := ts1 + ts2
	if denom <= 1e-9 {
		return 0.0
	}
	tau := math.Min(1.0, (2.0*ts1)/denom)
	halfSpan := 0.5 * (s1 + s2)
	pinchCap := math.Tanh(halfSpan / math.Max(0.20*altitude, 0.5))
	return altitude * pinchCap * math.Sin(0.5*math.Pi*tau)
}

// buildSupportGeometryAndOutline builds a closed 2-manifold watertight 3D BufferGeometry
// for the mirror's round ceramic disc support:
//   - Exact circular outer contour centered at m.discCenter with radius m.discRadius
//   - Flat back plate at z = -m.supportBackThick
//   - Flat glue beds at z = 0 under every mirror piece (core + crescent petals)
//   - Smooth convex ceramic relief rising from z = 0 at every mirror edge to z = m.supportAltitude
//     between all mirror pieces and across the round ceramic disc, rounding smoothly at the circular rim.
func buildSupportGeometryAndOutline(
	stage3d *threejs.Stage,
	m *mirrorBuiltContours,
	gridRes int,
) (*threejs.BufferGeometry, []expogeom.Pt2D) {
	geom := (&threejs.BufferGeometry{Name: "Mirror Ceramic Support Geom"}).Stage(stage3d)
	if m == nil {
		return geom, nil
	}

	pieces := make([]*mirrorPolySDF, 0, 1+len(m.petalLoops))
	if coreP := newMirrorPolySDF(m.coreLoop); coreP != nil {
		pieces = append(pieces, coreP)
	}
	for _, pl := range m.petalLoops {
		if pp := newMirrorPolySDF(pl); pp != nil {
			pieces = append(pieces, pp)
		}
	}
	if len(pieces) == 0 {
		return geom, nil
	}

	border := math.Max(m.supportBorder, 1.5)
	backThick := math.Max(m.supportBackThick, 1.5)
	altitude := math.Max(m.supportAltitude, 0.0)
	discCX := m.discCenter.X
	discCY := m.discCenter.Y
	discR := math.Max(m.discRadius, 20.0)
	rampWidth := math.Max(0.70*border, 5.0)
	hasMulti := len(pieces) > 1

	if gridRes < 64 {
		gridRes = 64
	}
	pad := 0.04*discR + 8.0
	fullSpan := 2.0 * (discR + pad)
	step := fullSpan / float64(gridRes)

	nGrid := max(int(math.Ceil(fullSpan/step)), 32)
	nx, ny := nGrid, nGrid
	x0 := discCX - 0.5*float64(nx)*step
	y0 := discCY - 0.5*float64(ny)*step

	stride := nx + 1
	total := stride * (ny + 1)
	d1 := make([]float64, total)
	d2 := make([]float64, total)
	dOmega := make([]float64, total)

	// Evaluate analytic signed distance to the round disc (dOmega) and exact distances (d1, d2) to mirror pieces.
	for j := 0; j <= ny; j++ {
		qy := y0 + float64(j)*step
		for i := 0; i <= nx; i++ {
			idx := j*stride + i
			qx := x0 + float64(i)*step

			rFromCenter := math.Hypot(qx-discCX, qy-discCY)
			do := rFromCenter - discR
			if i == 0 || i == nx || j == 0 || j == ny {
				do = math.Max(do, step)
			}
			dOmega[idx] = do

			// Outside a 2-cell band beyond the round disc we don't even need exact piece distances
			if do > 2.5*step {
				d1[idx] = do + border
				d2[idx] = do + border
				continue
			}

			q := expogeom.Pt2D{X: qx, Y: qy}
			best1 := math.MaxFloat64
			best2 := math.MaxFloat64
			for _, poly := range pieces {
				insideBox := qx >= poly.minX && qx <= poly.maxX && qy >= poly.minY && qy <= poly.maxY
				if !insideBox {
					if best2 < 1e15 && boxLowerBoundDistSq(qx, qy, poly.minX, poly.maxX, poly.minY, poly.maxY) >= best2*best2 {
						continue
					}
					sd := poly.unsignedDistWithBound(q, best2)
					if sd < best1 {
						best2 = best1
						best1 = sd
					} else if sd < best2 {
						best2 = sd
					}
				} else {
					sd := poly.signedDist(q)
					if sd < best1 {
						best2 = best1
						best1 = sd
					} else if sd < best2 {
						best2 = sd
					}
				}
			}
			d1[idx] = best1
			d2[idx] = best2
		}
	}

	zGrid := make([]float64, total)
	isGlazeNode := make([]bool, total)
	if altitude > 1e-6 {
		for idx := range total {
			dm := d1[idx]
			dOut := -dOmega[idx]
			if dm <= 0.0 || dOut <= 0.0 {
				continue
			}
			isGlazeNode[idx] = true
			zGrid[idx] = computeGlazeHeightValue(dm, d2[idx], dOut, hasMulti, rampWidth, altitude)
		}

		tmpZ := make([]float64, total)
		taubinStep := func(src, dst []float64, weight float64) {
			copy(dst, src)
			for j := 1; j < ny; j++ {
				row := j * stride
				for i := 1; i < nx; i++ {
					idx := row + i
					if !isGlazeNode[idx] {
						continue
					}
					avg := 0.15*(src[idx-1]+src[idx+1]+src[idx-stride]+src[idx+stride]) +
						0.10*(src[idx-stride-1]+src[idx-stride+1]+src[idx+stride-1]+src[idx+stride+1])
					v := src[idx] + weight*(avg-src[idx])
					if v < 0.0 {
						v = 0.0
					} else if v > altitude {
						v = altitude
					}
					dst[idx] = v
				}
			}
		}
		for range 3 {
			taubinStep(zGrid, tmpZ, 0.42)
			taubinStep(tmpZ, zGrid, -0.44)
		}
	}

	verts := make([]suppVert, total, total+8*(nx+ny))
	for j := 0; j <= ny; j++ {
		qy := y0 + float64(j)*step
		for i := 0; i <= nx; i++ {
			idx := j*stride + i
			do := dOmega[idx]
			if math.Abs(do) < 1e-6 {
				do = -1e-6
			}
			dm := d1[idx]
			if math.Abs(dm) < 1e-6 {
				dm = -1e-6
			}
			z := zGrid[idx]
			if do > 0 || dm < 0 {
				z = 0.0
			}
			verts[idx] = suppVert{
				x:       x0 + float64(i)*step,
				y:       qy,
				z:       z,
				dOmega:  do,
				dMirror: dm,
			}
		}
	}

	// Stage 1: Clip grid triangles to the exact round disc Omega = { dOmega <= 0 },
	// snapping every boundary crossing radially onto the exact circle of radius discR.
	omegaEdgeSplit := make(map[[2]int]int, 4*(nx+ny))
	getOmegaSplit := func(u, v int) int {
		a, b := u, v
		if a > b {
			a, b = b, a
		}
		key := [2]int{a, b}
		if id, ok := omegaEdgeSplit[key]; ok {
			return id
		}
		vu, vv := verts[u], verts[v]
		t := 0.5
		if math.Abs(vu.dOmega-vv.dOmega) > 1e-12 {
			t = vu.dOmega / (vu.dOmega - vv.dOmega)
		}
		px := vu.x + t*(vv.x-vu.x)
		py := vu.y + t*(vv.y-vu.y)
		// Exact radial projection onto the round disc circle
		dx, dy := px-discCX, py-discCY
		rLen := math.Hypot(dx, dy)
		if rLen > 1e-9 {
			px = discCX + discR*(dx/rLen)
			py = discCY + discR*(dy/rLen)
		}
		id := len(verts)
		verts = append(verts, suppVert{
			x:       px,
			y:       py,
			z:       0.0,
			dOmega:  0.0,
			dMirror: 1.0,
		})
		omegaEdgeSplit[key] = id
		return id
	}

	omegaTris := make([][3]int, 0, nx*ny)
	outerSegs := make([][2]int, 0, 4*(nx+ny))

	clipGridTriToOmega := func(a, b, c int) {
		inA := verts[a].dOmega < 0
		inB := verts[b].dOmega < 0
		inC := verts[c].dOmega < 0
		cnt := 0
		if inA {
			cnt++
		}
		if inB {
			cnt++
		}
		if inC {
			cnt++
		}
		switch cnt {
		case 0:
			return
		case 3:
			omegaTris = append(omegaTris, [3]int{a, b, c})
		case 1:
			if inB {
				a, b, c = b, c, a
			} else if inC {
				a, b, c = c, a, b
			}
			pAB := getOmegaSplit(a, b)
			pAC := getOmegaSplit(a, c)
			omegaTris = append(omegaTris, [3]int{a, pAB, pAC})
			outerSegs = append(outerSegs, [2]int{pAB, pAC})
		case 2:
			if !inA {
				a, b, c = b, c, a
			} else if !inB {
				a, b, c = c, a, b
			}
			pBC := getOmegaSplit(b, c)
			pAC := getOmegaSplit(a, c)
			omegaTris = append(omegaTris, [3]int{a, b, pBC}, [3]int{a, pBC, pAC})
			outerSegs = append(outerSegs, [2]int{pBC, pAC})
		}
	}

	for j := range ny {
		for i := range nx {
			v00 := j*stride + i
			v10 := v00 + 1
			v01 := v00 + stride
			v11 := v01 + 1
			if verts[v00].dOmega > 0 && verts[v10].dOmega > 0 && verts[v01].dOmega > 0 && verts[v11].dOmega > 0 {
				continue
			}
			if (i+j)%2 == 0 {
				clipGridTriToOmega(v00, v10, v11)
				clipGridTriToOmega(v00, v11, v01)
			} else {
				clipGridTriToOmega(v00, v10, v01)
				clipGridTriToOmega(v10, v11, v01)
			}
		}
	}

	// Stage 2: Split omegaTris along the exact mirror contours dMirror = 0.
	mirrorEdgeSplit := make(map[[2]int]int, 8*(nx+ny))
	getMirrorSplit := func(u, v int) int {
		a, b := u, v
		if a > b {
			a, b = b, a
		}
		key := [2]int{a, b}
		if id, ok := mirrorEdgeSplit[key]; ok {
			return id
		}
		vu, vv := verts[u], verts[v]
		t := 0.5
		if math.Abs(vu.dMirror-vv.dMirror) > 1e-12 {
			t = vu.dMirror / (vu.dMirror - vv.dMirror)
		}
		id := len(verts)
		verts = append(verts, suppVert{
			x:       vu.x + t*(vv.x-vu.x),
			y:       vu.y + t*(vv.y-vu.y),
			z:       0.0,
			dOmega:  -1.0,
			dMirror: 0.0,
		})
		mirrorEdgeSplit[key] = id
		return id
	}

	glazeTris := make([][3]int, 0, len(omegaTris)/2)
	flatPocketGridTris := make([][3]int, 0, len(omegaTris)/2)
	pocketCCWSegs := make([][2]int, 0, 8*(nx+ny))

	for _, tri := range omegaTris {
		a, b, c := tri[0], tri[1], tri[2]
		outA := verts[a].dMirror > 0
		outB := verts[b].dMirror > 0
		outC := verts[c].dMirror > 0
		cnt := 0
		if outA {
			cnt++
		}
		if outB {
			cnt++
		}
		if outC {
			cnt++
		}
		switch cnt {
		case 3:
			glazeTris = append(glazeTris, [3]int{a, b, c})
		case 0:
			flatPocketGridTris = append(flatPocketGridTris, [3]int{a, b, c})
		case 1:
			if outB {
				a, b, c = b, c, a
			} else if outC {
				a, b, c = c, a, b
			}
			pAB := getMirrorSplit(a, b)
			pAC := getMirrorSplit(a, c)
			glazeTris = append(glazeTris, [3]int{a, pAB, pAC})
			flatPocketGridTris = append(flatPocketGridTris, [3]int{pAB, b, c}, [3]int{pAB, c, pAC})
			pocketCCWSegs = append(pocketCCWSegs, [2]int{pAC, pAB})
		case 2:
			if !outA {
				a, b, c = b, c, a
			} else if !outB {
				a, b, c = c, a, b
			}
			pBC := getMirrorSplit(b, c)
			pAC := getMirrorSplit(a, c)
			glazeTris = append(glazeTris, [3]int{a, b, pBC}, [3]int{a, pBC, pAC})
			flatPocketGridTris = append(flatPocketGridTris, [3]int{pBC, c, pAC})
			pocketCCWSegs = append(pocketCCWSegs, [2]int{pAC, pBC})
		}
	}

	// Stage 2b: Adaptive cross-channel subdivision + curvilinear 2D tangential relaxation +
	// exact height re-evaluation & mesh Taubin fairing so narrow diagonal channels and wide
	// round-disc ceramic bays flow seamlessly without Cartesian artifacts.
	if len(glazeTris) > 0 {
		isBoundaryVert := func() []bool {
			bv := make([]bool, len(verts))
			for _, s := range outerSegs {
				bv[s[0]], bv[s[1]] = true, true
			}
			for _, s := range pocketCCWSegs {
				bv[s[0]], bv[s[1]] = true, true
			}
			for _, tri := range flatPocketGridTris {
				bv[tri[0]], bv[tri[1]], bv[tri[2]] = true, true, true
			}
			return bv
		}

		for subPass := range 2 {
			bVert := isBoundaryVert()
			edgeCount := make(map[[2]int]int, len(glazeTris)*2)
			for _, tri := range glazeTris {
				for k := range 3 {
					u, v := tri[k], tri[(k+1)%3]
					if u > v {
						u, v = v, u
					}
					edgeCount[[2]int{u, v}]++
				}
			}

			splitMid := make(map[[2]int]int)
			for ek, cnt := range edgeCount {
				if cnt != 2 {
					continue
				}
				u, v := ek[0], ek[1]
				shouldSplit := false
				if subPass == 0 {
					shouldSplit = bVert[u] && bVert[v]
				} else {
					shouldSplit = bVert[u] != bVert[v]
				}
				if !shouldSplit {
					continue
				}
				midID := len(verts)
				verts = append(verts, suppVert{
					x:       0.5 * (verts[u].x + verts[v].x),
					y:       0.5 * (verts[u].y + verts[v].y),
					z:       0.0,
					dOmega:  -1.0,
					dMirror: 1.0,
				})
				splitMid[ek] = midID
			}
			if len(splitMid) == 0 {
				continue
			}

			lookupMid := func(u, v int) (int, bool) {
				if u > v {
					u, v = v, u
				}
				id, ok := splitMid[[2]int{u, v}]
				return id, ok
			}

			nextTris := make([][3]int, 0, len(glazeTris)+2*len(splitMid))
			for _, tri := range glazeTris {
				a, b, c := tri[0], tri[1], tri[2]
				mAB, sAB := lookupMid(a, b)
				mBC, sBC := lookupMid(b, c)
				mCA, sCA := lookupMid(c, a)
				nSplit := 0
				if sAB {
					nSplit++
				}
				if sBC {
					nSplit++
				}
				if sCA {
					nSplit++
				}
				switch nSplit {
				case 0:
					nextTris = append(nextTris, tri)
				case 1:
					if sBC {
						a, b, c = b, c, a
						mAB = mBC
					} else if sCA {
						a, b, c = c, a, b
						mAB = mCA
					}
					nextTris = append(nextTris, [3]int{a, mAB, c}, [3]int{mAB, b, c})
				case 2:
					if !sAB {
						a, b, c = b, c, a
						mAB, mBC = mBC, mCA
					} else if !sBC {
						a, b, c = c, a, b
						mAB, mBC = mCA, mAB
					}
					nextTris = append(nextTris,
						[3]int{a, mAB, c},
						[3]int{mAB, mBC, c},
						[3]int{mAB, b, mBC},
					)
				case 3:
					nextTris = append(nextTris,
						[3]int{a, mAB, mCA},
						[3]int{mAB, b, mBC},
						[3]int{mCA, mBC, c},
						[3]int{mAB, mBC, mCA},
					)
				}
			}
			glazeTris = nextTris
		}

		nV := len(verts)
		pinned := isBoundaryVert()
		inGlaze := make([]bool, nV)
		adj := make([][]int, nV)
		incTris := make([][]int, nV)
		addNeighbor := func(u, v int) {
			for _, ex := range adj[u] {
				if ex == v {
					return
				}
			}
			adj[u] = append(adj[u], v)
		}
		for tIdx, tri := range glazeTris {
			a, b, c := tri[0], tri[1], tri[2]
			inGlaze[a], inGlaze[b], inGlaze[c] = true, true, true
			addNeighbor(a, b)
			addNeighbor(a, c)
			addNeighbor(b, a)
			addNeighbor(b, c)
			addNeighbor(c, a)
			addNeighbor(c, b)
			if !pinned[a] {
				incTris[a] = append(incTris[a], tIdx)
			}
			if !pinned[b] {
				incTris[b] = append(incTris[b], tIdx)
			}
			if !pinned[c] {
				incTris[c] = append(incTris[c], tIdx)
			}
		}

		var freeVerts []int
		for v := range nV {
			if inGlaze[v] && !pinned[v] && len(adj[v]) >= 3 {
				freeVerts = append(freeVerts, v)
			}
		}

		for range 4 {
			for _, v := range freeVerts {
				nbrs := adj[v]
				sumX, sumY := 0.0, 0.0
				for _, nb := range nbrs {
					sumX += verts[nb].x
					sumY += verts[nb].y
				}
				inv := 1.0 / float64(len(nbrs))
				candX := 0.56*verts[v].x + 0.44*(sumX*inv)
				candY := 0.56*verts[v].y + 0.44*(sumY*inv)

				oldX, oldY := verts[v].x, verts[v].y
				verts[v].x, verts[v].y = candX, candY
				valid := true
				for _, tIdx := range incTris[v] {
					tr := glazeTris[tIdx]
					pa := expogeom.Pt2D{X: verts[tr[0]].x, Y: verts[tr[0]].y}
					pb := expogeom.Pt2D{X: verts[tr[1]].x, Y: verts[tr[1]].y}
					pc := expogeom.Pt2D{X: verts[tr[2]].x, Y: verts[tr[2]].y}
					if suppCross2D(pa, pb, pc) <= 1e-5 {
						valid = false
						break
					}
				}
				if !valid {
					verts[v].x, verts[v].y = oldX, oldY
				}
			}
		}

		if altitude > 1e-6 {
			for _, v := range freeVerts {
				q := expogeom.Pt2D{X: verts[v].x, Y: verts[v].y}
				best1, best2 := math.MaxFloat64, math.MaxFloat64
				for _, poly := range pieces {
					if best2 < 1e15 && boxLowerBoundDistSq(q.X, q.Y, poly.minX, poly.maxX, poly.minY, poly.maxY) >= best2*best2 {
						continue
					}
					sd := poly.unsignedDistWithBound(q, best2)
					if sd < best1 {
						best2 = best1
						best1 = sd
					} else if sd < best2 {
						best2 = sd
					}
				}
				dOut := discR - math.Hypot(q.X-discCX, q.Y-discCY)
				verts[v].z = computeGlazeHeightValue(best1, best2, dOut, hasMulti, rampWidth, altitude)
			}

			bufZ := make([]float64, nV)
			meshTaubin := func(weight float64) {
				for _, v := range freeVerts {
					nbrs := adj[v]
					sumZ := 0.0
					for _, nb := range nbrs {
						sumZ += verts[nb].z
					}
					avgZ := sumZ / float64(len(nbrs))
					nz := verts[v].z + weight*(avgZ-verts[v].z)
					if nz < 0.0 {
						nz = 0.0
					} else if nz > altitude {
						nz = altitude
					}
					bufZ[v] = nz
				}
				for _, v := range freeVerts {
					verts[v].z = bufZ[v]
				}
			}
			for range 3 {
				meshTaubin(0.38)
				meshTaubin(-0.40)
			}
		}
	}

	// Stage 3: Chain outer circle ring and inner mirror pocket rings for compact flat triangulation.
	outerRings, okOuter := chainDirectedRings(outerSegs)
	hasOuterHole := false
	if okOuter {
		for _, r := range outerRings {
			if suppSignedAreaIndexed(verts, r) <= 0 {
				hasOuterHole = true
			}
		}
	}
	circleOutline := expogeom.MakeCircleLoop(discCX, discCY, discR, 256)

	pocketRings, okPockets := chainDirectedRings(pocketCCWSegs)
	hasPocketHole := false
	if okPockets {
		for _, r := range pocketRings {
			if suppSignedAreaIndexed(verts, r) <= 0 {
				hasPocketHole = true
				break
			}
		}
	}

	// Stage 4: Emit compact, 100% watertight 3D vertices and faces into BufferGeometry.
	frontMap := make([]int, len(verts))
	for i := range frontMap {
		frontMap[i] = -1
	}
	getFrontVert := func(poolID int) int {
		if gID := frontMap[poolID]; gID >= 0 {
			return gID
		}
		v := verts[poolID]
		gID := len(geom.Vertices)
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("SupportFV_%d", gID),
			X:    v.x,
			Y:    v.y + m.yLift,
			Z:    v.z,
		}).Stage(stage3d))
		frontMap[poolID] = gID
		return gID
	}
	emitFace := func(tag string, idx int, v1, v2, v3 int) {
		geom.Faces = append(geom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("%s_%d", tag, idx),
			V1:   v1,
			V2:   v2,
			V3:   v3,
		}).Stage(stage3d))
	}

	for i, tri := range glazeTris {
		emitFace("SuppGlaze", i, getFrontVert(tri[0]), getFrontVert(tri[1]), getFrontVert(tri[2]))
	}

	if okPockets && !hasPocketHole {
		pFaceIdx := 0
		for _, ring := range pocketRings {
			pTris := triangulateIndexedLoop(verts, ring)
			for _, tri := range pTris {
				emitFace("SuppBed", pFaceIdx, getFrontVert(tri[0]), getFrontVert(tri[1]), getFrontVert(tri[2]))
				pFaceIdx++
			}
		}
	} else {
		for i, tri := range flatPocketGridTris {
			emitFace("SuppBedG", i, getFrontVert(tri[0]), getFrontVert(tri[1]), getFrontVert(tri[2]))
		}
	}

	backMap := make([]int, len(verts))
	for i := range backMap {
		backMap[i] = -1
	}
	getBackVert := func(poolID int) int {
		if gID := backMap[poolID]; gID >= 0 {
			return gID
		}
		v := verts[poolID]
		gID := len(geom.Vertices)
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("SupportBV_%d", gID),
			X:    v.x,
			Y:    v.y + m.yLift,
			Z:    -backThick,
		}).Stage(stage3d))
		backMap[poolID] = gID
		return gID
	}

	if okOuter && !hasOuterHole && len(outerRings) > 0 {
		wallIdx := 0
		backIdx := 0
		for _, ring := range outerRings {
			kLen := len(ring)
			for k := range kLen {
				u := ring[k]
				v := ring[(k+1)%kLen]
				f0, f1 := getFrontVert(u), getFrontVert(v)
				b0, b1 := getBackVert(u), getBackVert(v)
				emitFace("SuppRim1", wallIdx, b0, b1, f1)
				emitFace("SuppRim2", wallIdx, b0, f1, f0)
				wallIdx++
			}
			bTris := triangulateIndexedLoop(verts, ring)
			for _, tri := range bTris {
				emitFace("SuppBack", backIdx, getBackVert(tri[0]), getBackVert(tri[2]), getBackVert(tri[1]))
				backIdx++
			}
		}
	} else {
		for i, seg := range outerSegs {
			f0, f1 := getFrontVert(seg[0]), getFrontVert(seg[1])
			b0, b1 := getBackVert(seg[0]), getBackVert(seg[1])
			emitFace("SuppRim1", i, b0, b1, f1)
			emitFace("SuppRim2", i, b0, f1, f0)
		}
		for i, tri := range omegaTris {
			emitFace("SuppBackG", i, getBackVert(tri[0]), getBackVert(tri[2]), getBackVert(tri[1]))
		}
	}

	return geom, circleOutline
}
