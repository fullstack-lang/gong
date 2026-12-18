package vase_test

import (
	"embed"
	"math"
	"net/http"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/probe"
	threejs_vase "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/vase"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
)

func TestSuspensionVariableVerticalThickness2D3DExportsAndSliders(t *testing.T) {
	var emptyFS embed.FS
	mux := http.NewServeMux()
	stage := models.NewStage("test_suspension_variable_thickness")
	prb := probe.NewProbe(mux, emptyFS, emptyFS, true, stage)

	lib := (&models.Library{
		Name:              "Herbarium",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8.0,
	}).Stage(stage)

	plant := (&models.PlantAbstract{
		Name:               "Suspension Variable (2,3)",
		PlantType:          models.Suspension,
		CurrentView:        models.VIEW_SUSPENSION_3D,
		N:                  2,
		M:                  3,
		StackHeight:        12,
		RhombusInsideAngle: 146.0,
		RhombusSideLength:  95.0,
		IsSelected:         true,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, plant)

	vase := (&models.TubeVaseAbstract{
		Name:                           "Suspension Variable (2,3)-TubeVaseAbstract",
		RibbonVerticalScale:            1.0,
		RelativeVerticalThickness:      0.14,
		RelativeRadialThickness:        0.04,
		RelativeCuttedStackFloorHeight: 0.0,
		RelativeRotatedTorusSeparation: 0.0,
		RotationRatio:                  1.0,
		RadialRepetitions:              1,
		Transparency:                   0.0,
		ColorCombination:               6,
		VoidLampIntensity:              1.25,
		VoidLampDiameter:               1.22,
	}).Stage(stage)
	plant.TubeVaseAbstract = vase

	updater := threejs_vase.NewThreeJSStageUpdater()
	stager := models.NewStager(mux, stage, prb, "", updater, nil, nil, nil)
	stager.SetCurrentPlant(plant)

	if len(plant.TubeVase3DDiagrams) == 0 {
		t.Fatalf("expected TubeVase3DDiagram created by semantic enforcement")
	}
	diag3D := plant.TubeVase3DDiagrams[0]
	diag3D.IsChecked = true
	diag3D.IsHiddenTorusStackShape = true
	diag3D.IsHiddenVerticalTorusStackShape = true
	diag3D.IsHiddenPartiallyRotatedTorusShape = true
	diag3D.IsHiddenStackOfPartiallyRotatedTorusShape = false
	diag3D.IsHiddenVoidLamps3DShape = false
	stage.Commit()

	// 1. Defaults check: HasVariableVerticalThickness is false initially, seed & variation initialized
	if vase.HasVariableVerticalThickness {
		t.Fatalf("expected HasVariableVerticalThickness=false by default")
	}
	if vase.VerticalThicknessRandomSeed != models.DefaultTubeVaseVerticalThicknessRandomSeed {
		t.Fatalf("expected default VerticalThicknessRandomSeed=%d, got %d",
			models.DefaultTubeVaseVerticalThicknessRandomSeed, vase.VerticalThicknessRandomSeed)
	}
	if math.Abs(vase.VerticalThicknessVariation-models.DefaultTubeVaseVerticalThicknessVariation) > 1e-9 {
		t.Fatalf("expected default VerticalThicknessVariation=%.2f, got %.4f",
			models.DefaultTubeVaseVerticalThicknessVariation, vase.VerticalThicknessVariation)
	}

	// Verify UI sliders when unchecked: "Variable Thickness" checkbox exists, child sliders hidden
	stager.UxSlider()
	fg := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0]
	hasVarCheckBox := false
	hasVarSlider := false
	hasSeedSlider := false
	for _, div := range fg.FormDivs {
		for _, cb := range div.CheckBoxs {
			if cb.Name == "Variable Thickness" {
				hasVarCheckBox = true
			}
		}
		for _, ff := range div.FormFields {
			if ff.Name == "Thickness Variation" {
				hasVarSlider = true
			}
			if ff.Name == "Random Seed" {
				hasSeedSlider = true
			}
		}
	}
	if !hasVarCheckBox {
		t.Fatalf("expected 'Variable Thickness' checkbox in Suspension Vase Core sliders")
	}
	if hasVarSlider || hasSeedSlider {
		t.Fatalf("did not expect Thickness Variation (%v) or Random Seed (%v) sliders while unchecked", hasVarSlider, hasSeedSlider)
	}

	// 2. Enable Variable Thickness and verify child sliders appear & sliding Variation to 0.0 is preserved
	vase.HasVariableVerticalThickness = true
	vase.VerticalThicknessVariation = 0.0
	stage.Commit()
	if vase.VerticalThicknessVariation != 0.0 {
		t.Fatalf("sliding VerticalThicknessVariation to 0.0 must not snap back in enforceDefaultValues, got %.4f",
			vase.VerticalThicknessVariation)
	}

	vase.VerticalThicknessVariation = 0.65
	vase.VerticalThicknessRandomSeed = 42
	stage.Commit()
	stager.UxSlider()

	fgChecked := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0]
	for _, div := range fgChecked.FormDivs {
		for _, ff := range div.FormFields {
			if ff.Name == "Thickness Variation" {
				hasVarSlider = true
			}
			if ff.Name == "Random Seed" {
				hasSeedSlider = true
			}
		}
	}
	if !hasVarSlider || !hasSeedSlider {
		t.Fatalf("expected Thickness Variation (%v) and Random Seed (%v) sliders when Variable Thickness is checked",
			hasVarSlider, hasSeedSlider)
	}

	// 3. Verify per-ring thicknesses vary deterministically and change with RandomSeed
	ringTs := models.ComputeTubeVaseRingVerticalThicknesses(plant)
	if len(ringTs) != plant.StackHeight {
		t.Fatalf("expected %d ring thicknesses, got %d", plant.StackHeight, len(ringTs))
	}
	baseT := vase.RelativeVerticalThickness * plant.RhombusSideLength
	minT, maxT := math.MaxFloat64, -math.MaxFloat64
	for h, th := range ringTs {
		if th < baseT*models.MinTubeVaseThicknessFactor-1e-6 || th > baseT*(1.0+vase.VerticalThicknessVariation)+1e-6 {
			t.Fatalf("ring %d thickness %.4f out of expected range [%.4f, %.4f]",
				h, th, baseT*models.MinTubeVaseThicknessFactor, baseT*(1.0+vase.VerticalThicknessVariation))
		}
		minT = math.Min(minT, th)
		maxT = math.Max(maxT, th)
	}
	if maxT-minT < 0.35*baseT {
		t.Fatalf("expected substantial thickness spread across %d rings, got min=%.3f max=%.3f (base=%.3f)",
			plant.StackHeight, minT, maxT, baseT)
	}

	vase.VerticalThicknessRandomSeed = 77
	ringTsSeed77 := models.ComputeTubeVaseRingVerticalThicknesses(plant)
	diffSeedCount := 0
	for h := range ringTs {
		if math.Abs(ringTs[h]-ringTsSeed77[h]) > 1e-4 {
			diffSeedCount++
		}
	}
	if diffSeedCount < plant.StackHeight/2 {
		t.Fatalf("expected changing RandomSeed 42->77 to change ring thicknesses, only %d/%d differed",
			diffSeedCount, plant.StackHeight)
	}
	vase.VerticalThicknessRandomSeed = 42
	stage.Commit()

	// 4. Verify 2D Level: StackOfRotatedGrowthCurve2DRibbon & PartiallyGrowthCurve2DRibbon reflect per-ring thicknesses
	pGrid := plant.PerpendicularVectorGrid
	if pGrid == nil || len(pGrid.PerpendicularVectors) < 2 {
		t.Fatalf("expected PerpendicularVectorGrid with >= 2 vectors")
	}
	expectedLen := len(pGrid.PerpendicularVectors) - 1
	v0 := pGrid.PerpendicularVectors[0]
	uvx := v0.EndX - v0.StartX
	uvy := v0.EndY - v0.StartY
	uvLen := math.Hypot(uvx, uvy)
	uvx, uvy = uvx/uvLen, uvy/uvLen

	rotRibbon := vase.StackOfRotatedGrowthCurve2DRibbon
	if rotRibbon == nil || len(rotRibbon.StackRotatedGrowthCurve2DRibbonStartShapes) != plant.StackHeight*expectedLen {
		t.Fatalf("expected %d 2D rotated ribbon start shapes, got %v",
			plant.StackHeight*expectedLen, rotRibbon)
	}
	for h := range plant.StackHeight {
		s := rotRibbon.StackRotatedGrowthCurve2DRibbonStartShapes[h*expectedLen]
		measured2DThick := math.Hypot(s.TopStartX-s.BottomStartX, s.TopStartY-s.BottomStartY)
		if math.Abs(measured2DThick-ringTs[h]) > 1e-3 {
			t.Fatalf("2D rotated ribbon ring %d: expected thickness %.4f, got %.4f", h, ringTs[h], measured2DThick)
		}
	}

	partRibbon := vase.PartiallyGrowthCurve2DRibbon
	if partRibbon == nil || len(partRibbon.PartiallyGrowthCurve2DRibbonStartShapes) != expectedLen {
		t.Fatalf("expected %d PartiallyGrowthCurve2DRibbon start shapes", expectedLen)
	}
	ps0 := partRibbon.PartiallyGrowthCurve2DRibbonStartShapes[0]
	partThick := math.Hypot(ps0.TopStartX-ps0.BottomStartX, ps0.TopStartY-ps0.BottomStartY)
	if math.Abs(partThick-ringTs[1]) > 1e-3 {
		t.Fatalf("2D PartiallyGrowthCurve2DRibbon: expected Ring 1 thickness %.4f, got %.4f", ringTs[1], partThick)
	}

	// 5. Verify 3D resampled ring curves, exact non-penetrating contact across all stacked layers, and Void Lamps
	globalR, _, ringBots, ringTops, ok := models.ComputeTubeVaseResampledRingCurves(plant)
	if !ok || len(ringBots) != plant.StackHeight || len(ringTops) != plant.StackHeight {
		t.Fatalf("expected %d resampled 3D ring curve pairs, ok=%v len=%d", plant.StackHeight, ok, len(ringBots))
	}
	for h := range plant.StackHeight {
		// At index 0 (start of arc), vertical span is ringTs[h] * uvy
		span0 := ringTops[h][0].Y - ringBots[h][0].Y
		wantSpan0 := ringTs[h] * uvy
		if math.Abs(span0-wantSpan0) > 0.15 {
			t.Fatalf("3D ring %d vertical span at angle 0: got %.4f, want ~%.4f", h, span0, wantSpan0)
		}
	}

	layerConfigs := models.ComputeTubeVaseActiveLayerConfigs(plant, diag3D, globalR)
	if len(layerConfigs) != plant.StackHeight {
		t.Fatalf("expected %d layerConfigs, got %d", plant.StackHeight, len(layerConfigs))
	}

	// Verify non-penetration & tangential contact between consecutive 3D rings
	nPts := len(ringBots[0]) - 1
	evalYAtTheta := func(pts []float64, theta, thetaOff, dy float64) float64 {
		rel := math.Mod(theta-thetaOff, 2.0*math.Pi)
		if rel < 0 {
			rel += 2.0 * math.Pi
		}
		f := (rel / (2.0 * math.Pi)) * float64(nPts)
		i0 := int(math.Floor(f)) % nPts
		i1 := (i0 + 1) % nPts
		frac := f - math.Floor(f)
		return (1.0-frac)*pts[i0] + frac*pts[i1] + dy
	}
	extractY := func(h int, isTop bool) []float64 {
		src := ringBots[h]
		if isTop {
			src = ringTops[h]
		}
		ys := make([]float64, nPts)
		for i := range nPts {
			ys[i] = src[i].Y
		}
		return ys
	}
	for h := 0; h < len(layerConfigs)-1; h++ {
		topLow := extractY(h, true)
		botHigh := extractY(h+1, false)
		minGap := math.MaxFloat64
		for s := range 720 {
			th := 2.0 * math.Pi * float64(s) / 720.0
			yL := evalYAtTheta(topLow, th, layerConfigs[h].ThetaOffset, layerConfigs[h].DY)
			yH := evalYAtTheta(botHigh, th, layerConfigs[h+1].ThetaOffset, layerConfigs[h+1].DY)
			minGap = math.Min(minGap, yH-yL)
		}
		if math.Abs(minGap) > 0.15 {
			t.Fatalf("3D contact gap between ring %d and ring %d: expected ~0.00 mm tangential contact, got minGap=%.4f mm",
				h, h+1, minGap)
		}
	}

	lamps := models.ComputeTubeVaseVoidLamps(plant, diag3D)
	if len(lamps) == 0 {
		t.Fatalf("expected phyllotactic void lamps between variable-thickness suspension rings")
	}
	for i, vl := range lamps {
		if vl.CenterRadius > vl.InnerRadius+1e-6 || vl.SphereRadius <= 0 {
			t.Fatalf("void lamp %d invalid placement: CenterRadius=%.3f InnerRadius=%.3f SphereRadius=%.3f",
				i, vl.CenterRadius, vl.InnerRadius, vl.SphereRadius)
		}
	}

	// 6. Verify Blender Suspension, Gallery Suspension, and STL exports include per-ring curves
	pySusp := models.GenerateTubeVaseSuspensionBlenderPy(plant)
	if !strings.Contains(pySusp, "RING_BOTTOMS = [\n    [") || !strings.Contains(pySusp, "RING_TOPS = [\n    [") {
		t.Fatalf("expected populated RING_BOTTOMS and RING_TOPS in Suspension Blender script")
	}
	var gallerySB strings.Builder
	if !models.WritePyGallerySuspensionData(&gallerySB, plant) {
		t.Fatalf("expected WritePyGallerySuspensionData to succeed")
	}
	if !strings.Contains(gallerySB.String(), "SUSP_RING_BOTTOMS = [\n    [") || !strings.Contains(gallerySB.String(), "SUSP_RING_TOPS = [\n    [") {
		t.Fatalf("expected populated SUSP_RING_BOTTOMS and SUSP_RING_TOPS in Gallery Suspension data")
	}
	stlAll := models.GenerateSTLWithPart(plant, models.STLExportAll)
	if !strings.Contains(stlAll, "facet normal") {
		t.Fatalf("expected valid STL facets for variable-thickness suspension")
	}

	// 7. Verify TelescopicStool does NOT expose Variable Thickness checkbox or activate variable thickness
	plant.PlantType = models.TelescopicStool
	plant.CurrentView = models.VIEW_TELESCOPIC_STOOL_3D
	stage.Commit()
	stager.UxSlider()
	if models.IsTubeVaseVariableVerticalThicknessActive(plant) {
		t.Fatalf("variable vertical thickness must not be active when PlantType is TelescopicStool")
	}
	fgTele := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0]
	for _, div := range fgTele.FormDivs {
		for _, cb := range div.CheckBoxs {
			if cb.Name == "Variable Thickness" {
				t.Fatalf("did not expect 'Variable Thickness' checkbox when PlantType is TelescopicStool")
			}
		}
	}

	// 8. Switch back to Suspension and disable HasVariableVerticalThickness -> verify uniform 2D thickness restored
	plant.PlantType = models.Suspension
	plant.CurrentView = models.VIEW_SUSPENSION_2D
	vase.HasVariableVerticalThickness = false
	stage.Commit()
	for h := range plant.StackHeight {
		s := vase.StackOfRotatedGrowthCurve2DRibbon.StackRotatedGrowthCurve2DRibbonStartShapes[h*expectedLen]
		measured2DThick := math.Hypot(s.TopStartX-s.BottomStartX, s.TopStartY-s.BottomStartY)
		if math.Abs(measured2DThick-baseT) > 1e-3 {
			t.Fatalf("after disabling variable thickness, ring %d 2D thickness %.4f != uniform %.4f", h, measured2DThick, baseT)
		}
	}
}

