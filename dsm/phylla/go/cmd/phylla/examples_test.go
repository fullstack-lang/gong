package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs_clock "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/clock"
	threejs_clocklegacy "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/clocklegacy"
	threejs_gallery "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/gallery"
	threejs_lowtable "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/lowtable"
	threejs_mirror "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/mirror"
	threejs_plant "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/plant"
	threejs_sofa "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/sofa"
	threejs_stool "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/stool"
	threejs_vase "github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/vase"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type phyllaExampleSpec struct {
	filename  string
	minPlants int
	builder   func(t *testing.T, stage *models.Stage)
}

func phyllaExampleSpecs() []phyllaExampleSpec {
	return []phyllaExampleSpec{
		{
			filename:  "simple_fibonacci_vase.go",
			minPlants: 1,
			builder:   buildSimpleFibonacciVase,
		},
		{
			filename:  "simple_telescopic_stool.go",
			minPlants: 1,
			builder:   buildSimpleTelescopicStool,
		},
		{
			filename:  "phyllotaxis_vessels_study.go",
			minPlants: 5,
			builder:   buildPhyllotaxisVesselsStudy,
		},
		{
			filename:  "parametric_luminaires_clocks.go",
			minPlants: 5,
			builder:   buildParametricLuminairesClocks,
		},
		{
			filename:  "museum_design_gallery.go",
			minPlants: 12,
			builder:   buildMuseumDesignGallery,
		},
	}
}

func newPhyllaStagerWithUpdaters(stack *level1stack.Level1Stack) *models.Stager {
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
		"",
		threejs_vase.NewThreeJSStageUpdater(),
		threejs_stool.NewStool3DStageUpdater(),
		threejs_clock.NewClock3DStageUpdater(),
		threejs_plant.NewPlant3DStageUpdater(),
	)
	stager.SetClockLegacy3DUpdater(threejs_clocklegacy.NewClockLegacy3DStageUpdater())
	stager.SetMirror3DUpdater(threejs_mirror.NewMirror3DStageUpdater())
	stager.SetTable3DUpdater(threejs_lowtable.NewTable3DStageUpdater())
	stager.SetSofa3DUpdater(threejs_sofa.NewSofa3DStageUpdater())
	stager.SetGalleryExporter(threejs_gallery.NewGalleryExporter())
	return stager
}

func loadBaselinePhyllaStage(t *testing.T, stage *models.Stage) {
	t.Helper()
	srcPath := filepath.Join("data", "stage.go")
	if err := stage.ParseAstFile(srcPath, true); err != nil {
		t.Fatalf("failed to parse baseline %s: %v", srcPath, err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()
}

func unstagePlantAndOwnedElements(stage *models.Stage, p *models.PlantAbstract) {
	if p == nil {
		return
	}
	if p.TubeVaseAbstract != nil {
		p.TubeVaseAbstract.Unstage(stage)
	}
	if p.StoolAbstract != nil {
		p.StoolAbstract.Unstage(stage.StoolStage)
	}
	if p.ClockLegacyAbstract != nil {
		p.ClockLegacyAbstract.Unstage(stage.ClocklegacyStage)
	}
	if p.ClockAbstract != nil {
		p.ClockAbstract.Unstage(stage.ClockStage)
	}
	if p.MirrorAbstract != nil {
		p.MirrorAbstract.Unstage(stage.MirrorStage)
	}
	if p.TableAbstract != nil {
		p.TableAbstract.Unstage(stage.LowtableStage)
	}
	if p.SofaAbstract != nil {
		p.SofaAbstract.Unstage(stage.SofaStage)
	}
	if p.MusicAbstract != nil {
		p.MusicAbstract.Unstage(stage.MusicStage)
	}
	for _, d := range p.Plant2DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.Plant3DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.Vase2DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.TubeVase3DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.Stool2DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.Stool3DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.ClockLegacy3DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.Clock2DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.Clock3DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.Mirror3DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.Table3DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	for _, d := range p.Sofa3DDiagrams {
		if d != nil {
			d.Unstage(stage)
		}
	}
	p.Unstage(stage)
}

func pruneStageToNamedPlants(stage *models.Stage, keepNames map[string]bool, selectedName string) {
	for _, p := range stage.GetInstancesSorted[*models.PlantAbstract]() {
		if !keepNames[p.Name] {
			unstagePlantAndOwnedElements(stage, p)
		} else {
			p.IsSelected = (p.Name == selectedName)
			// Clear checked flags on non-selected plants so enforceSingleSelectedPlant focuses cleanly on selectedName
			if !p.IsSelected {
				for _, d := range p.Plant2DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.Plant3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.Vase2DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.TubeVase3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.Stool2DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.Stool3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.ClockLegacy3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.Clock2DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.Clock3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.Mirror3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.Table3DDiagrams {
					d.IsChecked = false
				}
				for _, d := range p.Sofa3DDiagrams {
					d.IsChecked = false
				}
				if p.MusicAbstract != nil {
					p.MusicAbstract.IsChecked = false
				}
			}
		}
	}
	stage.Clean()
	stage.StoolStage.Clean()
	stage.ClocklegacyStage.Clean()
	stage.ClockStage.Clean()
	stage.MirrorStage.Clean()
	stage.LowtableStage.Clean()
	stage.SofaStage.Clean()
	stage.MusicStage.Clean()
}

// ---------------------------------------------------------------------------
// 1. Simple 1: Single Golden-Angle Fibonacci (8,13) Crystal Vase Study
// ---------------------------------------------------------------------------
func buildSimpleFibonacciVase(_ *testing.T, stage *models.Stage) {
	lib := (&models.Library{
		Name:              "Golden-Angle Fibonacci Vase Study",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8.0,
	}).Stage(stage)

	plant := (&models.PlantAbstract{
		Name:                             "Fibonacci (8,13) Crystal Vase",
		PlantType:                        models.VaseTrapeze,
		CurrentView:                      models.VIEW_VASE_TRAPEZE_3D,
		N:                                8,
		M:                                13,
		StackHeight:                      5,
		RhombusInsideAngle:               130.0,
		RhombusSideLength:                95.0,
		IsSelected:                       true,
		IsExpanded:                       true,
		IsPlant2DDiagramsNodeExpanded:    true,
		IsTubeVase3DDiagramsNodeExpanded: true,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, plant)

	vase := (&models.TubeVaseAbstract{
		Name:                         "Fibonacci (8,13) Crystal Vase-TubeVaseAbstract",
		Z_Ribbon:                     7.57,
		RibbonVerticalScale:          6.33,
		TopPlaneHeight:               0.65,
		BottomPlaneHeight:            0.15,
		BaseRingBottomPlaneHeight:    0.25,
		ProjectionAngle:              -14.90,
		BasePlateHeight:              0.26,
		CarvedOutTopRingsParameter:   0.22,
		BulbousStartTangentMagnitude: 7.79,
		BulbousEndAngle:              50.0,
		BulbousEndTangentMagnitude:   3.95,
		HasConstantThickness:         true,
		HasCurvedWall:                true,
		WallCurvature:                -0.15,
		HasLip:                       true,
		LipHeight:                    0.042,
		LipWidth:                     0.060,
		RelativeVerticalThickness:    0.08,
		RelativeRadialThickness:      0.01,
		RotationRatio:                1.0,
		RadialRepetitions:            1,
		Transparency:                 0.12,
		ColorCombination:             8,
		VoidLampIntensity:            1.0,
		VoidLampDiameter:             1.22,
		NbStepP1P2:                   10,
		HeightKey:                    50.0,
		WidthKey:                     30.0,
		RelativeKeySize:              0.20,
		MovieNbFrames:                1000,
	}).Stage(stage)
	plant.TubeVaseAbstract = vase

	cam := (&models.Rendered3DShape{
		Name:    "Fibonacci (8,13) Crystal Vase-TubeVase3DDiagram-Rendered3DShape",
		ViewX:   -1420.0,
		ViewY:   2150.0,
		ViewZ:   1850.0,
		TargetX: 0.0,
		TargetY: 980.0,
		TargetZ: 0.0,
		Fov:     50.0,
	}).Stage(stage)

	diag3D := (&models.TubeVase3DDiagram{
		Name:                                                  "Fibonacci (8,13) Crystal Vase-TubeVase3DDiagram",
		IsChecked:                                             true,
		IsExpanded:                                            true,
		IsHiddenTorusStackShape:                               true,
		IsHiddenVerticalTorusStackShape:                       true,
		IsHiddenPartiallyRotatedTorusShape:                    true,
		IsHiddenStackOfPartiallyRotatedTorusShape:             true,
		IsHiddenPointsAndLines3DShape:                         true,
		IsHiddenKeyHole3DShape:                                true,
		IsHiddenKey3DShape:                                    true,
		IsHiddenVolumeKey3DShape:                              true,
		IsHiddenTorusEdge3DShape:                              true,
		IsHiddenSampledPoints3DShape:                          true,
		IsHiddenOriginalPoints3DShape:                         true,
		IsHiddenAngle0Shape:                                   true,
		IsHiddenTiledFloor3DShape:                             false,
		IsHiddenTopCurvePlane1Shape:                           true,
		IsHiddenBottomCurvePlane1Shape:                        true,
		IsHiddenTopCurvePlane2Shape:                           true,
		IsHiddenBottomCurvePlane2Shape:                        true,
		IsHiddenCarvedOutTopCurvePlane1Shape:                  true,
		IsHiddenCarvedOutBottomCurvePlane1Shape:               true,
		IsHiddenVaseTrapezeRingShape:                          true,
		IsHiddenCarvedOutVaseTrapezeRingShape:                 true,
		IsHiddenStackOfRotatedCarvedOutVaseTrapezeRingsShape:  false,
		IsHiddenVaseTrapezeBasePlateShape:                     false,
		AmbientLightLevel:                                     0.35,
		CutoffAxis:                                            models.CutoffAxisX,
		Rendered3DShape:                                       cam,
	}).Stage(stage)
	plant.TubeVase3DDiagrams = append(plant.TubeVase3DDiagrams, diag3D)
}

// ---------------------------------------------------------------------------
// 2. Simple 2: Focused Parametric Telescopic Stool Study
// ---------------------------------------------------------------------------
func buildSimpleTelescopicStool(t *testing.T, stage *models.Stage) {
	loadBaselinePhyllaStage(t, stage)
	pruneStageToNamedPlants(stage, map[string]bool{
		"Telescopic stool": true,
	}, "Telescopic stool")

	for _, lib := range stage.GetInstancesSorted[*models.Library]() {
		if lib.IsRootLibrary {
			lib.Name = "Parametric Telescopic Stool Study"
			lib.IsExpanded = true
		}
	}
	for _, p := range stage.GetInstancesSorted[*models.PlantAbstract]() {
		if p.Name == "Telescopic stool" {
			p.IsSelected = true
			p.IsExpanded = true
			p.CurrentView = models.VIEW_TELESCOPIC_STOOL_3D
			for _, d := range p.TubeVase3DDiagrams {
				d.IsChecked = true
			}
		}
	}
}

// ---------------------------------------------------------------------------
// 3. Complex 1: Comparative Botanical & Ceramic Vessels Collection
//    Spans Fibonacci parastichy families (5,8), (8,13), and (13,21)
// ---------------------------------------------------------------------------
func buildPhyllotaxisVesselsStudy(_ *testing.T, stage *models.Stage) {
	root := (&models.Library{
		Name:              "Comparative Phyllotaxis Vessels & Botanical Study",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8.0,
	}).Stage(stage)

	botanicalLib := (&models.Library{
		Name:       "Botanical Spiral Specimens",
		IsExpanded: true,
	}).Stage(stage)
	botanicalLib.SetOwningLibrary(root)
	root.SubLibraries = append(root.SubLibraries, botanicalLib)

	vesselsLib := (&models.Library{
		Name:       "Crystal Vases & Terracotta Planters",
		IsExpanded: true,
	}).Stage(stage)
	vesselsLib.SetOwningLibrary(root)
	root.SubLibraries = append(root.SubLibraries, vesselsLib)

	// Specimen 1: Botanical (5,8)
	pBot58 := (&models.PlantAbstract{
		Name:               "Pine Cone Rosette (5,8)",
		PlantType:          models.Plant,
		CurrentView:        models.VIEW_PLANT_3D,
		N:                  5,
		M:                  8,
		StackHeight:        12,
		RhombusInsideAngle: 146.0,
		RhombusSideLength:  85.0,
	}).Stage(stage)
	pBot58.SetOwningLibrary(botanicalLib)
	botanicalLib.Plants = append(botanicalLib.Plants, pBot58)

	// Specimen 2: Botanical (13,21)
	pBot1321 := (&models.PlantAbstract{
		Name:               "Sunflower Capitulum (13,21)",
		PlantType:          models.Plant,
		CurrentView:        models.VIEW_PLANT_3D,
		N:                  13,
		M:                  21,
		StackHeight:        14,
		RhombusInsideAngle: 156.0,
		RhombusSideLength:  68.0,
	}).Stage(stage)
	pBot1321.SetOwningLibrary(botanicalLib)
	botanicalLib.Plants = append(botanicalLib.Plants, pBot1321)

	// Specimen 3: Terracotta Terrace Planter (5,8) — Selected
	pPot58 := (&models.PlantAbstract{
		Name:                             "Mediterranean Terracotta Planter (5,8)",
		PlantType:                        models.VaseTrapeze,
		CurrentView:                      models.VIEW_VASE_TRAPEZE_3D,
		N:                                5,
		M:                                8,
		StackHeight:                      5,
		RhombusInsideAngle:               130.0,
		RhombusSideLength:                110.0,
		IsSelected:                       true,
		IsExpanded:                       true,
		IsTubeVase3DDiagramsNodeExpanded: true,
	}).Stage(stage)
	pPot58.SetOwningLibrary(vesselsLib)
	vesselsLib.Plants = append(vesselsLib.Plants, pPot58)
	pPot58.TubeVaseAbstract = (&models.TubeVaseAbstract{
		Name:                         "Mediterranean Terracotta Planter (5,8)-TubeVaseAbstract",
		Z_Ribbon:                     7.57,
		RibbonVerticalScale:          6.33,
		TopPlaneHeight:               0.59,
		BottomPlaneHeight:            0.22,
		BaseRingBottomPlaneHeight:    0.25,
		ProjectionAngle:              -14.90,
		BasePlateHeight:              0.26,
		BulbousStartTangentMagnitude: 7.79,
		BulbousEndAngle:              50.0,
		BulbousEndTangentMagnitude:   3.95,
		HasConstantThickness:         true,
		HasRingBottom:                true,
		HasCurvedWall:                true,
		WallCurvature:                -0.18,
		HasLip:                       true,
		LipHeight:                    0.042,
		LipWidth:                     0.060,
		HasFillLevelLine:             true,
		HasDrainageHole:              true,
		DrainageHoleRadius:           0.085,
		HasFootRim:                   true,
		FootRimHeight:                0.035,
		FootRimWidth:                 0.045,
		RelativeVerticalThickness:    0.06,
		RelativeRadialThickness:      0.01,
		RotationRatio:                0.985,
		RadialRepetitions:            1,
		ColorCombination:             5,
		VoidLampIntensity:            1.0,
		VoidLampDiameter:             1.22,
		NbStepP1P2:                   10,
		MovieNbFrames:                1000,
	}).Stage(stage)

	// Specimen 4: Lorraine Crystal Vase (8,13)
	pVase813 := (&models.PlantAbstract{
		Name:               "Lorraine Crystal Vase (8,13)",
		PlantType:          models.VaseTrapeze,
		CurrentView:        models.VIEW_VASE_TRAPEZE_3D,
		N:                  8,
		M:                  13,
		StackHeight:        6,
		RhombusInsideAngle: 130.0,
		RhombusSideLength:  95.0,
	}).Stage(stage)
	pVase813.SetOwningLibrary(vesselsLib)
	vesselsLib.Plants = append(vesselsLib.Plants, pVase813)
	pVase813.TubeVaseAbstract = (&models.TubeVaseAbstract{
		Name:                         "Lorraine Crystal Vase (8,13)-TubeVaseAbstract",
		Z_Ribbon:                     7.57,
		RibbonVerticalScale:          6.33,
		TopPlaneHeight:               0.65,
		BottomPlaneHeight:            0.15,
		BaseRingBottomPlaneHeight:    0.25,
		ProjectionAngle:              -14.90,
		BasePlateHeight:              0.26,
		CarvedOutTopRingsParameter:   0.30,
		BulbousStartTangentMagnitude: 7.79,
		BulbousEndAngle:              50.0,
		BulbousEndTangentMagnitude:   3.95,
		HasConstantThickness:         true,
		HasCurvedWall:                true,
		WallCurvature:                -0.14,
		HasLip:                       true,
		LipHeight:                    0.042,
		LipWidth:                     0.060,
		RelativeVerticalThickness:    0.08,
		RelativeRadialThickness:      0.01,
		RotationRatio:                1.0,
		RadialRepetitions:            1,
		Transparency:                 0.14,
		ColorCombination:             8,
		VoidLampIntensity:            1.0,
		VoidLampDiameter:             1.22,
		NbStepP1P2:                   10,
		MovieNbFrames:                1000,
	}).Stage(stage)

	// Specimen 5: High-Order Ceramic Vessel (13,21)
	pVessel1321 := (&models.PlantAbstract{
		Name:               "High-Order Ceramic Vessel (13,21)",
		PlantType:          models.VaseTrapeze,
		CurrentView:        models.VIEW_VASE_TRAPEZE_3D,
		N:                  13,
		M:                  21,
		StackHeight:        4,
		RhombusInsideAngle: 134.0,
		RhombusSideLength:  80.0,
	}).Stage(stage)
	pVessel1321.SetOwningLibrary(vesselsLib)
	vesselsLib.Plants = append(vesselsLib.Plants, pVessel1321)
	pVessel1321.TubeVaseAbstract = (&models.TubeVaseAbstract{
		Name:                         "High-Order Ceramic Vessel (13,21)-TubeVaseAbstract",
		Z_Ribbon:                     7.57,
		RibbonVerticalScale:          6.33,
		TopPlaneHeight:               0.62,
		BottomPlaneHeight:            0.18,
		BaseRingBottomPlaneHeight:    0.25,
		ProjectionAngle:              -13.50,
		BasePlateHeight:              0.26,
		BulbousStartTangentMagnitude: 7.79,
		BulbousEndAngle:              50.0,
		BulbousEndTangentMagnitude:   3.95,
		HasConstantThickness:         true,
		HasRingBottom:                true,
		RelativeVerticalThickness:    0.07,
		RelativeRadialThickness:      0.01,
		RotationRatio:                1.0,
		RadialRepetitions:            1,
		Transparency:                 0.05,
		ColorCombination:             2,
		VoidLampIntensity:            1.0,
		VoidLampDiameter:             1.22,
		NbStepP1P2:                   10,
		MovieNbFrames:                1000,
	}).Stage(stage)
}

// ---------------------------------------------------------------------------
// 4. Complex 2: Architectural Suspension Luminaires, Mirrors & Horological Clocks
// ---------------------------------------------------------------------------
func buildParametricLuminairesClocks(t *testing.T, stage *models.Stage) {
	loadBaselinePhyllaStage(t, stage)
	pruneStageToNamedPlants(stage, map[string]bool{
		"Suspension (2,1,104)": true,
		"Clock":                true,
		"Clock Legacy":         true,
		"Mirror":               true,
	}, "Clock")

	var root *models.Library
	for _, lib := range stage.GetInstancesSorted[*models.Library]() {
		if lib.IsRootLibrary {
			root = lib
			lib.Name = "Architectural Luminaires, Mirrors & Horology"
			lib.IsExpanded = true
			break
		}
	}

	// Add a Golden-Angle (8,13) Void-Lamp Suspension luminaire companion specimen
	if root != nil {
		goldenSuspension := (&models.PlantAbstract{
			Name:               "Golden-Angle Void-Lamp Suspension (8,13)",
			PlantType:          models.Suspension,
			CurrentView:        models.VIEW_SUSPENSION_3D,
			N:                  8,
			M:                  13,
			StackHeight:        14,
			RhombusInsideAngle: 170.0,
			RhombusSideLength:  90.0,
		}).Stage(stage)
		goldenSuspension.SetOwningLibrary(root)
		root.Plants = append(root.Plants, goldenSuspension)

		goldenSuspension.TubeVaseAbstract = (&models.TubeVaseAbstract{
			Name:                      "Golden-Angle Void-Lamp Suspension (8,13)-TubeVaseAbstract",
			RibbonVerticalScale:       1.0,
			RelativeVerticalThickness: 0.012,
			RelativeRadialThickness:   0.04,
			RotationRatio:             1.0,
			RadialRepetitions:         1,
			ColorCombination:          7,
			VoidLampIntensity:         1.75,
			VoidLampDiameter:          1.22,
			NbStepP1P2:                10,
			MovieNbFrames:             1000,
		}).Stage(stage)
	}

	for _, p := range stage.GetInstancesSorted[*models.PlantAbstract]() {
		if p.Name == "Clock" {
			p.IsSelected = true
			p.IsExpanded = true
			p.CurrentView = models.VIEW_CLOCK_3D
			for _, d := range p.Clock3DDiagrams {
				d.IsChecked = true
			}
		}
	}
}

// ---------------------------------------------------------------------------
// 5. Complex 3: Complete Phylla Multi-Domain Museum Design Gallery
// ---------------------------------------------------------------------------
func buildMuseumDesignGallery(t *testing.T, stage *models.Stage) {
	loadBaselinePhyllaStage(t, stage)
	for _, lib := range stage.GetInstancesSorted[*models.Library]() {
		if lib.IsRootLibrary {
			lib.Name = "Phylla Multi-Domain Museum Design Gallery"
			lib.IsExpanded = true
		}
	}
}

func TestGeneratePhyllaExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("skipping example generation; set GENERATE_EXAMPLES=1 to regenerate data/*.go")
	}

	for _, spec := range phyllaExampleSpecs() {
		stack := level1stack.NewLevel1StackDelta("phylla-gen", "", "", true, true, false, true)
		spec.builder(t, stack.Stage)

		_ = newPhyllaStagerWithUpdaters(stack)
		stack.Stage.Commit()

		outPath := filepath.Join("data", spec.filename)
		stack.Stage.MarshallFile(outPath, "main")
		t.Logf("generated %s", outPath)
	}
}

func TestExamplesLoadAndMenu(t *testing.T) {
	specs := phyllaExampleSpecs()

	// Ensure data/stage.go remains present and untouched for existing tests
	if _, err := os.Stat(filepath.Join("data", "stage.go")); err != nil {
		t.Fatalf("missing baseline data/stage.go: %v", err)
	}

	for _, spec := range specs {
		path := filepath.Join("data", spec.filename)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing example file %s: %v", path, err)
		}

		stack := level1stack.NewLevel1StackDelta("phylla-test", path, "", true, true, true, true)
		stager := newPhyllaStagerWithUpdaters(stack)

		plants := stack.Stage.GetInstancesSorted[*models.PlantAbstract]()
		if len(plants) < spec.minPlants {
			t.Fatalf("%s: expected at least %d PlantAbstract specimens, got %d", spec.filename, spec.minPlants, len(plants))
		}

		if stager.GetCurrentPlant() == nil {
			t.Fatalf("%s: expected a selected current PlantAbstract after NewStager", spec.filename)
		}
	}

	// Verify root Library menu lists all 5 snake_case examples and excludes stage.go
	models.DataFS = &dataFS
	menuStack := level1stack.NewLevel1StackDelta("phylla-menu", filepath.Join("data", "stage.go"), "", true, true, true, true)
	menuStager := newPhyllaStagerWithUpdaters(menuStack)

	rootLib := menuStager.GetRootLibrary()
	if rootLib == nil {
		t.Fatalf("expected non-nil root Library")
	}

	var rootLibNode *tree.Node
	for _, n := range menuStager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
		if n.Name == rootLib.Name && n.Menu != nil {
			rootLibNode = n
			break
		}
	}
	if rootLibNode == nil || rootLibNode.Menu == nil {
		t.Fatalf("expected root Library tree node %q with Menu", rootLib.Name)
	}

	var gotGoFiles []string
	for _, btn := range rootLibNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Fatalf("stage.go must be hidden from root Library menu")
		}
		if filepath.Ext(btn.Name) == ".go" {
			gotGoFiles = append(gotGoFiles, btn.Name)
		}
	}
	if len(gotGoFiles) != len(specs) {
		t.Fatalf("expected %d .go example buttons in root Library menu, got %d: %v", len(specs), len(gotGoFiles), gotGoFiles)
	}
	for _, spec := range specs {
		if !slices.Contains(gotGoFiles, spec.filename) {
			t.Fatalf("expected %q in root Library menu buttons, got %v", spec.filename, gotGoFiles)
		}
	}
}
