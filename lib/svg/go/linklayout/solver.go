package linklayout

import (
	"cmp"
	"math"
	"slices"
)

type fixedPort struct {
	boxID string
	face  Side
	coord float64 // Y for Left/Right, X for Top/Bottom
}

type candidate struct {
	sim        simulatedLink
	staticCost float64
	piercings  int
}

// OptimizeLinks computes optimized LINK_TYPE_FLOATING_ORTHOGONAL routes for Problem.Links
// while treating Problem.Boxes as obstacles and Problem.FixedLinks as immutable spines to avoid.
func OptimizeLinks(problem Problem) []LinkRoute {
	opts := problem.Options.withDefaults()
	n := len(problem.Links)
	if n == 0 {
		return nil
	}

	boxByID := make(map[string]Box, len(problem.Boxes))
	for _, b := range problem.Boxes {
		boxByID[b.ID] = b
	}

	// Simulate fixed links (e.g. PBS/WBS/RBS composition spines) once
	var fixedSegs []Segment
	var fixedPorts []fixedPort
	for _, fl := range problem.FixedLinks {
		src, okS := boxByID[fl.SourceID]
		dst, okD := boxByID[fl.TargetID]
		if !okS || !okD {
			continue
		}
		sim := simulate(src, dst, specToRoute(fl), opts.CornerRadius)
		fixedSegs = append(fixedSegs, sim.segments...)
		if len(sim.segments) > 0 {
			fixedPorts = append(fixedPorts,
				fixedPort{
					boxID: fl.SourceID,
					face:  sim.startFace,
					coord: faceCoord(sim.startPt, sim.startFace),
				},
				fixedPort{
					boxID: fl.TargetID,
					face:  sim.endFace,
					coord: faceCoord(sim.endPt, sim.endFace),
				},
			)
		}
	}

	// Precompute candidate sets and static costs per link
	candidatesByLink := make([][]candidate, n)
	active := make([]simulatedLink, n)

	for i, spec := range problem.Links {
		fallback := sanitizeFallbackRoute(spec)
		src, okS := boxByID[spec.SourceID]
		dst, okD := boxByID[spec.TargetID]
		if !okS || !okD || spec.SourceID == spec.TargetID {
			sim := simulatedLink{route: fallback}
			if okS && okD {
				sim = simulate(src, dst, fallback, opts.CornerRadius)
			}
			candidatesByLink[i] = []candidate{{sim: sim, staticCost: 0}}
			active[i] = sim
			continue
		}

		cands := generateCandidatesForLink(spec, src, dst, problem.Boxes, fixedSegs, fixedPorts, opts)
		if len(cands) == 0 {
			sim := simulate(src, dst, fallback, opts.CornerRadius)
			cands = []candidate{{sim: sim, staticCost: 0}}
		}
		candidatesByLink[i] = cands
		active[i] = cands[0].sim
	}

	// Order links shortest Manhattan span first so tight local links claim clean paths first
	order := make([]int, n)
	for i := range n {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int {
		li, lj := problem.Links[i], problem.Links[j]
		di := linkSpan(li, boxByID)
		dj := linkSpan(lj, boxByID)
		if math.Abs(di-dj) > 1.0 {
			if di < dj {
				return -1
			}
			return 1
		}
		if c := cmp.Compare(li.SourceID, lj.SourceID); c != 0 {
			return c
		}
		if c := cmp.Compare(li.TargetID, lj.TargetID); c != 0 {
			return c
		}
		return cmp.Compare(li.ID, lj.ID)
	})

	// Pass 1: Greedy placement in deterministic order
	placed := make([]bool, n)
	for _, idx := range order {
		bestCand := pickBestCandidate(idx, candidatesByLink[idx], problem.Links, active, placed, opts)
		active[idx] = bestCand.sim
		placed[idx] = true
	}

	// Pass 2: Coordinate-descent refinement across all links (up to 3 sweeps)
	if n > 1 {
		for range 3 {
			changed := false
			for _, idx := range order {
				curCost := candidateTotalCost(idx, currentAsCandidate(idx, candidatesByLink[idx], active[idx]), problem.Links, active, placed, opts)
				bestCand := pickBestCandidate(idx, candidatesByLink[idx], problem.Links, active, placed, opts)
				newCost := candidateTotalCost(idx, bestCand, problem.Links, active, placed, opts)
				if newCost+1e-3 < curCost {
					active[idx] = bestCand.sim
					changed = true
				}
			}
			if !changed {
				break
			}
		}

		// Pass 3: Symmetric port centering on faces shared solely by dependency links
		polishSharedFacePorts(problem.Links, boxByID, problem.Boxes, fixedSegs, fixedPorts, active, opts)
	}

	out := make([]LinkRoute, n)
	for i := range n {
		r := active[i].route
		r.ID = problem.Links[i].ID
		r.StartRatio = round4(r.StartRatio)
		r.EndRatio = round4(r.EndRatio)
		r.CornerOffsetRatio = round4(r.CornerOffsetRatio)
		out[i] = r
	}
	return out
}

func round4(v float64) float64 {
	return math.Round(v*10000.0) / 10000.0
}

func specToRoute(s LinkSpec) LinkRoute {
	return LinkRoute{
		ID:                s.ID,
		StartOrientation:  s.StartOrientation,
		EndOrientation:    s.EndOrientation,
		StartRatio:        s.StartRatio,
		EndRatio:          s.EndRatio,
		CornerOffsetRatio: s.CornerOffsetRatio,
	}
}

func sanitizeFallbackRoute(s LinkSpec) LinkRoute {
	r := specToRoute(s)
	if r.StartOrientation == "" {
		r.StartOrientation = OrientationVertical
	}
	if r.EndOrientation == "" {
		r.EndOrientation = OrientationVertical
	}
	if r.StartRatio <= 0 || r.StartRatio >= 1 {
		r.StartRatio = 0.5
	}
	if r.EndRatio <= 0 || r.EndRatio >= 1 {
		r.EndRatio = 0.5
	}
	if r.CornerOffsetRatio == 0 {
		r.CornerOffsetRatio = 1.5
	}
	return r
}

func linkSpan(l LinkSpec, boxByID map[string]Box) float64 {
	s, okS := boxByID[l.SourceID]
	d, okD := boxByID[l.TargetID]
	if !okS || !okD {
		return 0
	}
	return math.Abs(s.CenterX()-d.CenterX()) + math.Abs(s.CenterY()-d.CenterY())
}

func faceCoord(pt Point, face Side) float64 {
	if face == SideLeft || face == SideRight {
		return pt.Y
	}
	return pt.X
}

func candidateRatiosForDim(dim, portMarginPx float64) []float64 {
	minR, maxR := validRatioBounds(dim, portMarginPx)
	base := []float64{0.50, 0.36, 0.64, 0.24, 0.76}
	var out []float64
	for _, r := range base {
		clamped := math.Max(minR, math.Min(maxR, r))
		dup := false
		for _, ex := range out {
			if math.Abs(ex-clamped) < 0.03 {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, clamped)
		}
	}
	return out
}

func generateCandidatesForLink(
	spec LinkSpec,
	src, dst Box,
	boxes []Box,
	fixedSegs []Segment,
	fixedPorts []fixedPort,
	opts Options,
) []candidate {
	if src.Width <= 1.0 || src.Height <= 1.0 || dst.Width <= 1.0 || dst.Height <= 1.0 {
		return nil
	}
	var rawRoutes []LinkRoute

	srcHRatios := candidateRatiosForDim(src.Height, opts.PortMarginPx)
	dstHRatios := candidateRatiosForDim(dst.Height, opts.PortMarginPx)
	srcVRatios := candidateRatiosForDim(src.Width, opts.PortMarginPx)
	dstVRatios := candidateRatiosForDim(dst.Width, opts.PortMarginPx)

	// 1. 0-bend straight horizontal candidates (when boxes have horizontal gap and overlapping Y range)
	if src.Right()+12.0 <= dst.X || dst.Right()+12.0 <= src.X {
		sMinR, sMaxR := validRatioBounds(src.Height, opts.PortMarginPx)
		dMinR, dMaxR := validRatioBounds(dst.Height, opts.PortMarginPx)
		ovMinY := math.Max(src.Y+sMinR*src.Height, dst.Y+dMinR*dst.Height)
		ovMaxY := math.Min(src.Y+sMaxR*src.Height, dst.Y+dMaxR*dst.Height)
		if ovMaxY >= ovMinY-1e-3 {
			var xMid float64
			if src.Right() < dst.X {
				xMid = 0.5 * (src.Right() + dst.X)
			} else {
				xMid = 0.5 * (dst.Right() + src.X)
			}
			cor := (xMid - src.X) / src.Width
			ySamples := []float64{
				0.5 * (ovMinY + ovMaxY),
				src.CenterY(),
				dst.CenterY(),
				ovMinY + 0.3*(ovMaxY-ovMinY),
				ovMinY + 0.7*(ovMaxY-ovMinY),
			}
			for _, y := range ySamples {
				if y < ovMinY-1e-3 || y > ovMaxY+1e-3 {
					continue
				}
				rawRoutes = append(rawRoutes, LinkRoute{
					ID:                spec.ID,
					StartOrientation:  OrientationHorizontal,
					EndOrientation:    OrientationHorizontal,
					StartRatio:        (y - src.Y) / src.Height,
					EndRatio:          (y - dst.Y) / dst.Height,
					CornerOffsetRatio: cor,
				})
			}
		}
	}

	// 2. 0-bend straight vertical candidates (when boxes have vertical gap and overlapping X range)
	if src.Bottom()+12.0 <= dst.Y || dst.Bottom()+12.0 <= src.Y {
		sMinR, sMaxR := validRatioBounds(src.Width, opts.PortMarginPx)
		dMinR, dMaxR := validRatioBounds(dst.Width, opts.PortMarginPx)
		ovMinX := math.Max(src.X+sMinR*src.Width, dst.X+dMinR*dst.Width)
		ovMaxX := math.Min(src.X+sMaxR*src.Width, dst.X+dMaxR*dst.Width)
		if ovMaxX >= ovMinX-1e-3 {
			var yMid float64
			if src.Bottom() < dst.Y {
				yMid = 0.5 * (src.Bottom() + dst.Y)
			} else {
				yMid = 0.5 * (dst.Bottom() + src.Y)
			}
			cor := (yMid - src.Y) / src.Height
			xSamples := []float64{
				0.5 * (ovMinX + ovMaxX),
				src.CenterX(),
				dst.CenterX(),
				ovMinX + 0.3*(ovMaxX-ovMinX),
				ovMinX + 0.7*(ovMaxX-ovMinX),
			}
			for _, x := range xSamples {
				if x < ovMinX-1e-3 || x > ovMaxX+1e-3 {
					continue
				}
				rawRoutes = append(rawRoutes, LinkRoute{
					ID:                spec.ID,
					StartOrientation:  OrientationVertical,
					EndOrientation:    OrientationVertical,
					StartRatio:        (x - src.X) / src.Width,
					EndRatio:          (x - dst.X) / dst.Width,
					CornerOffsetRatio: cor,
				})
			}
		}
	}

	// 3. 1-bend L-routes: V -> H and H -> V
	for _, sr := range srcVRatios {
		for _, er := range dstHRatios {
			rawRoutes = append(rawRoutes, LinkRoute{
				ID:                spec.ID,
				StartOrientation:  OrientationVertical,
				EndOrientation:    OrientationHorizontal,
				StartRatio:        sr,
				EndRatio:          er,
				CornerOffsetRatio: 1.5,
			})
		}
	}
	for _, sr := range srcHRatios {
		for _, er := range dstVRatios {
			rawRoutes = append(rawRoutes, LinkRoute{
				ID:                spec.ID,
				StartOrientation:  OrientationHorizontal,
				EndOrientation:    OrientationVertical,
				StartRatio:        sr,
				EndRatio:          er,
				CornerOffsetRatio: 1.5,
			})
		}
	}

	// 4. 2-bend H -> H routes across discovered vertical corridors & U-detours
	if src.Width > 0 {
		xChannels := discoverVerticalCorridors(src, dst, boxes, fixedSegs, opts)
		for _, xMid := range xChannels {
			cor := (xMid - src.X) / src.Width
			for _, sr := range srcHRatios {
				for _, er := range dstHRatios {
					rawRoutes = append(rawRoutes, LinkRoute{
						ID:                spec.ID,
						StartOrientation:  OrientationHorizontal,
						EndOrientation:    OrientationHorizontal,
						StartRatio:        sr,
						EndRatio:          er,
						CornerOffsetRatio: cor,
					})
				}
			}
		}
	}

	// 5. 2-bend V -> V routes across discovered horizontal corridors & U-detours
	if src.Height > 0 {
		yChannels := discoverHorizontalCorridors(src, dst, boxes, fixedSegs, opts)
		for _, yMid := range yChannels {
			cor := (yMid - src.Y) / src.Height
			for _, sr := range srcVRatios {
				for _, er := range dstVRatios {
					rawRoutes = append(rawRoutes, LinkRoute{
						ID:                spec.ID,
						StartOrientation:  OrientationVertical,
						EndOrientation:    OrientationVertical,
						StartRatio:        sr,
						EndRatio:          er,
						CornerOffsetRatio: cor,
					})
				}
			}
		}
	}

	// Evaluate geometric validity and static cost
	var valid []candidate
	minPiercings := math.MaxInt
	for _, r := range rawRoutes {
		sim := simulate(src, dst, r, opts.CornerRadius)
		if !isValidSimulatedRoute(src, dst, sim, opts) {
			continue
		}
		sc, piercings := computeStaticCost(spec, src, dst, sim, boxes, fixedSegs, fixedPorts, opts)
		if piercings < minPiercings {
			minPiercings = piercings
		}
		valid = append(valid, candidate{
			sim:        sim,
			staticCost: sc,
			piercings:  piercings,
		})
	}

	if len(valid) == 0 {
		return nil
	}

	// Filter to minimum-piercing tier (if obstacle-free routes exist, drop box-piercing routes completely)
	var filtered []candidate
	for _, c := range valid {
		if c.piercings == minPiercings {
			filtered = append(filtered, c)
		}
	}
	slices.SortStableFunc(filtered, func(a, b candidate) int {
		if a.staticCost < b.staticCost {
			return -1
		}
		if a.staticCost > b.staticCost {
			return 1
		}
		return 0
	})

	// Keep top candidates per (startFace, endFace, bends) bucket so diverse ports/corridors survive for multi-link de-crowding
	type bucketKey struct {
		sf    Side
		ef    Side
		bends int
	}
	bucketCounts := make(map[bucketKey]int)
	var pruned []candidate
	const maxPerBucket = 24
	const maxTotal = 120
	for _, c := range filtered {
		bk := bucketKey{sf: c.sim.startFace, ef: c.sim.endFace, bends: c.sim.bends}
		if bucketCounts[bk] >= maxPerBucket {
			continue
		}
		bucketCounts[bk]++
		pruned = append(pruned, c)
		if len(pruned) >= maxTotal {
			break
		}
	}
	return pruned
}

type interval1D struct {
	lo float64
	hi float64
}

func mergeIntervals(ivs []interval1D) []interval1D {
	if len(ivs) == 0 {
		return nil
	}
	slices.SortFunc(ivs, func(a, b interval1D) int {
		if a.lo < b.lo {
			return -1
		}
		if a.lo > b.lo {
			return 1
		}
		return cmp.Compare(a.hi, b.hi)
	})
	merged := []interval1D{ivs[0]}
	for _, iv := range ivs[1:] {
		last := &merged[len(merged)-1]
		if iv.lo <= last.hi+1.0 {
			if iv.hi > last.hi {
				last.hi = iv.hi
			}
		} else {
			merged = append(merged, iv)
		}
	}
	return merged
}

func dedupCoords(vals []float64, minX, tol float64) []float64 {
	var valid []float64
	for _, v := range vals {
		if v >= minX {
			valid = append(valid, v)
		}
	}
	slices.Sort(valid)
	var out []float64
	for _, v := range valid {
		if len(out) == 0 || v-out[len(out)-1] >= tol {
			out = append(out, v)
		}
	}
	return out
}

func discoverVerticalCorridors(src, dst Box, boxes []Box, fixedSegs []Segment, opts Options) []float64 {
	var xs []float64

	// 1. Direct horizontal gap between src and dst
	if src.Right()+2*opts.MinStubLength <= dst.X {
		lo := src.Right() + opts.MinStubLength
		hi := dst.X - opts.MinStubLength
		mid := 0.5 * (src.Right() + dst.X)
		xs = append(xs, mid)
		for _, delta := range []float64{-opts.TrackSpacing, opts.TrackSpacing, -2 * opts.TrackSpacing, 2 * opts.TrackSpacing} {
			if mid+delta >= lo && mid+delta <= hi {
				xs = append(xs, mid+delta)
			}
		}
	} else if dst.Right()+2*opts.MinStubLength <= src.X {
		lo := dst.Right() + opts.MinStubLength
		hi := src.X - opts.MinStubLength
		mid := 0.5 * (dst.Right() + src.X)
		xs = append(xs, mid)
		for _, delta := range []float64{-opts.TrackSpacing, opts.TrackSpacing, -2 * opts.TrackSpacing, 2 * opts.TrackSpacing} {
			if mid+delta >= lo && mid+delta <= hi {
				xs = append(xs, mid+delta)
			}
		}
	}

	// 2. Open corridors in local Y-band (obstacles + fixed vertical spines)
	bandMinY := math.Min(src.Y, dst.Y) - 20.0
	bandMaxY := math.Max(src.Bottom(), dst.Bottom()) + 20.0

	var blocked []interval1D
	localMinX, localMaxX := math.Min(src.X, dst.X), math.Max(src.Right(), dst.Right())
	globalMinX, globalMaxX := localMinX, localMaxX

	for _, b := range boxes {
		if b.X < globalMinX {
			globalMinX = b.X
		}
		if b.Right() > globalMaxX {
			globalMaxX = b.Right()
		}
		if b.Bottom() >= bandMinY && b.Y <= bandMaxY {
			if b.X < localMinX {
				localMinX = b.X
			}
			if b.Right() > localMaxX {
				localMaxX = b.Right()
			}
			pad := opts.ObstacleMargin
			if b.ID == src.ID || b.ID == dst.ID {
				pad = opts.MinStubLength
			}
			blocked = append(blocked, interval1D{lo: b.X - pad, hi: b.Right() + pad})
		}
	}
	for _, fs := range fixedSegs {
		if fs.Orientation == OrientationVertical {
			sMinY := math.Min(fs.Start.Y, fs.End.Y)
			sMaxY := math.Max(fs.Start.Y, fs.End.Y)
			if sMaxY >= bandMinY && sMinY <= bandMaxY {
				blocked = append(blocked, interval1D{
					lo: fs.Start.X - opts.TrackSpacing,
					hi: fs.Start.X + opts.TrackSpacing,
				})
			}
		}
	}

	merged := mergeIntervals(blocked)
	for i := 0; i+1 < len(merged); i++ {
		gapLo := merged[i].hi
		gapHi := merged[i+1].lo
		if gapHi >= gapLo {
			mid := 0.5 * (gapLo + gapHi)
			xs = append(xs, mid)
			if gapHi-gapLo >= 2*opts.TrackSpacing {
				xs = append(xs, mid-opts.TrackSpacing, mid+opts.TrackSpacing)
			}
		}
	}

	// 3. Outer left/right U-detour tracks
	for _, off := range []float64{30.0, 46.0, 62.0} {
		xs = append(xs, localMaxX+off, localMinX-off)
	}
	xs = append(xs, globalMaxX+32.0, globalMaxX+48.0, globalMinX-32.0)

	return dedupCoords(xs, opts.CanvasMinX, 6.0)
}

func discoverHorizontalCorridors(src, dst Box, boxes []Box, fixedSegs []Segment, opts Options) []float64 {
	var ys []float64

	// 1. Direct vertical gap between src and dst
	if src.Bottom()+2*opts.MinStubLength <= dst.Y {
		lo := src.Bottom() + opts.MinStubLength
		hi := dst.Y - opts.MinStubLength
		mid := 0.5 * (src.Bottom() + dst.Y)
		ys = append(ys, mid)
		for _, delta := range []float64{-opts.TrackSpacing, opts.TrackSpacing} {
			if mid+delta >= lo && mid+delta <= hi {
				ys = append(ys, mid+delta)
			}
		}
	} else if dst.Bottom()+2*opts.MinStubLength <= src.Y {
		lo := dst.Bottom() + opts.MinStubLength
		hi := src.Y - opts.MinStubLength
		mid := 0.5 * (dst.Bottom() + src.Y)
		ys = append(ys, mid)
		for _, delta := range []float64{-opts.TrackSpacing, opts.TrackSpacing} {
			if mid+delta >= lo && mid+delta <= hi {
				ys = append(ys, mid+delta)
			}
		}
	}

	// 2. Open corridors in local X-band
	bandMinX := math.Min(src.X, dst.X) - 20.0
	bandMaxX := math.Max(src.Right(), dst.Right()) + 20.0

	var blocked []interval1D
	localMinY, localMaxY := math.Min(src.Y, dst.Y), math.Max(src.Bottom(), dst.Bottom())
	globalMinY, globalMaxY := localMinY, localMaxY

	for _, b := range boxes {
		if b.Y < globalMinY {
			globalMinY = b.Y
		}
		if b.Bottom() > globalMaxY {
			globalMaxY = b.Bottom()
		}
		if b.Right() >= bandMinX && b.X <= bandMaxX {
			if b.Y < localMinY {
				localMinY = b.Y
			}
			if b.Bottom() > localMaxY {
				localMaxY = b.Bottom()
			}
			pad := opts.ObstacleMargin
			if b.ID == src.ID || b.ID == dst.ID {
				pad = opts.MinStubLength
			}
			blocked = append(blocked, interval1D{lo: b.Y - pad, hi: b.Bottom() + pad})
		}
	}
	for _, fs := range fixedSegs {
		if fs.Orientation == OrientationHorizontal {
			sMinX := math.Min(fs.Start.X, fs.End.X)
			sMaxX := math.Max(fs.Start.X, fs.End.X)
			if sMaxX >= bandMinX && sMinX <= bandMaxX {
				blocked = append(blocked, interval1D{
					lo: fs.Start.Y - opts.TrackSpacing,
					hi: fs.Start.Y + opts.TrackSpacing,
				})
			}
		}
	}

	merged := mergeIntervals(blocked)
	for i := 0; i+1 < len(merged); i++ {
		gapLo := merged[i].hi
		gapHi := merged[i+1].lo
		if gapHi >= gapLo {
			mid := 0.5 * (gapLo + gapHi)
			ys = append(ys, mid)
			if gapHi-gapLo >= 2*opts.TrackSpacing {
				ys = append(ys, mid-opts.TrackSpacing, mid+opts.TrackSpacing)
			}
		}
	}

	// 3. Outer top/bottom U-detour tracks
	for _, off := range []float64{30.0, 46.0, 62.0} {
		ys = append(ys, localMaxY+off, localMinY-off)
	}
	ys = append(ys, globalMaxY+32.0, globalMaxY+48.0, globalMinY-32.0)

	return dedupCoords(ys, opts.CanvasMinY, 6.0)
}

func computeStaticCost(
	spec LinkSpec,
	src, dst Box,
	sim simulatedLink,
	boxes []Box,
	fixedSegs []Segment,
	fixedPorts []fixedPort,
	opts Options,
) (cost float64, piercings int) {
	// 1. Box obstacle piercings
	for _, b := range boxes {
		if b.ID == spec.SourceID || b.ID == spec.TargetID {
			continue
		}
		hitThisBox := false
		for _, seg := range sim.segments {
			if ok, ov := segmentPiercesBox(seg, b, opts.ObstacleMargin); ok {
				cost += 10.0 * ov
				hitThisBox = true
			}
		}
		if hitThisBox {
			piercings++
			cost += 10000.0
		}
	}

	// 2. Fixed link overlaps and crossings
	for _, seg := range sim.segments {
		for _, fs := range fixedSegs {
			if ok, ov := segmentsParallelOverlap(seg, fs, opts.TrackSpacing); ok {
				cost += 2200.0 + 5.0*ov
			} else if segmentsCross(seg, fs) {
				cost += 260.0
			}
		}
	}

	// 3. Fixed port crowding (e.g. avoid colliding with composition trunk on left/top center 0.5)
	sCoord := faceCoord(sim.startPt, sim.startFace)
	eCoord := faceCoord(sim.endPt, sim.endFace)
	minStartSep := 20.0
	if spec.HasStartLabel {
		minStartSep = 34.0
	}
	minEndSep := 20.0
	if spec.HasEndLabel {
		minEndSep = 34.0
	}
	for _, fp := range fixedPorts {
		if fp.boxID == spec.SourceID && fp.face == sim.startFace {
			if d := math.Abs(sCoord - fp.coord); d < minStartSep {
				cost += 520.0 + (minStartSep-d)*20.0
			}
		}
		if fp.boxID == spec.TargetID && fp.face == sim.endFace {
			if d := math.Abs(eCoord - fp.coord); d < minEndSep {
				cost += 520.0 + (minEndSep-d)*20.0
			}
		}
	}

	// 4. Bends & U-detour turnbacks
	cost += 85.0 * float64(sim.bends)
	if sim.bends == 2 {
		// U-detour turns back onto the same side (Left->Left, Right->Right, Top->Top, Bottom->Bottom)
		if sim.startFace == sim.endFace {
			cost += 35.0
		}
	}

	// 5. Cramped face clearance (< CrampedClearance, e.g. 15px gap between stacked tasks)
	startClear := faceRayClearance(spec.SourceID, sim.startPt, sim.startFace, boxes)
	if startClear < opts.CrampedClearance {
		cost += (opts.CrampedClearance - startClear) * 3.0
	}
	endClear := faceRayClearance(spec.TargetID, sim.endPt, sim.endFace, boxes)
	if endClear < opts.CrampedClearance {
		cost += (opts.CrampedClearance - endClear) * 3.0
	}

	// 6. Gentle preference for horizontal side entry on wide boxes when bend counts tie
	if dst.Width >= 1.4*dst.Height && (sim.endFace == SideTop || sim.endFace == SideBottom) {
		cost += 10.0
	}
	if src.Width >= 1.4*src.Height && (sim.startFace == SideTop || sim.startFace == SideBottom) {
		cost += 4.0
	}

	// 7. Total path length & centered anchor preference
	totalLen := 0.0
	for _, seg := range sim.segments {
		totalLen += seg.Length()
	}
	cost += 0.04 * totalLen
	cost += 28.0 * (math.Abs(sim.route.StartRatio-0.5) + math.Abs(sim.route.EndRatio-0.5))

	return cost, piercings
}

func computeDynamicCost(
	idx int,
	spec LinkSpec,
	sim simulatedLink,
	links []LinkSpec,
	active []simulatedLink,
	placed []bool,
	opts Options,
) float64 {
	cost := 0.0
	sCoord := faceCoord(sim.startPt, sim.startFace)
	eCoord := faceCoord(sim.endPt, sim.endFace)

	for j, other := range active {
		if j == idx || !placed[j] || len(other.segments) == 0 {
			continue
		}
		otherSpec := links[j]

		// Segment vs segment interactions
		for _, segA := range sim.segments {
			for _, segB := range other.segments {
				if ok, ov := segmentsParallelOverlap(segA, segB, opts.TrackSpacing); ok {
					cost += 2000.0 + 5.0*ov
				} else if segmentsCross(segA, segB) {
					cost += 240.0
				}
			}
		}

		// Same-face port crowding across all 4 endpoint combinations
		checkPortPair := func(boxA string, faceA Side, coordA float64, labelA bool, boxB string, faceB Side, coordB float64, labelB bool) {
			if boxA != boxB || faceA != faceB {
				return
			}
			minSep := 22.0
			if labelA || labelB {
				minSep = 36.0
			}
			if d := math.Abs(coordA - coordB); d < minSep {
				cost += 500.0 + (minSep-d)*22.0
			}
		}

		oSCoord := faceCoord(other.startPt, other.startFace)
		oECoord := faceCoord(other.endPt, other.endFace)

		checkPortPair(spec.SourceID, sim.startFace, sCoord, spec.HasStartLabel, otherSpec.SourceID, other.startFace, oSCoord, otherSpec.HasStartLabel)
		checkPortPair(spec.SourceID, sim.startFace, sCoord, spec.HasStartLabel, otherSpec.TargetID, other.endFace, oECoord, otherSpec.HasEndLabel)
		checkPortPair(spec.TargetID, sim.endFace, eCoord, spec.HasEndLabel, otherSpec.SourceID, other.startFace, oSCoord, otherSpec.HasStartLabel)
		checkPortPair(spec.TargetID, sim.endFace, eCoord, spec.HasEndLabel, otherSpec.TargetID, other.endFace, oECoord, otherSpec.HasEndLabel)
	}
	return cost
}

func candidateTotalCost(
	idx int,
	cand candidate,
	links []LinkSpec,
	active []simulatedLink,
	placed []bool,
	opts Options,
) float64 {
	return cand.staticCost + computeDynamicCost(idx, links[idx], cand.sim, links, active, placed, opts)
}

func pickBestCandidate(
	idx int,
	cands []candidate,
	links []LinkSpec,
	active []simulatedLink,
	placed []bool,
	opts Options,
) candidate {
	best := cands[0]
	bestCost := candidateTotalCost(idx, best, links, active, placed, opts)
	for _, c := range cands[1:] {
		// Lower bound pruning: staticCost alone already >= bestCost
		if c.staticCost >= bestCost {
			continue
		}
		tc := candidateTotalCost(idx, c, links, active, placed, opts)
		if tc < bestCost {
			best = c
			bestCost = tc
		}
	}
	return best
}

func currentAsCandidate(idx int, cands []candidate, cur simulatedLink) candidate {
	for _, c := range cands {
		if c.sim.route == cur.route {
			return c
		}
	}
	return cands[0]
}

// polishSharedFacePorts evenly centers ratios around 0.5 on faces shared exclusively by >= 2 non-straight dependency links,
// preserving their crossing-free order and accepting only if zero additional hard conflicts are created.
func polishSharedFacePorts(
	links []LinkSpec,
	boxByID map[string]Box,
	boxes []Box,
	fixedSegs []Segment,
	fixedPorts []fixedPort,
	active []simulatedLink,
	opts Options,
) {
	type faceKey struct {
		boxID string
		face  Side
	}
	type attachment struct {
		linkIdx int
		isStart bool
		coord   float64
		labeled bool
	}

	hasFixedOnFace := make(map[faceKey]bool)
	for _, fp := range fixedPorts {
		hasFixedOnFace[faceKey{boxID: fp.boxID, face: fp.face}] = true
	}

	byFace := make(map[faceKey][]attachment)
	hasZeroBendOnFace := make(map[faceKey]bool)

	for i, sim := range active {
		if len(sim.segments) == 0 {
			continue
		}
		sfk := faceKey{boxID: links[i].SourceID, face: sim.startFace}
		efk := faceKey{boxID: links[i].TargetID, face: sim.endFace}
		if sim.bends == 0 {
			hasZeroBendOnFace[sfk] = true
			hasZeroBendOnFace[efk] = true
			continue
		}
		byFace[sfk] = append(byFace[sfk], attachment{
			linkIdx: i,
			isStart: true,
			coord:   faceCoord(sim.startPt, sim.startFace),
			labeled: links[i].HasStartLabel,
		})
		byFace[efk] = append(byFace[efk], attachment{
			linkIdx: i,
			isStart: false,
			coord:   faceCoord(sim.endPt, sim.endFace),
			labeled: links[i].HasEndLabel,
		})
	}

	// Deterministic iteration over face keys
	var keys []faceKey
	for k, list := range byFace {
		if len(list) >= 2 && !hasFixedOnFace[k] && !hasZeroBendOnFace[k] {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return
	}
	slices.SortFunc(keys, func(a, b faceKey) int {
		if c := cmp.Compare(a.boxID, b.boxID); c != 0 {
			return c
		}
		return cmp.Compare(int(a.face), int(b.face))
	})

	countHardIssues := func(state []simulatedLink) int {
		issues := 0
		for i, sim := range state {
			for _, b := range boxes {
				if b.ID == links[i].SourceID || b.ID == links[i].TargetID {
					continue
				}
				for _, seg := range sim.segments {
					if ok, _ := segmentPiercesBox(seg, b, opts.ObstacleMargin); ok {
						issues += 10
					}
				}
			}
			for _, seg := range sim.segments {
				for _, fs := range fixedSegs {
					if ok, _ := segmentsParallelOverlap(seg, fs, opts.TrackSpacing); ok {
						issues += 5
					} else if segmentsCross(seg, fs) {
						issues++
					}
				}
			}
			for j := i + 1; j < len(state); j++ {
				for _, segA := range sim.segments {
					for _, segB := range state[j].segments {
						if ok, _ := segmentsParallelOverlap(segA, segB, opts.TrackSpacing); ok {
							issues += 5
						} else if segmentsCross(segA, segB) {
							issues++
						}
					}
				}
			}
		}
		return issues
	}

	baseIssues := countHardIssues(active)

	for _, fk := range keys {
		box, ok := boxByID[fk.boxID]
		if !ok {
			continue
		}
		atts := byFace[fk]
		slices.SortStableFunc(atts, func(a, b attachment) int {
			if math.Abs(a.coord-b.coord) > 0.5 {
				if a.coord < b.coord {
					return -1
				}
				return 1
			}
			return cmp.Compare(a.linkIdx, b.linkIdx)
		})

		faceLen := box.Width
		if fk.face == SideLeft || fk.face == SideRight {
			faceLen = box.Height
		}
		if faceLen <= 0 {
			continue
		}
		minR, maxR := validRatioBounds(faceLen, opts.PortMarginPx)
		anyLabeled := false
		for _, a := range atts {
			if a.labeled {
				anyLabeled = true
				break
			}
		}
		stepPx := 26.0
		if anyLabeled {
			stepPx = 40.0
		}
		k := len(atts)
		availPx := (maxR - minR) * faceLen
		if float64(k-1)*stepPx > availPx && k > 1 {
			stepPx = availPx / float64(k-1)
		}

		trial := make([]simulatedLink, len(active))
		copy(trial, active)
		allValid := true

		for posIdx, att := range atts {
			offsetPx := (float64(posIdx) - 0.5*float64(k-1)) * stepPx
			newRatio := math.Max(minR, math.Min(maxR, 0.5+offsetPx/faceLen))
			r := trial[att.linkIdx].route
			if att.isStart {
				r.StartRatio = newRatio
			} else {
				r.EndRatio = newRatio
			}
			src := boxByID[links[att.linkIdx].SourceID]
			dst := boxByID[links[att.linkIdx].TargetID]
			prev := active[att.linkIdx]
			sim := simulate(src, dst, r, opts.CornerRadius)
			if sim.bends != prev.bends || sim.startFace != prev.startFace || sim.endFace != prev.endFace ||
				!isValidSimulatedRoute(src, dst, sim, opts) {
				allValid = false
				break
			}
			trial[att.linkIdx] = sim
		}

		if allValid && countHardIssues(trial) <= baseIssues {
			copy(active, trial)
			baseIssues = countHardIssues(active)
		}
	}
}
