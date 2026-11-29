package expogeom

import (
	"math"
	"sort"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

type Pt2D struct {
	X, Y float64
}

func Dist2D(a, b Pt2D) float64 {
	return math.Hypot(b.X-a.X, b.Y-a.Y)
}

func Lerp2D(a, b Pt2D, t float64) Pt2D {
	return Pt2D{
		X: a.X + t*(b.X-a.X),
		Y: a.Y + t*(b.Y-a.Y),
	}
}

// FrontLineProfile stores one periodic dimensionless 1D phyllotactic front line
// calibrated to expo.ghx's unit lattice (where one rhombus side = sqrt(2)).
type FrontLineProfile struct {
	RadialReps    int
	SamplesPerRep int     // angular samples per repetition
	BaseY         []float64 // dimensionless base radius y_0(u) >= ~0.707 over u in [0, 1)
	DeltaThetaRep float64 // angular shift per growth step within one repetition (radians)
	DeltaYNorm    float64 // dimensionless radial rise per growth step
}

func ExtractFrontLineProfile(plant *models.PlantAbstract, radialRepetitions int, reverseChirality bool) *FrontLineProfile {
	if plant == nil || plant.StartArcShapeGrid == nil || len(plant.StartArcShapeGrid.StartArcShapes) == 0 {
		return nil
	}
	if radialRepetitions < 1 {
		radialRepetitions = 1
	}

	circumference := 10.0
	if plant.RhombusStuff != nil && plant.RhombusStuff.PlantCircumferenceShape != nil && plant.RhombusStuff.PlantCircumferenceShape.Length > 0 {
		circumference = plant.RhombusStuff.PlantCircumferenceShape.Length
	} else if pGrid := plant.PerpendicularVectorGrid; pGrid != nil && len(pGrid.PerpendicularVectors) > 1 {
		first := pGrid.PerpendicularVectors[0]
		last := pGrid.PerpendicularVectors[len(pGrid.PerpendicularVectors)-1]
		circumference = last.StartX - first.StartX
	}
	if circumference <= 1e-6 {
		circumference = 10.0
	}

	sideLen := plant.RhombusSideLength
	if sideLen <= 1e-6 {
		sideLen = 100.0
	}
	// In expo.ghx (G=1.0), unit grid rotated 45 deg and scaled by sqrt(3) has rhombus side = sqrt(2).
	unitLen := sideLen / math.Sqrt2

	type sampleXY struct {
		x, y float64
	}
	var rawPts []sampleXY

	appendArc := func(x1, y1, x2, y2, r float64, sweepFlag, largeArcFlag bool) {
		dx := x2 - x1
		dy := y2 - y1
		d := math.Hypot(dx, dy)
		if d < 1e-9 {
			return
		}
		if r < d/2.0 {
			r = d / 2.0
		}
		h := math.Sqrt(math.Max(0.0, r*r-(d*d)/4.0))
		var cx, cy float64
		if sweepFlag != largeArcFlag {
			cx = (x1+x2)/2.0 - h*dy/d
			cy = (y1+y2)/2.0 + h*dx/d
		} else {
			cx = (x1+x2)/2.0 + h*dy/d
			cy = (y1+y2)/2.0 - h*dx/d
		}
		startA := math.Atan2(y1-cy, x1-cx)
		endA := math.Atan2(y2-cy, x2-cx)
		if sweepFlag {
			for endA < startA {
				endA += 2 * math.Pi
			}
		} else {
			for endA > startA {
				endA -= 2 * math.Pi
			}
		}
		const steps = 48
		for i := 0; i <= steps; i++ {
			if i == 0 && len(rawPts) > 0 {
				continue
			}
			t := float64(i) / float64(steps)
			a := startA + t*(endA-startA)
			rawPts = append(rawPts, sampleXY{
				x: cx + r*math.Cos(a),
				y: cy + r*math.Sin(a),
			})
		}
	}

	startArcs := plant.StartArcShapeGrid.StartArcShapes
	var endArcs []*models.EndArcShape
	if plant.EndArcShapeGrid != nil {
		endArcs = plant.EndArcShapeGrid.EndArcShapes
	}
	for i := range startArcs {
		sa := startArcs[i]
		appendArc(sa.StartX, sa.StartY, sa.EndX, sa.EndY, sa.RadiusX, !sa.SweepFlag, sa.LargeArcFlag)
		if i < len(endArcs) {
			ea := endArcs[i]
			appendArc(ea.EndX, ea.EndY, ea.StartX, ea.StartY, ea.RadiusX, ea.SweepFlag, ea.LargeArcFlag)
		}
	}
	if len(rawPts) < 4 {
		return nil
	}

	// Normalize x into [0, 1) and sort monotonically.
	type normSample struct {
		u, y float64
	}
	norm := make([]normSample, 0, len(rawPts))
	minY := math.MaxFloat64
	for _, p := range rawPts {
		if p.y < minY {
			minY = p.y
		}
	}
	for _, p := range rawPts {
		u := math.Mod(p.x/circumference, 1.0)
		if u < 0 {
			u += 1.0
		}
		if reverseChirality {
			u = 1.0 - u
			if u >= 1.0 {
				u = 0.0
			}
		}
		norm = append(norm, normSample{
			u: u,
			y: 1.0/math.Sqrt2 + (p.y-minY)/unitLen,
		})
	}
	sort.Slice(norm, func(i, j int) bool { return norm[i].u < norm[j].u })

	// Deduplicate close u values
	dedup := make([]normSample, 0, len(norm)+2)
	for _, s := range norm {
		if len(dedup) == 0 || s.u-dedup[len(dedup)-1].u > 1e-6 {
			dedup = append(dedup, s)
		}
	}
	if len(dedup) < 3 {
		return nil
	}

	// Periodic wraparound sentinel points
	first := dedup[0]
	last := dedup[len(dedup)-1]
	wrapped := make([]normSample, 0, len(dedup)+2)
	wrapped = append(wrapped, normSample{u: last.u - 1.0, y: last.y})
	wrapped = append(wrapped, dedup...)
	wrapped = append(wrapped, normSample{u: first.u + 1.0, y: first.y})

	const samplesPerRep = 240
	baseY := make([]float64, samplesPerRep)
	idx := 0
	for k := range samplesPerRep {
		u := float64(k) / float64(samplesPerRep)
		for idx < len(wrapped)-2 && wrapped[idx+1].u < u {
			idx++
		}
		du := wrapped[idx+1].u - wrapped[idx].u
		t := 0.0
		if du > 1e-12 {
			t = (u - wrapped[idx].u) / du
		}
		baseY[k] = wrapped[idx].y + t*(wrapped[idx+1].y-wrapped[idx].y)
	}

	var gx, gy float64
	if plant.GrowthVectorShape != nil {
		gx = plant.GrowthVectorShape.X
		gy = math.Abs(plant.GrowthVectorShape.Y)
	}
	if gy <= 1e-6 {
		gy = 0.35 * sideLen
	}

	chiralitySign := 1.0
	if reverseChirality {
		chiralitySign = -1.0
	}
	deltaTheta := chiralitySign * (gx / circumference) * (2.0 * math.Pi / float64(radialRepetitions))
	deltaYNorm := gy / unitLen

	return &FrontLineProfile{
		RadialReps:    radialRepetitions,
		SamplesPerRep: samplesPerRep,
		BaseY:         baseY,
		DeltaThetaRep: deltaTheta,
		DeltaYNorm:    deltaYNorm,
	}
}

// EvalYNorm evaluates the periodic dimensionless front line at arbitrary angle theta (radians)
// for stack level shiftSteps (can be fractional or integer) and extra Y scale factor.
func (p *FrontLineProfile) EvalYNorm(theta float64, shiftSteps float64, extraYScale float64) float64 {
	if p == nil || len(p.BaseY) == 0 {
		return 1.0
	}
	if extraYScale <= 0 {
		extraYScale = 1.0
	}
	periodRad := 2.0 * math.Pi / float64(p.RadialReps)
	localA := math.Mod(theta-shiftSteps*p.DeltaThetaRep, periodRad)
	if localA < 0 {
		localA += periodRad
	}
	u := localA / periodRad
	f := u * float64(p.SamplesPerRep)
	i0 := int(math.Floor(f)) % p.SamplesPerRep
	i1 := (i0 + 1) % p.SamplesPerRep
	t := f - math.Floor(f)
	y0 := p.BaseY[i0]*(1.0-t) + p.BaseY[i1]*t
	return y0 + shiftSteps*p.DeltaYNorm*extraYScale
}

// BuildClosedPolarLoop samples a 360-degree closed CCW 2D loop (no duplicate end vertex)
// applying an optional radial mapping function mapR (if nil, identity).
func (p *FrontLineProfile) BuildClosedPolarLoop(
	numPoints int,
	shiftSteps float64,
	extraYScale float64,
	angleOffsetRad float64,
	scale float64,
	mapR func(yNorm float64) float64,
) []Pt2D {
	if numPoints < 24 {
		numPoints = 24
	}
	out := make([]Pt2D, numPoints)
	for i := range numPoints {
		theta := float64(i) * 2.0 * math.Pi / float64(numPoints)
		yNorm := p.EvalYNorm(theta, shiftSteps, extraYScale)
		r := yNorm
		if mapR != nil {
			r = mapR(yNorm)
		}
		r *= scale
		a := theta + angleOffsetRad
		out[i] = Pt2D{
			X: r * math.Cos(a),
			Y: r * math.Sin(a),
		}
	}
	return out
}
