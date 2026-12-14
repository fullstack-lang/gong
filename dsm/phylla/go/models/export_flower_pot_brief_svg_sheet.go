package models

import (
	"fmt"
	"math"
	"strings"
)

// GenerateFlowerPot2DTechnicalSheetSVG generates an ISO-style A4-portrait architectural 2D
// orthographic drawing sheet (Plan View, Front Elevation of the stacked assembly, and full-width
// Section A-A showing the wall, thickened outer lip volume, soil fill-level groove, 2° sloped
// floor, drainage hole, and raised foot rim) with exact millimeter dimensions.
func GenerateFlowerPot2DTechnicalSheetSVG(plant *PlantAbstract) (string, FlowerPotBriefSpecs, bool) {
	g, ok := extractFlowerPot2DGeometry(plant)
	if !ok {
		return "", FlowerPotBriefSpecs{}, false
	}

	// Exact A4 portrait proportions (210 : 297 ≈ 820 : 1160) so Page 3 fills the sheet
	const (
		sheetW = 820.0
		sheetH = 1160.0
	)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="100%%" height="100%%" style="display:block;background:#fdfcf9;">`, sheetW, sheetH))
	sb.WriteString(`<defs>
  <pattern id="terracottaHatch" width="7" height="7" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
    <rect width="7" height="7" fill="#f3e5dc"/>
    <line x1="0" y1="0" x2="0" y2="7" stroke="#a65238" stroke-width="1.1" stroke-opacity="0.72"/>
  </pattern>
  <marker id="dimArrowStart" viewBox="0 0 8 6" refX="0" refY="3" markerWidth="6.5" markerHeight="5" orient="auto">
    <path d="M8,0 L0,3 L8,6 Z" fill="#3a332e"/>
  </marker>
  <marker id="dimArrowEnd" viewBox="0 0 8 6" refX="8" refY="3" markerWidth="6.5" markerHeight="5" orient="auto">
    <path d="M0,0 L8,3 L0,6 Z" fill="#3a332e"/>
  </marker>
</defs>`)

	// Outer technical border
	sb.WriteString(fmt.Sprintf(`<rect x="8" y="8" width="%.0f" height="%.0f" fill="none" stroke="#c8bfb4" stroke-width="1.2" stroke-opacity="1.0"/>`, sheetW-16, sheetH-16))
	// Clean architectural dividers: top-left Plan | top-right Elevation, bottom full-width Section A-A
	sb.WriteString(`<line x1="448" y1="18" x2="448" y2="575" stroke="#e3dcd2" stroke-width="1.0" stroke-opacity="1.0"/>`)
	sb.WriteString(`<line x1="18" y1="585" x2="802" y2="585" stroke="#e3dcd2" stroke-width="1.0" stroke-opacity="1.0"/>`)

	// Helper for horizontal dimension line
	drawHDim := func(x1, x2, y, extFromY float64, label string) {
		sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#7d7268" stroke-width="0.7" stroke-opacity="0.85"/>`, x1, extFromY, x1, y))
		sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#7d7268" stroke-width="0.7" stroke-opacity="0.85"/>`, x2, extFromY, x2, y))
		sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#3a332e" stroke-width="0.95" stroke-opacity="1.0" marker-start="url(#dimArrowStart)" marker-end="url(#dimArrowEnd)"/>`, x1, y, x2, y))
		midX := 0.5 * (x1 + x2)
		sb.WriteString(fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="%.1f" height="14" rx="2" fill="#fdfcf9"/>`, midX-float64(len(label))*3.3-4, y-15, float64(len(label))*6.6+8))
		sb.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" text-anchor="middle" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" font-weight="600" fill="#2c2622">%s</text>`, midX, y-4.5, label))
	}

	// Helper for vertical dimension line
	drawVDim := func(y1, y2, x, extFromX float64, label string, textRight bool) {
		sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#7d7268" stroke-width="0.7" stroke-opacity="0.85"/>`, extFromX, y1, x, y1))
		sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#7d7268" stroke-width="0.7" stroke-opacity="0.85"/>`, extFromX, y2, x, y2))
		sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#3a332e" stroke-width="0.95" stroke-opacity="1.0" marker-start="url(#dimArrowStart)" marker-end="url(#dimArrowEnd)"/>`, x, y1, x, y2))
		midY := 0.5 * (y1 + y2)
		anchor := "start"
		tx := x + 6
		if !textRight {
			anchor = "end"
			tx = x - 6
		}
		sb.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" text-anchor="%s" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" font-weight="600" fill="#2c2622">%s</text>`, tx, midY+3.5, anchor, label))
	}

	// =========================================================================
	// VIEW 1 (TOP-LEFT): PLAN VIEW (TOP PROJECTION)
	// =========================================================================
	sb.WriteString(`<text x="26" y="34" font-family="system-ui, -apple-system, sans-serif" font-size="12" font-weight="700" letter-spacing="1.2" fill="#8f432b">01 / PLAN VIEW</text>`)

	minX, maxX, minZ, maxZ := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, pt := range g.cLipTop {
		minX = math.Min(minX, pt.X)
		maxX = math.Max(maxX, pt.X)
		minZ = math.Min(minZ, pt.Z)
		maxZ = math.Max(maxZ, pt.Z)
	}
	spanX := math.Max(1.0, maxX-minX)
	spanZ := math.Max(1.0, maxZ-minZ)
	planScale := math.Min(280.0/spanX, 325.0/spanZ)
	planCX := 208.0
	planCY := 285.0
	midXMM := 0.5 * (minX + maxX)
	midZMM := 0.5 * (minZ + maxZ)

	toPlan := func(xMM, zMM float64) (float64, float64) {
		return planCX + (xMM-midXMM)*planScale, planCY + (zMM-midZMM)*planScale
	}
	polyPathPlan := func(pts []vector3) string {
		var p strings.Builder
		for i, pt := range pts {
			sx, sy := toPlan(pt.X, pt.Z)
			if i == 0 {
				p.WriteString(fmt.Sprintf("M%.2f,%.2f", sx, sy))
			} else {
				p.WriteString(fmt.Sprintf(" L%.2f,%.2f", sx, sy))
			}
		}
		p.WriteString(" Z")
		return p.String()
	}

	fcx, fcy := toPlan(g.apparatus.centerX, g.apparatus.centerZ)
	sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#a69c92" stroke-width="0.8" stroke-dasharray="10,4,2,4" stroke-opacity="0.9"/>`, planCX-168, fcy, planCX+168, fcy))
	sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#a69c92" stroke-width="0.8" stroke-dasharray="10,4,2,4" stroke-opacity="0.9"/>`, fcx, planCY-178, fcx, planCY+178))

	// Section A-A cut line along Z = centerZ
	sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#8f432b" stroke-width="1.35" stroke-dasharray="12,4,2,4" stroke-opacity="1.0"/>`, planCX-166, fcy, planCX+166, fcy))
	sb.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" font-family="system-ui, sans-serif" font-size="12" font-weight="700" fill="#8f432b">A</text>`, planCX-182, fcy+4))
	sb.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" font-family="system-ui, sans-serif" font-size="12" font-weight="700" fill="#8f432b">A</text>`, planCX+170, fcy+4))

	// Outer lip contour (bold)
	sb.WriteString(fmt.Sprintf(`<path d="%s" fill="#f7efe8" fill-opacity="0.6" stroke="#2c2622" stroke-width="1.7" stroke-opacity="1.0"/>`, polyPathPlan(g.cLipTop)))
	if g.hasLip && g.isSteppedLip {
		// Stepped constant-thickness inner rim contour (solid) + interior horizontal step shelf (dashed)
		sb.WriteString(fmt.Sprintf(`<path d="%s" fill="none" stroke="#8f432b" stroke-width="0.9" stroke-dasharray="3,2" stroke-opacity="0.8"/>`, polyPathPlan(g.cOuterP1)))
		sb.WriteString(fmt.Sprintf(`<path d="%s" fill="#fdfcf9" stroke="#2c2622" stroke-width="1.25" stroke-opacity="1.0"/>`, polyPathPlan(g.cInnerLipTop)))
		sb.WriteString(fmt.Sprintf(`<path d="%s" fill="none" stroke="#8f432b" stroke-width="0.95" stroke-dasharray="3,2" stroke-opacity="0.85"/>`, polyPathPlan(g.cInnerWallStepBot)))
	} else {
		// Outer wall below lip (shows lip thickness band in plan)
		if g.hasLip {
			sb.WriteString(fmt.Sprintf(`<path d="%s" fill="none" stroke="#8f432b" stroke-width="0.9" stroke-dasharray="3,2" stroke-opacity="0.8"/>`, polyPathPlan(g.cOuterP1)))
		}
		// Inner wall rim contour
		sb.WriteString(fmt.Sprintf(`<path d="%s" fill="#fdfcf9" stroke="#2c2622" stroke-width="1.25" stroke-opacity="1.0"/>`, polyPathPlan(g.cInnerP1)))
	}
	// Outer base contour (hidden/dashed)
	sb.WriteString(fmt.Sprintf(`<path d="%s" fill="none" stroke="#8a7f74" stroke-width="0.95" stroke-dasharray="4,3" stroke-opacity="0.85"/>`, polyPathPlan(g.cOuterP2)))
	// Central drainage hole
	if g.apparatus.activeHole && len(g.apparatus.cHoleTop) > 0 {
		sb.WriteString(fmt.Sprintf(`<path d="%s" fill="none" stroke="#8a7f74" stroke-width="0.75" stroke-opacity="0.85"/>`, polyPathPlan(g.apparatus.cHoleChamfer)))
		sb.WriteString(fmt.Sprintf(`<path d="%s" fill="#e8e2da" stroke="#2c2622" stroke-width="1.15" stroke-opacity="1.0"/>`, polyPathPlan(g.apparatus.cHoleTop)))
	}

	xLeftPx, _ := toPlan(minX, midZMM)
	xRightPx, _ := toPlan(maxX, midZMM)
	_, yTopPx := toPlan(midXMM, minZ)
	_, yBotPx := toPlan(midXMM, maxZ)

	drawHDim(xLeftPx, xRightPx, yTopPx-26, yTopPx, fmt.Sprintf("%.1f mm", g.specs.OuterMaxSpanXMM))
	drawVDim(yTopPx, yBotPx, xRightPx+32, xRightPx, fmt.Sprintf("%.1f mm", g.specs.OuterMaxSpanZMM), true)

	if g.specs.HasDrainageHole && g.specs.DrainageHoleDiamMM > 0 {
		sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#3a332e" stroke-width="0.85" stroke-opacity="1.0"/>`, fcx+6, fcy+6, 310.0, 492.0))
		sb.WriteString(`<line x1="310.0" y1="492.0" x2="432.0" y2="492.0" stroke="#3a332e" stroke-width="0.85" stroke-opacity="1.0"/>`)
		sb.WriteString(fmt.Sprintf(`<text x="314.0" y="487.0" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" font-weight="600" fill="#2c2622">Ø %.1f mm drain</text>`, g.specs.DrainageHoleDiamMM))
	}

	sb.WriteString(fmt.Sprintf(`<text x="28" y="518" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" fill="#4f463f">Ø eq. rim:  %.1f mm</text>`, g.specs.OuterRimEqDiamMM))
	sb.WriteString(fmt.Sprintf(`<text x="28" y="536" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" fill="#4f463f">Ø eq. base: %.1f mm</text>`, g.specs.BaseEqDiamMM))
	sb.WriteString(fmt.Sprintf(`<text x="28" y="554" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" fill="#8f432b" font-weight="600">Δθ step:    %.1f°</text>`, g.specs.StackRotationDeg))

	// =========================================================================
	// VIEW 3 (TOP-RIGHT): FRONT ELEVATION — STACKED ASSEMBLY (N POTS)
	// =========================================================================
	sb.WriteString(fmt.Sprintf(`<text x="466" y="34" font-family="system-ui, -apple-system, sans-serif" font-size="12" font-weight="700" letter-spacing="1.2" fill="#8f432b">03 / FRONT ELEVATION (%d-POT STACK)</text>`, g.specs.StackPotCount))

	elevScale := math.Min(195.0/math.Max(1.0, g.specs.TotalStackWidthMM), 445.0/math.Max(1.0, g.specs.TotalStackHeightMM))
	elevCX := 622.0
	elevBaseY := 526.0
	toElev := func(xMM, yRelMM float64) (float64, float64) {
		return elevCX + xMM*elevScale, elevBaseY - yRelMM*elevScale
	}

	sb.WriteString(fmt.Sprintf(`<line x1="474" y1="%.2f" x2="778" y2="%.2f" stroke="#2c2622" stroke-width="1.3" stroke-opacity="1.0"/>`, elevBaseY, elevBaseY))
	_, stackTopPx := toElev(0, g.specs.TotalStackHeightMM)
	sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#a69c92" stroke-width="0.8" stroke-dasharray="10,4,2,4" stroke-opacity="0.9"/>`, elevCX, stackTopPx-14, elevCX, elevBaseY+10))

	// Precompute straight uncurved outer radii per azimuth for exact curved-wall + lip sampling
	nAz := len(g.cOuterP2)
	rOutStBotAz := make([]float64, nAz)
	rOutStTopAz := make([]float64, nAz)
	cosAz := make([]float64, nAz)
	sinAz := make([]float64, nAz)
	drBotVal := g.deltaRAtY(g.p2H)
	drTopVal := g.deltaRAtY(g.p1H)
	for i := range nAz {
		r2 := math.Hypot(g.cOuterP2[i].X, g.cOuterP2[i].Z)
		r1 := math.Hypot(g.cOuterP1[i].X, g.cOuterP1[i].Z)
		rOutStBotAz[i] = r2 - drBotVal
		rOutStTopAz[i] = r1 - drTopVal
		th := math.Atan2(g.cOuterP2[i].Z, g.cOuterP2[i].X)
		cosAz[i] = math.Cos(th)
		sinAz[i] = math.Sin(th)
	}
	lipWidthMM := g.specs.LipOverhangMM
	yLipBotLocal := g.p1H
	if g.hasLip && len(g.cWallLipBot) > 0 {
		yLipBotLocal = g.cWallLipBot[0].Y
	}
	yLipBotRel := yLipBotLocal - g.p2H

	type elevSlice struct {
		yLocal float64
		inLip  bool
	}
	var slices []elevSlice
	if g.hasLip && yLipBotLocal > g.p2H+1.0 && yLipBotLocal < g.p1H-1.0 {
		for s := 0; s <= 6; s++ {
			t := float64(s) / 6.0
			slices = append(slices, elevSlice{yLocal: g.p2H + t*(yLipBotLocal-g.p2H), inLip: false})
		}
		for s := 0; s <= 8; s++ {
			t := float64(s) / 8.0
			slices = append(slices, elevSlice{yLocal: yLipBotLocal + t*(g.p1H-yLipBotLocal), inLip: true})
		}
	} else {
		for s := 0; s <= 12; s++ {
			t := float64(s) / 12.0
			slices = append(slices, elevSlice{yLocal: g.p2H + t*(g.p1H-g.p2H), inLip: false})
		}
	}

	tierFills := []string{"#efe3d8", "#f4ebe2", "#efe3d8", "#f4ebe2", "#efe3d8"}
	for k, layer := range g.layers {
		cosT := math.Cos(layer.thetaRad)
		sinT := math.Sin(layer.thetaRad)

		leftEnv := make([][2]float64, 0, len(slices))
		rightEnv := make([][2]float64, 0, len(slices))
		var lipLineL, lipLineR, lipLineY float64
		hasLipLine := false

		for _, sl := range slices {
			yRel := layer.dyRelMM + (sl.yLocal - g.p2H)
			u := (sl.yLocal - g.p2H) / g.ringHeight
			dr := g.deltaRAtY(sl.yLocal)
			extraR := 0.0
			if sl.inLip {
				extraR = lipWidthMM
			}
			minXR, maxXR := math.Inf(1), math.Inf(-1)
			for i := range nAz {
				r := (1.0-u)*rOutStBotAz[i] + u*rOutStTopAz[i] + dr + extraR
				x3 := r * cosAz[i]
				z3 := r * sinAz[i]
				rx := x3*cosT - z3*sinT
				if rx < minXR {
					minXR = rx
				}
				if rx > maxXR {
					maxXR = rx
				}
			}
			lx, ly := toElev(minXR, yRel)
			rx, ry := toElev(maxXR, yRel)
			leftEnv = append(leftEnv, [2]float64{lx, ly})
			rightEnv = append(rightEnv, [2]float64{rx, ry})
			if sl.inLip && !hasLipLine {
				lipLineL = lx
				lipLineR = rx
				lipLineY = ly
				hasLipLine = true
			}
		}

		var d strings.Builder
		for i, p := range leftEnv {
			if i == 0 {
				d.WriteString(fmt.Sprintf("M%.2f,%.2f", p[0], p[1]))
			} else {
				d.WriteString(fmt.Sprintf(" L%.2f,%.2f", p[0], p[1]))
			}
		}
		for i := len(rightEnv) - 1; i >= 0; i-- {
			d.WriteString(fmt.Sprintf(" L%.2f,%.2f", rightEnv[i][0], rightEnv[i][1]))
		}
		d.WriteString(" Z")
		fill := tierFills[k%len(tierFills)]
		sb.WriteString(fmt.Sprintf(`<path d="%s" fill="%s" stroke="#2c2622" stroke-width="1.35" stroke-opacity="1.0"/>`, d.String(), fill))

		if hasLipLine {
			sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#8f432b" stroke-width="0.9" stroke-opacity="0.85"/>`, lipLineL, lipLineY, lipLineR, lipLineY))
		}

		_, midTierY := toElev(0, layer.dyRelMM+g.ringHeight*0.58)
		sb.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" text-anchor="middle" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="9.5" fill="#7d7268">POT #%d</text>`, elevCX, midTierY, k+1))
	}

	halfStackW := 0.5 * g.specs.TotalStackWidthMM * elevScale
	drawVDim(stackTopPx, elevBaseY, elevCX-halfStackW-18, elevCX-halfStackW, fmt.Sprintf("H %.0f mm", g.specs.TotalStackHeightMM), false)
	if len(g.layers) >= 2 {
		_, y0 := toElev(0, g.layers[0].dyRelMM+g.ringHeight)
		_, y1 := toElev(0, g.layers[1].dyRelMM+g.ringHeight)
		drawVDim(y1, y0, elevCX+halfStackW+16, elevCX+halfStackW, fmt.Sprintf("ΔH %.1f", g.specs.StackPitchDYMM), true)
	}
	drawHDim(elevCX-halfStackW, elevCX+halfStackW, elevBaseY+26, elevBaseY, fmt.Sprintf("Stack width %.1f mm", g.specs.TotalStackWidthMM))

	// =========================================================================
	// VIEW 2 (BOTTOM FULL-WIDTH): SECTION A-A — SINGLE POT WITH LIP VOLUME
	// =========================================================================
	sb.WriteString(`<text x="26" y="612" font-family="system-ui, -apple-system, sans-serif" font-size="12" font-weight="700" letter-spacing="1.2" fill="#8f432b">02 / SECTION A–A</text>`)

	leftIdx, rightIdx := 0, 0
	bestLeftScore, bestRightScore := math.Inf(1), math.Inf(1)
	for i, pt := range g.cLipTop {
		dz := math.Abs(pt.Z - g.apparatus.centerZ)
		if pt.X < g.apparatus.centerX && dz < bestLeftScore {
			bestLeftScore = dz
			leftIdx = i
		}
		if pt.X > g.apparatus.centerX && dz < bestRightScore {
			bestRightScore = dz
			rightIdx = i
		}
	}

	secScale := math.Min(500.0/spanX, 390.0/math.Max(1.0, g.ringHeight))
	secCX := 378.0
	secBaseY := 1068.0
	toSec := func(xMM, yLocalMM float64) (float64, float64) {
		return secCX + (xMM-midXMM)*secScale, secBaseY - (yLocalMM-g.p2H)*secScale
	}

	buildWallSectionPts := func(idx int, sign float64) (outerPts, innerPts [][2]float64, lipBotOuterX, lipBotWallX, yLipB float64) {
		const nSteps = 18
		rOutBot := math.Hypot(g.cOuterP2[idx].X, g.cOuterP2[idx].Z)
		rOutTop := math.Hypot(g.cOuterP1[idx].X, g.cOuterP1[idx].Z)
		rInBot := math.Hypot(g.cInnerP2[idx].X, g.cInnerP2[idx].Z)
		rInTop := math.Hypot(g.cInnerP1[idx].X, g.cInnerP1[idx].Z)

		rOutStBot := rOutBot - drBotVal
		rOutStTop := rOutTop - drTopVal
		rInStBot := rInBot - drBotVal
		rInStTop := rInTop - drTopVal

		yLipB = g.p1H
		if g.hasLip {
			yLipB = g.cWallLipBot[idx].Y
		}

		// Lower outer wall: from base (p2H) up to lip shoulder (yLipB)
		for s := 0; s <= nSteps; s++ {
			t := float64(s) / float64(nSteps)
			y := g.p2H + t*(yLipB-g.p2H)
			u := (y - g.p2H) / g.ringHeight
			r := (1.0-u)*rOutStBot + u*rOutStTop + g.deltaRAtY(y)
			outerPts = append(outerPts, [2]float64{sign * r, y})
		}
		lipBotWallX = outerPts[len(outerPts)-1][0]

		// Thickened upper lip collar: horizontal step outward by lipWidthMM at yLipB,
		// then follow the curved outer wall + lipWidthMM all the way up to p1H!
		if g.hasLip && lipWidthMM > 1e-3 {
			for s := 0; s <= nSteps; s++ {
				t := float64(s) / float64(nSteps)
				y := yLipB + t*(g.p1H-yLipB)
				u := (y - g.p2H) / g.ringHeight
				r := (1.0-u)*rOutStBot + u*rOutStTop + g.deltaRAtY(y) + lipWidthMM
				if s == 0 {
					lipBotOuterX = sign * r
				}
				outerPts = append(outerPts, [2]float64{sign * r, y})
			}
		} else {
			lipBotOuterX = lipBotWallX
		}

		// Inner wall: from top (p1H) down to plancher (p2H + hRingBottom)
		yPlancher := g.p2H + g.hRingBottom
		if g.hasLip && g.isSteppedLip && lipWidthMM > 1e-3 && len(g.cInnerWallStepBot) > idx {
			yInStep := g.cInnerWallStepBot[idx].Y
			rInStepLo := math.Hypot(g.cInnerWallStepBot[idx].X, g.cInnerWallStepBot[idx].Z)
			rInStepHi := math.Hypot(g.cInnerStepOut[idx].X, g.cInnerStepOut[idx].Z)
			rInTopStepped := math.Hypot(g.cInnerLipTop[idx].X, g.cInnerLipTop[idx].Z)
			stepOffBot := math.Max(0.0, rInStepHi-rInStepLo)
			stepOffTop := math.Max(0.0, rInTopStepped-rInTop)

			// Upper stepped inner collar (uniform wall thickness down to yInStep)
			for s := 0; s <= nSteps; s++ {
				t := float64(s) / float64(nSteps)
				y := g.p1H - t*(g.p1H-yInStep)
				u := (y - g.p2H) / g.ringHeight
				off := (1.0-t)*stepOffTop + t*stepOffBot
				r := (1.0-u)*rInStBot + u*rInStTop + g.deltaRAtY(y) + off
				if g.hasFillLine && y > yInStep+g.grooveHalfH && math.Abs(y-g.yFillLocal) < g.grooveHalfH*1.6 {
					r += g.grooveDepth * 0.95
				}
				innerPts = append(innerPts, [2]float64{sign * r, y})
			}
			// Horizontal inner step shelf inward to lower inner wall at yInStep, then down to yPlancher
			for s := 0; s <= nSteps; s++ {
				t := float64(s) / float64(nSteps)
				y := yInStep - t*(yInStep-yPlancher)
				u := (y - g.p2H) / g.ringHeight
				r := (1.0-u)*rInStBot + u*rInStTop + g.deltaRAtY(y)
				if g.hasFillLine && y < yInStep-g.grooveHalfH && math.Abs(y-g.yFillLocal) < g.grooveHalfH*1.6 {
					r += g.grooveDepth * 0.95
				}
				innerPts = append(innerPts, [2]float64{sign * r, y})
			}
		} else {
			for s := 0; s <= nSteps*2; s++ {
				t := float64(s) / float64(nSteps*2)
				y := g.p1H - t*(g.p1H-yPlancher)
				u := (y - g.p2H) / g.ringHeight
				r := (1.0-u)*rInStBot + u*rInStTop + g.deltaRAtY(y)
				if g.hasFillLine && math.Abs(y-g.yFillLocal) < g.grooveHalfH*1.6 {
					r += g.grooveDepth * 0.95
				}
				innerPts = append(innerPts, [2]float64{sign * r, y})
			}
		}
		return outerPts, innerPts, lipBotOuterX, lipBotWallX, yLipB
	}

	leftOuter, leftInner, leftLipOutX, _, yLipB := buildWallSectionPts(leftIdx, -1.0)
	rightOuter, rightInner, rightLipOutX, _, _ := buildWallSectionPts(rightIdx, 1.0)

	lxTop, lyTop := toSec(leftOuter[len(leftOuter)-1][0], g.p1H)
	rxTop, _ := toSec(rightOuter[len(rightOuter)-1][0], g.p1H)
	lxBot, lyBot := toSec(leftOuter[0][0], g.p2H)
	rxBot, _ := toSec(rightOuter[0][0], g.p2H)
	sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#9e9388" stroke-width="0.95" stroke-opacity="0.85"/>`, lxTop, lyTop, rxTop, lyTop))
	sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#9e9388" stroke-width="0.95" stroke-opacity="0.85"/>`, lxBot, lyBot, rxBot, lyBot))

	// Horizontal lip-shoulder / stepped-lip line across the background elevation
	if g.hasLip && yLipB > g.p2H+1.0 && yLipB < g.p1H-1.0 {
		lLipPx, lipYPx := toSec(leftLipOutX, yLipB)
		rLipPx, _ := toSec(rightLipOutX, yLipB)
		sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#8f432b" stroke-width="0.95" stroke-dasharray="6,3" stroke-opacity="0.75"/>`, lLipPx, lipYPx, rLipPx, lipYPx))
		shoulderLabel := fmt.Sprintf("outer lip shoulder (+%.1f mm)", g.specs.LipOverhangMM)
		if g.isSteppedLip {
			shoulderLabel = fmt.Sprintf("uniform-thickness lip step (+%.1f mm)", g.specs.LipOverhangMM)
		}
		sb.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui, sans-serif" font-size="10" font-weight="600" fill="#8f432b">%s</text>`, secCX, lipYPx-5, shoulderLabel))
	}

	// Fill-level groove horizontal dashed reference line across interior
	if g.hasFillLine {
		_, fy := toSec(0, g.yFillLocal)
		sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#7d7268" stroke-width="0.9" stroke-dasharray="4,3" stroke-opacity="0.85"/>`, lxBot+24, fy, rxBot-24, fy))
		sb.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui, sans-serif" font-size="9.5" fill="#6d6259">soil fill-level groove</text>`, secCX, fy-5))
	}

	holeHalfR := 0.5 * g.specs.DrainageHoleDiamMM
	yPlancher := g.p2H + g.hRingBottom
	yRecess := g.p2H + g.specs.FootRimHeightMM
	footWidth := g.specs.FootRimWidthMM
	if footWidth <= 0 {
		footWidth = 6.0
	}

	drawHalfSection := func(outerPts, innerPts [][2]float64, sign float64) {
		var pts [][2]float64
		pts = append(pts, outerPts...)
		pts = append(pts, innerPts...)
		if g.specs.HasRingBottom {
			if g.specs.HasDrainageHole && holeHalfR > 1.0 {
				pts = append(pts, [2]float64{sign * holeHalfR, yPlancher - 1.5})
				pts = append(pts, [2]float64{sign * holeHalfR, yRecess})
			} else {
				pts = append(pts, [2]float64{0, yPlancher})
				pts = append(pts, [2]float64{0, yRecess})
			}
			if g.specs.HasFootRim {
				rOuterBot := math.Abs(outerPts[0][0])
				rFootIn := math.Max(holeHalfR+2.0, rOuterBot-footWidth)
				pts = append(pts, [2]float64{sign * rFootIn, yRecess})
				pts = append(pts, [2]float64{sign * rFootIn, g.p2H})
			}
		}
		var d strings.Builder
		for i, p := range pts {
			sx, sy := toSec(p[0], p[1])
			if i == 0 {
				d.WriteString(fmt.Sprintf("M%.2f,%.2f", sx, sy))
			} else {
				d.WriteString(fmt.Sprintf(" L%.2f,%.2f", sx, sy))
			}
		}
		d.WriteString(" Z")
		sb.WriteString(fmt.Sprintf(`<path d="%s" fill="url(#terracottaHatch)" stroke="#2c2622" stroke-width="1.5" stroke-opacity="1.0"/>`, d.String()))
	}
	drawHalfSection(leftOuter, leftInner, -1.0)
	drawHalfSection(rightOuter, rightInner, 1.0)

	// Centerline of section
	sb.WriteString(fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#a69c92" stroke-width="0.8" stroke-dasharray="10,4,2,4" stroke-opacity="0.9"/>`, secCX, lyTop-18, secCX, lyBot+16))

	// Section dimensions
	drawHDim(lxTop, rxTop, lyTop-24, lyTop, fmt.Sprintf("Outer rim %.1f mm", g.specs.OuterMaxSpanXMM))
	drawVDim(lyTop, lyBot, lxTop-24, lxTop, fmt.Sprintf("H %.1f mm", g.specs.SinglePotHeightMM), false)
	if g.hasLip && yLipB > g.p2H+1.0 && yLipB < g.p1H-1.0 {
		_, lipYPx := toSec(0, yLipB)
		drawVDim(lyTop, lipYPx, rxTop+24, rxTop, fmt.Sprintf("Lip %.1f mm", g.specs.LipCollarHeightMM), true)
		drawVDim(lipYPx, lyBot, rxTop+24, rxBot, fmt.Sprintf("%.1f mm", yLipB-g.p2H), true)
	} else if g.hasFillLine {
		_, fy := toSec(0, g.yFillLocal)
		drawVDim(fy, lyBot, rxTop+24, rxBot, fmt.Sprintf("%.1f mm", g.specs.FillLineHeightMM), true)
	}
	drawHDim(lxBot, rxBot, lyBot+30, lyBot, fmt.Sprintf("Base Ø %.1f mm", g.specs.BaseEqDiamMM))

	// Clean compact engineering key along the bottom margin (zero overlap with section dimensions)
	sb.WriteString(`<line x1="24" y1="1104" x2="796" y2="1104" stroke="#e3dcd2" stroke-width="0.9" stroke-opacity="1.0"/>`)
	sb.WriteString(fmt.Sprintf(`<text x="32" y="1123" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" fill="#4f463f">Wall thick: %.1f mm</text>`, g.specs.WallThickMM))
	if g.hasLip {
		if g.isSteppedLip {
			sb.WriteString(fmt.Sprintf(`<text x="290" y="1123" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" fill="#4f463f">Lip step: +%.1f mm (wall %.1f mm)</text>`, g.specs.LipOverhangMM, g.specs.LipThickMM))
		} else {
			sb.WriteString(fmt.Sprintf(`<text x="290" y="1123" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" fill="#4f463f">Lip thick: %.1f mm (+%.1f mm)</text>`, g.specs.LipThickMM, g.specs.LipOverhangMM))
		}
		sb.WriteString(fmt.Sprintf(`<text x="580" y="1123" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" fill="#4f463f">Lip collar: %.1f mm</text>`, g.specs.LipCollarHeightMM))
	}
	if g.specs.HasRingBottom {
		sb.WriteString(fmt.Sprintf(`<text x="32" y="1141" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" fill="#4f463f">Floor slab: %.1f mm</text>`, g.specs.BottomSlabMM))
	}
	if g.specs.HasFootRim {
		sb.WriteString(fmt.Sprintf(`<text x="290" y="1141" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" fill="#4f463f">Foot rim H: %.1f mm</text>`, g.specs.FootRimHeightMM))
	}
	sb.WriteString(fmt.Sprintf(`<text x="580" y="1141" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="10.5" font-weight="600" fill="#8f432b">Dry weight: %.2f kg</text>`, g.specs.WeightKg))

	// Suppress unused variable warning for yLipBotRel if needed
	_ = yLipBotRel

	sb.WriteString(`</svg>`)
	return sb.String(), g.specs, true
}
