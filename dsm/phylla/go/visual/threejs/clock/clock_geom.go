package clock

import (
	"fmt"
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

type clockBuiltContours struct {
	outerLoop    []expogeom.Pt2D
	outerHoles   [][]expogeom.Pt2D
	minutesLoop  []expogeom.Pt2D
	minutesHoles [][]expogeom.Pt2D
	hoursLoop    []expogeom.Pt2D
	hoursHoles   [][]expogeom.Pt2D

	plateThick float64
	layerGap   float64
	yLift      float64
	maxRadius  float64
}

type ClockMeshesResult struct {
	OuterGeom   *threejs.BufferGeometry
	MinutesGeom *threejs.BufferGeometry
	HoursGeom   *threejs.BufferGeometry
	PlateThick  float64
	LayerGap    float64
	YLift       float64
	MaxRadius   float64
	ShaftRadius float64
}

func ComputeClockMeshes(stage3d *threejs.Stage, plant *models.PlantAbstract) *ClockMeshesResult {
	c := computeClockContours(plant)
	if c == nil {
		return nil
	}
	if stage3d == nil {
		stage3d = threejs.NewStage("clock_meshes")
	}
	outerG, minG, hrG := buildClockGeometries(stage3d, c)
	return &ClockMeshesResult{
		OuterGeom:   outerG,
		MinutesGeom: minG,
		HoursGeom:   hrG,
		PlateThick:  c.plateThick,
		LayerGap:    c.layerGap,
		YLift:       c.yLift,
		MaxRadius:   c.maxRadius,
		ShaftRadius: plant.ClockAbstract.ShaftRadius,
	}
}

func makeKeyholeLoop(cx, tipY, diamMM float64) []expogeom.Pt2D {
	if diamMM <= 2.0 {
		return nil
	}
	rBig := 0.32 * diamMM
	rSlot := 0.16 * diamMM
	slotTopC := tipY - rSlot
	bigC := tipY - 0.68*diamMM
	if slotTopC <= bigC+rBig*0.35 {
		return expogeom.MakeCircleLoop(cx, tipY-0.5*diamMM, 0.35*diamMM, 32)
	}

	// Angle on bottom circle where x = +-rSlot and y > bigC
	sinAlpha := math.Min(0.95, rSlot/rBig)
	alpha := math.Asin(sinAlpha) // from +Y axis

	var pts []expogeom.Pt2D
	// Top semicircle of narrow slot from right (+rSlot, slotTopC) CCW over top to left (-rSlot, slotTopC)
	const topSteps = 12
	for i := 0; i <= topSteps; i++ {
		ang := float64(i) * math.Pi / float64(topSteps) // 0 .. Pi
		pts = append(pts, expogeom.Pt2D{
			X: cx + rSlot*math.Cos(ang),
			Y: slotTopC + rSlot*math.Sin(ang),
		})
	}
	// Left side down to bottom circle junction, then CCW around bottom circle to right junction
	startAng := 0.5*math.Pi + alpha
	endAng := 2.5*math.Pi - alpha
	const botSteps = 24
	for i := 0; i <= botSteps; i++ {
		ang := startAng + float64(i)*(endAng-startAng)/float64(botSteps)
		pts = append(pts, expogeom.Pt2D{
			X: cx + rBig*math.Cos(ang),
			Y: bigC + rBig*math.Sin(ang),
		})
	}
	return expogeom.EnsureCCW(pts)
}

func buildPolarLoopWithConvexVCutout(
	profile *expogeom.FrontLineProfile,
	shiftSteps float64,
	extraYScale float64,
	angleOffsetRad float64,
	scale float64,
	vDirRad float64,
	halfAngleDeg float64,
	vConvexity float64,
	shaftRadius float64,
) []expogeom.Pt2D {
	if halfAngleDeg <= 0 {
		halfAngleDeg = 9.0
	}
	delta := math.Max(1.0, math.Min(60.0, halfAngleDeg)) * math.Pi / 180.0
	convexity := math.Max(0.0, math.Min(0.30, vConvexity))
	maxApexHalfAng := 0.44 * math.Pi
	if delta < maxApexHalfAng {
		maxConv := 0.25 * math.Tan(maxApexHalfAng-delta)
		if convexity > maxConv {
			convexity = maxConv
		}
	} else {
		convexity = 0.0
	}

	evalR := func(phi float64) float64 {
		return profile.EvalYNorm(phi-angleOffsetRad, shiftSteps, extraYScale) * scale
	}

	phiLeft := vDirRad + delta
	phiRight := vDirRad + 2.0*math.Pi - delta

	rLeft := evalR(phiLeft)
	rRight := evalR(phiRight)
	pLeft := expogeom.Pt2D{X: rLeft * math.Cos(phiLeft), Y: rLeft * math.Sin(phiLeft)}
	pRight := expogeom.Pt2D{X: rRight * math.Cos(phiRight), Y: rRight * math.Sin(phiRight)}

	lenL := math.Max(1e-6, math.Hypot(pLeft.X, pLeft.Y))
	nxL, nyL := -pLeft.Y/lenL, pLeft.X/lenL

	lenR := math.Max(1e-6, math.Hypot(pRight.X, pRight.Y))
	nxR, nyR := pRight.Y/lenR, -pRight.X/lenR

	clampInsideBorder := func(x, y, t float64) expogeom.Pt2D {
		if t > 1e-4 && t < 0.999 {
			r := math.Hypot(x, y)
			ang := math.Atan2(y, x)
			rLim := evalR(ang) - 0.1
			if rLim > 0.5 && r > rLim {
				x *= rLim / r
				y *= rLim / r
			}
		}
		return expogeom.Pt2D{X: x, Y: y}
	}

	armLeft := func(t float64) expogeom.Pt2D {
		bow := convexity * lenL * 4.0 * t * (1.0 - t)
		return clampInsideBorder(t*pLeft.X+bow*nxL, t*pLeft.Y+bow*nyL, t)
	}
	armRight := func(t float64) expogeom.Pt2D {
		bow := convexity * lenR * 4.0 * t * (1.0 - t)
		return clampInsideBorder(t*pRight.X+bow*nxR, t*pRight.Y+bow*nyR, t)
	}

	const numBorder = 224
	const armSteps = 28
	pts := make([]expogeom.Pt2D, 0, numBorder+2*armSteps+40)

	// 1. Solid outer border of the plate from left V-tip CCW around to right V-tip
	for i := 0; i <= numBorder; i++ {
		phi := phiLeft + (float64(i)/float64(numBorder))*(phiRight-phiLeft)
		r := evalR(phi)
		pts = append(pts, expogeom.Pt2D{
			X: r * math.Cos(phi),
			Y: r * math.Sin(phi),
		})
	}

	// 2. Slight convex curved V from right border tip inward to center (0,0) and outward to left border tip
	if shaftRadius <= 0.15 || shaftRadius >= 0.65*math.Min(lenL, lenR) {
		for k := armSteps - 1; k >= 1; k-- {
			pts = append(pts, armRight(float64(k)/float64(armSteps)))
		}
		pts = append(pts, expogeom.Pt2D{X: 0, Y: 0})
		for k := 1; k < armSteps; k++ {
			pts = append(pts, armLeft(float64(k)/float64(armSteps)))
		}
	} else {
		findArmShaftT := func(evalArm func(float64) expogeom.Pt2D) float64 {
			lo, hi := 0.0, 1.0
			for range 20 {
				mid := 0.5 * (lo + hi)
				p := evalArm(mid)
				if math.Hypot(p.X, p.Y) < shaftRadius {
					lo = mid
				} else {
					hi = mid
				}
			}
			return 0.5 * (lo + hi)
		}
		tR := findArmShaftT(armRight)
		tL := findArmShaftT(armLeft)

		for k := armSteps - 1; k >= 1; k-- {
			t := tR + (float64(k)/float64(armSteps))*(1.0-tR)
			pts = append(pts, armRight(t))
		}

		qR := armRight(tR)
		qL := armLeft(tL)
		angR := math.Atan2(qR.Y, qR.X)
		angL := math.Atan2(qL.Y, qL.X)
		for angL >= angR {
			angL -= 2.0 * math.Pi
		}
		const shaftSteps = 32
		for s := 0; s <= shaftSteps; s++ {
			a := angR + (float64(s)/float64(shaftSteps))*(angL-angR)
			pts = append(pts, expogeom.Pt2D{
				X: shaftRadius * math.Cos(a),
				Y: shaftRadius * math.Sin(a),
			})
		}

		for k := 1; k < armSteps; k++ {
			t := tL + (float64(k)/float64(armSteps))*(1.0-tL)
			pts = append(pts, armLeft(t))
		}
	}

	return expogeom.EnsureCCW(pts)
}

func computeClockContours(plant *models.PlantAbstract) *clockBuiltContours {
	if plant == nil || plant.ClockAbstract == nil {
		return nil
	}
	ca := plant.ClockAbstract
	profile := expogeom.ExtractFrontLineProfile(plant, ca.RadialRepetitions, ca.IsReverseChirality)
	if profile == nil {
		return nil
	}

	scale := math.Max(ca.Scale, 10.0)
	minutePlateScale := ca.MinutePlateScale
	if minutePlateScale <= 0.0 {
		minutePlateScale = 1.0
	}
	minutePlateScale = math.Max(1.0, math.Min(1.4, minutePlateScale))
	minuteScale := scale * minutePlateScale
	extraSpace := math.Max(ca.ExtentExtraSpace, 1.0)
	zeroRad := ca.ZeroHourAngle * math.Pi

	minMod := math.Mod(ca.Minute, 60.0)
	if minMod < 0 {
		minMod += 60.0
	}
	totalHours := math.Mod(ca.Hour+minMod/60.0, 12.0)
	if totalHours < 0 {
		totalHours += 12.0
	}

	hourRot := -2.0 * math.Pi * (totalHours / 12.0)
	minRot := -2.0 * math.Pi * (minMod / 60.0)

	outerLoop := profile.BuildClosedPolarLoop(240, 2.0, extraSpace, zeroRad, scale, nil)

	var minutesLoop, hoursLoop []expogeom.Pt2D
	var outerHoles, minutesHoles, hoursHoles [][]expogeom.Pt2D

	if ca.ShaftRadius > 0.15 {
		shaft := expogeom.MakeCircleLoop(0, 0, ca.ShaftRadius, 36)
		if len(shaft) >= 3 {
			outerHoles = append(outerHoles, shaft)
			if !ca.HasCurvedVCutout {
				minutesHoles = append(minutesHoles, shaft)
				hoursHoles = append(hoursHoles, shaft)
			}
		}
	}

	if ca.HasHangingKeyhole && ca.HangingBumpTipY > ca.ShaftRadius+ca.HangingBumpDiamMM+2.0 {
		kh := makeKeyholeLoop(0, ca.HangingBumpTipY, ca.HangingBumpDiamMM)
		if len(kh) >= 3 {
			outerHoles = append(outerHoles, kh)
		}
	}

	if ca.HasCurvedVCutout {
		minutesLoop = buildPolarLoopWithConvexVCutout(
			profile, 1.0, 1.0, zeroRad+minRot, minuteScale,
			0.5*math.Pi+minRot, ca.VCutoutHalfAngleDeg, ca.VCutoutConvexity, ca.ShaftRadius,
		)
		hoursLoop = buildPolarLoopWithConvexVCutout(
			profile, 0.0, 1.0, zeroRad+hourRot, scale,
			0.5*math.Pi+hourRot, ca.VCutoutHalfAngleDeg, ca.VCutoutConvexity, ca.ShaftRadius,
		)
	} else {
		minutesLoop = profile.BuildClosedPolarLoop(240, 1.0, 1.0, zeroRad+minRot, minuteScale, nil)
		hoursLoop = profile.BuildClosedPolarLoop(240, 0.0, 1.0, zeroRad+hourRot, scale, nil)

		if ca.MinuteHoleRadius > 0.002 {
			mx := -ca.MinuteHoleRadialPos * minuteScale * math.Sin(minRot)
			my := ca.MinuteHoleRadialPos * minuteScale * math.Cos(minRot)
			mHole := expogeom.MakeCircleLoop(mx, my, ca.MinuteHoleRadius*minuteScale, 40)
			if len(mHole) >= 3 && ca.MinuteHoleRadialPos*minuteScale-ca.MinuteHoleRadius*minuteScale > ca.ShaftRadius+0.5 {
				minutesHoles = append(minutesHoles, mHole)
			}
		}

		if ca.HourHoleRadius > 0.002 {
			hx := -ca.HourHoleRadialPos * scale * math.Sin(hourRot)
			hy := ca.HourHoleRadialPos * scale * math.Cos(hourRot)
			hHole := expogeom.MakeCircleLoop(hx, hy, ca.HourHoleRadius*scale, 44)
			if len(hHole) >= 3 && ca.HourHoleRadialPos*scale-ca.HourHoleRadius*scale > ca.ShaftRadius+0.5 {
				hoursHoles = append(hoursHoles, hHole)
			}
		}
	}

	minY := math.MaxFloat64
	maxR := 50.0
	for _, loop := range [][]expogeom.Pt2D{outerLoop, minutesLoop, hoursLoop} {
		for _, p := range loop {
			if p.Y < minY {
				minY = p.Y
			}
			r := math.Hypot(p.X, p.Y)
			if r > maxR {
				maxR = r
			}
		}
	}
	yLift := 30.0 - minY

	return &clockBuiltContours{
		outerLoop:    outerLoop,
		outerHoles:   outerHoles,
		minutesLoop:  minutesLoop,
		minutesHoles: minutesHoles,
		hoursLoop:    hoursLoop,
		hoursHoles:   hoursHoles,
		plateThick:   math.Max(ca.PlateThickness, 0.5),
		layerGap:     math.Max(ca.LayerSpacing, 0.0),
		yLift:        yLift,
		maxRadius:    maxR,
	}
}

func buildClockGeometries(stage3d *threejs.Stage, c *clockBuiltContours) (outerGeom, minutesGeom, hoursGeom *threejs.BufferGeometry) {
	outerGeom = (&threejs.BufferGeometry{Name: "Clock Outer Disc Geom"}).Stage(stage3d)
	minutesGeom = (&threejs.BufferGeometry{Name: "Clock Minutes Disc Geom"}).Stage(stage3d)
	hoursGeom = (&threejs.BufferGeometry{Name: "Clock Hours Disc Geom"}).Stage(stage3d)

	z0 := 0.0
	z1 := c.plateThick
	z2 := c.plateThick + c.layerGap
	z3 := 2.0*c.plateThick + c.layerGap
	z4 := 2.0*(c.plateThick + c.layerGap)
	z5 := 3.0*c.plateThick + 2.0*c.layerGap

	expogeom.AppendExtrudedXYPlate(stage3d, outerGeom, "OuterDisc", c.outerLoop, c.outerHoles, z0, z1, c.yLift)
	expogeom.AppendExtrudedXYPlate(stage3d, minutesGeom, "MinutesDisc", c.minutesLoop, c.minutesHoles, z2, z3, c.yLift)
	expogeom.AppendExtrudedXYPlate(stage3d, hoursGeom, "HoursDisc", c.hoursLoop, c.hoursHoles, z4, z5, c.yLift)
	return
}

func GenerateClockOBJ(_ *models.Stager, plant *models.PlantAbstract) string {
	c := computeClockContours(plant)
	if c == nil {
		return ""
	}
	tmpStage := threejs.NewStage("")
	outerG, minG, hrG := buildClockGeometries(tmpStage, c)
	return expogeom.WriteOBJ(
		fmt.Sprintf("Clock %s (units: mm)", plant.Name),
		[]expogeom.NamedGeomPart{
			{Name: "Clock_Outer_Disc", Geom: outerG},
			{Name: "Clock_Minutes_Disc", Geom: minG},
			{Name: "Clock_Hours_Disc", Geom: hrG},
		},
	)
}

func GenerateClockSTL(_ *models.Stager, plant *models.PlantAbstract) string {
	c := computeClockContours(plant)
	if c == nil {
		return ""
	}
	tmpStage := threejs.NewStage("")
	outerG, minG, hrG := buildClockGeometries(tmpStage, c)
	return expogeom.WriteSTL("Phylla_Clock", []*threejs.BufferGeometry{outerG, minG, hrG})
}

func translateLoop(loop []expogeom.Pt2D, dx, dy float64) []expogeom.Pt2D {
	out := make([]expogeom.Pt2D, len(loop))
	for i, p := range loop {
		out[i] = expogeom.Pt2D{X: p.X + dx, Y: p.Y + dy}
	}
	return out
}

func GenerateClock2DDXF(_ *models.Stager, plant *models.PlantAbstract) string {
	c := computeClockContours(plant)
	if c == nil {
		return ""
	}
	stepX := c.maxRadius * 2.35

	outerLoops := [][]expogeom.Pt2D{c.outerLoop}
	for _, h := range expogeom.ClipHolesStrictlyInside(expogeom.EnsureCCW(c.outerLoop), c.outerHoles, 0.2) {
		outerLoops = append(outerLoops, h)
	}

	minLoops := [][]expogeom.Pt2D{translateLoop(c.minutesLoop, stepX, 0)}
	for _, h := range expogeom.ClipHolesStrictlyInside(expogeom.EnsureCCW(c.minutesLoop), c.minutesHoles, 0.2) {
		minLoops = append(minLoops, translateLoop(h, stepX, 0))
	}

	hrLoops := [][]expogeom.Pt2D{translateLoop(c.hoursLoop, 2.0*stepX, 0)}
	for _, h := range expogeom.ClipHolesStrictlyInside(expogeom.EnsureCCW(c.hoursLoop), c.hoursHoles, 0.2) {
		hrLoops = append(hrLoops, translateLoop(h, 2.0*stepX, 0))
	}

	return expogeom.Write2DDXF([]expogeom.DXFLayerLoops{
		{LayerName: "CLOCK_OUTER_DISC", ColorACI: 4, Loops: outerLoops},
		{LayerName: "CLOCK_MINUTES_DISC", ColorACI: 5, Loops: minLoops},
		{LayerName: "CLOCK_HOURS_DISC", ColorACI: 3, Loops: hrLoops},
	})
}
