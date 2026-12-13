package models_test

import (
	"embed"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/probe"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestPhyllaMergedFormSlidersCheckboxesSelectAndAccordions(t *testing.T) {
	var emptyFS embed.FS
	mux := http.NewServeMux()
	stage := models.NewStage("phylla-test")
	prb := probe.NewProbe(mux, emptyFS, emptyFS, true, stage)

	lib := (&models.Library{
		Name:          "Root",
		IsRootLibrary: true,
	}).Stage(stage)

	vase := (&models.TubeVaseAbstract{
		Name:                  "Trapeze",
		HasConstantThickness:  false,
		HasCurvedWall:         false,
		WallCurvature:         -0.25,
		LipHeight:             0.5,
		LipWidth:              0.2,
		RadialRepetitions:     2,
		ColorCombination:      1,
		RelativeRadialThickness: 0.1,
		RelativeVerticalThickness: 0.1,
	}).Stage(stage)

	plant := (&models.PlantAbstract{
		Name:               "P1",
		N:                  5,
		M:                  8,
		RhombusSideLength:  50,
		RhombusInsideAngle: 60,
		StackHeight:        10,
		PlantType:          models.VaseTrapeze,
		TubeVaseAbstract:   vase,
		CurrentView:        models.VIEW_PLANT_2D,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, plant)

	stager := models.NewStager(mux, stage, prb, "", nil, nil, nil, nil)
	stager.SetCurrentPlant(plant)

	// 1. In VIEW_PLANT_2D, verify PlantType select + Plant Lattice accordion are staged in sliderStage
	stager.UxSlider()
	formGroups := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()
	if len(formGroups) != 1 {
		t.Fatalf("expected 1 FormGroup in sliderStage, got %d", len(formGroups))
	}
	fg2D := formGroups[0]
	if !fg2D.HideSubmitButton {
		t.Fatalf("expected HideSubmitButton=true on phylla FormGroup")
	}

	var foundPlantTypeSelect bool
	for _, div := range fg2D.FormDivs {
		if div.Name == "PlantType" && len(div.FormFields) == 1 && div.FormFields[0].FormFieldSelect != nil {
			foundPlantTypeSelect = true
		}
	}
	if !foundPlantTypeSelect {
		t.Fatalf("expected PlantType select in VIEW_PLANT_2D FormGroup")
	}

	// 2. Switch to VIEW_VASE_TRAPEZE_3D and verify VaseTrapeze accordions + real CheckBoxes (no 0..1 bool sliders!)
	plant.CurrentView = models.VIEW_VASE_TRAPEZE_3D
	stager.UxSlider()

	formGroups = stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()
	fg3D := formGroups[0]

	accordions := map[string]bool{}
	var curvedWallCB *form.CheckBox
	var nSlider *form.FormFieldInt
	var ambientSlider *form.FormFieldFloat64
	for _, div := range fg3D.FormDivs {
		if div.IsAStartAccordionGroup {
			accordions[div.AccordionGroupName] = true
		}
		for _, cb := range div.CheckBoxs {
			if cb.Name == "Curved Wall" {
				curvedWallCB = cb
			}
		}
		for _, ff := range div.FormFields {
			if ff.Name == "N" && ff.FormFieldInt != nil && ff.FormFieldInt.IsSlider {
				nSlider = ff.FormFieldInt
			}
			if ff.Name == "Ambient Light" && ff.FormFieldFloat64 != nil && ff.FormFieldFloat64.IsSlider {
				ambientSlider = ff.FormFieldFloat64
			}
		}
	}

	for _, expectedAcc := range []string{"Plant Lattice", "Vase Core", "Ribbon & Planes", "Bulbous, Wall & Lip", "Fill Line & Drainage", "Lighting", "Cutoff Plane"} {
		if !accordions[expectedAcc] {
			t.Fatalf("expected accordion %q in VaseTrapeze 3D controls, got %v", expectedAcc, accordions)
		}
	}

	var fillLineCB, drainageHoleCB, footRimCB *form.CheckBox
	var holeRadiusSlider, footHeightSlider, footWidthSlider *form.FormFieldFloat64
	for _, div := range fg3D.FormDivs {
		for _, cb := range div.CheckBoxs {
			switch cb.Name {
			case "Fill Level Line":
				fillLineCB = cb
			case "Drainage Hole":
				drainageHoleCB = cb
			case "Foot Rim":
				footRimCB = cb
			}
		}
		for _, ff := range div.FormFields {
			if ff.FormFieldFloat64 != nil && ff.FormFieldFloat64.IsSlider {
				switch ff.Name {
				case "Drainage Hole Radius":
					holeRadiusSlider = ff.FormFieldFloat64
				case "Foot Rim Height":
					footHeightSlider = ff.FormFieldFloat64
				case "Foot Rim Width":
					footWidthSlider = ff.FormFieldFloat64
				}
			}
		}
	}
	if fillLineCB == nil || drainageHoleCB == nil || footRimCB == nil ||
		holeRadiusSlider == nil || footHeightSlider == nil || footWidthSlider == nil {
		t.Fatalf("missing Fill Line & Drainage controls: fill=%v hole=%v foot=%v r=%v h=%v w=%v",
			fillLineCB != nil, drainageHoleCB != nil, footRimCB != nil,
			holeRadiusSlider != nil, footHeightSlider != nil, footWidthSlider != nil)
	}
	if curvedWallCB == nil {
		t.Fatalf("expected real CheckBox for 'Curved Wall' instead of 0..1 slider")
	}
	if nSlider == nil {
		t.Fatalf("expected int slider for 'N'")
	}
	if ambientSlider == nil {
		t.Fatalf("expected float64 slider for 'Ambient Light'")
	}
	if ambientSlider.Value != models.DefaultTubeVase3DAmbientLightLevel {
		t.Fatalf("expected default Ambient Light slider value %.2f, got %.2f", models.DefaultTubeVase3DAmbientLightLevel, ambientSlider.Value)
	}

	frontAmbient := *ambientSlider
	frontAmbient.Value = 0.25
	stager.GetSliderStage().OnAfterUpdateFromFront(ambientSlider, &frontAmbient)
	if plant.TubeVase3DDiagrams[0].AmbientLightLevel != 0.25 {
		t.Fatalf("expected diagram.AmbientLightLevel=0.25 after live slider update, got %.2f", plant.TubeVase3DDiagrams[0].AmbientLightLevel)
	}

	// Simulate live frontend toggle on Curved Wall checkbox & N slider
	frontCB := *curvedWallCB
	frontCB.Value = true
	stager.GetSliderStage().OnAfterUpdateFromFront(curvedWallCB, &frontCB)
	if !vase.HasCurvedWall {
		t.Fatalf("expected vase.HasCurvedWall to update to true via live CheckBox proxy")
	}

	// Setting N=13 when M=8 triggers OnAfterUpdateSliderElement -> enforceSemantic, which swaps N<=M to N=8, M=13
	frontN := *nSlider
	frontN.Value = 13
	stager.GetSliderStage().OnAfterUpdateFromFront(nSlider, &frontN)
	if plant.N != 8 || plant.M != 13 {
		t.Fatalf("expected plant.N=8 and plant.M=13 after live slider update + semantic enforcement, got N=%d M=%d", plant.N, plant.M)
	}
}

func TestTubeVase3DCutoffSliderControlsAndRoundtrip(t *testing.T) {
	var emptyFS embed.FS
	mux := http.NewServeMux()
	stage := models.NewStage("phylla-cutoff-slider-test")
	prb := probe.NewProbe(mux, emptyFS, emptyFS, true, stage)

	lib := (&models.Library{
		Name:          "Root",
		IsRootLibrary: true,
	}).Stage(stage)

	vase := (&models.TubeVaseAbstract{
		Name:                      "TubeVase",
		RadialRepetitions:         2,
		ColorCombination:          1,
		RelativeRadialThickness:   0.1,
		RelativeVerticalThickness: 0.1,
	}).Stage(stage)

	plant := (&models.PlantAbstract{
		Name:               "TV1",
		N:                  5,
		M:                  8,
		RhombusSideLength:  50,
		RhombusInsideAngle: 60,
		StackHeight:        5,
		PlantType:          models.Suspension,
		TubeVaseAbstract:   vase,
		CurrentView:        models.VIEW_PLANT_3D,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, plant)

	stager := models.NewStager(mux, stage, prb, "", nil, nil, nil, nil)
	stager.SetCurrentPlant(plant)

	// Not shown in VIEW_PLANT_3D
	stager.UxSlider()
	fg := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0]
	for _, div := range fg.FormDivs {
		if div.IsAStartAccordionGroup && div.AccordionGroupName == "Cutoff Plane" {
			t.Fatalf("did not expect Cutoff Plane accordion in VIEW_PLANT_3D")
		}
	}

	// Shown in VIEW_TUBE_VASE_3D
	plant.CurrentView = models.VIEW_SUSPENSION_3D
	stager.UxSlider()
	fg = stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0]

	var enableCB, helperCB, flipCB *form.CheckBox
	var axisSelect *form.FormFieldSelect
	var offsetSlider *form.FormFieldFloat64

	for _, div := range fg.FormDivs {
		for _, cb := range div.CheckBoxs {
			switch cb.Name {
			case "Enable Cutoff":
				enableCB = cb
			case "Show Cutoff Plane":
				helperCB = cb
			case "Flip Cutoff":
				flipCB = cb
			}
		}
		for _, ff := range div.FormFields {
			if ff.Name == "Cutoff Axis" && ff.FormFieldSelect != nil {
				axisSelect = ff.FormFieldSelect
			}
			if ff.Name == "Cutoff Offset" && ff.FormFieldFloat64 != nil {
				offsetSlider = ff.FormFieldFloat64
			}
		}
	}

	if enableCB == nil || helperCB == nil || flipCB == nil || axisSelect == nil || offsetSlider == nil {
		t.Fatalf("missing Cutoff Plane form controls: enable=%v helper=%v flip=%v axis=%v offset=%v",
			enableCB != nil, helperCB != nil, flipCB != nil, axisSelect != nil, offsetSlider != nil)
	}

	diagram := plant.TubeVase3DDiagrams[0]

	frontEnable := *enableCB
	frontEnable.Value = true
	stager.GetSliderStage().OnAfterUpdateFromFront(enableCB, &frontEnable)

	frontHelper := *helperCB
	frontHelper.Value = true
	stager.GetSliderStage().OnAfterUpdateFromFront(helperCB, &frontHelper)

	frontFlip := *flipCB
	frontFlip.Value = true
	stager.GetSliderStage().OnAfterUpdateFromFront(flipCB, &frontFlip)

	var yOpt *form.Option
	for opt := range *stager.GetSliderStage().GetInstancesSet[*form.Option]() {
		if opt.Name == "Y" {
			yOpt = opt
			break
		}
	}
	if yOpt == nil {
		t.Fatalf("expected Option 'Y' in Cutoff Axis select")
	}
	frontSelect := *axisSelect
	frontSelect.Value = yOpt
	stager.GetSliderStage().OnAfterUpdateFromFront(axisSelect, &frontSelect)

	frontOffset := *offsetSlider
	frontOffset.Value = -0.35
	stager.GetSliderStage().OnAfterUpdateFromFront(offsetSlider, &frontOffset)

	if !diagram.IsCutoffEnabled || !diagram.IsCutoffHelperVisible || !diagram.IsCutoffFlipped ||
		diagram.CutoffAxis != models.CutoffAxisY || diagram.CutoffOffset != -0.35 {
		t.Fatalf("unexpected diagram cutoff state: %+v", diagram)
	}

	// Verify AST Marshall/Parse roundtrip preserves cutoff and ambient light fields
	diagram.AmbientLightLevel = 1.65
	tmpPath := filepath.Join(t.TempDir(), "stage.go")
	stage.MarshallFile(tmpPath, "main")

	stage2 := models.NewStage("phylla-cutoff-roundtrip")
	if err := stage2.ParseAstFile(tmpPath, true); err != nil {
		t.Fatalf("failed to parse marshalled stage: %v", err)
	}
	for d2 := range stage2.TubeVase3DDiagrams {
		if !d2.IsCutoffEnabled || !d2.IsCutoffHelperVisible || !d2.IsCutoffFlipped ||
			d2.CutoffAxis != models.CutoffAxisY || d2.CutoffOffset != -0.35 || d2.AmbientLightLevel != 1.65 {
			t.Fatalf("roundtrip lost cutoff or ambient light state: %+v", d2)
		}
	}
}

func TestLibraryNodeClickShowsLiveLibraryControlsAndScalesBlenderExports(t *testing.T) {
	var emptyFS embed.FS
	mux := http.NewServeMux()
	stage := models.NewStage("phylla-lib-precision-test")
	prb := probe.NewProbe(mux, emptyFS, emptyFS, true, stage)

	lib := (&models.Library{
		Name:          "Herbarium",
		IsRootLibrary: true,
		IsExpanded:    true,
	}).Stage(stage)

	vaseAbs := (&models.TubeVaseAbstract{
		Name:                       "Vase Trapeze-TubeVaseAbstract",
		Z_Ribbon:                   7.5,
		RibbonVerticalScale:        6.0,
		TopPlaneHeight:             0.58,
		BottomPlaneHeight:          0.22,
		BaseRingBottomPlaneHeight:  0.25,
		ProjectionAngle:            -15.0,
		BasePlateHeight:            0.24,
		CarvedOutTopRingsParameter: 0.45,
		RelativeVerticalThickness:  0.06,
		RotationRatio:              1.0,
		RadialRepetitions:          2,
		ColorCombination:           4,
	}).Stage(stage)

	vasePlant := (&models.PlantAbstract{
		Name:               "Vase Trapeze",
		N:                  2,
		M:                  3,
		RhombusSideLength:  120,
		RhombusInsideAngle: 130,
		StackHeight:        4,
		PlantType:          models.VaseTrapeze,
		TubeVaseAbstract:   vaseAbs,
		CurrentView:        models.VIEW_VASE_TRAPEZE_3D,
		IsSelected:         true,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, vasePlant)

	tubePlant := (&models.PlantAbstract{
		Name:               "Tube Vase",
		N:                  8,
		M:                  13,
		RhombusSideLength:  95,
		RhombusInsideAngle: 172,
		StackHeight:        12,
		PlantType:          models.Suspension,
		CurrentView:        models.VIEW_SUSPENSION_3D,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, tubePlant)

	stoolPlant := (&models.PlantAbstract{
		Name:               "Stool",
		N:                  1,
		M:                  2,
		RhombusSideLength:  100,
		RhombusInsideAngle: 90,
		StackHeight:        3,
		PlantType:          models.Stool,
		CurrentView:        models.VIEW_STOOL_3D,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, stoolPlant)

	stager := models.NewStager(mux, stage, prb, "", nil, nil, nil, nil)

	// 1. Default precision on Library should be Standard
	if lib.RenderingPrecision != models.RenderingPrecisionStandard {
		t.Fatalf("expected default RenderingPrecision=%q, got %q", models.RenderingPrecisionStandard, lib.RenderingPrecision)
	}
	if stager.GetSelectedLibrary() != nil {
		t.Fatalf("expected selectedLibrary to be nil initially")
	}

	// Find Herbarium library node in treeStage2D and click it
	var libNode *tree.Node
	for n := range *stager.GetTreeStage().GetInstancesSet[*tree.Node]() {
		if n.Name == "Herbarium" {
			libNode = n
			break
		}
	}
	if libNode == nil || libNode.OnClick == nil {
		t.Fatalf("expected clickable 'Herbarium' library node in tree")
	}

	libNode.OnClick(libNode)

	if stager.GetSelectedLibrary() != lib {
		t.Fatalf("expected stager.GetSelectedLibrary() == Herbarium after clicking library node")
	}

	// 2. Verify both sliderStage and sliderStoolStage now display live "Library Controls"
	for _, stg := range []*form.Stage{stager.GetSliderStage(), stager.GetSliderStoolStage()} {
		fgs := stg.GetInstancesSorted[*form.FormGroup]()
		if len(fgs) != 1 || fgs[0].Name != "Library Controls" || !fgs[0].HideSubmitButton {
			t.Fatalf("expected live 'Library Controls' FormGroup in %s, got %+v", stg.GetName(), fgs)
		}
	}

	fgLib := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0]
	var precisionSelect *form.FormFieldSelect
	for _, div := range fgLib.FormDivs {
		for _, ff := range div.FormFields {
			if ff.Name == "RenderingPrecision" && ff.FormFieldSelect != nil {
				precisionSelect = ff.FormFieldSelect
			}
		}
	}
	if precisionSelect == nil || precisionSelect.Value == nil || precisionSelect.Value.Name != "Standard" {
		t.Fatalf("expected RenderingPrecision select initialized to 'Standard', got %+v", precisionSelect)
	}

	// 3. Simulate selecting "Draft" in the live Library Controls dropdown
	var draftOpt *form.Option
	for _, opt := range precisionSelect.Options {
		if opt.Name == "Draft" {
			draftOpt = opt
			break
		}
	}
	if draftOpt == nil {
		t.Fatalf("expected 'Draft' option in RenderingPrecision select")
	}
	frontSelect := *precisionSelect
	frontSelect.Value = draftOpt
	stager.GetSliderStage().OnAfterUpdateFromFront(precisionSelect, &frontSelect)

	if lib.RenderingPrecision != models.RenderingPrecisionDraft {
		t.Fatalf("expected lib.RenderingPrecision='Draft' after live select update, got %q", lib.RenderingPrecision)
	}

	// Verify Crystal Vase, Terrace, and Suspension Blender .py exports scale resolution & samples to Draft
	crystalDraft := models.GenerateVaseTrapezeCrystalTableBlenderPy(vasePlant)
	for _, want := range []string{
		`RENDERING_PRECISION = "Draft"`,
		`RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "720"))`,
		`RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "900"))`,
		`CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "48"))`,
	} {
		if !strings.Contains(crystalDraft, want) {
			t.Errorf("expected Crystal Vase Draft script to contain %q", want)
		}
	}

	terraceDraft := models.GenerateVaseTrapezeTerraceBlenderPy(vasePlant)
	for _, want := range []string{
		`RENDERING_PRECISION = "Draft"`,
		`RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "800"))`,
		`RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "800"))`,
		`CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "48"))`,
	} {
		if !strings.Contains(terraceDraft, want) {
			t.Errorf("expected Terrace Draft script to contain %q", want)
		}
	}

	suspDraft := models.GenerateTubeVaseSuspensionBlenderPy(tubePlant)
	for _, want := range []string{
		`RENDERING_PRECISION = "Draft"`,
		`RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "800"))`,
		`RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "800"))`,
		`CYCLES_SAMPLES_PURE = int(os.environ.get("PHYLLA_SAMPLES_PURE", os.environ.get("PHYLLA_SAMPLES", "40")))`,
		`CYCLES_SAMPLES_LAMPS = int(os.environ.get("PHYLLA_SAMPLES_LAMPS", os.environ.get("PHYLLA_SAMPLES", "56")))`,
	} {
		if !strings.Contains(suspDraft, want) {
			t.Errorf("expected Suspension Draft script to contain %q", want)
		}
	}

	// 4. Click a Plant node again -> right-hand form switches back to "Plant Controls"
	var vaseNode *tree.Node
	for n := range *stager.GetTreeStage().GetInstancesSet[*tree.Node]() {
		if n.Name == "Vase Trapeze" {
			vaseNode = n
			break
		}
	}
	if vaseNode == nil || vaseNode.OnClick == nil {
		t.Fatalf("expected clickable 'Vase Trapeze' plant node in tree")
	}
	vaseNode.OnClick(vaseNode)

	if stager.GetSelectedLibrary() != nil {
		t.Fatalf("expected selectedLibrary to clear to nil after clicking a plant node")
	}
	fgPlant := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()
	if len(fgPlant) != 1 || fgPlant[0].Name != "Plant Controls" {
		t.Fatalf("expected 'Plant Controls' FormGroup after clicking plant node, got %+v", fgPlant)
	}

	// 5. Verify AST Marshall/Parse roundtrip preserves Library.RenderingPrecision
	tmpPath := filepath.Join(t.TempDir(), "stage_lib_precision.go")
	stage.MarshallFile(tmpPath, "main")

	stage2 := models.NewStage("phylla-lib-precision-roundtrip")
	if err := stage2.ParseAstFile(tmpPath, true); err != nil {
		t.Fatalf("failed to parse marshalled stage: %v", err)
	}
	for l2 := range stage2.Librarys {
		if l2.IsRootLibrary && l2.RenderingPrecision != models.RenderingPrecisionDraft {
			t.Fatalf("roundtrip lost Library.RenderingPrecision: got %q, want %q", l2.RenderingPrecision, models.RenderingPrecisionDraft)
		}
	}
}

func TestSuspensionAndTelescopicStoolSlidersAndTree(t *testing.T) {
	var emptyFS embed.FS
	mux := http.NewServeMux()
	stage := models.NewStage("phylla-telescopic-stool-ui-test")
	prb := probe.NewProbe(mux, emptyFS, emptyFS, true, stage)

	lib := (&models.Library{
		Name:          "Herbarium",
		IsRootLibrary: true,
		IsExpanded:    true,
	}).Stage(stage)

	telePlant := (&models.PlantAbstract{
		Name:               "Telescopic stool",
		N:                  2,
		M:                  3,
		RhombusSideLength:  95,
		RhombusInsideAngle: 146,
		StackHeight:        14,
		PlantType:          models.TelescopicStool,
		CurrentView:        models.VIEW_PLANT_2D,
		IsSelected:         true,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, telePlant)

	stager := models.NewStager(mux, stage, prb, "", nil, nil, nil, nil)
	stager.SetCurrentPlant(telePlant)
	stager.UxSlider()

	// 1. Verify PlantType dropdown in VIEW_PLANT_2D includes "Suspension" and "Telescopic stool", and no "Tube Vase"
	fg2D := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0]
	var plantTypeSelect *form.FormFieldSelect
	for _, div := range fg2D.FormDivs {
		if div.Name == "PlantType" && len(div.FormFields) == 1 {
			plantTypeSelect = div.FormFields[0].FormFieldSelect
		}
	}
	if plantTypeSelect == nil {
		t.Fatalf("expected PlantType select in VIEW_PLANT_2D")
	}
	optNames := map[string]bool{}
	for _, opt := range plantTypeSelect.Options {
		optNames[opt.Name] = true
	}
	if !optNames["Suspension"] || !optNames["Telescopic stool"] {
		t.Fatalf("expected 'Suspension' and 'Telescopic stool' options in PlantType select, got %v", optNames)
	}
	if optNames["Tube Vase"] || optNames["TubeVase"] {
		t.Fatalf("did not expect legacy 'Tube Vase' option in PlantType select, got %v", optNames)
	}

	// 2. Switch to VIEW_TELESCOPIC_STOOL_3D and verify ring sliders exist without Void Lamp sliders or 3D Void Lamps tree node
	telePlant.CurrentView = models.VIEW_TELESCOPIC_STOOL_3D
	if len(telePlant.TubeVase3DDiagrams) > 0 {
		telePlant.TubeVase3DDiagrams[0].IsChecked = true
	}
	stage.Commit()
	stager.UxSlider()

	fg3D := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0]
	var hasRotRatio, hasAmbientLight, hasVoidLampSlider bool
	for _, div := range fg3D.FormDivs {
		for _, ff := range div.FormFields {
			switch ff.Name {
			case "Rot Ratio":
				hasRotRatio = true
			case "Ambient Light":
				hasAmbientLight = true
			case "Void Lamp Intensity", "Void Lamp Diameter":
				hasVoidLampSlider = true
			}
		}
	}
	if !hasRotRatio || !hasAmbientLight {
		t.Fatalf("expected Rot Ratio (%v) and Ambient Light (%v) sliders in Telescopic stool 3D view", hasRotRatio, hasAmbientLight)
	}
	if hasVoidLampSlider {
		t.Fatalf("did not expect Void Lamp sliders in Telescopic stool 3D view")
	}

	for n := range *stager.GetTreeStage().GetInstancesSet[*tree.Node]() {
		if n.Name == "3D Void Lamps" {
			t.Fatalf("did not expect '3D Void Lamps' node in Telescopic stool 3D diagram tree")
		}
	}
}

func TestTelescopicStoolStrutSliders2DSVGAndRoundtrip(t *testing.T) {
	var emptyFS embed.FS
	mux := http.NewServeMux()
	stage := models.NewStage("phylla-telescopic-struts-2d-test")
	prb := probe.NewProbe(mux, emptyFS, emptyFS, true, stage)

	lib := (&models.Library{
		Name:          "Herbarium",
		IsRootLibrary: true,
		IsExpanded:    true,
	}).Stage(stage)

	telePlant := (&models.PlantAbstract{
		Name:               "Telescopic stool",
		N:                  1,
		M:                  2,
		RhombusSideLength:  335,
		RhombusInsideAngle: 121,
		StackHeight:        8,
		PlantType:          models.TelescopicStool,
		CurrentView:        models.VIEW_VASE_2D,
		IsSelected:         true,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, telePlant)

	stager := models.NewStager(mux, stage, prb, "", nil, nil, nil, nil)
	stager.SetCurrentPlant(telePlant)

	vase := telePlant.TubeVaseAbstract
	if vase == nil {
		t.Fatalf("expected TubeVaseAbstract created by semantic enforcement")
	}
	vase.RadialRepetitions = 3
	vase.RelativeVerticalThickness = 0.16
	vase.RelativeRadialThickness = 0.04
	vase.RelativeRotatedTorusSeparation = 0.02
	if len(telePlant.Vase2DDiagrams) == 0 {
		t.Fatalf("expected Vase2DDiagram created by semantic enforcement")
	}
	vase2DDiag := telePlant.Vase2DDiagrams[0]
	vase2DDiag.IsChecked = true
	vase2DDiag.IsVaseClampingNodesExpanded = true
	vase2DDiag.IsExpanded = true
	stage.Commit()
	stager.UxSlider()

	if !vase.IsAutomaticStruts {
		t.Fatalf("expected IsAutomaticStruts=true by default")
	}

	// Verify 2D SVG renders strut bar, J0/J1 joint housings, J1 constraint arc, and readout with non-zero opacities
	svgStage := stager.GetSvgVaseStage()
	var foundBar, foundArc, foundJ0, foundJ1, foundReadout bool
	for l := range *svgStage.GetInstancesSet[*svg.Line]() {
		if strings.HasSuffix(l.Name, "-StrutShape-Primary-Link") {
			foundBar = true
			if l.Presentation.StrokeOpacity <= 0 {
				t.Fatalf("expected StrokeOpacity > 0 on %q", l.Name)
			}
		}
		if strings.HasSuffix(l.Name, "-StrutShape-J1-Arc-0") {
			foundArc = true
			if l.Presentation.StrokeOpacity <= 0 {
				t.Fatalf("expected StrokeOpacity > 0 on %q", l.Name)
			}
		}
	}
	for c := range *svgStage.GetInstancesSet[*svg.Circle]() {
		if strings.HasSuffix(c.Name, "-StrutShape-Primary-J0-HoleOpening") {
			foundJ0 = true
			if c.Presentation.StrokeOpacity <= 0 || c.Presentation.FillOpacity <= 0 {
				t.Fatalf("expected StrokeOpacity and FillOpacity > 0 on %q", c.Name)
			}
		}
		if strings.HasSuffix(c.Name, "-StrutShape-Primary-J1-HoleOpening") {
			foundJ1 = true
		}
	}
	for txt := range *svgStage.GetInstancesSet[*svg.Text]() {
		if strings.HasSuffix(txt.Name, "-StrutShape-Readout") {
			foundReadout = true
		}
	}
	if !foundBar || !foundArc || !foundJ0 || !foundJ1 || !foundReadout {
		t.Fatalf("missing 2D SVG strut visuals: bar=%v arc=%v j0=%v j1=%v readout=%v",
			foundBar, foundArc, foundJ0, foundJ1, foundReadout)
	}

	// Verify "Struts & Joints" tree node exists in 2D view
	var found2DTreeNode bool
	for n := range *stager.GetTreeStage().GetInstancesSet[*tree.Node]() {
		if n.Name == "Holes & Split Links" {
			found2DTreeNode = true
		}
	}
	if !found2DTreeNode {
		t.Fatalf("expected 'Holes & Split Links' node in Vase2DDiagram tree for TelescopicStool")
	}

	// Verify "Struts & Joints" slider accordion in automatic mode hides manual joint sliders
	findStrutControls := func() (hasAccordion bool, autoCB *form.CheckBox, botSlider, topSlider, diamSlider *form.FormFieldFloat64) {
		fg := stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0]
		for _, div := range fg.FormDivs {
			if div.IsAStartAccordionGroup && div.AccordionGroupName == "Holes & Split Links" {
				hasAccordion = true
			}
			for _, cb := range div.CheckBoxs {
				if cb.Name == "Automatic Hole Positions" {
					autoCB = cb
				}
			}
			for _, ff := range div.FormFields {
				if ff.FormFieldFloat64 == nil {
					continue
				}
				switch ff.Name {
				case "Bottom Hole Pos":
					botSlider = ff.FormFieldFloat64
				case "Top Hole Pos":
					topSlider = ff.FormFieldFloat64
				case "Link Diameter (mm)":
					diamSlider = ff.FormFieldFloat64
				}
			}
		}
		return
	}

	hasAcc, autoCB, botSl, topSl, diamSl := findStrutControls()
	if !hasAcc || autoCB == nil || !autoCB.Value || diamSl == nil {
		t.Fatalf("expected Struts & Joints accordion (%v), Automatic checkbox (%v), and Strut Rel Diameter slider (%v)",
			hasAcc, autoCB != nil, diamSl != nil)
	}
	if botSl != nil || topSl != nil {
		t.Fatalf("did not expect manual Bottom/Top Joint Pos sliders while IsAutomaticStruts=true")
	}

	// Toggle Automatic Strut Joints off -> manual sliders appear and update joint positions
	frontAuto := *autoCB
	frontAuto.Value = false
	stager.GetSliderStage().OnAfterUpdateFromFront(autoCB, &frontAuto)
	if vase.IsAutomaticStruts {
		t.Fatalf("expected vase.IsAutomaticStruts=false after unchecking Automatic Strut Joints")
	}
	stager.UxSlider()
	_, _, botSl, topSl, _ = findStrutControls()
	if botSl == nil || topSl == nil {
		t.Fatalf("expected Bottom Joint Pos and Top Joint Pos sliders when IsAutomaticStruts=false")
	}

	frontBot := *botSl
	frontBot.Value = 0.22
	stager.GetSliderStage().OnAfterUpdateFromFront(botSl, &frontBot)
	frontTop := *topSl
	frontTop.Value = 0.64
	stager.GetSliderStage().OnAfterUpdateFromFront(topSl, &frontTop)
	if vase.StrutBottomJointPos != 0.22 || vase.StrutTopJointPos != 0.64 {
		t.Fatalf("expected manual joint positions (0.22, 0.64), got (%.4f, %.4f)",
			vase.StrutBottomJointPos, vase.StrutTopJointPos)
	}

	// Switch to 3D view and verify "3D Struts and Joints" tree node
	telePlant.CurrentView = models.VIEW_TELESCOPIC_STOOL_3D
	if len(telePlant.TubeVase3DDiagrams) > 0 {
		telePlant.TubeVase3DDiagrams[0].IsChecked = true
		telePlant.TubeVase3DDiagrams[0].IsExpanded = true
	}
	stage.Commit()

	var found3DTreeNode, foundExportStrutBtn bool
	for n := range *stager.GetTreeStage().GetInstancesSet[*tree.Node]() {
		if n.Name == "3D Split Links" {
			found3DTreeNode = true
		}
		if n.Menu != nil {
			for _, btn := range n.Menu.Buttons {
				if btn.Name == "export split link STL" {
					foundExportStrutBtn = true
				}
			}
		}
	}
	if !found3DTreeNode {
		t.Fatalf("expected '3D Split Links' node in TubeVase3DDiagram tree for TelescopicStool")
	}
	if !foundExportStrutBtn {
		t.Fatalf("expected 'export split link STL' menu button on TelescopicStool plant node")
	}

	// Verify Hole Clearance, Snap Tolerance, and Dyneema Cord toggle + sliders
	stager.UxSlider()
	var clearanceSl, snapLipSl *form.FormFieldFloat64
	var dyneemaCB *form.CheckBox
	for _, div := range stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0].FormDivs {
		for _, cb := range div.CheckBoxs {
			if cb.Name == "Dyneema Cord Mode (Ø 2 mm)" {
				dyneemaCB = cb
			}
		}
		for _, ff := range div.FormFields {
			if ff.FormFieldFloat64 == nil {
				continue
			}
			switch ff.Name {
			case "Hole Clearance (mm)":
				clearanceSl = ff.FormFieldFloat64
			case "Snap Tolerance (mm)":
				snapLipSl = ff.FormFieldFloat64
			}
		}
	}
	if clearanceSl == nil || snapLipSl == nil || dyneemaCB == nil {
		t.Fatalf("expected Hole Clearance (%v), Snap Tolerance (%v), and Dyneema checkbox (%v)",
			clearanceSl != nil, snapLipSl != nil, dyneemaCB != nil)
	}

	// Toggle Dyneema Cord mode on -> verify Dyneema sliders appear, 2D readout updates, and export split link STL button is hidden
	telePlant.CurrentView = models.VIEW_VASE_2D
	frontDyn := *dyneemaCB
	frontDyn.Value = true
	stager.GetSliderStage().OnAfterUpdateFromFront(dyneemaCB, &frontDyn)
	if !vase.IsDyneemaCord {
		t.Fatalf("expected vase.IsDyneemaCord=true after checking Dyneema Cord Mode")
	}
	stager.UxSlider()
	var cordDiamSl, cordClearSl, cordChamfSl, dimpleSl *form.FormFieldFloat64
	for _, div := range stager.GetSliderStage().GetInstancesSorted[*form.FormGroup]()[0].FormDivs {
		for _, ff := range div.FormFields {
			if ff.FormFieldFloat64 == nil {
				continue
			}
			switch ff.Name {
			case "Cord Diameter (mm)":
				cordDiamSl = ff.FormFieldFloat64
			case "Cord Hole Clearance (mm)":
				cordClearSl = ff.FormFieldFloat64
			case "Cord Hole Chamfer (mm)":
				cordChamfSl = ff.FormFieldFloat64
			case "Peak Dimple Depth (mm)":
				dimpleSl = ff.FormFieldFloat64
			}
		}
	}
	if cordDiamSl == nil || cordClearSl == nil || cordChamfSl == nil || dimpleSl == nil {
		t.Fatalf("expected Dyneema sliders (diam=%v clear=%v chamf=%v dimple=%v)",
			cordDiamSl != nil, cordClearSl != nil, cordChamfSl != nil, dimpleSl != nil)
	}
	var foundDyneemaReadout bool
	for txt := range *stager.GetSvgVaseStage().GetInstancesSet[*svg.Text]() {
		if strings.HasSuffix(txt.Name, "-Readout") && strings.Contains(txt.Content, "Dyneema") {
			foundDyneemaReadout = true
		}
	}
	if !foundDyneemaReadout {
		t.Fatalf("expected 2D SVG readout to mention Dyneema when IsDyneemaCord=true")
	}
	for n := range *stager.GetTreeStage().GetInstancesSet[*tree.Node]() {
		if n.Menu != nil {
			for _, btn := range n.Menu.Buttons {
				if btn.Name == "export split link STL" {
					t.Fatalf("did not expect 'export split link STL' button when IsDyneemaCord=true")
				}
			}
		}
	}

	// Verify AST Marshall / Parse roundtrip of new strut fields
	vase2DDiag.IsHiddenStrutShape = true
	telePlant.TubeVase3DDiagrams[0].IsHiddenStruts3DShape = true
	vase.LinkCrossSectionDiameter = 4.2
	vase.LinkHoleClearance = 0.9
	vase.LinkSnapTolerance = 0.3

	tmpPath := filepath.Join(t.TempDir(), "stage_telescopic_struts.go")
	stage.MarshallFile(tmpPath, "main")

	stage2 := models.NewStage("phylla-telescopic-struts-roundtrip")
	if err := stage2.ParseAstFile(tmpPath, true); err != nil {
		t.Fatalf("failed to parse marshalled stage: %v", err)
	}
	var gotVase *models.TubeVaseAbstract
	for v := range stage2.TubeVaseAbstracts {
		gotVase = v
	}
	if gotVase == nil || gotVase.IsAutomaticStruts != false || !gotVase.IsDyneemaCord ||
		gotVase.StrutBottomJointPos != 0.22 || gotVase.StrutTopJointPos != 0.64 ||
		gotVase.LinkCrossSectionDiameter != 4.2 ||
		gotVase.LinkHoleClearance != 0.9 || gotVase.LinkSnapTolerance != 0.3 ||
		gotVase.CordDiameter != models.DefaultTelescopicStoolCordDiameter ||
		gotVase.CordHoleClearance != models.DefaultTelescopicStoolCordHoleClearance ||
		gotVase.CordHoleChamfer != models.DefaultTelescopicStoolCordHoleChamfer ||
		gotVase.CordPeakDimpleDepth != models.DefaultTelescopicStoolCordPeakDimpleDepth {
		t.Fatalf("roundtrip mismatch on TubeVaseAbstract strut/cord fields: %+v", gotVase)
	}
	for d2 := range stage2.Vase2DDiagrams {
		if !d2.IsHiddenStrutShape {
			t.Fatalf("expected Vase2DDiagram.IsHiddenStrutShape=true after roundtrip")
		}
	}
	for d3 := range stage2.TubeVase3DDiagrams {
		if !d3.IsHiddenStruts3DShape {
			t.Fatalf("expected TubeVase3DDiagram.IsHiddenStruts3DShape=true after roundtrip")
		}
	}
}
