package models

import (
	"fmt"
	"math"
	"sync"
)

const (
	strutContactRatioSamples = 200
	strutProfileXSamples     = 1440
	quickLinkOutwardTiltRad  = 32.0 * math.Pi / 180.0
)

// QuickLinkCatalogSpec holds standard off-the-shelf millimeter dimensions for a DIN 56927 Form B /
// Péguet Maillon Rapide Grande Ouverture (wide-opening) oval screw link.
type QuickLinkCatalogSpec struct {
	Preset      QuickLinkPreset
	Label       string
	WireDiam    float64 // d (mm)
	InnerLength float64 // L_in (mm)
	InnerWidth  float64 // W_in (mm)
	OuterLength float64 // L_out = L_in + 2*d (mm)
	GateOpening float64 // O (mm) when hex sleeve is unscrewed
	NutFlats    float64 // S_nut across hex flats (mm)
	NutLength   float64 // L_nut hex sleeve length (mm)
}

// StandardQuickLinkCatalog lists off-the-shelf Grande Ouverture quick links ordered from smallest to largest.
var StandardQuickLinkCatalog = []QuickLinkCatalogSpec{
	{
		Preset:      QuickLinkGO3_0,
		Label:       "3.0mm GO",
		WireDiam:    3.0,
		InnerLength: 33.5,
		InnerWidth:  9.0,
		OuterLength: 39.5,
		GateOpening: 8.5,
		NutFlats:    5.5,
		NutLength:   14.0,
	},
	{
		Preset:      QuickLinkGO3_5,
		Label:       "3.5mm GO",
		WireDiam:    3.5,
		InnerLength: 39.0,
		InnerWidth:  10.0,
		OuterLength: 46.0,
		GateOpening: 10.0,
		NutFlats:    6.0,
		NutLength:   16.0,
	},
	{
		Preset:      QuickLinkGO4_0,
		Label:       "4.0mm GO",
		WireDiam:    4.0,
		InnerLength: 45.0,
		InnerWidth:  11.5,
		OuterLength: 53.0,
		GateOpening: 11.5,
		NutFlats:    7.0,
		NutLength:   19.0,
	},
	{
		Preset:      QuickLinkGO5_0,
		Label:       "5.0mm GO",
		WireDiam:    5.0,
		InnerLength: 52.0,
		InnerWidth:  13.0,
		OuterLength: 62.0,
		GateOpening: 13.0,
		NutFlats:    8.0,
		NutLength:   22.0,
	},
	{
		Preset:      QuickLinkGO6_0,
		Label:       "6.0mm GO",
		WireDiam:    6.0,
		InnerLength: 64.0,
		InnerWidth:  15.0,
		OuterLength: 76.0,
		GateOpening: 14.5,
		NutFlats:    10.0,
		NutLength:   26.0,
	},
	{
		Preset:      QuickLinkGO8_0,
		Label:       "8.0mm GO",
		WireDiam:    8.0,
		InnerLength: 86.0,
		InnerWidth:  18.0,
		OuterLength: 102.0,
		GateOpening: 17.5,
		NutFlats:    13.0,
		NutLength:   33.0,
	},
	{
		Preset:      QuickLinkGO10_0,
		Label:       "10.0mm GO",
		WireDiam:    10.0,
		InnerLength: 105.0,
		InnerWidth:  21.0,
		OuterLength: 125.0,
		GateOpening: 20.5,
		NutFlats:    16.0,
		NutLength:   38.0,
	},
}

// LookupQuickLinkCatalogSpec returns the catalog spec for a non-Auto preset (defaults to 3.5mm GO if unknown).
func LookupQuickLinkCatalogSpec(preset QuickLinkPreset) QuickLinkCatalogSpec {
	for _, spec := range StandardQuickLinkCatalog {
		if spec.Preset == preset {
			return spec
		}
	}
	return StandardQuickLinkCatalog[1]
}

// TelescopicStoolStrutKinematics holds the resolved 2D and 3D kinematics for the off-the-shelf
// Grande Ouverture quick links (maillons rapides) and 3D-printed 45°-teardrop pad-eye eyelets
// solidarising consecutive rings of a TelescopicStool.
type TelescopicStoolStrutKinematics struct {
	Valid bool

	SelectedPreset QuickLinkPreset
	QuickLinkLabel string

	CircLen       float64
	GlobalR       float64
	OuterR        float64
	JointR        float64
	JointStandoff float64

	// Off-the-shelf Quick Link dimensions (mm)
	WireDiam             float64
	WireRadius           float64
	StrutRadius          float64 // alias for WireRadius
	LinkInnerLength      float64
	LinkInnerWidth       float64
	LinkOuterLength      float64
	LinkBendCenterRadius float64
	LinkStraightHalfLen  float64
	GateOpening          float64
	NutFlats             float64
	NutOuterRadius       float64
	NutLength            float64
	OutwardTiltRad       float64

	// 3D-printed 45°-teardrop pad-eye lug dimensions (mm)
	EyeletHoleRadius          float64
	EyeletOuterRadius         float64
	EyeletArchThickness       float64
	EyeletTangentialWidth     float64
	EyeletRootTangentialWidth float64
	GatePassCrossSection      float64
	GateClearanceMargin       float64
	UBendClearanceMargin      float64
	AssemblyFeasible          bool

	WallThickness float64
	VertThickness float64
	RadialReps    int

	OverCenterRatioScale float64
	WavePeakRatio        float64
	OverCenterDropMM     float64

	BottomU      float64
	TopU         float64
	BottomLocalX float64
	BottomLocalY float64
	TopLocalX    float64
	TopLocalY    float64
	UDiff        float64
	Wrap         int

	TautCenterDist    float64
	StrutLength3D     float64 // alias for TautCenterDist
	DistAtRot0        float64
	DistAtRot1        float64
	SlackAtRot0       float64
	SlackAtRot1       float64
	TensionOverrunMax float64
	ForwardLockSlope  float64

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
	quickLinkPreset     QuickLinkPreset
	isAuto              bool
	bottomU             float64
	topU                float64
	holeClearance       float64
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
	circLen              float64
	globalR              float64
	outerR               float64
	radReps              int
	perpDX               float64
	growthX              float64
	effectiveGrowthX     float64
	overCenterRatioScale float64
	wavePeakRatio        float64
	overCenterDropMM     float64
	rotSep               float64
	vThick               float64
	rThick               float64
	holeClear            float64
	minRingBotY          float64
	maxRingTopY          float64
	yBotTable            []float64
	yTopTable            []float64
	dxContact            []float64
	dyContact            []float64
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

	vThick := vase.RelativeVerticalThickness * sideLen
	if vThick <= 0 {
		vThick = 5.0
	}
	rotSep := vase.RelativeRotatedTorusSeparation * sideLen
	holeClear := vase.StrutHoleClearance
	if holeClear <= 0 {
		holeClear = DefaultTelescopicStoolStrutHoleClearance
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
	minRingBotY := math.MaxFloat64
	maxRingTopY := -math.MaxFloat64
	for i := range strutProfileXSamples {
		x := float64(i) * circLen / float64(strutProfileXSamples)
		yb, yt, _, ok := EvalRingBottomTopCenterY(plant, x)
		if !ok {
			return nil, false
		}
		yBotTable[i] = yb
		yTopTable[i] = yt
		if yb < minRingBotY {
			minRingBotY = yb
		}
		if yt > maxRingTopY {
			maxRingTopY = yt
		}
	}

	evalBotFast := func(x float64) float64 {
		u := math.Mod(x, circLen)
		if u < 0 {
			u += circLen
		}
		f := u * float64(strutProfileXSamples) / circLen
		i0 := int(math.Floor(f))
		if i0 < 0 || i0 >= strutProfileXSamples {
			i0 = 0
		}
		i1 := (i0 + 1) % strutProfileXSamples
		t := f - math.Floor(f)
		return yBotTable[i0] + t*(yBotTable[i1]-yBotTable[i0])
	}

	evalContactDYAtDX := func(dx float64) float64 {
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
		return bestDY + rotSep
	}

	// Determine whether natural GrowthVectorShape.X already passes over a wave crest (dyPeak > dyEnd)
	// or stops right at a symmetric peak (in which case we extend slightly past the crest so sitting
	// weight locks positively between the wave crest and the taut quick link).
	rawGrowthX := plant.GrowthVectorShape.X
	overScale := 1.0
	if math.Abs(rawGrowthX) > 1e-4 {
		dy0 := evalContactDYAtDX(perpDX)
		maxPeak := dy0
		for m := 1; m <= 100; m++ {
			r := float64(m) / 100.0
			dy := evalContactDYAtDX(r*rawGrowthX + perpDX)
			if dy > maxPeak {
				maxPeak = dy
			}
		}
		dyEnd := evalContactDYAtDX(rawGrowthX + perpDX)
		waveGain := math.Max(0.0, maxPeak-dy0)
		targetDrop := math.Min(0.22*waveGain, math.Max(0.75, 0.14*vThick))
		if waveGain > 0.5 && maxPeak-dyEnd < targetDrop {
			// Scan up to 0.82 * circLen in the direction of rawGrowthX to cross over the wave crest
			// into a stable post-crest detent pocket (where downward sitting load locks forward against the taut link).
			maxScanScale := math.Max(1.35, 0.82*circLen/math.Abs(rawGrowthX))
			bestScale := 1.0
			const scanSteps = 120
			for sStep := 1; sStep <= scanSteps; sStep++ {
				candScale := 1.0 + (maxScanScale-1.0)*float64(sStep)/float64(scanSteps)
				dyCand := evalContactDYAtDX(candScale*rawGrowthX + perpDX)
				if dyCand > maxPeak {
					maxPeak = dyCand
					waveGain = math.Max(0.0, maxPeak-dy0)
					targetDrop = math.Min(0.20*waveGain, math.Max(0.75, 0.14*vThick))
				}
				bestScale = candScale
				if maxPeak-dyCand >= targetDrop {
					break
				}
			}
			overScale = bestScale
		}
	}
	effGrowthX := rawGrowthX * overScale

	dxContact := make([]float64, strutContactRatioSamples+1)
	dyContact := make([]float64, strutContactRatioSamples+1)
	maxWaveDY := -1e9
	peakIdx := 0
	for m := 0; m <= strutContactRatioSamples; m++ {
		r := float64(m) / float64(strutContactRatioSamples)
		effR := r * overScale
		if m == 0 || (m == strutContactRatioSamples && math.Abs(overScale-1.0) < 1e-9) {
			dxExact, dyExact, _ := ComputeContactGrowthCurveDYForRatio(plant, effR)
			dxContact[m] = dxExact
			dyContact[m] = dyExact
		} else if m == strutContactRatioSamples {
			dxExact, dyExact, _ := ComputeContactGrowthCurveDYForRatio(plant, effR)
			dxContact[m] = dxExact
			dyContact[m] = dyExact
		} else {
			dx := r*effGrowthX + perpDX
			dxContact[m] = dx
			dyContact[m] = evalContactDYAtDX(dx)
		}
		if dyContact[m] > maxWaveDY {
			maxWaveDY = dyContact[m]
			peakIdx = m
		}
	}

	wavePeakRatio := float64(peakIdx) / float64(strutContactRatioSamples)
	overCenterDrop := math.Max(0.0, maxWaveDY-dyContact[strutContactRatioSamples])

	return &ringContactProfile{
		circLen:              circLen,
		globalR:              globalR,
		outerR:               outerR,
		radReps:              radReps,
		perpDX:               perpDX,
		growthX:              rawGrowthX,
		effectiveGrowthX:     effGrowthX,
		overCenterRatioScale: overScale,
		wavePeakRatio:        wavePeakRatio,
		overCenterDropMM:     overCenterDrop,
		rotSep:               rotSep,
		vThick:               vThick,
		rThick:               rThick,
		holeClear:            holeClear,
		minRingBotY:          minRingBotY,
		maxRingTopY:          maxRingTopY,
		yBotTable:            yBotTable,
		yTopTable:            yTopTable,
		dxContact:            dxContact,
		dyContact:            dyContact,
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

type eyeletLinkGeom struct {
	standoff            float64
	jointR              float64
	wireR               float64
	bendCenterR         float64
	straightHalfLen     float64
	nutOuterR           float64
	holeR               float64
	eyeletOuterR        float64
	archThick           float64
	tangentialW         float64
	rootTangentialW     float64
	tautCenterDist      float64
	gatePassSection     float64
	gateClearanceMargin float64
	uBendClearance      float64
}

func (p *ringContactProfile) computeEyeletAndLinkGeometry(spec QuickLinkCatalogSpec, maxDth float64) eyeletLinkGeom {
	d := spec.WireDiam
	wireR := 0.5 * d
	bendCenterR := 0.5 * (spec.InnerWidth + d)
	straightHalfLen := math.Max(0.5, 0.5*(spec.InnerLength-spec.InnerWidth))
	nutOuterR := spec.NutFlats / math.Sqrt(3.0)

	// 1. Tangential width W_t of the radial eye-lug fin:
	//    <= 0.40 * InnerWidth so the oval quick link swings freely from 0° to 90° with zero pinching,
	//    and compact enough to pass effortlessly through the unscrewed gate opening O.
	tangentialW := math.Max(2.2, math.Min(0.92*d, 0.40*spec.InnerWidth))
	if tangentialW > 0.52*spec.GateOpening {
		tangentialW = 0.52 * spec.GateOpening
	}
	rootTangentialW := math.Min(1.65*tangentialW, tangentialW+0.55*p.vThick)

	// 2. Teardrop hole base circle radius R_hole:
	//    Accounts for wire diameter d + 180° U-bend curvature sagitta across W_t + 2 * user clearance,
	//    so the eyelet slides smoothly around the quick link's curved 180° nose during assembly.
	halfWt := 0.5 * tangentialW
	sagitta := bendCenterR - math.Sqrt(math.Max(0.0, bendCenterR*bendCenterR-halfWt*halfWt))
	minHoleDiam := math.Max(1.68*d, d+2.0*sagitta+2.0*p.holeClear)
	holeR := 0.5 * minHoleDiam
	uBendClearance := 2.0*holeR - (d + 2.0*sagitta)

	// 3. Outer arch wall thickness T_arch:
	//    Strong enough for tensile sitting/carrying loads while ensuring the rounded cross-section
	//    diagonal passes cleanly through the unscrewed gate opening O with generous hand clearance.
	archThick := math.Max(2.1, 0.80*d)
	maxArchForGate := 0.72 * spec.GateOpening
	if archThick > maxArchForGate {
		archThick = maxArchForGate
	}
	eyeletOuterR := holeR + archThick
	// Rounded arch cross-section effective pass-through diameter across gate O:
	gatePassSection := 0.88 * math.Hypot(tangentialW, archThick)
	gateClearanceMargin := spec.GateOpening - gatePassSection

	// 4. Radial standoff of eyelet hole center JointR = OuterR + standoff:
	//    - Keeps solid back wall behind the teardrop hole (>= max(1.2, 0.45*d)), AND
	//    - Keeps the inward unthreaded spine of the quick link strictly outside OuterR at midpoint of chord maxDth.
	clampedDth := math.Min(maxDth, 0.80*math.Pi)
	backWall := math.Max(1.20, 0.45*d)
	minBossStandoff := holeR + backWall

	inwardSpineOffset := bendCenterR*math.Sin(quickLinkOutwardTiltRad) + wireR + 0.85
	minChordJointR := (p.outerR + inwardSpineOffset) / math.Cos(0.5*clampedDth)
	standoff := math.Max(minBossStandoff, minChordJointR-p.outerR)
	jointR := p.outerR + standoff

	// 5. Exact center-to-center hole distance when the quick link's inner U-bends pull taut
	//    against the inner bearing rims of J0 (+holeR) and J1 (-holeR):
	tautCenterDist := spec.InnerLength + 2.0*holeR

	return eyeletLinkGeom{
		standoff:            standoff,
		jointR:              jointR,
		wireR:               wireR,
		bendCenterR:         bendCenterR,
		straightHalfLen:     straightHalfLen,
		nutOuterR:           nutOuterR,
		holeR:               holeR,
		eyeletOuterR:        eyeletOuterR,
		archThick:           archThick,
		tangentialW:         tangentialW,
		rootTangentialW:     rootTangentialW,
		tautCenterDist:      tautCenterDist,
		gatePassSection:     gatePassSection,
		gateClearanceMargin: gateClearanceMargin,
		uBendClearance:      uBendClearance,
	}
}

func (p *ringContactProfile) buildKinematicsForJoints(
	plant *PlantAbstract,
	spec QuickLinkCatalogSpec,
	u0, u1 float64,
	exactEndpoints bool,
) *TelescopicStoolStrutKinematics {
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

	eg := p.computeEyeletAndLinkGeometry(spec, maxDth)

	v := y1 - y0
	distAtSample := func(m int) float64 {
		dth := (uDiff + p.dxContact[m]) / p.globalR
		cr := 2.0 * eg.jointR * math.Sin(0.5*dth)
		vr := v + p.dyContact[m]
		return math.Hypot(cr, vr)
	}

	var dist0, dist1, maxOverrun float64
	for m := 0; m <= strutContactRatioSamples; m++ {
		dm := distAtSample(m)
		if m == 0 {
			dist0 = dm
		}
		if m == strutContactRatioSamples {
			dist1 = dm
		}
		if over := dm - eg.tautCenterDist; over > maxOverrun {
			maxOverrun = over
		}
	}

	slack0 := eg.tautCenterDist - dist0
	slack1 := eg.tautCenterDist - dist1

	// Finite-difference slope dD/dr at r = 1.0: positive means rotating further forward (> 1.0)
	// increases joint separation and is positively blocked in tension by the quick link.
	dPrev := distAtSample(strutContactRatioSamples - 2)
	forwardSlope := (dist1 - dPrev) / (2.0 / float64(strutContactRatioSamples))

	feasible := eg.gateClearanceMargin >= 0.6 &&
		eg.uBendClearance >= 0.3 &&
		maxOverrun <= 0.25 &&
		math.Abs(slack1) <= 0.50 &&
		forwardSlope > 0.5

	return &TelescopicStoolStrutKinematics{
		Valid:                     true,
		SelectedPreset:            spec.Preset,
		QuickLinkLabel:            spec.Label,
		CircLen:                   p.circLen,
		GlobalR:                   p.globalR,
		OuterR:                    p.outerR,
		JointR:                    eg.jointR,
		JointStandoff:             eg.standoff,
		WireDiam:                  spec.WireDiam,
		WireRadius:                eg.wireR,
		StrutRadius:               eg.wireR,
		LinkInnerLength:           spec.InnerLength,
		LinkInnerWidth:            spec.InnerWidth,
		LinkOuterLength:           spec.OuterLength,
		LinkBendCenterRadius:      eg.bendCenterR,
		LinkStraightHalfLen:       eg.straightHalfLen,
		GateOpening:               spec.GateOpening,
		NutFlats:                  spec.NutFlats,
		NutOuterRadius:            eg.nutOuterR,
		NutLength:                 spec.NutLength,
		OutwardTiltRad:            quickLinkOutwardTiltRad,
		EyeletHoleRadius:          eg.holeR,
		EyeletOuterRadius:         eg.eyeletOuterR,
		EyeletArchThickness:       eg.archThick,
		EyeletTangentialWidth:     eg.tangentialW,
		EyeletRootTangentialWidth: eg.rootTangentialW,
		GatePassCrossSection:      eg.gatePassSection,
		GateClearanceMargin:       eg.gateClearanceMargin,
		UBendClearanceMargin:      eg.uBendClearance,
		AssemblyFeasible:          feasible,
		WallThickness:             p.rThick,
		VertThickness:             p.vThick,
		RadialReps:                p.radReps,
		OverCenterRatioScale:      p.overCenterRatioScale,
		WavePeakRatio:             p.wavePeakRatio,
		OverCenterDropMM:          p.overCenterDropMM,
		BottomU:                   u0,
		TopU:                      u1,
		BottomLocalX:              x0,
		BottomLocalY:              y0,
		TopLocalX:                 x1,
		TopLocalY:                 y1,
		UDiff:                     uDiff,
		Wrap:                      wrapInt,
		TautCenterDist:            eg.tautCenterDist,
		StrutLength3D:             eg.tautCenterDist,
		DistAtRot0:                dist0,
		DistAtRot1:                dist1,
		SlackAtRot0:               slack0,
		SlackAtRot1:               slack1,
		TensionOverrunMax:         maxOverrun,
		ForwardLockSlope:          forwardSlope,
		GapAtRot0:                 0.0,
		GapAtRot1:                 0.0,
		MaxLift:                   0.0,
		MaxTorsionDeg:             maxDth * 180.0 / math.Pi,
	}
}

func solveOptimalQuickLinkJointsForSpec(
	plant *PlantAbstract,
	p *ringContactProfile,
	spec QuickLinkCatalogSpec,
) (bestU0, bestU1, bestCost float64) {
	dx0, dy0 := p.dxContact[0], p.dyContact[0]
	dx1, dy1 := p.dxContact[strutContactRatioSamples], p.dyContact[strutContactRatioSamples]
	growthSign := 1.0
	if p.effectiveGrowthX < 0 {
		growthSign = -1.0
	}

	minEyeletSepMM := func(eg eyeletLinkGeom) float64 {
		return math.Max(2.2*eg.rootTangentialW, 1.8*eg.eyeletOuterR)
	}

	// Root function f(u0, u1) = Dist(rot=1)^2 - TautCenterDist^2 == 0,
	// searching for exact taut forward-locking configurations at full expansion (rot = 1).
	evalTautAtRot1Diff := func(u0, u1 float64) (diff float64, ok bool) {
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
		eg := p.computeEyeletAndLinkGeometry(spec, maxDth)

		du := math.Abs(u1 - u0)
		if du > 0.5 {
			du = 1.0 - du
		}
		if du*p.circLen < minEyeletSepMM(eg) {
			return 0, false
		}

		c1 := 2.0 * eg.jointR * math.Sin(0.5*dth1)
		d1Sq := c1*c1 + (v+dy1)*(v+dy1)
		return d1Sq - eg.tautCenterDist*eg.tautCenterDist, true
	}

	costOf := func(k *TelescopicStoolStrutKinematics) float64 {
		c := 2500.0*math.Abs(k.SlackAtRot1) + 2000.0*k.TensionOverrunMax
		if k.SlackAtRot0 < 0 {
			c += 2000.0 * (-k.SlackAtRot0)
		} else {
			c += 1.6 * k.SlackAtRot0
		}
		// Require positive forward tension lock at rot = 1 (dth1 aligned with expansion direction)
		dth1 := (k.UDiff + dx1) / p.globalR
		if dth1*growthSign <= 0.04 || k.ForwardLockSlope <= 1.0 {
			c += 800.0
		}
		// Keep J0 above bottom-ring floor plane and J1 below top-ring seat plane so pad-eye lugs never protrude.
		if lowOver := (p.minRingBotY + k.EyeletOuterRadius + 0.3) - k.BottomLocalY; lowOver > 0 {
			c += 120.0 * lowOver
		}
		if highOver := (k.TopLocalY + math.Sqrt2*k.EyeletOuterRadius + 0.3) - p.maxRingTopY; highOver > 0 {
			c += 120.0 * highOver
		}
		if k.Wrap != 0 {
			c += 0.25
		}
		return c
	}

	bestCost = math.MaxFloat64
	found := false

	const searchGrid = 144
	for i := range searchGrid {
		u0 := float64(i) / float64(searchGrid)
		var prevF float64
		var prevOK bool
		for j := 0; j <= searchGrid; j++ {
			u1 := float64(j) / float64(searchGrid)
			if j == searchGrid {
				u1 = 1.0 - 1e-9
			}
			f, ok := evalTautAtRot1Diff(u0, u1)
			if j > 0 && prevOK && ok && ((prevF <= 0 && f >= 0) || (prevF >= 0 && f <= 0)) && math.Abs(f-prevF) < 1e7 {
				lo := float64(j-1) / float64(searchGrid)
				hi := u1
				fLo := prevF
				for range 24 {
					mid := 0.5 * (lo + hi)
					fm, okM := evalTautAtRot1Diff(u0, mid)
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
				kin := p.buildKinematicsForJoints(plant, spec, u0, u1Root, false)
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
				du := math.Abs(u1 - u0)
				if du > 0.5 {
					du = 1.0 - du
				}
				kin := p.buildKinematicsForJoints(plant, spec, u0, u1, false)
				c := costOf(kin)
				if du*p.circLen < 1.8*kin.EyeletRootTangentialWidth {
					c += 1500.0
				}
				if c < bestCost {
					bestCost = c
					bestU0 = u0
					bestU1 = u1
				}
			}
		}
	}

	return bestU0, bestU1, bestCost
}

func selectBestCatalogQuickLink(
	plant *PlantAbstract,
	p *ringContactProfile,
	isAutoJoints bool,
	manualU0, manualU1 float64,
) (QuickLinkCatalogSpec, float64, float64) {
	idealWire := math.Max(3.0, math.Min(10.0, 0.44*p.vThick))
	bestIdx := 0
	bestScore := math.MaxFloat64
	var bestU0, bestU1 float64

	for idx, spec := range StandardQuickLinkCatalog {
		var u0, u1, kinCost float64
		if isAutoJoints {
			u0, u1, kinCost = solveOptimalQuickLinkJointsForSpec(plant, p, spec)
		} else {
			u0, u1 = manualU0, manualU1
			kin := p.buildKinematicsForJoints(plant, spec, u0, u1, false)
			kinCost = 2000.0*kin.TensionOverrunMax + 40.0*math.Abs(kin.SlackAtRot1) + 5.0*math.Abs(kin.SlackAtRot0)
		}
		kin := p.buildKinematicsForJoints(plant, spec, u0, u1, false)

		// Penalize oversized eyelets that crowd one repetition circumference or dwarf the ring band thickness.
		proportionCost := 14.0 * math.Abs(spec.WireDiam-idealWire)
		if p.circLen < 3.4*kin.EyeletRootTangentialWidth {
			proportionCost += 2500.0
		}
		if 2.0*kin.EyeletOuterRadius > 2.2*p.vThick {
			proportionCost += 180.0 * (2.0*kin.EyeletOuterRadius - 2.2*p.vThick)
		}
		// Prefer moderate forward tilt angle at rot=1 (~18°..48°) so tangential tension on the eyelet stays low.
		dy1 := p.dyContact[strutContactRatioSamples]
		if kin.TautCenterDist < 1.08*dy1 {
			proportionCost += 600.0
		}

		totalScore := kinCost + proportionCost
		if totalScore < bestScore {
			bestScore = totalScore
			bestIdx = idx
			bestU0 = u0
			bestU1 = u1
		}
	}

	return StandardQuickLinkCatalog[bestIdx], bestU0, bestU1
}

// ComputeTelescopicStoolStrutKinematics computes (and caches by geometry key) the off-the-shelf
// quick link and 3D-printed eyelet kinematics for a TelescopicStool plant.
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
	normPreset := NormalizeQuickLinkPreset(vase.QuickLinkPreset)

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
		quickLinkPreset:     normPreset,
		isAuto:              vase.IsAutomaticStruts,
		bottomU:             vase.StrutBottomJointPos,
		topU:                vase.StrutTopJointPos,
		holeClearance:       vase.StrutHoleClearance,
		firstBottomArcStart: firstBot,
		firstTopArcStart:    firstTop,
	}
	if key.isAuto {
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
	var chosenSpec QuickLinkCatalogSpec

	if normPreset == QuickLinkAuto {
		chosenSpec, u0, u1 = selectBestCatalogQuickLink(plant, profile, vase.IsAutomaticStruts, u0, u1)
	} else {
		chosenSpec = LookupQuickLinkCatalogSpec(normPreset)
		if vase.IsAutomaticStruts {
			u0, u1, _ = solveOptimalQuickLinkJointsForSpec(plant, profile, chosenSpec)
		}
	}

	kin := profile.buildKinematicsForJoints(plant, chosenSpec, u0, u1, true)

	strutCacheMu.Lock()
	if len(strutCacheMap) > 128 {
		strutCacheMap = make(map[strutCacheKey]*TelescopicStoolStrutKinematics)
	}
	strutCacheMap[key] = kin
	strutCacheMu.Unlock()

	return kin
}

// EvalStepForRatio evaluates the horizontal shift dx, wave-contact vertical shift dy,
// and modulo-wrapped currentDX for a single ring-to-ring rotation ratio in [0, 1].
// Unlike rigid struts, the oblong quick link carries zero compression so rings ride 100%
// flush in solid wave-on-wave contact across [0, 1] and pull taut into the over-center lock at 1.0.
func (k *TelescopicStoolStrutKinematics) EvalStepForRatio(plant *PlantAbstract, rotationRatio float64) (dx, dy, currentDX float64) {
	effRatio := rotationRatio
	if k != nil && k.Valid && k.OverCenterRatioScale > 0 {
		effRatio = rotationRatio * k.OverCenterRatioScale
	}
	return ComputeContactGrowthCurveDYForRatio(plant, effRatio)
}

// Eval2DJointPositionsForRatio returns the 2D coordinates of the lower eyelet J0 on the base ribbon
// and the connected upper eyelet J1(r) at the given rotationRatio, together with the primary-ribbon J1 X.
func (k *TelescopicStoolStrutKinematics) Eval2DJointPositionsForRatio(plant *PlantAbstract, rotationRatio float64) (j0X, j0Y, j1ConnectedX, j1PrimaryX, j1Y float64) {
	dx, dy, currentDX := k.EvalStepForRatio(plant, rotationRatio)
	j0X = k.BottomLocalX
	j0Y = k.BottomLocalY
	j1ConnectedX = k.BottomLocalX + k.UDiff + dx
	j1PrimaryX = k.TopLocalX + currentDX
	j1Y = k.TopLocalY + dy
	return
}

// Joint3DPositions computes the 3D wall anchor and exterior eyelet hole center positions for a pair of rings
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

// QuickLink3DPose computes the 3D center, right-handed orthonormal frame
// (eMajor along J0->J1, eWidth pointing toward the outer hex-nut straight leg, eNormal normal to the oval loop),
// and center-to-center distance & slack for one off-the-shelf quick link.
func (k *TelescopicStoolStrutKinematics) QuickLink3DPose(
	dxBottom, dyBottom, dxTop, dyTop float64,
	rep int,
) (center, eMajor, eWidth, eNormal [3]float64, joint0, joint1 [3]float64, dist, slack float64) {
	_, joint0, _, joint1 = k.Joint3DPositions(dxBottom, dyBottom, dxTop, dyTop, rep)

	span := [3]float64{
		joint1[0] - joint0[0],
		joint1[1] - joint0[1],
		joint1[2] - joint0[2],
	}
	dist = math.Sqrt(span[0]*span[0] + span[1]*span[1] + span[2]*span[2])
	if dist > 1e-6 {
		eMajor = [3]float64{span[0] / dist, span[1] / dist, span[2] / dist}
	} else {
		eMajor = [3]float64{0, 1, 0}
	}

	slack = k.TautCenterDist - dist

	// Anchor the bottom inner U-bend against J0's upper hole rim when slack > 0 (shifted +0.5*slack along +eMajor
	// relative to midpoint) so bottom-ring links never dip toward the floor while both eyelets stay inside the slot.
	upShift := 0.0
	if slack > 0 {
		upShift = 0.45 * slack
	}
	mid := [3]float64{
		0.5 * (joint0[0] + joint1[0]),
		0.5 * (joint0[1] + joint1[1]),
		0.5 * (joint0[2] + joint1[2]),
	}
	center = [3]float64{
		mid[0] + upShift*eMajor[0],
		mid[1] + upShift*eMajor[1],
		mid[2] + upShift*eMajor[2],
	}

	nMid := [3]float64{mid[0], 0, mid[2]}
	nLen := math.Hypot(nMid[0], nMid[2])
	if nLen > 1e-6 {
		nMid[0] /= nLen
		nMid[2] /= nLen
	} else {
		nMid = [3]float64{1, 0, 0}
	}

	dotNE := nMid[0]*eMajor[0] + nMid[1]*eMajor[1] + nMid[2]*eMajor[2]
	nPerp := [3]float64{
		nMid[0] - dotNE*eMajor[0],
		nMid[1] - dotNE*eMajor[1],
		nMid[2] - dotNE*eMajor[2],
	}
	npLen := math.Sqrt(nPerp[0]*nPerp[0] + nPerp[1]*nPerp[1] + nPerp[2]*nPerp[2])
	if npLen > 1e-6 {
		nPerp[0] /= npLen
		nPerp[1] /= npLen
		nPerp[2] /= npLen
	} else {
		nPerp = [3]float64{1, 0, 0}
	}

	// tPerp = eMajor x nPerp (unit tangential vector perpendicular to link major axis)
	tPerp := [3]float64{
		eMajor[1]*nPerp[2] - eMajor[2]*nPerp[1],
		eMajor[2]*nPerp[0] - eMajor[0]*nPerp[2],
		eMajor[0]*nPerp[1] - eMajor[1]*nPerp[0],
	}

	cg, sg := math.Cos(k.OutwardTiltRad), math.Sin(k.OutwardTiltRad)
	// +eWidth points toward the outer hex-nut sleeve leg; -eWidth points toward the inner unthreaded spine.
	eWidth = [3]float64{
		cg*tPerp[0] + sg*nPerp[0],
		cg*tPerp[1] + sg*nPerp[1],
		cg*tPerp[2] + sg*nPerp[2],
	}
	eNormal = [3]float64{
		-sg*tPerp[0] + cg*nPerp[0],
		-sg*tPerp[1] + cg*nPerp[1],
		-sg*tPerp[2] + cg*nPerp[2],
	}
	return
}

// QuickLinkStadiumPoints samples closed (or open-loop) 3D centerline points around the oval quick link
// together with the 3D endpoints (nutP0, nutP1) of the hexagonal screw sleeve on the outer leg (+eWidth).
func (k *TelescopicStoolStrutKinematics) QuickLinkStadiumPoints(
	dxBottom, dyBottom, dxTop, dyTop float64,
	rep int,
	arcSubdivs int,
) (loopPts [][3]float64, nutP0, nutP1 [3]float64, eMajor, eWidth, eNormal [3]float64) {
	if arcSubdivs < 6 {
		arcSubdivs = 6
	}
	center, eMaj, eWid, eNorm, _, _, _, _ := k.QuickLink3DPose(dxBottom, dyBottom, dxTop, dyTop, rep)
	eMajor, eWidth, eNormal = eMaj, eWid, eNorm

	h := k.LinkStraightHalfLen
	rB := k.LinkBendCenterRadius

	toWorld := func(xi, eta float64) [3]float64 {
		return [3]float64{
			center[0] + xi*eMaj[0] + eta*eWid[0],
			center[1] + xi*eMaj[1] + eta*eWid[1],
			center[2] + xi*eMaj[2] + eta*eWid[2],
		}
	}

	// 1. Top 180° U-bend: angle from 0 (+eWidth outer leg) through pi/2 (+eMajor apex) to pi (-eWidth inner spine)
	for i := 0; i <= arcSubdivs; i++ {
		a := float64(i) * math.Pi / float64(arcSubdivs)
		loopPts = append(loopPts, toWorld(h+rB*math.Sin(a), rB*math.Cos(a)))
	}
	// 2. Inner straight spine (-eWidth) going down from +h to -h (3 collinear points keep Catmull-Rom razor-straight)
	loopPts = append(loopPts,
		toWorld(+0.66*h, -rB),
		toWorld(0.0, -rB),
		toWorld(-0.66*h, -rB),
	)
	// 3. Bottom 180° U-bend: angle from pi (-eWidth) through 3*pi/2 (-eMajor apex) to 2*pi (+eWidth)
	for i := 0; i <= arcSubdivs; i++ {
		a := math.Pi + float64(i)*math.Pi/float64(arcSubdivs)
		loopPts = append(loopPts, toWorld(-h+rB*math.Sin(a), rB*math.Cos(a)))
	}
	// 4. Outer straight gated leg (+eWidth) going up from -h to +h
	loopPts = append(loopPts,
		toWorld(-0.66*h, +rB),
		toWorld(0.0, +rB),
		toWorld(+0.66*h, +rB),
	)

	halfNut := math.Min(0.5*k.NutLength, 0.92*h)
	if halfNut < 1.5 {
		halfNut = math.Min(2.5, h)
	}
	nutP0 = toWorld(-halfNut, +rB)
	nutP1 = toWorld(+halfNut, +rB)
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
			math.Abs(s.StrutLength-kin.TautCenterDist) > 1e-4 ||
			math.Abs(s.GapAtRot0-kin.SlackAtRot0) > 1e-4 ||
			math.Abs(s.GapAtRot1-kin.SlackAtRot1) > 1e-4 ||
			math.Abs(s.MaxLift-kin.OverCenterDropMM) > 1e-4 ||
			math.Abs(s.MaxTorsionDeg-kin.MaxTorsionDeg) > 1e-4 ||
			math.Abs(s.JointRadialStandoff-kin.JointStandoff) > 1e-4 {
			s.Name = expectedName
			s.BottomJointX = j0X
			s.BottomJointY = j0Y
			s.TopJointX = j1ConnX
			s.TopJointY = j1Y
			s.StrutLength = kin.TautCenterDist
			s.GapAtRot0 = kin.SlackAtRot0
			s.GapAtRot1 = kin.SlackAtRot1
			s.MaxLift = kin.OverCenterDropMM
			s.MaxTorsionDeg = kin.MaxTorsionDeg
			s.JointRadialStandoff = kin.JointStandoff
			needCommit = true
		}
	}

	return needCommit
}
