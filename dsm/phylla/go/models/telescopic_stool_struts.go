package models

import (
	"fmt"
	"math"
	"sync"
)

const (
	strutContactRatioSamples = 200
	strutProfileXSamples     = 1440
)

// TelescopicStoolStrutKinematics holds the resolved 2D and 3D kinematics of the snap-fit split links
// (and the radial through-holes they pass through) solidarising consecutive rings of a TelescopicStool.
//
// J0 is the hole on the lower ring, J1 the hole on the upper ring. Both hole centers lie on the ring
// centerline (vertically) at mid-wall radius JointR (radially). The link keeps the J0-J1 distance
// StrutLength3D constant, exactly like the former rigid strut, so the telescoping kinematics are unchanged.
type TelescopicStoolStrutKinematics struct {
	Valid bool

	CircLen       float64
	GlobalR       float64
	OuterR        float64
	JointR        float64 // hole center radius (mid-wall)
	JointStandoff float64 // JointR - OuterR (negative: the pivot is inside the wall)

	LinkWireRadius       float64 // half of LinkCrossSectionDiameter (or half of CordDiameter in Dyneema mode)
	LinkHoleClearance    float64
	LinkSnapTolerance    float64
	IsDyneemaCord        bool    // true = 2 mm braided Dyneema cord through-holes + wave-peak locking dimples
	CordPeakDimpleDepth  float64 // depth (mm) of compressive locking dimple at deployed wave peaks
	DeployedContactPeakX float64 // local x in [0, CircLen) of top contact peak at RotationRatio=1.0
	HoleThroatRadius     float64 // (LinkCrossSectionDiameter + LinkHoleClearance)/2 or (CordDiameter + CordHoleClearance)/2
	HoleFlareRad        float64 // hourglass half-angle so the link can yaw with the ring rotation
	HoleChamfer         float64 // 45° edge relief on both openings
	HoleOuterEdgeRadius float64 // hole radius on the outer wall surface (incl. chamfer)
	HoleInnerEdgeRadius float64 // hole radius on the inner wall surface (incl. chamfer)
	LinkOuterOffset     float64 // link outer straight side offset from the hole centers (along outward bisector)
	LinkInnerOffset     float64 // link inner straight side offset from the hole centers (toward the axis)

	WallThickness float64
	VertThickness float64
	RadialReps    int

	BottomU      float64
	TopU         float64
	BottomLocalX float64
	BottomLocalY float64
	TopLocalX    float64
	TopLocalY    float64
	UDiff        float64
	Wrap         int

	StrutLength3D float64
	GapAtRot0     float64
	GapAtRot1     float64
	MaxLift       float64
	MaxTorsionDeg float64
}

type strutCacheKey struct {
	n, m                int
	insideAngle         float64
	sideLength          float64
	circLen             float64
	growthX, growthY    float64
	relVertThick        float64
	relRadThick         float64
	relRotSep           float64
	radialReps          int
	isAuto              bool
	bottomU             float64
	topU                float64
	linkDiam            float64
	holeClearance       float64
	snapTolerance       float64
	holeChamfer         float64
	isDyneemaCord       bool
	cordDiam            float64
	cordHoleClearance   float64
	cordHoleChamfer     float64
	cordPeakDimple      float64
	firstBottomArcStart float64
	firstTopArcStart    float64
}

var (
	strutCacheMu  sync.Mutex
	strutCacheMap = make(map[strutCacheKey]*TelescopicStoolStrutKinematics)
)

// EvalRingBottomTopCenterY evaluates the bottom edge, top edge, and vertical centerline Y
// of the unshifted base ring at periodic horizontal coordinate x.
func EvalRingBottomTopCenterY(plant *PlantAbstract, x float64) (yBot, yTop, yMid float64, ok bool) {
	if plant == nil || plant.RhombusStuff == nil || plant.RhombusStuff.PlantCircumferenceShape == nil {
		return 0, 0, 0, false
	}
	circLen := plant.RhombusStuff.PlantCircumferenceShape.Length
	if circLen <= 0 {
		return 0, 0, 0, false
	}

	xMod := math.Mod(x, circLen)
	if xMod < 0 {
		xMod += circLen
	}

	yBot = -1e9
	for _, xTest := range []float64{xMod, xMod + circLen, xMod - circLen} {
		y := evaluateCurveY(plant, false, xTest)
		if y > yBot {
			yBot = y
		}
	}

	yTop = -1e9
	for _, xTest := range []float64{xMod, xMod + circLen, xMod - circLen} {
		y := evaluateCurveY(plant, true, xTest)
		if y > yTop {
			yTop = y
		}
	}

	if yBot <= -1e8 || yTop <= -1e8 {
		return 0, 0, 0, false
	}
	return yBot, yTop, 0.5 * (yBot + yTop), true
}

type ringContactProfile struct {
	circLen   float64
	globalR   float64
	outerR    float64
	wireRad   float64
	radReps   int
	perpDX    float64
	growthX   float64
	rotSep    float64
	vThick    float64
	rThick    float64
	holeClear float64
	snapTol              float64
	chamfer              float64
	isDyneemaCord        bool
	cordPeakDimple       float64
	deployedContactPeakX float64
	yBotTable            []float64
	yTopTable []float64
	dxContact []float64
	dyContact []float64
}

func buildRingContactProfile(plant *PlantAbstract) (*ringContactProfile, bool) {
	if plant == nil || plant.TubeVaseAbstract == nil ||
		plant.RhombusStuff == nil || plant.RhombusStuff.PlantCircumferenceShape == nil ||
		plant.GrowthVectorShape == nil || plant.PerpendicularVectorGrid == nil ||
		len(plant.PerpendicularVectorGrid.PerpendicularVectors) < 2 ||
		plant.GrowthCurve2D == nil || plant.GrowthCurve2D.StartHalfwayArcShapeGrid == nil ||
		len(plant.GrowthCurve2D.StartHalfwayArcShapeGrid.StartHalfwayArcShapes) == 0 ||
		plant.TubeVaseAbstract.TopGrowthCurve2D == nil ||
		plant.TubeVaseAbstract.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid == nil ||
		len(plant.TubeVaseAbstract.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes) == 0 {
		return nil, false
	}

	circLen := plant.RhombusStuff.PlantCircumferenceShape.Length
	if circLen <= 0 {
		return nil, false
	}

	vase := plant.TubeVaseAbstract
	radReps := vase.RadialRepetitions
	if radReps < 1 {
		radReps = 1
	}
	globalR := circLen * float64(radReps) / (2.0 * math.Pi)
	if globalR <= 0 {
		return nil, false
	}

	sideLen := plant.RhombusSideLength
	rThick := vase.RelativeRadialThickness * sideLen
	if rThick <= 0 {
		rThick = 5.0
	}
	outerR := globalR + rThick

	linkDiam := vase.LinkCrossSectionDiameter
	if linkDiam < 0.5 {
		linkDiam = DefaultTelescopicStoolLinkCrossSectionDiameter
	}
	wireRad := 0.5 * linkDiam

	vThick := vase.RelativeVerticalThickness * sideLen
	rotSep := vase.RelativeRotatedTorusSeparation * sideLen
	holeClear := vase.LinkHoleClearance
	if holeClear <= 0 {
		holeClear = DefaultTelescopicStoolLinkHoleClearance
	}
	snapTol := vase.LinkSnapTolerance
	if snapTol < 0 {
		snapTol = 0
	}
	chamfer := vase.LinkHoleChamfer
	if chamfer <= 0 {
		chamfer = DefaultTelescopicStoolLinkHoleChamfer
	}
	cordPeakDimple := 0.0
	if vase.IsDyneemaCord {
		cordD := vase.CordDiameter
		if cordD <= 0 {
			cordD = DefaultTelescopicStoolCordDiameter
		}
		wireRad = 0.5 * cordD
		holeClear = vase.CordHoleClearance
		if holeClear <= 0 {
			holeClear = DefaultTelescopicStoolCordHoleClearance
		}
		chamfer = vase.CordHoleChamfer
		if chamfer <= 0 {
			chamfer = DefaultTelescopicStoolCordHoleChamfer
		}
		cordPeakDimple = math.Max(0.0, vase.CordPeakDimpleDepth)
		chamfer = math.Min(chamfer, 0.35*rThick)
	} else {
		chamfer = math.Min(chamfer, 0.2*rThick)
	}

	vFirst := plant.PerpendicularVectorGrid.PerpendicularVectors[0]
	vx := vFirst.EndX - vFirst.StartX
	vy := vFirst.EndY - vFirst.StartY
	if vLen := math.Hypot(vx, vy); vLen > 0 {
		vx /= vLen
	} else {
		vx = 0
	}
	perpDX := vThick * vx

	yBotTable := make([]float64, strutProfileXSamples)
	yTopTable := make([]float64, strutProfileXSamples)
	for i := range strutProfileXSamples {
		x := float64(i) * circLen / float64(strutProfileXSamples)
		yb, yt, _, ok := EvalRingBottomTopCenterY(plant, x)
		if !ok {
			return nil, false
		}
		yBotTable[i] = yb
		yTopTable[i] = yt
	}

	evalBotFast := func(x float64) float64 {
		u := math.Mod(x, circLen)
		if u < 0 {
			u += circLen
		}
		f := u * float64(strutProfileXSamples) / circLen
		i0 := int(math.Floor(f))
		if i0 < 0 {
			i0 = 0
		}
		if i0 >= strutProfileXSamples {
			i0 = 0
		}
		i1 := (i0 + 1) % strutProfileXSamples
		t := f - math.Floor(f)
		return yBotTable[i0] + t*(yBotTable[i1]-yBotTable[i0])
	}

	dxContact := make([]float64, strutContactRatioSamples+1)
	dyContact := make([]float64, strutContactRatioSamples+1)
	deployedContactPeakX := 0.0
	for m := 0; m <= strutContactRatioSamples; m++ {
		r := float64(m) / float64(strutContactRatioSamples)
		if m == 0 || m == strutContactRatioSamples {
			dxExact, dyExact, cdxExact := ComputeContactGrowthCurveDYForRatio(plant, r)
			dxContact[m] = dxExact
			dyContact[m] = dyExact
			if m == strutContactRatioSamples {
				bestDiff := -1e9
				for i := range strutProfileXSamples {
					x := float64(i) * circLen / float64(strutProfileXSamples)
					diff := yTopTable[i] - evalBotFast(x-cdxExact)
					if diff > bestDiff {
						bestDiff = diff
						deployedContactPeakX = x
					}
				}
			}
			continue
		}
		dx := r*plant.GrowthVectorShape.X + perpDX
		cdx := math.Mod(dx, circLen)
		if cdx < 0 {
			cdx += circLen
		}
		bestDY := -1e9
		for i := range strutProfileXSamples {
			x := float64(i) * circLen / float64(strutProfileXSamples)
			diff := yTopTable[i] - evalBotFast(x-cdx)
			if diff > bestDY {
				bestDY = diff
			}
		}
		if bestDY <= -1e8 {
			bestDY = vThick
		}
		dxContact[m] = dx
		dyContact[m] = bestDY + rotSep
	}

	return &ringContactProfile{
		circLen:   circLen,
		globalR:   globalR,
		outerR:    outerR,
		wireRad:   wireRad,
		radReps:   radReps,
		perpDX:    perpDX,
		growthX:   plant.GrowthVectorShape.X,
		rotSep:    rotSep,
		vThick:    vThick,
		rThick:    rThick,
		holeClear: holeClear,
		snapTol:              snapTol,
		chamfer:              chamfer,
		isDyneemaCord:        vase.IsDyneemaCord,
		cordPeakDimple:       cordPeakDimple,
		deployedContactPeakX: deployedContactPeakX,
		yBotTable:            yBotTable,
		yTopTable: yTopTable,
		dxContact: dxContact,
		dyContact: dyContact,
	}, true
}

func (p *ringContactProfile) evalCenterlineFast(u float64) float64 {
	uMod := math.Mod(u, 1.0)
	if uMod < 0 {
		uMod += 1.0
	}
	f := uMod * float64(strutProfileXSamples)
	i0 := int(math.Floor(f)) % strutProfileXSamples
	i1 := (i0 + 1) % strutProfileXSamples
	t := f - math.Floor(f)
	yb := p.yBotTable[i0] + t*(p.yBotTable[i1]-p.yBotTable[i0])
	yt := p.yTopTable[i0] + t*(p.yTopTable[i1]-p.yTopTable[i0])
	return 0.5 * (yb + yt)
}

type linkHoleGeometry struct {
	rC, throatR, flareRad, chamfer float64
	outerEdgeR, innerEdgeR         float64
	wOut, wIn                      float64
}

// computeLinkHoleGeometry sizes the hourglass radial through-holes and the split link loop for a
// maximum ring-to-ring angular span maxDth between J0 and J1 over the whole rotation range.
func (p *ringContactProfile) computeLinkHoleGeometry(maxDth float64) linkHoleGeometry {
	var g linkHoleGeometry
	rIn, rOut := p.globalR, p.outerR
	g.rC = 0.5 * (rIn + rOut)
	g.throatR = p.wireRad + 0.5*p.holeClear
	g.chamfer = p.chamfer

	// In Dyneema cord mode, the flexible braided rope bends smoothly around a generous quarter-circle
	// fillet at both openings, so the bore stays a clean straight cylinder perpendicular to the wall.
	// In rigid split-link mode, the bore flares into an hourglass to let the rigid end segment yaw.
	halfDth := 0.5 * math.Min(math.Abs(maxDth), 0.78*math.Pi)
	if p.isDyneemaCord {
		g.flareRad = 0.0
		g.outerEdgeR = g.throatR + g.chamfer
		g.innerEdgeR = g.throatR + g.chamfer
	} else {
		g.flareRad = math.Max(2.0*math.Pi/180.0, math.Min(40.0*math.Pi/180.0, halfDth+3.0*math.Pi/180.0))
		tanF := math.Tan(g.flareRad)
		g.outerEdgeR = g.throatR + math.Max(0, rOut-g.chamfer-g.rC)*tanF + g.chamfer
		g.innerEdgeR = g.throatR + math.Max(0, g.rC-g.chamfer-rIn)*tanF + g.chamfer
	}

	// Straight sides must clear the outer / inner ring wall surfaces along the whole chord.
	gap := math.Max(1.0, p.holeClear)
	if p.isDyneemaCord {
		gap = 0.8
	}
	cosH, sinH := math.Cos(halfDth), math.Sin(halfDth)
	g.wOut = math.Max(rOut+p.wireRad+gap-g.rC*cosH, (rOut-g.rC)+p.wireRad+gap)
	minWIn := (g.rC - rIn) + p.wireRad + gap
	r2 := rIn - p.wireRad - gap
	g.wIn = minWIn
	if r2 > g.rC*sinH {
		g.wIn = math.Max(minWIn, g.rC*cosH-math.Sqrt(r2*r2-(g.rC*sinH)*(g.rC*sinH)))
	}
	return g
}

func (p *ringContactProfile) buildKinematicsForJoints(plant *PlantAbstract, u0, u1 float64, exactEndpoints bool) *TelescopicStoolStrutKinematics {
	u0 = math.Mod(u0, 1.0)
	if u0 < 0 {
		u0 += 1.0
	}
	u1 = math.Mod(u1, 1.0)
	if u1 < 0 {
		u1 += 1.0
	}

	x0 := u0 * p.circLen
	x1 := u1 * p.circLen
	var y0, y1 float64
	if exactEndpoints {
		var ok0, ok1 bool
		_, _, y0, ok0 = EvalRingBottomTopCenterY(plant, x0)
		_, _, y1, ok1 = EvalRingBottomTopCenterY(plant, x1)
		if !ok0 || !ok1 {
			y0 = p.evalCenterlineFast(u0)
			y1 = p.evalCenterlineFast(u1)
		}
	} else {
		y0 = p.evalCenterlineFast(u0)
		y1 = p.evalCenterlineFast(u1)
	}

	dx0 := p.dxContact[0]
	dx1 := p.dxContact[strutContactRatioSamples]
	wrapFloat := -math.Round(((x1 - x0) + 0.5*(dx0+dx1)) / p.circLen)
	wrapInt := int(wrapFloat)
	uDiff := (x1 - x0) + wrapFloat*p.circLen

	dth0 := (uDiff + dx0) / p.globalR
	dth1 := (uDiff + dx1) / p.globalR
	maxDth := math.Max(math.Abs(dth0), math.Abs(dth1))

	hg := p.computeLinkHoleGeometry(maxDth)
	jointR := hg.rC

	v := y1 - y0
	L := 0.0
	for m := 0; m <= strutContactRatioSamples; m++ {
		dth := (uDiff + p.dxContact[m]) / p.globalR
		cr := 2.0 * jointR * math.Sin(0.5*dth)
		vr := v + p.dyContact[m]
		req := math.Abs(cr)
		if vr > 0 {
			req = math.Hypot(cr, vr)
		}
		if req > L {
			L = req
		}
	}

	var gap0, gap1, maxLift float64
	for m := 0; m <= strutContactRatioSamples; m++ {
		dth := (uDiff + p.dxContact[m]) / p.globalR
		cr := 2.0 * jointR * math.Sin(0.5*dth)
		dyStrut := math.Sqrt(math.Max(0.0, L*L-cr*cr)) - v
		lift := dyStrut - p.dyContact[m]
		if m == 0 {
			gap0 = math.Max(0.0, lift)
		}
		if m == strutContactRatioSamples {
			gap1 = math.Max(0.0, lift)
		}
		if lift > maxLift {
			maxLift = lift
		}
	}

	return &TelescopicStoolStrutKinematics{
		Valid:               true,
		CircLen:             p.circLen,
		GlobalR:             p.globalR,
		OuterR:              p.outerR,
		JointR:              jointR,
		JointStandoff:       jointR - p.outerR,
		LinkWireRadius:       p.wireRad,
		LinkHoleClearance:    p.holeClear,
		LinkSnapTolerance:    p.snapTol,
		IsDyneemaCord:        p.isDyneemaCord,
		CordPeakDimpleDepth:  p.cordPeakDimple,
		DeployedContactPeakX: p.deployedContactPeakX,
		HoleThroatRadius:     hg.throatR,
		HoleFlareRad:        hg.flareRad,
		HoleChamfer:         hg.chamfer,
		HoleOuterEdgeRadius: hg.outerEdgeR,
		HoleInnerEdgeRadius: hg.innerEdgeR,
		LinkOuterOffset:     hg.wOut,
		LinkInnerOffset:     hg.wIn,
		WallThickness:       p.rThick,
		VertThickness:       p.vThick,
		RadialReps:          p.radReps,
		BottomU:             u0,
		TopU:                u1,
		BottomLocalX:        x0,
		BottomLocalY:        y0,
		TopLocalX:           x1,
		TopLocalY:           y1,
		UDiff:               uDiff,
		Wrap:                wrapInt,
		StrutLength3D:       L,
		GapAtRot0:           gap0,
		GapAtRot1:           gap1,
		MaxLift:             maxLift,
		MaxTorsionDeg:       maxDth * 180.0 / math.Pi,
	}
}

func solveOptimalStrutJoints(plant *PlantAbstract, p *ringContactProfile) (bestU0, bestU1 float64) {
	dx0, dy0 := p.dxContact[0], p.dyContact[0]
	dx1, dy1 := p.dxContact[strutContactRatioSamples], p.dyContact[strutContactRatioSamples]

	evalEndpointDiff := func(u0, u1 float64) (diff float64, ok bool) {
		x0 := u0 * p.circLen
		x1 := u1 * p.circLen
		y0 := p.evalCenterlineFast(u0)
		y1 := p.evalCenterlineFast(u1)
		v := y1 - y0
		if v+dy0 < 0 || v+dy1 < 0 {
			return 0, false
		}
		w := -math.Round(((x1 - x0) + 0.5*(dx0+dx1)) / p.circLen)
		uDiff := (x1 - x0) + w*p.circLen
		dth0 := (uDiff + dx0) / p.globalR
		dth1 := (uDiff + dx1) / p.globalR
		maxDth := math.Max(math.Abs(dth0), math.Abs(dth1))
		if maxDth >= 0.85*math.Pi {
			return 0, false
		}
		hg := p.computeLinkHoleGeometry(maxDth)
		rJ := hg.rC
		// Keep J0 and J1 holes well separated on middle rings so the hole windows never collide.
		du := math.Abs(u1 - u0)
		if du > 0.5 {
			du = 1.0 - du
		}
		if du*p.circLen < 4.2*math.Max(hg.outerEdgeR, hg.innerEdgeR)+2.0 {
			return 0, false
		}
		c0 := 2.0 * rJ * math.Sin(0.5*dth0)
		c1 := 2.0 * rJ * math.Sin(0.5*dth1)
		d0Sq := c0*c0 + (v+dy0)*(v+dy0)
		d1Sq := c1*c1 + (v+dy1)*(v+dy1)
		return d1Sq - d0Sq, true
	}

	costOf := func(k *TelescopicStoolStrutKinematics) float64 {
		wrapPenalty := 0.0
		if k.Wrap != 0 {
			wrapPenalty = 0.05
		}
		return 1000.0*(k.GapAtRot0+k.GapAtRot1) + 1.0*k.MaxLift + 0.01*k.StrutLength3D + wrapPenalty
	}

	bestCost := math.MaxFloat64
	found := false

	const searchGrid = 180
	for i := range searchGrid {
		u0 := float64(i) / float64(searchGrid)
		var prevF float64
		var prevOK bool
		for j := 0; j <= searchGrid; j++ {
			u1 := float64(j) / float64(searchGrid)
			if j == searchGrid {
				u1 = 1.0 - 1e-9
			}
			f, ok := evalEndpointDiff(u0, u1)
			if j > 0 && prevOK && ok && ((prevF <= 0 && f >= 0) || (prevF >= 0 && f <= 0)) && math.Abs(f-prevF) < 1e7 {
				lo := float64(j-1) / float64(searchGrid)
				hi := u1
				fLo := prevF
				for range 26 {
					mid := 0.5 * (lo + hi)
					fm, okM := evalEndpointDiff(u0, mid)
					if !okM {
						break
					}
					if (fLo <= 0 && fm >= 0) || (fLo >= 0 && fm <= 0) {
						hi = mid
					} else {
						lo = mid
						fLo = fm
					}
				}
				u1Root := 0.5 * (lo + hi)
				kin := p.buildKinematicsForJoints(plant, u0, u1Root, false)
				c := costOf(kin)
				if c < bestCost {
					bestCost = c
					bestU0 = u0
					bestU1 = u1Root
					found = true
				}
			}
			prevF = f
			prevOK = ok
		}
	}

	if !found {
		const fallbackGrid = 72
		for i := range fallbackGrid {
			u0 := float64(i) / float64(fallbackGrid)
			for j := range fallbackGrid {
				u1 := float64(j) / float64(fallbackGrid)
				kin := p.buildKinematicsForJoints(plant, u0, u1, false)
				c := costOf(kin)
				if c < bestCost {
					bestCost = c
					bestU0 = u0
					bestU1 = u1
				}
			}
		}
	}

	return bestU0, bestU1
}

// ComputeTelescopicStoolStrutKinematics computes (and caches by geometry key) the strut and joint
// kinematics for a TelescopicStool plant.
func ComputeTelescopicStoolStrutKinematics(plant *PlantAbstract) *TelescopicStoolStrutKinematics {
	if plant == nil || plant.PlantType != TelescopicStool || plant.TubeVaseAbstract == nil ||
		plant.RhombusStuff == nil || plant.RhombusStuff.PlantCircumferenceShape == nil ||
		plant.GrowthVectorShape == nil ||
		plant.GrowthCurve2D == nil || plant.GrowthCurve2D.StartHalfwayArcShapeGrid == nil ||
		len(plant.GrowthCurve2D.StartHalfwayArcShapeGrid.StartHalfwayArcShapes) == 0 ||
		plant.TubeVaseAbstract.TopGrowthCurve2D == nil ||
		plant.TubeVaseAbstract.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid == nil ||
		len(plant.TubeVaseAbstract.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes) == 0 {
		return nil
	}

	vase := plant.TubeVaseAbstract
	firstBot := plant.GrowthCurve2D.StartHalfwayArcShapeGrid.StartHalfwayArcShapes[0].StartY
	firstTop := vase.TopGrowthCurve2D.TopStartHalfwayArcShapeGrid.TopStartHalfwayArcShapes[0].StartY

	key := strutCacheKey{
		n:                   plant.N,
		m:                   plant.M,
		insideAngle:         plant.RhombusInsideAngle,
		sideLength:          plant.RhombusSideLength,
		circLen:             plant.RhombusStuff.PlantCircumferenceShape.Length,
		growthX:             plant.GrowthVectorShape.X,
		growthY:             plant.GrowthVectorShape.Y,
		relVertThick:        vase.RelativeVerticalThickness,
		relRadThick:         vase.RelativeRadialThickness,
		relRotSep:           vase.RelativeRotatedTorusSeparation,
		radialReps:          vase.RadialRepetitions,
		isAuto:              vase.IsAutomaticStruts,
		bottomU:             vase.StrutBottomJointPos,
		topU:                vase.StrutTopJointPos,
		linkDiam:            vase.LinkCrossSectionDiameter,
		holeClearance:       vase.LinkHoleClearance,
		snapTolerance:       vase.LinkSnapTolerance,
		holeChamfer:         vase.LinkHoleChamfer,
		isDyneemaCord:       vase.IsDyneemaCord,
		cordDiam:            vase.CordDiameter,
		cordHoleClearance:   vase.CordHoleClearance,
		cordHoleChamfer:     vase.CordHoleChamfer,
		cordPeakDimple:      vase.CordPeakDimpleDepth,
		firstBottomArcStart: firstBot,
		firstTopArcStart:    firstTop,
	}
	if key.isAuto {
		// In automatic mode, optimal positions depend purely on ring geometry, not previous cached slider floats.
		key.bottomU = -1.0
		key.topU = -1.0
	}

	strutCacheMu.Lock()
	if cached, ok := strutCacheMap[key]; ok {
		strutCacheMu.Unlock()
		return cached
	}
	strutCacheMu.Unlock()

	profile, ok := buildRingContactProfile(plant)
	if !ok {
		return nil
	}

	u0 := vase.StrutBottomJointPos
	u1 := vase.StrutTopJointPos
	if vase.IsAutomaticStruts {
		u0, u1 = solveOptimalStrutJoints(plant, profile)
	}

	kin := profile.buildKinematicsForJoints(plant, u0, u1, true)

	strutCacheMu.Lock()
	if len(strutCacheMap) > 128 {
		strutCacheMap = make(map[strutCacheKey]*TelescopicStoolStrutKinematics)
	}
	strutCacheMap[key] = kin
	strutCacheMu.Unlock()

	return kin
}

// EvalStepForRatio evaluates the horizontal shift dx, strut-constrained vertical shift dy,
// and modulo-wrapped currentDX for a single ring-to-ring rotation ratio in [0, 1].
func (k *TelescopicStoolStrutKinematics) EvalStepForRatio(plant *PlantAbstract, rotationRatio float64) (dx, dy, currentDX float64) {
	dx, dyContact, currentDX := ComputeContactGrowthCurveDYForRatio(plant, rotationRatio)
	if k == nil || !k.Valid || k.GlobalR <= 0 {
		return dx, dyContact, currentDX
	}

	dth := (k.UDiff + dx) / k.GlobalR
	cr := 2.0 * k.JointR * math.Sin(0.5*dth)
	v := k.TopLocalY - k.BottomLocalY
	dyStrut := math.Sqrt(math.Max(0.0, k.StrutLength3D*k.StrutLength3D-cr*cr)) - v
	return dx, dyStrut, currentDX
}

// Eval2DJointPositionsForRatio returns the 2D coordinates of the lower joint J0 on the base ribbon
// and the connected upper joint J1(r) at the given rotationRatio, together with the primary-ribbon J1 X.
func (k *TelescopicStoolStrutKinematics) Eval2DJointPositionsForRatio(plant *PlantAbstract, rotationRatio float64) (j0X, j0Y, j1ConnectedX, j1PrimaryX, j1Y float64) {
	dx, dy, currentDX := k.EvalStepForRatio(plant, rotationRatio)
	j0X = k.BottomLocalX
	j0Y = k.BottomLocalY
	j1ConnectedX = k.BottomLocalX + k.UDiff + dx
	j1PrimaryX = k.TopLocalX + currentDX
	j1Y = k.TopLocalY + dy
	return
}

// DyneemaUpperHoleSpacing returns the center-to-center arc spacing (mm) between the 3 closely-spaced
// upper anchor holes (J1L, J1C, J1R) used in Dyneema mode to belay-lock the exterior knot so it cannot slip.
func (k *TelescopicStoolStrutKinematics) DyneemaUpperHoleSpacing() float64 {
	edgeR := math.Max(k.HoleOuterEdgeRadius, k.HoleInnerEdgeRadius)
	return math.Max(4.2*edgeR, 11.5)
}

// Joint3DPositions computes the 3D outer hole opening (wall) and hole center pivot (joint) positions for a pair of rings
// at cumulative shifts (dxBottom, dyBottom) and (dxTop, dyTop) and radial repetition index rep.
func (k *TelescopicStoolStrutKinematics) Joint3DPositions(dxBottom, dyBottom, dxTop, dyTop float64, rep int) (wall0, joint0, wall1, joint1 [3]float64) {
	baseTheta := 0.0
	if k.RadialReps > 0 {
		baseTheta = float64(rep) * 2.0 * math.Pi / float64(k.RadialReps)
	}
	theta0 := (k.BottomLocalX+dxBottom)/k.GlobalR + baseTheta
	theta1 := (k.BottomLocalX+k.UDiff+dxTop)/k.GlobalR + baseTheta

	y0 := k.BottomLocalY + dyBottom
	y1 := k.TopLocalY + dyTop

	c0, s0 := math.Cos(theta0), math.Sin(theta0)
	c1, s1 := math.Cos(theta1), math.Sin(theta1)

	rAnchor := k.OuterR - 0.35*(k.OuterR-k.GlobalR)
	wall0 = [3]float64{rAnchor * c0, y0, rAnchor * s0}
	joint0 = [3]float64{k.JointR * c0, y0, k.JointR * s0}
	wall1 = [3]float64{rAnchor * c1, y1, rAnchor * s1}
	joint1 = [3]float64{k.JointR * c1, y1, k.JointR * s1}
	return
}

func enforceTelescopicStoolStrutShape(stage *Stage, plant *PlantAbstract) (needCommit bool) {
	if plant == nil || plant.TubeVaseAbstract == nil {
		return false
	}
	vase := plant.TubeVaseAbstract
	if plant.PlantType != TelescopicStool {
		return false
	}

	kin := ComputeTelescopicStoolStrutKinematics(plant)
	if kin == nil || !kin.Valid {
		return false
	}

	if vase.IsAutomaticStruts {
		if math.Abs(vase.StrutBottomJointPos-kin.BottomU) > 1e-6 {
			vase.StrutBottomJointPos = kin.BottomU
			needCommit = true
		}
		if math.Abs(vase.StrutTopJointPos-kin.TopU) > 1e-6 {
			vase.StrutTopJointPos = kin.TopU
			needCommit = true
		}
	}

	if vase.StrutShape != nil {
		j0X, j0Y, j1ConnX, _, j1Y := kin.Eval2DJointPositionsForRatio(plant, vase.RotationRatio)
		expectedName := fmt.Sprintf("%s-StrutShape", vase.Name)
		s := vase.StrutShape
		if s.Name != expectedName ||
			math.Abs(s.BottomJointX-j0X) > 1e-4 ||
			math.Abs(s.BottomJointY-j0Y) > 1e-4 ||
			math.Abs(s.TopJointX-j1ConnX) > 1e-4 ||
			math.Abs(s.TopJointY-j1Y) > 1e-4 ||
			math.Abs(s.StrutLength-kin.StrutLength3D) > 1e-4 ||
			math.Abs(s.GapAtRot0-kin.GapAtRot0) > 1e-4 ||
			math.Abs(s.GapAtRot1-kin.GapAtRot1) > 1e-4 ||
			math.Abs(s.MaxLift-kin.MaxLift) > 1e-4 ||
			math.Abs(s.MaxTorsionDeg-kin.MaxTorsionDeg) > 1e-4 ||
			math.Abs(s.JointRadialStandoff-kin.JointStandoff) > 1e-4 {
			s.Name = expectedName
			s.BottomJointX = j0X
			s.BottomJointY = j0Y
			s.TopJointX = j1ConnX
			s.TopJointY = j1Y
			s.StrutLength = kin.StrutLength3D
			s.GapAtRot0 = kin.GapAtRot0
			s.GapAtRot1 = kin.GapAtRot1
			s.MaxLift = kin.MaxLift
			s.MaxTorsionDeg = kin.MaxTorsionDeg
			s.JointRadialStandoff = kin.JointStandoff
			needCommit = true
		}
	}

	return needCommit
}
