package models

import (
	"math"
	"strings"
)

// Snap-fit split link (Option A) for the TelescopicStool.
//
// The link is a closed rounded-rectangle loop lying in the plane spanned by
//   - u: the chord from the lower hole center J0 (on ring h) to the upper hole center J1 (on ring h+1)
//   - w: the horizontal outward bisector direction (perpendicular to u)
//
// Link-local coordinates (a, b, z):
//   - a along u: the two "end segments" crossing the ring walls radially sit at a = 0 (J0) and a = L (J1)
//   - b along w: the outer straight side runs at b = +OuterOffset (outside the rings),
//     the inner straight side at b = -InnerOffset (inside the rings)
//   - z along u x w
//
// The outer straight side is split at its middle (a = L/2). Across the split, a male barb
// (on the J1 side arm) snaps into a female recess (on the J0 side arm). The inner straight side is
// thinned (compliant spine) so the link can be flexed open by hand and threaded through both holes.

// SplitLinkGeometry gathers the resolved dimensions (mm) of one snap-fit split link.
type SplitLinkGeometry struct {
	Length       float64 // a-distance between the two end segments (= hole center distance)
	OuterOffset  float64 // b of the outer (split) straight side centerline
	InnerOffset  float64 // -b of the inner (spine) straight side centerline
	CornerRadius float64 // centerline corner radius

	WireRadius  float64 // nominal cross-section radius
	SpineRadius float64 // reduced cross-section radius of the compliant spine (inner side middle)
	LatchRadius float64 // locally thickened cross-section radius around the latch

	SplitGap      float64 // axial gap between the two arm end faces when closed
	SnapTolerance float64 // radial / axial clearance between barb and recess

	NeckRadius   float64
	NeckLength   float64 // from male shoulder face to barb retaining face
	BarbRadius   float64
	BarbLength   float64 // retaining face to tip
	TipRadius    float64
	RecessMouthR float64
	RecessMouthD float64 // depth of the mouth bore (lip thickness)
	RecessR      float64
	RecessD      float64 // total recess depth from female face
}

// ResolveSplitLinkGeometry derives the split link geometry from the kinematics.
func (k *TelescopicStoolStrutKinematics) ResolveSplitLinkGeometry() SplitLinkGeometry {
	g := SplitLinkGeometry{
		Length:        k.StrutLength3D,
		OuterOffset:   k.LinkOuterOffset,
		InnerOffset:   k.LinkInnerOffset,
		WireRadius:    k.LinkWireRadius,
		SnapTolerance: k.LinkSnapTolerance,
	}
	rho := math.Max(0.4, g.WireRadius)
	g.SpineRadius = 0.75 * rho
	g.LatchRadius = 1.6 * rho
	g.SplitGap = math.Max(1.2, 0.8*rho)

	rL := g.LatchRadius
	tol := math.Max(0.0, g.SnapTolerance)
	g.NeckRadius = 0.36 * rL
	g.BarbRadius = 0.56 * rL
	g.TipRadius = 0.30 * rL
	g.RecessMouthR = g.NeckRadius + tol
	g.RecessR = g.BarbRadius + tol
	g.RecessMouthD = math.Max(0.8, 0.45*rL)
	// As modeled (print-in-place closed state), the barb retaining face sits tol behind the lip
	// and the tip stops tol short of the recess bottom, so male and female never touch.
	g.NeckLength = g.SplitGap + g.RecessMouthD + tol
	g.BarbLength = math.Max(1.2, 0.9*rL)
	g.RecessD = g.RecessMouthD + g.BarbLength + 2*tol

	maxCorner := math.Min(
		0.45*(g.OuterOffset+g.InnerOffset),
		0.25*g.Length,
	)
	g.CornerRadius = math.Max(1.6*rL, math.Min(4.0*rho, maxCorner))
	if g.CornerRadius > maxCorner && maxCorner > 0 {
		g.CornerRadius = maxCorner
	}
	return g
}

type linkPathSample struct {
	a, b   float64 // centerline position
	ta, tb float64 // unit tangent
}

// splitLinkCenterline returns the centerline samples from the female end (J0 side arm,
// just after the split) going around the loop (J0 end segment, inner spine, J1 end segment)
// to the male end (J1 side arm, just before the split), with the side tag of each sample
// (0: outer J0 arm, 1: J0 end segment, 2: inner spine, 3: J1 end segment, 4: outer J1 arm).
// When detailed is false, a coarse sampling suitable for viewport previews is returned.
func splitLinkCenterline(g SplitLinkGeometry, detailed bool) (samples []linkPathSample, sideTag []int) {
	L := g.Length
	bo := g.OuterOffset
	bi := -g.InnerOffset
	rc := g.CornerRadius
	half := 0.5 * g.SplitGap
	mid := 0.5 * L

	fineStep := math.Max(0.35, 0.5*g.WireRadius)
	coarseStep := math.Max(4.0*fineStep, L/40.0)
	if !detailed {
		fineStep = coarseStep
	}
	latchZone := 0.5*g.SplitGap + g.RecessD + 1.0 + math.Max(3.0*g.LatchRadius, 6.0) + 2.0*fineStep
	spineSpan := L - 2*rc
	stepFor := func(a float64, tag int) float64 {
		switch tag {
		case 0, 4:
			if math.Abs(a-mid) < latchZone {
				return fineStep
			}
		case 2:
			if spineSpan > 0 {
				x := (a - rc) / spineSpan
				e := math.Min(x, 1-x)
				if e > 0.04 && e < 0.24 {
					return math.Max(fineStep, spineSpan/60.0)
				}
			}
		}
		return coarseStep
	}

	addStraight := func(a0, b0, a1, b1 float64, tag int, includeStart bool) {
		dA, dB := a1-a0, b1-b0
		length := math.Hypot(dA, dB)
		if length <= 1e-9 {
			return
		}
		ta, tb := dA/length, dB/length
		if includeStart {
			samples = append(samples, linkPathSample{a: a0, b: b0, ta: ta, tb: tb})
			sideTag = append(sideTag, tag)
		}
		pos := 0.0
		for pos < length-1e-9 {
			step := stepFor(a0+pos*ta, tag)
			// Look ahead so fine zones are never skipped by a coarse step.
			if s2 := stepFor(a0+math.Min(length, pos+step)*ta, tag); s2 < step {
				step = s2
			}
			pos = math.Min(length, pos+step)
			if length-pos < 0.25*step {
				pos = length
			}
			samples = append(samples, linkPathSample{a: a0 + pos*ta, b: b0 + pos*tb, ta: ta, tb: tb})
			sideTag = append(sideTag, tag)
		}
	}
	addArc := func(ca, cb, phi0, phi1 float64, tag int) {
		const arcSegs = 10
		for i := 1; i <= arcSegs; i++ {
			phi := phi0 + float64(i)*(phi1-phi0)/float64(arcSegs)
			sgn := 1.0
			if phi1 < phi0 {
				sgn = -1.0
			}
			samples = append(samples, linkPathSample{
				a:  ca + rc*math.Cos(phi),
				b:  cb + rc*math.Sin(phi),
				ta: -sgn * math.Sin(phi),
				tb: sgn * math.Cos(phi),
			})
			sideTag = append(sideTag, tag)
		}
	}

	// Path (counter-clockwise seen from +z): female face (mid - half, bo) heading -a,
	// corner (0, bo), J0 end segment (-b), corner (0, bi), inner spine (+a), corner (L, bi),
	// J1 end segment (+b), corner (L, bo), outer J1 arm (-a) to the male face at mid + half.
	addStraight(mid-half, bo, rc, bo, 0, true)
	addArc(rc, bo-rc, math.Pi/2, math.Pi, 1)
	addStraight(0, bo-rc, 0, bi+rc, 1, false)
	addArc(rc, bi+rc, math.Pi, 1.5*math.Pi, 2)
	addStraight(rc, bi, L-rc, bi, 2, false)
	addArc(L-rc, bi+rc, 1.5*math.Pi, 2.0*math.Pi, 3)
	addStraight(L, bi+rc, L, bo-rc, 3, false)
	addArc(L-rc, bo-rc, 0, math.Pi/2, 4)
	addStraight(L-rc, bo, mid+half, bo, 4, false)
	return samples, sideTag
}

// SplitLinkCenterlinePoints returns a coarse link-local (a, b, 0) centerline polyline of the split
// link (from the female end to the male end), for lightweight viewport previews.
func SplitLinkCenterlinePoints(g SplitLinkGeometry) [][3]float64 {
	samples, _ := splitLinkCenterline(g, false)
	pts := make([][3]float64, 0, len(samples))
	for _, s := range samples {
		pts = append(pts, [3]float64{s.a, s.b, 0})
	}
	return pts
}

// DyneemaCordLoopPoints returns a closed link-local (a, b, 0) centerline loop for Blender fallback.
func DyneemaCordLoopPoints(g SplitLinkGeometry) [][3]float64 {
	L := g.Length
	bo := g.OuterOffset
	bi := -g.InnerOffset
	rc := math.Min(math.Max(2.5*g.WireRadius, 3.0), math.Min(0.45*(bo-bi), 0.25*L))
	var pts [][3]float64
	addArc := func(ca, cb, phi0, phi1 float64) {
		const segs = 8
		for i := 0; i <= segs; i++ {
			phi := phi0 + float64(i)*(phi1-phi0)/float64(segs)
			pts = append(pts, [3]float64{ca + rc*math.Cos(phi), cb + rc*math.Sin(phi), 0})
		}
	}
	addArc(rc, bo-rc, math.Pi/2, math.Pi)
	addArc(rc, bi+rc, math.Pi, 1.5*math.Pi)
	addArc(L-rc, bi+rc, 1.5*math.Pi, 2.0*math.Pi)
	addArc(L-rc, bo-rc, 0, math.Pi/2)
	return pts
}

// DyneemaCord3DAssembly holds the world-space polylines of one taut Ø 2 mm braided Dyneema cord
// connecting ring h (1 hole at J0) to ring h+1 (3-hole belay cluster J1L, J1C, J1R) plus its
// decorative exterior reef knot (nœud plat) seated flush between J1L and J1R.
type DyneemaCord3DAssembly struct {
	MainStrand [][3]float64 // taut loop: J1L_out -> J1L bore -> inner chord -> J0 bore -> outer cylinder helix -> J1C bore -> inner bridge -> J1R bore -> J1R_out
	KnotLeft   [][3]float64 // left bight of the exterior reef knot (from J1L_out -> interlocking loop -> tucked tail)
	KnotRight  [][3]float64 // right bight of the exterior reef knot (from J1R_out -> interlocking loop -> tucked tail)
}

// ComputeDyneemaCord3DAssembly computes the exact taut world-space 3D paths for one Dyneema cord
// and its exterior reef knot between consecutive rings at cumulative shifts (dxBottom, dyBottom)
// and (dxTop, dyTop) for radial repetition rep.
//   - On the outside of the cylinder, the cord hugs r = OuterR + rCord along the geodesic helix
//     from J0 to J1C (zero floating).
//   - On the inside of the hollow cylinder, the cord runs as a straight taut chord from J0_in to J1L_in.
//   - At J1, the cord weaves through 3 close holes (J1L, J1C, J1R) and ties in a flat reef knot
//     centered on the outer face at J1C (ring mid-height), so it cannot slip and never blocks stacking.
func ComputeDyneemaCord3DAssembly(
	kin *TelescopicStoolStrutKinematics,
	plant *PlantAbstract,
	dxBottom, dyBottom, dxTop, dyTop float64,
	rep int,
) (DyneemaCord3DAssembly, bool) {
	if kin == nil || !kin.Valid || kin.GlobalR <= 0 || kin.OuterR <= kin.GlobalR {
		return DyneemaCord3DAssembly{}, false
	}
	rIn := kin.GlobalR
	rOut := kin.OuterR
	rCord := math.Max(0.4, kin.LinkWireRadius)
	rOutCord := rOut + rCord
	rInCord := math.Max(1.0, rIn-rCord)

	baseTheta := 0.0
	if kin.RadialReps > 0 {
		baseTheta = float64(rep) * 2.0 * math.Pi / float64(kin.RadialReps)
	}
	th0 := (kin.BottomLocalX+dxBottom)/rIn + baseTheta
	th1C := (kin.BottomLocalX+kin.UDiff+dxTop)/rIn + baseTheta
	y0 := kin.BottomLocalY + dyBottom
	y1C := kin.TopLocalY + dyTop

	dxCluster := kin.DyneemaUpperHoleSpacing()
	dthCluster := dxCluster / rIn
	th1L := th1C - dthCluster
	th1R := th1C + dthCluster

	y1L := y1C
	if _, _, ym, ok := EvalRingBottomTopCenterY(plant, kin.TopLocalX-dxCluster); ok {
		y1L = ym + dyTop
	}
	y1R := y1C
	if _, _, ym, ok := EvalRingBottomTopCenterY(plant, kin.TopLocalX+dxCluster); ok {
		y1R = ym + dyTop
	}

	cylPt := func(r, th, y float64) [3]float64 {
		return [3]float64{r * math.Cos(th), y, r * math.Sin(th)}
	}
	lerp3 := func(a, b [3]float64, t float64) [3]float64 {
		return [3]float64{
			a[0] + t*(b[0]-a[0]),
			a[1] + t*(b[1]-a[1]),
			a[2] + t*(b[2]-a[2]),
		}
	}

	pJ1LOut := cylPt(rOutCord, th1L, y1L)
	pJ1LIn := cylPt(rInCord, th1L, y1L)
	pJ0In := cylPt(rInCord, th0, y0)
	pJ0Out := cylPt(rOutCord, th0, y0)
	pJ1COut := cylPt(rOutCord, th1C, y1C)
	pJ1CIn := cylPt(rInCord, th1C, y1C)
	pJ1RIn := cylPt(rInCord, th1R, y1R)
	pJ1ROut := cylPt(rOutCord, th1R, y1R)

	// 1. Taut MainStrand polyline:
	var mainPts [][3]float64
	// Through J1L bore (outside -> inside)
	mainPts = append(mainPts, pJ1LOut, lerp3(pJ1LOut, pJ1LIn, 0.5), pJ1LIn)
	// Straight taut inner chord inside the hollow cylinder (J1L_in -> J0_in)
	mainPts = append(mainPts,
		lerp3(pJ1LIn, pJ0In, 0.25),
		lerp3(pJ1LIn, pJ0In, 0.50),
		lerp3(pJ1LIn, pJ0In, 0.75),
		pJ0In,
	)
	// Through J0 bore (inside -> outside)
	mainPts = append(mainPts, lerp3(pJ0In, pJ0Out, 0.5), pJ0Out)
	// Taut outer geodesic helix hugging r = OuterR + rCord (J0_out -> J1C_out)
	const outerSteps = 20
	for s := 1; s <= outerSteps; s++ {
		t := float64(s) / float64(outerSteps)
		th := th0 + t*(th1C-th0)
		y := y0 + t*(y1C-y0)
		mainPts = append(mainPts, cylPt(rOutCord, th, y))
	}
	// Through J1C bore (outside -> inside)
	mainPts = append(mainPts, lerp3(pJ1COut, pJ1CIn, 0.5), pJ1CIn)
	// Inner belay lock bridge hugging r = rIn - rCord (J1C_in -> J1R_in)
	for s := 1; s <= 3; s++ {
		t := float64(s) / 3.0
		th := th1C + t*(th1R-th1C)
		y := y1C + t*(y1R-y1C)
		mainPts = append(mainPts, cylPt(rInCord, th, y))
	}
	// Through J1R bore (inside -> outside)
	mainPts = append(mainPts, lerp3(pJ1RIn, pJ1ROut, 0.5), pJ1ROut)

	// 2. Exterior Reef Knot (Nœud Plat) centered on the outer cylinder face at J1C,
	//    resting flush between J1L and J1R along the local wave tangent.
	nOut := [3]float64{math.Cos(th1C), 0, math.Sin(th1C)}
	tRaw := [3]float64{pJ1ROut[0] - pJ1LOut[0], pJ1ROut[1] - pJ1LOut[1], pJ1ROut[2] - pJ1LOut[2]}
	dotN := tRaw[0]*nOut[0] + tRaw[1]*nOut[1] + tRaw[2]*nOut[2]
	uK := [3]float64{tRaw[0] - dotN*nOut[0], tRaw[1] - dotN*nOut[1], tRaw[2] - dotN*nOut[2]}
	uLen := math.Sqrt(uK[0]*uK[0] + uK[1]*uK[1] + uK[2]*uK[2])
	if uLen <= 1e-9 {
		uK = [3]float64{-math.Sin(th1C), 0, math.Cos(th1C)}
	} else {
		uK = [3]float64{uK[0] / uLen, uK[1] / uLen, uK[2] / uLen}
	}
	// vK = nOut x uK (lies tangent to the outer cylinder surface, perpendicular to the wave)
	vK := [3]float64{
		nOut[1]*uK[2] - nOut[2]*uK[1],
		nOut[2]*uK[0] - nOut[0]*uK[2],
		nOut[0]*uK[1] - nOut[1]*uK[0],
	}
	oK := cylPt(rOut, th1C, y1C)

	// Project local (u, v, n) onto the outer cylinder at exact radial standoff (rOut + n).
	knotPt := func(u, v, n float64) [3]float64 {
		px := oK[0] + u*uK[0] + v*vK[0]
		py := oK[1] + u*uK[1] + v*vK[1]
		pz := oK[2] + u*uK[2] + v*vK[2]
		rCur := math.Hypot(px, pz)
		if rCur <= 1e-9 {
			return [3]float64{px + n*nOut[0], py + n*nOut[1], pz + n*nOut[2]}
		}
		scale := (rOut + n) / rCur
		return [3]float64{px * scale, py, pz * scale}
	}

	// Left bight: J1L_out -> enters reef knot -> crosses over -> wraps right bight -> crosses under -> neat left tail.
	s := rCord
	knotLeft := [][3]float64{
		pJ1LOut,
		knotPt(-0.62*dxCluster, 0.2*s, 1.15*s),
		knotPt(-3.2*s, 0.7*s, 1.5*s),
		knotPt(-1.1*s, 1.65*s, 2.75*s), // crosses OVER
		knotPt(+1.3*s, 1.65*s, 2.15*s),
		knotPt(+2.5*s, 0.0*s, 1.45*s),  // right wrap turnaround
		knotPt(+1.3*s, -1.65*s, 1.35*s),
		knotPt(-1.1*s, -1.65*s, 1.05*s), // crosses UNDER
		knotPt(-3.4*s, -1.35*s, 1.15*s),
		knotPt(-5.4*s, -2.1*s, 1.05*s),  // neat short tail tucked flush against outer wall
	}

	// Right bight: J1R_out -> enters reef knot -> crosses under -> wraps left bight -> crosses over -> neat right tail.
	knotRight := [][3]float64{
		pJ1ROut,
		knotPt(+0.62*dxCluster, -0.2*s, 1.15*s),
		knotPt(+3.2*s, -0.7*s, 1.35*s),
		knotPt(+1.1*s, -1.65*s, 1.05*s), // crosses UNDER
		knotPt(-1.3*s, -1.65*s, 1.55*s),
		knotPt(-2.5*s, 0.0*s, 2.25*s),   // left wrap turnaround (elevated cleanly over left entry)
		knotPt(-1.3*s, +1.65*s, 1.65*s),
		knotPt(+1.1*s, +1.65*s, 2.75*s), // crosses OVER
		knotPt(+3.4*s, +1.35*s, 1.25*s),
		knotPt(+5.4*s, +2.1*s, 1.05*s),  // neat short tail tucked flush against outer wall
	}

	return DyneemaCord3DAssembly{
		MainStrand: mainPts,
		KnotLeft:   knotLeft,
		KnotRight:  knotRight,
	}, true
}

// EmitDyneemaCordLoopFacets emits a closed tubular mesh of a 2 mm Dyneema cord loop (for Blender
// Cycles visualization only; excluded from ring STL export).
func EmitDyneemaCordLoopFacets(g SplitLinkGeometry, emit func(v1, v2, v3 [3]float64)) bool {
	if emit == nil || g.Length <= 0 || g.WireRadius <= 0 {
		return false
	}
	pts := DyneemaCordLoopPoints(g)
	N := len(pts)
	if N < 8 {
		return false
	}
	const K = 16
	r := g.WireRadius
	rings := make([][K][3]float64, N)
	for i := range N {
		prev := pts[(i-1+N)%N]
		next := pts[(i+1)%N]
		ta, tb := next[0]-prev[0], next[1]-prev[1]
		tl := math.Hypot(ta, tb)
		if tl <= 1e-9 {
			ta, tb = 1, 0
		} else {
			ta /= tl
			tb /= tl
		}
		na, nb := -tb, ta
		for k := range K {
			psi := 2.0 * math.Pi * float64(k) / float64(K)
			c, s := math.Cos(psi), math.Sin(psi)
			rings[i][k] = [3]float64{pts[i][0] + r*c*na, pts[i][1] + r*c*nb, r * s}
		}
	}
	for i := range N {
		A := rings[i]
		B := rings[(i+1)%N]
		for k := range K {
			k1 := (k + 1) % K
			emit(A[k], A[k1], B[k])
			emit(A[k1], B[k1], B[k])
		}
	}
	return true
}

func smoothStep01(x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	return x * x * (3 - 2*x)
}

// EmitSplitLinkFacets emits a watertight, outward-oriented triangulation of one snap-fit split link
// in link-local coordinates (a, b, z) -> returned as [3]float64{a, b, z}.
// When layFlat is true, the result is shifted so that min z = 0 (flat on the XY print bed).
func EmitSplitLinkFacets(g SplitLinkGeometry, layFlat bool, emit func(v1, v2, v3 [3]float64)) bool {
	if emit == nil || g.Length <= 0 || g.WireRadius <= 0 || g.OuterOffset+g.InnerOffset <= 2*g.CornerRadius {
		return false
	}
	samples, tags := splitLinkCenterline(g, true)
	if len(samples) < 8 {
		return false
	}

	const K = 24
	mid := 0.5 * g.Length
	rho := g.WireRadius
	latchBlend := math.Max(3.0*g.LatchRadius, 6.0)

	radiusAt := func(i int) float64 {
		s := samples[i]
		switch tags[i] {
		case 0, 4: // outer straight side: thickened latch boss near the split
			d := math.Abs(s.a - mid)
			inner := 0.5*g.SplitGap + g.RecessD + 1.0
			f := 1.0 - smoothStep01((d-inner)/latchBlend)
			return rho + f*(g.LatchRadius-rho)
		case 2: // inner straight side: compliant spine thinning in the middle 60%
			span := g.Length - 2*g.CornerRadius
			if span <= 0 {
				return rho
			}
			x := (s.a - g.CornerRadius) / span // 0..1
			edge := math.Min(x, 1-x)           // 0 at corners, 0.5 at middle
			f := smoothStep01((edge - 0.08) / 0.12)
			return rho + f*(g.SpineRadius-rho)
		}
		return rho
	}

	// Frame: B = +z (plane normal), N = B x T (in-plane), ring point = c + r (cos psi N + sin psi B).
	type ring [K][3]float64
	makeRing := func(ca, cb, ta, tb, axial, r float64) ring {
		var rg ring
		na, nb := -tb, ta // N = z x T
		pa := ca + axial*ta
		pb := cb + axial*tb
		for k := range K {
			psi := 2.0 * math.Pi * float64(k) / float64(K)
			c, s := math.Cos(psi), math.Sin(psi)
			rg[k] = [3]float64{pa + r*c*na, pb + r*c*nb, r * s}
		}
		return rg
	}
	makeCenter := func(ca, cb, ta, tb, axial float64) ring {
		var rg ring
		for k := range K {
			rg[k] = [3]float64{ca + axial*ta, cb + axial*tb, 0}
		}
		return rg
	}

	var profile []ring

	// Female end (first sample, tangent T0 points away from the gap into the arm body).
	f0 := samples[0]
	rF := radiusAt(0)
	profile = append(profile,
		makeCenter(f0.a, f0.b, f0.ta, f0.tb, g.RecessD),                    // recess bottom center
		makeRing(f0.a, f0.b, f0.ta, f0.tb, g.RecessD, g.RecessR),           // recess bottom edge
		makeRing(f0.a, f0.b, f0.ta, f0.tb, g.RecessMouthD, g.RecessR),      // recess chamber wall
		makeRing(f0.a, f0.b, f0.ta, f0.tb, g.RecessMouthD, g.RecessMouthR), // lip back face
		makeRing(f0.a, f0.b, f0.ta, f0.tb, 0, g.RecessMouthR),              // mouth bore
		makeRing(f0.a, f0.b, f0.ta, f0.tb, 0, rF),                          // female end face
	)
	// Tube body: skip samples that fall inside the recess depth so the outer skin never
	// crosses the cavity (they are on a straight segment, so only the axial position matters).
	for i := 1; i < len(samples); i++ {
		s := samples[i]
		if tags[i] == 0 && (s.a > f0.a-g.RecessD-0.3) {
			continue
		}
		if tags[i] == 4 && i == len(samples)-1 {
			break
		}
		profile = append(profile, makeRing(s.a, s.b, s.ta, s.tb, 0, radiusAt(i)))
	}
	// Male end (last sample, tangent points into the gap).
	mEnd := samples[len(samples)-1]
	rM := radiusAt(len(samples) - 1)
	profile = append(profile,
		makeRing(mEnd.a, mEnd.b, mEnd.ta, mEnd.tb, 0, rM),                                  // male shoulder outer
		makeRing(mEnd.a, mEnd.b, mEnd.ta, mEnd.tb, 0, g.NeckRadius),                        // shoulder inner
		makeRing(mEnd.a, mEnd.b, mEnd.ta, mEnd.tb, g.NeckLength, g.NeckRadius),             // neck
		makeRing(mEnd.a, mEnd.b, mEnd.ta, mEnd.tb, g.NeckLength, g.BarbRadius),             // retaining face
		makeRing(mEnd.a, mEnd.b, mEnd.ta, mEnd.tb, g.NeckLength+g.BarbLength, g.TipRadius), // lead-in cone
		makeCenter(mEnd.a, mEnd.b, mEnd.ta, mEnd.tb, g.NeckLength+g.BarbLength),            // tip center
	)

	zShift := 0.0
	if layFlat {
		maxR := math.Max(rho, g.LatchRadius)
		zShift = maxR
	}
	out := func(p [3]float64) [3]float64 {
		return [3]float64{p[0], p[1], p[2] + zShift}
	}
	emitND := func(a, b, c [3]float64) {
		if sameVec3(a, b) || sameVec3(b, c) || sameVec3(c, a) {
			return
		}
		emit(out(a), out(b), out(c))
	}
	for j := 0; j+1 < len(profile); j++ {
		A := profile[j]
		Bn := profile[j+1]
		for k := range K {
			k1 := (k + 1) % K
			emitND(A[k], A[k1], Bn[k])
			emitND(A[k1], Bn[k1], Bn[k])
		}
	}
	return true
}

// LinkFrame3D returns the world-space origin (J0 hole center) and the link-local axes
// (u along chord, w horizontal outward, n = u x w) for one link between two rings.
func LinkFrame3D(j0, j1 [3]float64) (origin, u, w, n [3]float64, ok bool) {
	d := [3]float64{j1[0] - j0[0], j1[1] - j0[1], j1[2] - j0[2]}
	dl := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	if dl <= 1e-9 {
		return
	}
	u = [3]float64{d[0] / dl, d[1] / dl, d[2] / dl}
	// Horizontal (XZ plane, Y up) bisector of the two radial directions.
	mx, mz := j0[0]+j1[0], j0[2]+j1[2]
	ml := math.Hypot(mx, mz)
	if ml <= 1e-9 {
		return
	}
	w = [3]float64{mx / ml, 0, mz / ml}
	// Remove any residual component along u (exact for rings centered on the Y axis).
	dot := w[0]*u[0] + w[1]*u[1] + w[2]*u[2]
	w = [3]float64{w[0] - dot*u[0], w[1] - dot*u[1], w[2] - dot*u[2]}
	wl := math.Sqrt(w[0]*w[0] + w[1]*w[1] + w[2]*w[2])
	if wl <= 1e-9 {
		return
	}
	w = [3]float64{w[0] / wl, w[1] / wl, w[2] / wl}
	n = [3]float64{
		u[1]*w[2] - u[2]*w[1],
		u[2]*w[0] - u[0]*w[2],
		u[0]*w[1] - u[1]*w[0],
	}
	return j0, u, w, n, true
}

// LinkLocalToWorld maps link-local (a, b, z) to world coordinates.
func LinkLocalToWorld(p, origin, u, w, n [3]float64) [3]float64 {
	return [3]float64{
		origin[0] + p[0]*u[0] + p[1]*w[0] + p[2]*n[0],
		origin[1] + p[0]*u[1] + p[1]*w[1] + p[2]*n[1],
		origin[2] + p[0]*u[2] + p[1]*w[2] + p[2]*n[2],
	}
}

// GenerateSplitLinkSTL generates a watertight ASCII STL of one snap-fit split link.
func GenerateSplitLinkSTL(plant *PlantAbstract) string {
	return GenerateSTLWithPart(plant, STLExportSplitLink)
}

func writeTelescopicStoolSplitLinkSTL(sb *strings.Builder, plant *PlantAbstract) {
	if plant == nil || plant.PlantType != TelescopicStool || plant.TubeVaseAbstract == nil {
		return
	}
	// In Dyneema cord mode, cord loops are off-the-shelf rope and excluded from STL export.
	if plant.TubeVaseAbstract.IsDyneemaCord {
		return
	}
	kin := ComputeTelescopicStoolStrutKinematics(plant)
	if kin == nil || !kin.Valid || kin.StrutLength3D <= 0 {
		return
	}
	g := kin.ResolveSplitLinkGeometry()
	layFlat := plant.TubeVaseAbstract.IsLinkExportLaidFlat
	EmitSplitLinkFacets(g, true, func(v1, v2, v3 [3]float64) {
		if !layFlat {
			// Upright: rotate the link plane to XZ (a -> X, b -> Z, z -> -Y) keeping orientation.
			r := func(p [3]float64) vector3 { return vector3{X: p[0], Y: -p[2], Z: p[1]} }
			writeFacet(sb, r(v1), r(v2), r(v3))
			return
		}
		writeFacet(sb,
			vector3{X: v1[0], Y: v1[1], Z: v1[2]},
			vector3{X: v2[0], Y: v2[1], Z: v2[2]},
			vector3{X: v3[0], Y: v3[1], Z: v3[2]},
		)
	})
}
