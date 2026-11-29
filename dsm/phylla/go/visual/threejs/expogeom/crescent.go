package expogeom

import "math"

type CrescentContour struct {
	Loop     []Pt2D // Closed CCW loop in 2D (already scaled by physical Scale)
	InnerArc []Pt2D // Unoffset inner boundary arc (start -> end) for leg placement
}

func signedArea2D(pts []Pt2D) float64 {
	n := len(pts)
	if n < 3 {
		return 0
	}
	sum := 0.0
	for i := range n {
		j := (i + 1) % n
		sum += pts[i].X*pts[j].Y - pts[j].X*pts[i].Y
	}
	return 0.5 * sum
}

func EnsureCCW(pts []Pt2D) []Pt2D {
	out := make([]Pt2D, len(pts))
	copy(out, pts)
	if signedArea2D(out) < 0 {
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	return out
}

func EnsureCW(pts []Pt2D) []Pt2D {
	out := make([]Pt2D, len(pts))
	copy(out, pts)
	if signedArea2D(out) > 0 {
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	return out
}

// OffsetClosedLoopInward offsets a closed CCW loop inward by dist (>= 0).
func OffsetClosedLoopInward(loop []Pt2D, dist float64) []Pt2D {
	ccw := EnsureCCW(loop)
	n := len(ccw)
	if n < 3 || dist <= 1e-7 {
		return ccw
	}
	out := make([]Pt2D, n)
	for i := range n {
		prev := ccw[(i+n-1)%n]
		curr := ccw[i]
		next := ccw[(i+1)%n]

		e1x, e1y := curr.X-prev.X, curr.Y-prev.Y
		l1 := math.Hypot(e1x, e1y)
		if l1 > 1e-12 {
			e1x /= l1
			e1y /= l1
		}
		e2x, e2y := next.X-curr.X, next.Y-curr.Y
		l2 := math.Hypot(e2x, e2y)
		if l2 > 1e-12 {
			e2x /= l2
			e2y /= l2
		}
		// For CCW loop in XY, inward left-hand normal is (-ey, ex).
		n1x, n1y := -e1y, e1x
		n2x, n2y := -e2y, e2x
		bx, by := n1x+n2x, n1y+n2y
		bl := math.Hypot(bx, by)
		var mx, my float64
		if bl > 1e-9 {
			bx /= bl
			by /= bl
			denom := bx*n1x + by*n1y
			miter := 1.0
			if denom > 0.35 {
				miter = 1.0 / denom
			} else {
				miter = 1.0 / 0.35
			}
			if miter > 2.2 {
				miter = 2.2
			}
			mx, my = bx*dist*miter, by*dist*miter
		} else {
			mx, my = n1x*dist, n1y*dist
		}
		out[i] = Pt2D{X: curr.X + mx, Y: curr.Y + my}
	}
	return EnsureCCW(out)
}

func openPolylineNormalsToward(poly []Pt2D, refDir Pt2D) []Pt2D {
	n := len(poly)
	normals := make([]Pt2D, n)
	if n == 0 {
		return normals
	}
	if n == 1 {
		l := math.Hypot(refDir.X, refDir.Y)
		if l > 1e-9 {
			normals[0] = Pt2D{X: refDir.X / l, Y: refDir.Y / l}
		} else {
			normals[0] = Pt2D{X: 1, Y: 0}
		}
		return normals
	}
	for i := range n {
		var tx, ty float64
		switch i {
		case 0:
			tx, ty = poly[1].X-poly[0].X, poly[1].Y-poly[0].Y
		case n - 1:
			tx, ty = poly[n-1].X-poly[n-2].X, poly[n-1].Y-poly[n-2].Y
		default:
			tx, ty = poly[i+1].X-poly[i-1].X, poly[i+1].Y-poly[i-1].Y
		}
		l := math.Hypot(tx, ty)
		if l > 1e-12 {
			normals[i] = Pt2D{X: ty / l, Y: -tx / l}
		} else if i > 0 {
			normals[i] = normals[i-1]
		} else {
			normals[i] = Pt2D{X: 1, Y: 0}
		}
	}
	mid := n / 2
	if normals[mid].X*refDir.X+normals[mid].Y*refDir.Y < 0 {
		for i := range normals {
			normals[i].X = -normals[i].X
			normals[i].Y = -normals[i].Y
		}
	}
	return normals
}

func offsetOpenPolyline(poly []Pt2D, dist float64, towardsDir Pt2D) []Pt2D {
	out := make([]Pt2D, len(poly))
	if len(poly) == 0 {
		return out
	}
	normals := openPolylineNormalsToward(poly, towardsDir)
	for i := range poly {
		out[i] = Pt2D{
			X: poly[i].X + dist*normals[i].X,
			Y: poly[i].Y + dist*normals[i].Y,
		}
	}
	return out
}

func intersectSegments2D(a0, a1, b0, b1 Pt2D) (Pt2D, float64, float64, bool) {
	rx, ry := a1.X-a0.X, a1.Y-a0.Y
	sx, sy := b1.X-b0.X, b1.Y-b0.Y
	denom := rx*sy - ry*sx
	if math.Abs(denom) < 1e-12 {
		return Pt2D{}, 0, 0, false
	}
	qpx, qpy := b0.X-a0.X, b0.Y-a0.Y
	ta := (qpx*sy - qpy*sx) / denom
	tb := (qpx*ry - qpy*rx) / denom
	const eps = 1e-7
	if ta >= -eps && ta <= 1.0+eps && tb >= -eps && tb <= 1.0+eps {
		ta = math.Max(0.0, math.Min(1.0, ta))
		tb = math.Max(0.0, math.Min(1.0, tb))
		return Lerp2D(a0, a1, ta), ta, tb, true
	}
	return Pt2D{}, 0, 0, false
}

func findCrossingLeft(polyA, polyB []Pt2D) (Pt2D, float64, float64, bool) {
	midA, midB := (len(polyA)-1)/2, (len(polyB)-1)/2
	for i := midA - 1; i >= 0; i-- {
		for j := midB - 1; j >= 0; j-- {
			if p, ta, tb, ok := intersectSegments2D(polyA[i], polyA[i+1], polyB[j], polyB[j+1]); ok {
				return p, float64(i) + ta, float64(j) + tb, true
			}
		}
	}
	return Pt2D{}, 0, 0, false
}

func findCrossingRight(polyA, polyB []Pt2D) (Pt2D, float64, float64, bool) {
	midA, midB := (len(polyA)-1)/2, (len(polyB)-1)/2
	for i := midA; i < len(polyA)-1; i++ {
		for j := midB; j < len(polyB)-1; j++ {
			if p, ta, tb, ok := intersectSegments2D(polyA[i], polyA[i+1], polyB[j], polyB[j+1]); ok {
				return p, float64(i) + ta, float64(j) + tb, true
			}
		}
	}
	return Pt2D{}, 0, 0, false
}

func evalPolylineAtParam(poly []Pt2D, param float64) Pt2D {
	n := len(poly)
	if n == 0 {
		return Pt2D{}
	}
	if param <= 0 {
		return poly[0]
	}
	if param >= float64(n-1) {
		return poly[n-1]
	}
	idx := int(math.Floor(param))
	if idx >= n-1 {
		return poly[n-1]
	}
	return Lerp2D(poly[idx], poly[idx+1], param-float64(idx))
}

func trimPolyline(poly []Pt2D, pStart, pEnd float64) []Pt2D {
	n := len(poly)
	if n == 0 {
		return nil
	}
	pStart = math.Max(0, pStart)
	pEnd = math.Min(float64(n-1), pEnd)
	if pEnd <= pStart+1e-9 {
		pt := evalPolylineAtParam(poly, pStart)
		return []Pt2D{pt, pt}
	}
	var res []Pt2D
	res = append(res, evalPolylineAtParam(poly, pStart))
	firstIdx := int(math.Floor(pStart)) + 1
	lastIdx := int(math.Ceil(pEnd)) - 1
	for k := firstIdx; k <= lastIdx; k++ {
		if k >= 0 && k < n && Dist2D(res[len(res)-1], poly[k]) > 1e-7 {
			res = append(res, poly[k])
		}
	}
	endPt := evalPolylineAtParam(poly, pEnd)
	if Dist2D(res[len(res)-1], endPt) > 1e-7 || len(res) == 1 {
		res = append(res, endPt)
	}
	return res
}

func closestPointOnRange(poly []Pt2D, q Pt2D, iMin, iMax int) (Pt2D, float64) {
	n := len(poly)
	if n == 0 {
		return Pt2D{}, 0
	}
	if n == 1 {
		return poly[0], 0
	}
	iMin = max(0, iMin)
	iMax = min(n-1, iMax)
	if iMax <= iMin {
		return poly[iMin], float64(iMin)
	}
	bestDSq := math.MaxFloat64
	var bestPt Pt2D
	var bestP float64
	for i := iMin; i < iMax; i++ {
		a, b := poly[i], poly[i+1]
		dx, dy := b.X-a.X, b.Y-a.Y
		lSq := dx*dx + dy*dy
		t := 0.0
		if lSq > 1e-18 {
			t = math.Max(0.0, math.Min(1.0, ((q.X-a.X)*dx+(q.Y-a.Y)*dy)/lSq))
		}
		proj := Pt2D{X: a.X + t*dx, Y: a.Y + t*dy}
		dSq := (q.X-proj.X)*(q.X-proj.X) + (q.Y-proj.Y)*(q.Y-proj.Y)
		if dSq < bestDSq {
			bestDSq = dSq
			bestPt = proj
			bestP = float64(i) + t
		}
	}
	return bestPt, bestP
}

func ResamplePolylineUniform(poly []Pt2D, numSegments int) []Pt2D {
	if numSegments < 1 {
		numSegments = 1
	}
	if len(poly) == 0 {
		return make([]Pt2D, numSegments+1)
	}
	if len(poly) == 1 {
		out := make([]Pt2D, numSegments+1)
		for i := range out {
			out[i] = poly[0]
		}
		return out
	}
	cum := make([]float64, len(poly))
	total := 0.0
	for i := 1; i < len(poly); i++ {
		total += Dist2D(poly[i-1], poly[i])
		cum[i] = total
	}
	if total <= 1e-12 {
		out := make([]Pt2D, numSegments+1)
		for i := range out {
			out[i] = poly[0]
		}
		return out
	}
	out := make([]Pt2D, numSegments+1)
	out[0] = poly[0]
	out[numSegments] = poly[len(poly)-1]
	segIdx := 0
	for k := 1; k < numSegments; k++ {
		target := float64(k) * total / float64(numSegments)
		for segIdx < len(cum)-2 && cum[segIdx+1] < target {
			segIdx++
		}
		segLen := cum[segIdx+1] - cum[segIdx]
		t := 0.0
		if segLen > 1e-12 {
			t = (target - cum[segIdx]) / segLen
		}
		out[k] = Lerp2D(poly[segIdx], poly[segIdx+1], t)
	}
	return out
}

func sampleTipArc2D(center, pStart, pEnd, pTip Pt2D, numSegments int) []Pt2D {
	if numSegments <= 1 {
		return nil
	}
	r := 0.5 * (Dist2D(center, pStart) + Dist2D(center, pEnd))
	aStart := math.Atan2(pStart.Y-center.Y, pStart.X-center.X)
	aEnd := math.Atan2(pEnd.Y-center.Y, pEnd.X-center.X)
	delta := aEnd - aStart
	for delta <= -math.Pi {
		delta += 2.0 * math.Pi
	}
	for delta > math.Pi {
		delta -= 2.0 * math.Pi
	}
	midShort := Pt2D{
		X: center.X + r*math.Cos(aStart+0.5*delta),
		Y: center.Y + r*math.Sin(aStart+0.5*delta),
	}
	midLong := Pt2D{
		X: center.X - r*math.Cos(aStart+0.5*delta),
		Y: center.Y - r*math.Sin(aStart+0.5*delta),
	}
	if Dist2D(midLong, pTip) < Dist2D(midShort, pTip) {
		if delta > 0 {
			delta -= 2.0 * math.Pi
		} else {
			delta += 2.0 * math.Pi
		}
	}
	pts := make([]Pt2D, numSegments-1)
	for k := 1; k < numSegments; k++ {
		u := float64(k) / float64(numSegments)
		ang := aStart + u*delta
		pts[k-1] = Pt2D{
			X: center.X + r*math.Cos(ang),
			Y: center.Y + r*math.Sin(ang),
		}
	}
	return pts
}

// ExtractCrescentPetals builds all RadialReps crescent loops between curve shiftK (scaled by firstCurveScale)
// and curve shiftK+1, applying tip filleting (tipFilletScaled), inward gap offset (gapOffsetScaled),
// and global angular offset angleOffsetRad.
func (p *FrontLineProfile) ExtractCrescentPetals(
	shiftK int,
	firstCurveScale float64,
	tipFilletScaled float64,
	gapOffsetScaled float64,
	angleOffsetRad float64,
	scale float64,
	mapR func(yNorm float64) float64,
) []*CrescentContour {
	if p == nil || p.RadialReps < 1 {
		return nil
	}
	if firstCurveScale < 1.0 {
		firstCurveScale = 1.0
	}

	periodRad := 2.0 * math.Pi / float64(p.RadialReps)
	const fineN = 720
	fineStep := periodRad / float64(fineN)

	rInner := make([]float64, fineN)
	rOuter := make([]float64, fineN)
	gap := make([]float64, fineN)

	minIdx := 0
	minGap := math.MaxFloat64
	for m := range fineN {
		alpha := float64(m) * fineStep
		yi := p.EvalYNorm(alpha, float64(shiftK), 1.0)
		yo := p.EvalYNorm(alpha, float64(shiftK+1), 1.0)
		ri, ro := yi, yo
		if mapR != nil {
			ri = mapR(yi)
			ro = mapR(yo)
		}
		ri *= firstCurveScale * scale
		ro *= scale
		rInner[m] = ri
		rOuter[m] = ro
		// Crescent exists where outer curve bulges beyond scaled inner curve
		g := ro - ri
		gap[m] = g
		if math.Abs(g) < minGap {
			minGap = math.Abs(g)
			minIdx = m
		}
	}

	// Unwrap starting at minimum-gap contact zone so the positive crescent sits cleanly inside (0, fineN).
	// Find global minimum of (rOuter - rInner) to start safely outside the crescent bulge.
	troughIdx := minIdx
	minSigned := math.MaxFloat64
	for m := range fineN {
		if gap[m] < minSigned {
			minSigned = gap[m]
			troughIdx = m
		}
	}

	uAng := make([]float64, fineN+1)
	uRI := make([]float64, fineN+1)
	uRO := make([]float64, fineN+1)
	uGap := make([]float64, fineN+1)
	peakJ := 0
	maxSigned := -math.MaxFloat64
	startAlpha := float64(troughIdx) * fineStep
	for j := 0; j <= fineN; j++ {
		idx := (troughIdx + j) % fineN
		uAng[j] = startAlpha + float64(j)*fineStep
		uRI[j] = rInner[idx]
		uRO[j] = rOuter[idx]
		uGap[j] = gap[idx]
		if uGap[j] > maxSigned {
			maxSigned = uGap[j]
			peakJ = j
		}
	}
	if maxSigned <= 1e-4 {
		return nil
	}

	// Walk left and right from peakJ until uGap <= 0 (exact CCX intersection or minimum touch).
	jStart := peakJ
	for jStart > 0 && uGap[jStart] > 0 {
		jStart--
	}
	jEnd := peakJ
	for jEnd < fineN && uGap[jEnd] > 0 {
		jEnd++
	}
	if jEnd-jStart < 4 {
		return nil
	}

	// Interpolate exact left/right intersection points where uGap == 0
	interpEndpoint := func(j0, j1 int) Pt2D {
		g0, g1 := uGap[j0], uGap[j1]
		t := 0.5
		if math.Abs(g1-g0) > 1e-12 {
			t = math.Max(0.0, math.Min(1.0, -g0/(g1-g0)))
		}
		ang := uAng[j0] + t*(uAng[j1]-uAng[j0])
		r := 0.5 * ((uRI[j0] + t*(uRI[j1]-uRI[j0])) + (uRO[j0] + t*(uRO[j1]-uRO[j0])))
		return Pt2D{X: r * math.Cos(ang), Y: r * math.Sin(ang)}
	}

	var pTipLeft, pTipRight Pt2D
	if uGap[jStart] <= 0 && jStart+1 <= fineN {
		pTipLeft = interpEndpoint(jStart, jStart+1)
	} else {
		r := 0.5 * (uRI[jStart] + uRO[jStart])
		pTipLeft = Pt2D{X: r * math.Cos(uAng[jStart]), Y: r * math.Sin(uAng[jStart])}
	}
	if uGap[jEnd] <= 0 && jEnd-1 >= 0 {
		pTipRight = interpEndpoint(jEnd-1, jEnd)
	} else {
		r := 0.5 * (uRI[jEnd] + uRO[jEnd])
		pTipRight = Pt2D{X: r * math.Cos(uAng[jEnd]), Y: r * math.Sin(uAng[jEnd])}
	}

	extRaw := []Pt2D{pTipLeft}
	intRaw := []Pt2D{pTipLeft}
	for j := jStart + 1; j < jEnd; j++ {
		c, s := math.Cos(uAng[j]), math.Sin(uAng[j])
		extRaw = append(extRaw, Pt2D{X: uRO[j] * c, Y: uRO[j] * s})
		intRaw = append(intRaw, Pt2D{X: uRI[j] * c, Y: uRI[j] * s})
	}
	extRaw = append(extRaw, pTipRight)
	intRaw = append(intRaw, pTipRight)

	innerArcBase := ResamplePolylineUniform(intRaw, 64)

	// Apply inward gap offset on both extRaw (toward intRaw) and intRaw (toward extRaw) if gapOffsetScaled > 0
	mid := len(extRaw) / 2
	midThick := Dist2D(extRaw[mid], intRaw[mid])
	if midThick <= 1e-4 {
		return nil
	}

	extTrim := extRaw
	intTrim := intRaw
	effGap := math.Max(0.0, math.Min(gapOffsetScaled, 0.30*midThick))
	if effGap > 1e-5 {
		outToIn := Pt2D{X: intRaw[mid].X - extRaw[mid].X, Y: intRaw[mid].Y - extRaw[mid].Y}
		inToOut := Pt2D{X: extRaw[mid].X - intRaw[mid].X, Y: extRaw[mid].Y - intRaw[mid].Y}
		extOff := offsetOpenPolyline(extRaw, effGap, outToIn)
		intOff := offsetOpenPolyline(intRaw, effGap, inToOut)
		pL, sL, tL, okL := findCrossingLeft(extOff, intOff)
		pR, sR, tR, okR := findCrossingRight(extOff, intOff)
		if okL && okR && sR > sL+1e-4 && tR > tL+1e-4 {
			extTrim = trimPolyline(extOff, sL, sR)
			intTrim = trimPolyline(intOff, tL, tR)
			extTrim[0], intTrim[0] = pL, pL
			extTrim[len(extTrim)-1], intTrim[len(intTrim)-1] = pR, pR
		}
	}

	if len(extTrim) < 3 || len(intTrim) < 3 {
		return nil
	}
	midE := extTrim[len(extTrim)/2]
	midI := intTrim[len(intTrim)/2]
	trimWidth := Dist2D(midE, midI)
	if trimWidth <= 1e-4 {
		return nil
	}

	outToInDir := Pt2D{X: midI.X - midE.X, Y: midI.Y - midE.Y}
	inToOutDir := Pt2D{X: midE.X - midI.X, Y: midE.Y - midI.Y}
	tipL := extTrim[0]
	tipR := extTrim[len(extTrim)-1]

	const bodySegs = 56
	const filletSegs = 14

	reqFillet := math.Max(0.0, math.Min(tipFilletScaled, 0.42*trimWidth))

	type filletFit struct {
		cL, cR       Pt2D
		tLE, tLI     Pt2D
		tRE, tRI     Pt2D
		sLE, sRE     float64
		sLI, sRI     float64
	}
	tryFillet := func(r float64) (filletFit, bool) {
		if r <= 1e-5 {
			return filletFit{}, false
		}
		eIn := offsetOpenPolyline(extTrim, r, outToInDir)
		iIn := offsetOpenPolyline(intTrim, r, inToOutDir)
		cL, _, _, okL := findCrossingLeft(eIn, iIn)
		cR, _, _, okR := findCrossingRight(eIn, iIn)
		if !okL || !okR {
			return filletFit{}, false
		}
		tLE, sLE := closestPointOnRange(extTrim, cL, 0, len(extTrim)/2)
		tLI, sLI := closestPointOnRange(intTrim, cL, 0, len(intTrim)/2)
		tRE, sRE := closestPointOnRange(extTrim, cR, len(extTrim)/2, len(extTrim)-1)
		tRI, sRI := closestPointOnRange(intTrim, cR, len(intTrim)/2, len(intTrim)-1)
		if sRE-sLE < 0.14*float64(len(extTrim)-1) || sRI-sLI < 0.14*float64(len(intTrim)-1) {
			return filletFit{}, false
		}
		return filletFit{cL: cL, cR: cR, tLE: tLE, tLI: tLI, tRE: tRE, tRI: tRI, sLE: sLE, sRE: sRE, sLI: sLI, sRI: sRI}, true
	}

	var baseLoop []Pt2D
	if reqFillet > 1e-5 {
		fit, ok := tryFillet(reqFillet)
		if !ok {
			lo, hi := 0.0, reqFillet
			for range 20 {
				mR := 0.5 * (lo + hi)
				if f, okM := tryFillet(mR); okM {
					fit = f
					ok = true
					lo = mR
				} else {
					hi = mR
				}
			}
		}
		if ok {
			eSub := trimPolyline(extTrim, fit.sLE, fit.sRE)
			eSub[0], eSub[len(eSub)-1] = fit.tLE, fit.tRE
			eBody := ResamplePolylineUniform(eSub, bodySegs)

			iSub := trimPolyline(intTrim, fit.sLI, fit.sRI)
			iSub[0], iSub[len(iSub)-1] = fit.tLI, fit.tRI
			iSamp := ResamplePolylineUniform(iSub, bodySegs)
			iRev := make([]Pt2D, len(iSamp))
			for i := range iSamp {
				iRev[i] = iSamp[len(iSamp)-1-i]
			}
			rArc := sampleTipArc2D(fit.cR, fit.tRE, fit.tRI, tipR, filletSegs)
			lArc := sampleTipArc2D(fit.cL, fit.tLI, fit.tLE, tipL, filletSegs)

			baseLoop = append(baseLoop, eBody...)
			baseLoop = append(baseLoop, rArc...)
			baseLoop = append(baseLoop, iRev...)
			baseLoop = append(baseLoop, lArc...)
		}
	}

	if len(baseLoop) == 0 {
		nE, nI := len(extTrim), len(intTrim)
		epsE, epsI := 0.01*float64(nE-1), 0.01*float64(nI-1)
		eBody := ResamplePolylineUniform(trimPolyline(extTrim, epsE, float64(nE-1)-epsE), bodySegs)
		iSamp := ResamplePolylineUniform(trimPolyline(intTrim, epsI, float64(nI-1)-epsI), bodySegs)
		iRev := make([]Pt2D, len(iSamp))
		for i := range iSamp {
			iRev[i] = iSamp[len(iSamp)-1-i]
		}
		baseLoop = append(baseLoop, eBody...)
		baseLoop = append(baseLoop, iRev...)
	}
	baseLoop = EnsureCCW(baseLoop)

	results := make([]*CrescentContour, 0, p.RadialReps)
	for rep := range p.RadialReps {
		rot := float64(rep)*periodRad + angleOffsetRad
		c, s := math.Cos(rot), math.Sin(rot)
		rotLoop := make([]Pt2D, len(baseLoop))
		for i, pt := range baseLoop {
			rotLoop[i] = Pt2D{X: pt.X*c - pt.Y*s, Y: pt.X*s + pt.Y*c}
		}
		rotInner := make([]Pt2D, len(innerArcBase))
		for i, pt := range innerArcBase {
			rotInner[i] = Pt2D{X: pt.X*c - pt.Y*s, Y: pt.X*s + pt.Y*c}
		}
		results = append(results, &CrescentContour{
			Loop:     rotLoop,
			InnerArc: rotInner,
		})
	}
	return results
}

// SampleInnerArcLegPoints places 3 leg centers along an inward-offset of an open inner arc
// (matching expo.ghx #379 Low Table 2 indices 15%, 48%, 83%).
func SampleInnerArcLegPoints(innerArc []Pt2D, inwardOffset float64) []Pt2D {
	if len(innerArc) < 3 {
		return nil
	}
	mid := innerArc[len(innerArc)/2]
	// Inward toward origin (0,0) for inner arc? No: into the crescent body (radially outward from innerArc!).
	radOut := Pt2D{X: mid.X, Y: mid.Y}
	offArc := offsetOpenPolyline(innerArc, inwardOffset, radOut)
	sampled := ResamplePolylineUniform(offArc, 100)
	return []Pt2D{sampled[15], sampled[48], sampled[83]}
}
