package expogeom

import (
	"fmt"
	"math"
	"sort"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func cross2D(a, b, c Pt2D) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func pointInTriangle2D(p, a, b, c Pt2D) bool {
	c1 := cross2D(a, b, p)
	c2 := cross2D(b, c, p)
	c3 := cross2D(c, a, p)
	const eps = -1e-9
	return c1 >= eps && c2 >= eps && c3 >= eps
}

func cleanSimpleLoop(pts []Pt2D) []Pt2D {
	out := make([]Pt2D, 0, len(pts))
	for _, p := range pts {
		if len(out) == 0 || Dist2D(out[len(out)-1], p) > 1e-6 {
			out = append(out, p)
		}
	}
	if len(out) > 1 && Dist2D(out[0], out[len(out)-1]) <= 1e-6 {
		out = out[:len(out)-1]
	}
	return out
}

// mergeHoleIntoOuter splices a CW hole into a CCW outer polygon via a visible horizontal-ray bridge cut.
func mergeHoleIntoOuter(outer []Pt2D, holeCW []Pt2D) []Pt2D {
	if len(holeCW) < 3 || len(outer) < 3 {
		return outer
	}
	// 1. Find rightmost vertex M of hole
	mIdx := 0
	for i := 1; i < len(holeCW); i++ {
		if holeCW[i].X > holeCW[mIdx].X || (holeCW[i].X == holeCW[mIdx].X && holeCW[i].Y < holeCW[mIdx].Y) {
			mIdx = i
		}
	}
	mPt := holeCW[mIdx]

	// 2. Cast horizontal ray +X from mPt to find closest intersection with outer edges
	nO := len(outer)
	bestX := math.MaxFloat64
	bestEdge := -1
	var hitPt Pt2D

	for i := range nO {
		a := outer[i]
		b := outer[(i+1)%nO]
		if (a.Y > mPt.Y) == (b.Y > mPt.Y) {
			continue
		}
		t := (mPt.Y - a.Y) / (b.Y - a.Y)
		ix := a.X + t*(b.X-a.X)
		if ix >= mPt.X-1e-9 && ix < bestX {
			bestX = ix
			bestEdge = i
			hitPt = Pt2D{X: ix, Y: mPt.Y}
		}
	}
	if bestEdge < 0 {
		// Fallback: connect to closest outer vertex
		bestD := math.MaxFloat64
		bestV := 0
		for i, p := range outer {
			d := Dist2D(mPt, p)
			if d < bestD {
				bestD = d
				bestV = i
			}
		}
		return spliceAtVertices(outer, bestV, holeCW, mIdx)
	}

	// Pick endpoint P of intersected edge with larger X, then check if any reflex outer vertex lies inside triangle (mPt, hitPt, P).
	iA := bestEdge
	iB := (bestEdge + 1) % nO
	pIdx := iA
	if outer[iB].X > outer[iA].X {
		pIdx = iB
	}
	pPt := outer[pIdx]

	// Ensure triangle (mPt, hitPt, pPt) is CCW for pointInTriangle2D test
	tA, tB, tC := mPt, hitPt, pPt
	if cross2D(tA, tB, tC) < 0 {
		tB, tC = tC, tB
	}

	bestAngle := math.MaxFloat64
	bestBridgeIdx := pIdx
	foundReflex := false
	for i := range nO {
		if i == pIdx {
			continue
		}
		prev := outer[(i+nO-1)%nO]
		curr := outer[i]
		next := outer[(i+1)%nO]
		// Reflex in CCW polygon if cross2D(prev, curr, next) < 0
		if cross2D(prev, curr, next) < 0 && pointInTriangle2D(curr, tA, tB, tC) {
			ang := math.Abs(math.Atan2(curr.Y-mPt.Y, curr.X-mPt.X))
			if !foundReflex || ang < bestAngle || (math.Abs(ang-bestAngle) < 1e-9 && Dist2D(mPt, curr) < Dist2D(mPt, outer[bestBridgeIdx])) {
				foundReflex = true
				bestAngle = ang
				bestBridgeIdx = i
			}
		}
	}

	return spliceAtVertices(outer, bestBridgeIdx, holeCW, mIdx)
}

func spliceAtVertices(outer []Pt2D, oIdx int, holeCW []Pt2D, hIdx int) []Pt2D {
	nO := len(outer)
	nH := len(holeCW)
	merged := make([]Pt2D, 0, nO+nH+2)
	for i := 0; i <= oIdx; i++ {
		merged = append(merged, outer[i])
	}
	for k := range nH {
		merged = append(merged, holeCW[(hIdx+k)%nH])
	}
	merged = append(merged, holeCW[hIdx])
	merged = append(merged, outer[oIdx])
	for i := oIdx + 1; i < nO; i++ {
		merged = append(merged, outer[i])
	}
	return merged
}

// TriangulatePolygonWithHoles triangulates a closed 2D outer loop with zero or more interior hole loops.
// Returns the flattened vertex slice and CCW triangle index triples.
func TriangulatePolygonWithHoles(outer []Pt2D, holes [][]Pt2D) ([]Pt2D, [][3]int) {
	poly := EnsureCCW(cleanSimpleLoop(outer))
	if len(poly) < 3 {
		return nil, nil
	}

	if len(holes) > 0 {
		type holeEntry struct {
			pts  []Pt2D
			maxX float64
		}
		validHoles := make([]holeEntry, 0, len(holes))
		for _, h := range holes {
			hc := EnsureCW(cleanSimpleLoop(h))
			if len(hc) < 3 {
				continue
			}
			mx := -math.MaxFloat64
			for _, p := range hc {
				if p.X > mx {
					mx = p.X
				}
			}
			validHoles = append(validHoles, holeEntry{pts: hc, maxX: mx})
		}
		// Merge holes from rightmost maxX downward so bridge rays never cross not-yet-merged holes.
		sort.Slice(validHoles, func(i, j int) bool { return validHoles[i].maxX > validHoles[j].maxX })
		for _, h := range validHoles {
			poly = mergeHoleIntoOuter(poly, h.pts)
		}
	}

	n := len(poly)
	idxList := make([]int, n)
	for i := range n {
		idxList[i] = i
	}

	var tris [][3]int
	guard := 0
	maxGuard := n * n * 3

	for len(idxList) > 3 && guard < maxGuard {
		guard++
		m := len(idxList)
		earFound := false

		for pass := range 2 {
			// pass 0: strict non-empty triangle check; pass 1: relaxed epsilon for bridge seam degeneracies
			areaEps := 1e-10
			if pass == 1 {
				areaEps = -1e-8
			}
			for k := range m {
				iPrev := idxList[(k+m-1)%m]
				iCurr := idxList[k]
				iNext := idxList[(k+1)%m]
				a, b, c := poly[iPrev], poly[iCurr], poly[iNext]

				if cross2D(a, b, c) <= areaEps {
					continue
				}

				hasInside := false
				for j := range m {
					ij := idxList[j]
					if ij == iPrev || ij == iCurr || ij == iNext {
						continue
					}
					p := poly[ij]
					if Dist2D(p, a) < 1e-7 || Dist2D(p, b) < 1e-7 || Dist2D(p, c) < 1e-7 {
						continue
					}
					if pointInTriangle2D(p, a, b, c) {
						hasInside = true
						break
					}
				}
				if !hasInside {
					if math.Abs(cross2D(a, b, c)) > 1e-11 {
						tris = append(tris, [3]int{iPrev, iCurr, iNext})
					}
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
			// Emergency fallback: clip least-bad ear so algorithm always terminates
			iPrev, iCurr, iNext := idxList[0], idxList[1], idxList[2]
			if math.Abs(cross2D(poly[iPrev], poly[iCurr], poly[iNext])) > 1e-11 {
				tris = append(tris, [3]int{iPrev, iCurr, iNext})
			}
			idxList = append(idxList[:1], idxList[2:]...)
		}
	}

	if len(idxList) == 3 {
		a, b, c := poly[idxList[0]], poly[idxList[1]], poly[idxList[2]]
		if cross2D(a, b, c) > 1e-11 {
			tris = append(tris, [3]int{idxList[0], idxList[1], idxList[2]})
		} else if cross2D(a, c, b) > 1e-11 {
			tris = append(tris, [3]int{idxList[0], idxList[2], idxList[1]})
		}
	}

	return poly, tris
}

// MakeCircleLoop builds a regular N-gon circle centered at (cx, cy) with radius r.
func MakeCircleLoop(cx, cy, r float64, segments int) []Pt2D {
	if r <= 1e-6 || segments < 8 {
		return nil
	}
	pts := make([]Pt2D, segments)
	for i := range segments {
		ang := float64(i) * 2.0 * math.Pi / float64(segments)
		pts[i] = Pt2D{X: cx + r*math.Cos(ang), Y: cy + r*math.Sin(ang)}
	}
	return pts
}

// ClipHolesStrictlyInside keeps only hole loops whose vertices all lie strictly inside outerLoop
// (with margin > 0), preventing degenerate boolean boundaries when sliders push holes near edges.
func ClipHolesStrictlyInside(outerCCW []Pt2D, holes [][]Pt2D, margin float64) [][]Pt2D {
	var valid [][]Pt2D
	for _, h := range holes {
		if len(h) < 3 {
			continue
		}
		allIn := true
		for _, pt := range h {
			if !PointInPolygon(pt, outerCCW) || minDistToLoopEdges(pt, outerCCW) < margin {
				allIn = false
				break
			}
		}
		if allIn {
			valid = append(valid, h)
		}
	}
	return valid
}

func PointInPolygon(pt Pt2D, poly []Pt2D) bool {
	inside := false
	n := len(poly)
	j := n - 1
	for i := range n {
		pi, pj := poly[i], poly[j]
		if ((pi.Y > pt.Y) != (pj.Y > pt.Y)) &&
			(pt.X < (pj.X-pi.X)*(pt.Y-pi.Y)/(pj.Y-pi.Y)+pi.X) {
			inside = !inside
		}
		j = i
	}
	return inside
}

func minDistToLoopEdges(q Pt2D, loop []Pt2D) float64 {
	n := len(loop)
	best := math.MaxFloat64
	for i := range n {
		a, b := loop[i], loop[(i+1)%n]
		dx, dy := b.X-a.X, b.Y-a.Y
		lSq := dx*dx + dy*dy
		t := 0.0
		if lSq > 1e-18 {
			t = math.Max(0.0, math.Min(1.0, ((q.X-a.X)*dx+(q.Y-a.Y)*dy)/lSq))
		}
		d := math.Hypot(q.X-(a.X+t*dx), q.Y-(a.Y+t*dy))
		if d < best {
			best = d
		}
	}
	return best
}

// AppendExtrudedXYPlate appends a watertight vertical XY plate extruded from zBack to zFront (zFront > zBack),
// shifted vertically by +yLift in Three.js world space (X right, Y up, Z toward viewer).
func AppendExtrudedXYPlate(
	stage *threejs.Stage,
	geom *threejs.BufferGeometry,
	partName string,
	outer []Pt2D,
	holes [][]Pt2D,
	zBack, zFront float64,
	yLift float64,
) {
	outerCCW := EnsureCCW(cleanSimpleLoop(outer))
	if len(outerCCW) < 3 || zFront <= zBack+1e-6 {
		return
	}
	safeHoles := ClipHolesStrictlyInside(outerCCW, holes, 0.25)
	capVerts, capTris := TriangulatePolygonWithHoles(outerCCW, safeHoles)
	if len(capVerts) < 3 || len(capTris) == 0 {
		return
	}

	// Front cap (+Z normal: CCW in XY)
	frontCapBase := len(geom.Vertices)
	for i, p := range capVerts {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s FrontCap %d", partName, i),
			X:    p.X, Y: p.Y + yLift, Z: zFront,
		}).Stage(stage))
	}
	for i, tri := range capTris {
		geom.Faces = append(geom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("%s FrontFace %d", partName, i),
			V1:   frontCapBase + tri[0],
			V2:   frontCapBase + tri[1],
			V3:   frontCapBase + tri[2],
		}).Stage(stage))
	}

	// Back cap (-Z normal: reverse winding)
	backCapBase := len(geom.Vertices)
	for i, p := range capVerts {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s BackCap %d", partName, i),
			X:    p.X, Y: p.Y + yLift, Z: zBack,
		}).Stage(stage))
	}
	for i, tri := range capTris {
		geom.Faces = append(geom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("%s BackFace %d", partName, i),
			V1:   backCapBase + tri[0],
			V2:   backCapBase + tri[2],
			V3:   backCapBase + tri[1],
		}).Stage(stage))
	}

	// Side walls for outer boundary (CCW -> outward normal) and each hole (CW -> inward hole wall normal)
	appendWallLoop := func(loop []Pt2D, loopTag string) {
		m := len(loop)
		fBase := len(geom.Vertices)
		for i, p := range loop {
			geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("%s %s WF %d", partName, loopTag, i),
				X:    p.X, Y: p.Y + yLift, Z: zFront,
			}).Stage(stage))
		}
		bBase := len(geom.Vertices)
		for i, p := range loop {
			geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("%s %s WB %d", partName, loopTag, i),
				X:    p.X, Y: p.Y + yLift, Z: zBack,
			}).Stage(stage))
		}
		for i := range m {
			nextI := (i + 1) % m
			f0, f1 := fBase+i, fBase+nextI
			b0, b1 := bBase+i, bBase+nextI
			// For CCW loop in XY: (b0, b1, f1) and (b0, f1, f0) point outward!
			geom.Faces = append(geom.Faces,
				(&threejs.Triangle{Name: fmt.Sprintf("%s %s WT1 %d", partName, loopTag, i), V1: b0, V2: b1, V3: f1}).Stage(stage),
				(&threejs.Triangle{Name: fmt.Sprintf("%s %s WT2 %d", partName, loopTag, i), V1: b0, V2: f1, V3: f0}).Stage(stage),
			)
		}
	}

	appendWallLoop(outerCCW, "Outer")
	for hIdx, h := range safeHoles {
		appendWallLoop(EnsureCW(cleanSimpleLoop(h)), fmt.Sprintf("Hole%d", hIdx))
	}
}

// AppendExtrudedXZSlab appends a watertight horizontal slab extruded from yBottom to yTop (yTop > yBottom)
// where 2D contour (p.X, p.Y) maps to right-handed Three.js (X = p.X, Y, Z = -p.Y) so +Y_up preserves 2D CCW chirality.
func AppendExtrudedXZSlab(
	stage *threejs.Stage,
	geom *threejs.BufferGeometry,
	partName string,
	outer []Pt2D,
	yBottom, yTop float64,
) {
	outerCCW := EnsureCCW(cleanSimpleLoop(outer))
	if len(outerCCW) < 3 || yTop <= yBottom+1e-6 {
		return
	}
	capVerts, capTris := TriangulatePolygonWithHoles(outerCCW, nil)
	if len(capVerts) < 3 || len(capTris) == 0 {
		return
	}

	// Note: mapping (x, y2d) -> (X = x, Y = yTop, Z = -y2d) has Jacobian det = +1 wrt +Y normal!
	// Let's check: e1=(1,0)->(1,0,0), e2=(0,1)->(0,0,-1); e1 x e2 = (0, +1, 0) = +Y!
	topBase := len(geom.Vertices)
	for i, p := range capVerts {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s TopCap %d", partName, i),
			X:    p.X, Y: yTop, Z: -p.Y,
		}).Stage(stage))
	}
	for i, tri := range capTris {
		geom.Faces = append(geom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("%s TopFace %d", partName, i),
			V1:   topBase + tri[0],
			V2:   topBase + tri[1],
			V3:   topBase + tri[2],
		}).Stage(stage))
	}

	botBase := len(geom.Vertices)
	for i, p := range capVerts {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s BotCap %d", partName, i),
			X:    p.X, Y: yBottom, Z: -p.Y,
		}).Stage(stage))
	}
	for i, tri := range capTris {
		geom.Faces = append(geom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("%s BotFace %d", partName, i),
			V1:   botBase + tri[0],
			V2:   botBase + tri[2],
			V3:   botBase + tri[1],
		}).Stage(stage))
	}

	m := len(outerCCW)
	wTop := len(geom.Vertices)
	for i, p := range outerCCW {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s WTop %d", partName, i),
			X:    p.X, Y: yTop, Z: -p.Y,
		}).Stage(stage))
	}
	wBot := len(geom.Vertices)
	for i, p := range outerCCW {
		geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
			Name: fmt.Sprintf("%s WBot %d", partName, i),
			X:    p.X, Y: yBottom, Z: -p.Y,
		}).Stage(stage))
	}
	for i := range m {
		nextI := (i + 1) % m
		t0, t1 := wTop+i, wTop+nextI
		b0, b1 := wBot+i, wBot+nextI
		// e_along = (+1, 0, 0) at bottom of CCW circle (y=-R -> Z=+R), outward normal is +Z:
		// (b1 - b0) x (t0 - b0) = (1,0,0) x (0,1,0) = (0,0,+1) -> (b0, b1, t1), (b0, t1, t0)!
		geom.Faces = append(geom.Faces,
			(&threejs.Triangle{Name: fmt.Sprintf("%s WT1 %d", partName, i), V1: b0, V2: b1, V3: t1}).Stage(stage),
			(&threejs.Triangle{Name: fmt.Sprintf("%s WT2 %d", partName, i), V1: b0, V2: t1, V3: t0}).Stage(stage),
		)
	}
}

// AppendVerticalCylinder appends a watertight capped vertical cylinder centered at 2D (cx, cy2d) -> Three.js (cx, y, -cy2d).
func AppendVerticalCylinder(
	stage *threejs.Stage,
	geom *threejs.BufferGeometry,
	partName string,
	cx, cy2d float64,
	yBottom, yTop float64,
	radius float64,
	segments int,
) {
	circle := MakeCircleLoop(cx, cy2d, radius, max(segments, 24))
	AppendExtrudedXZSlab(stage, geom, partName, circle, yBottom, yTop)
}

// SetupObjectCanvas creates a lit Three.js Canvas with camera persistence wired to rendered3DShape.
func SetupObjectCanvas(
	stage3d *threejs.Stage,
	stager *models.Stager,
	canvasName string,
	rendered3DShape *models.Rendered3DShape,
	sceneRadius float64,
	targetY float64,
	frontFacing bool,
) *threejs.Canvas {
	stage3d.Reset()
	canvas := (&threejs.Canvas{Name: canvasName}).Stage(stage3d)

	r := math.Max(sceneRadius, 120.0)
	keyLight := (&threejs.DirectionalLight{
		Name: "Key Light", Position: threejs.Position{X: r * 1.8, Y: r * 2.2, Z: r * 2.5}, LightAbstract: threejs.LightAbstract{Intensity: 1.25}, IsWithCastShadow: true,
	}).Stage(stage3d)
	fillLight := (&threejs.DirectionalLight{
		Name: "Fill Light", Position: threejs.Position{X: -r * 2.0, Y: r * 1.2, Z: r * 1.8}, LightAbstract: threejs.LightAbstract{Intensity: 0.70},
	}).Stage(stage3d)
	rimLight := (&threejs.DirectionalLight{
		Name: "Back Rim Light", Position: threejs.Position{X: 0, Y: r * 1.5, Z: -r * 2.2}, LightAbstract: threejs.LightAbstract{Intensity: 0.65},
	}).Stage(stage3d)
	canvas.DirectionalLights = append(canvas.DirectionalLights, keyLight, fillLight, rimLight)

	ambLight := (&threejs.AmbiantLight{
		Name: "Ambient Light", LightAbstract: threejs.LightAbstract{Intensity: 0.50},
	}).Stage(stage3d)
	canvas.AmbiantLight = ambLight

	if rendered3DShape != nil && (rendered3DShape.ViewX != 0 || rendered3DShape.ViewY != 0 || rendered3DShape.ViewZ != 0) {
		fov := rendered3DShape.Fov
		if fov <= 0 {
			fov = 45
		}
		canvas.Camera = (&threejs.Camera{
			Name:    canvasName + " Camera",
			X:       rendered3DShape.ViewX,
			Y:       rendered3DShape.ViewY,
			Z:       rendered3DShape.ViewZ,
			TargetX: rendered3DShape.TargetX,
			TargetY: rendered3DShape.TargetY,
			TargetZ: rendered3DShape.TargetZ,
			Fov:     fov,
		}).Stage(stage3d)
	} else {
		var camX, camY, camZ float64
		if frontFacing {
			camX = r * 0.45
			camY = targetY + r*0.20
			camZ = r * 2.85
		} else {
			camX = r * 1.75
			camY = targetY + r*1.55
			camZ = r * 1.85
		}
		canvas.Camera = (&threejs.Camera{
			Name:    canvasName + " Camera",
			X:       camX,
			Y:       camY,
			Z:       camZ,
			TargetY: targetY,
			Fov:     45,
		}).Stage(stage3d)
	}

	canvas.Camera.OnUpdate = func(updatedCamera *threejs.Camera) {
		if rendered3DShape != nil {
			rendered3DShape.ViewX = updatedCamera.X
			rendered3DShape.ViewY = updatedCamera.Y
			rendered3DShape.ViewZ = updatedCamera.Z
			rendered3DShape.TargetX = updatedCamera.TargetX
			rendered3DShape.TargetY = updatedCamera.TargetY
			rendered3DShape.TargetZ = updatedCamera.TargetZ
			rendered3DShape.Fov = updatedCamera.Fov
			if stager != nil && stager.GetStage() != nil {
				stager.GetStage().CommitWithSuspendedCallbacks()
			}
		}
	}

	return canvas
}
