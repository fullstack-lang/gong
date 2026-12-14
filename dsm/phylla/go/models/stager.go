// generated boilerplate code
// edit the file for adding other stages
package models

import (
	"net/http"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"

	load_fullstack "github.com/fullstack-lang/gong/lib/load/go/fullstack"
	load "github.com/fullstack-lang/gong/lib/load/go/models"

	split "github.com/fullstack-lang/gong/lib/split/go/models"
	split_stack "github.com/fullstack-lang/gong/lib/split/go/stack"

	ssg_stack "github.com/fullstack-lang/gong/lib/ssg/go/level1stack"
	ssg "github.com/fullstack-lang/gong/lib/ssg/go/models"

	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
	threejs_stack "github.com/fullstack-lang/gong/lib/threejs/go/stack"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	tree_stack "github.com/fullstack-lang/gong/lib/tree/go/stack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	form_stack "github.com/fullstack-lang/gong/lib/form/go/stack"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	svg_stack "github.com/fullstack-lang/gong/lib/svg/go/stack"

	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	markdown_stack "github.com/fullstack-lang/gong/lib/markdown/go/stack"

	cursor "github.com/fullstack-lang/gong/lib/cursor/go/models"
	cursor_stack "github.com/fullstack-lang/gong/lib/cursor/go/stack"

	tone "github.com/fullstack-lang/gong/lib/tone/go/models"
	tone_stack "github.com/fullstack-lang/gong/lib/tone/go/stack"
)

type ThreeJSStageUpdaterInterface interface {
	UpdateThreeJSStage(stager *Stager)
	UpdateCutoffPlane(stager *Stager)
	UpdateAmbientLight(stager *Stager)
	StartMovieRecordingTubeVase3D(stager *Stager, plant *PlantAbstract, tubeVase3DDiagram *TubeVase3DDiagram)
	StopMovieRecording(stager *Stager)
	IsMovieRecording() bool
	GetMovieRecordingFrameCount() int
}

type Stool3DStageUpdaterInterface interface {
	UpdateStool3DStage(stager *Stager)
	GenerateStoolOBJ(stager *Stager, plant *PlantAbstract) string
	GenerateStoolSTL(stager *Stager, plant *PlantAbstract) string
	GenerateStoolCNCStackOBJ(stager *Stager, plant *PlantAbstract) string
	GenerateStoolCNCStackSTL(stager *Stager, plant *PlantAbstract) string
	ComputeStoolCNCInsights(stager *Stager, plant *PlantAbstract) (StoolCNCInsights, bool)
	GenerateStool2DDWG(stager *Stager, plant *PlantAbstract) []byte
	GenerateStool3DDWG(stager *Stager, plant *PlantAbstract) []byte
	GenerateStoolHaussmannBlenderPy(stager *Stager, plant *PlantAbstract) string
	GenerateStoolManufacturingPDF(stager *Stager, plant *PlantAbstract) []byte
}

type ClockLegacy3DStageUpdaterInterface interface {
	UpdateClockLegacy3DStage(stager *Stager)
}

type Clock3DStageUpdaterInterface interface {
	UpdateClock3DStage(stager *Stager)
	GenerateClockOBJ(stager *Stager, plant *PlantAbstract) string
	GenerateClockSTL(stager *Stager, plant *PlantAbstract) string
	GenerateClock2DDXF(stager *Stager, plant *PlantAbstract) string
	GenerateClockMuseumBlenderPy(stager *Stager, plant *PlantAbstract) string
}

type Mirror3DStageUpdaterInterface interface {
	UpdateMirror3DStage(stager *Stager)
	GenerateMirrorOBJ(stager *Stager, plant *PlantAbstract) string
	GenerateMirrorSTL(stager *Stager, plant *PlantAbstract) string
	GenerateMirror2DDXF(stager *Stager, plant *PlantAbstract) string
	GenerateMirrorMuseumBlenderPy(stager *Stager, plant *PlantAbstract) string
}

type Table3DStageUpdaterInterface interface {
	UpdateTable3DStage(stager *Stager)
	GenerateTableOBJ(stager *Stager, plant *PlantAbstract) string
	GenerateTableSTL(stager *Stager, plant *PlantAbstract) string
	GenerateTable2DDXF(stager *Stager, plant *PlantAbstract) string
	GenerateTableMuseumBlenderPy(stager *Stager, plant *PlantAbstract) string
	GenerateTableStoolsDetachedBlenderPy(stager *Stager, plant *PlantAbstract) string
}

type Sofa3DStageUpdaterInterface interface {
	UpdateSofa3DStage(stager *Stager)
	GenerateSofaOBJ(stager *Stager, plant *PlantAbstract) string
	GenerateSofaSTL(stager *Stager, plant *PlantAbstract) string
	GenerateSofa2DDXF(stager *Stager, plant *PlantAbstract) string
	GenerateSofaMuseumBlenderPy(stager *Stager, plant *PlantAbstract) string
}

type Plant3DStageUpdaterInterface interface {
	UpdatePlant3DStage(stager *Stager)
}

type Stager struct {
	stage      *Stage
	splitStage *split.Stage
	probeForm  ProbeIF

	buttonStage         *button.Stage  // "buttonStage" is the DSM mandatory name (to be changed)
	loadStage           *load.Stage    // mandatory
	loadStageMultistage *load.Stage
	threejsStage        *threejs.Stage // "treeStage" is the DSM mandatory name (to be changed)
	stool3dStage        *threejs.Stage
	clockLegacy3dStage  *threejs.Stage
	clock3dStage        *threejs.Stage
	mirror3dStage       *threejs.Stage
	table3dStage        *threejs.Stage
	sofa3dStage         *threejs.Stage
	plant3dStage        *threejs.Stage

	treeStage2D            *tree.Stage
	treeStage3D            *tree.Stage
	sliderStage            *form.Stage
	sliderStoolStage       *form.Stage
	sliderClockLegacyStage *form.Stage
	sliderClockStage       *form.Stage
	sliderMirrorStage      *form.Stage
	sliderTableStage       *form.Stage
	sliderSofaStage        *form.Stage
	sliderMusicStage       *form.Stage
	ssgStage               *ssg.Stage // mandatory
	svgPlantStage          *svg.Stage
	svgVaseStage           *svg.Stage
	svgMusicStage          *svg.Stage
	svgStage               *svg.Stage
	buttonMusicStage       *button.Stage
	toneStage              *tone.Stage
	cursorStage            *cursor.Stage
	cursor                 *cursor.Cursor
	markdownStage          *markdown.Stage
	renderMarkdownStage    *markdown.Stage
	renderButtonStage      *button.Stage

	forceRaytracedView bool
	raytraceSession    *raytraceSessionState

	svgObject *svg.SVG

	musicNotes          []*MusicNoteData
	circumferenceLength float64

	// DSM mandatory
	// map to navigate from abstract elements to all diagrams where they are displayed
	map_Element_Diagrams map[AbstractType][]DiagramIF

	// DSM mandatory
	fileName        string // fileName is used to store the name of the file to load or save
	persistanceFile string

	// DSM specific
	// the plant or library that is currently selected for the form
	selectedPlant   *PlantAbstract
	selectedLibrary *Library

	threeJSUpdater       ThreeJSStageUpdaterInterface
	stool3DUpdater       Stool3DStageUpdaterInterface
	clockLegacy3DUpdater ClockLegacy3DStageUpdaterInterface
	clock3DUpdater       Clock3DStageUpdaterInterface
	mirror3DUpdater      Mirror3DStageUpdaterInterface
	table3DUpdater       Table3DStageUpdaterInterface
	sofa3DUpdater        Sofa3DStageUpdaterInterface
	plant3DUpdater       Plant3DStageUpdaterInterface
	galleryExporter      GalleryExporterInterface

	// maps
	m_Plant_Library map[*PlantAbstract]*Library
}

func NewStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
	persistanceFile string,
	threeJSUpdater ThreeJSStageUpdaterInterface,
	stool3DUpdater Stool3DStageUpdaterInterface,
	clock3DUpdater Clock3DStageUpdaterInterface,
	plant3DUpdater Plant3DStageUpdaterInterface,
) (stager *Stager) {
	return newStager(r, stage, probeForm, persistanceFile, threeJSUpdater, stool3DUpdater, clock3DUpdater, plant3DUpdater, false)
}

func NewEmbeddedStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
) (stager *Stager) {
	return newStager(r, stage, probeForm, "", nil, nil, nil, nil, true)
}

func newStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
	persistanceFile string,
	threeJSUpdater ThreeJSStageUpdaterInterface,
	stool3DUpdater Stool3DStageUpdaterInterface,
	clock3DUpdater Clock3DStageUpdaterInterface,
	plant3DUpdater Plant3DStageUpdaterInterface,
	embedded bool,
) (stager *Stager) {

	stager = new(Stager)

	stager.stage = stage
	stager.SetEmbedded(embedded)
	if embedded {
		stager.probeForm = stager.WrapEmbeddedProbe(probeForm)
	} else {
		stager.probeForm = probeForm
	}
	stager.persistanceFile = persistanceFile
	stager.threeJSUpdater = threeJSUpdater
	stager.stool3DUpdater = stool3DUpdater
	stager.clock3DUpdater = clock3DUpdater
	stager.plant3DUpdater = plant3DUpdater

	// the root split name is "" by convention for standalone applications
	stager.buttonStage = button_stack.NewStack(r, stager.SubStackName("button"), "", "", "", true, true).Stage
	stager.loadStage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("load"))
	stager.loadStageMultistage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("multistage"))
	stager.sliderStage = form_stack.NewStack(r, stager.SubStackName("plantFormStage"), "", "", "", true, true).Stage
	stager.sliderStoolStage = form_stack.NewStack(r, stager.SubStackName("sliderStoolStage"), "", "", "", true, true).Stage
	stager.sliderClockLegacyStage = form_stack.NewStack(r, stager.SubStackName("sliderClockLegacyStage"), "", "", "", true, true).Stage
	stager.sliderClockStage = form_stack.NewStack(r, stager.SubStackName("sliderClockStage"), "", "", "", true, true).Stage
	stager.sliderMirrorStage = form_stack.NewStack(r, stager.SubStackName("sliderMirrorStage"), "", "", "", true, true).Stage
	stager.sliderTableStage = form_stack.NewStack(r, stager.SubStackName("sliderTableStage"), "", "", "", true, true).Stage
	stager.sliderSofaStage = form_stack.NewStack(r, stager.SubStackName("sliderSofaStage"), "", "", "", true, true).Stage
	stager.sliderMusicStage = form_stack.NewStack(r, stager.SubStackName("sliderMusicStage"), "", "", "", true, true).Stage
	stager.splitStage = split_stack.NewStack(r, stager.RootOrEmbeddedSplitStackName(), "", "", "", false, false).Stage
	stager.ssgStage = ssg_stack.NewLevel1Stack(stager.SubStackName("ssg"), "", "", true, true).Stage
	stager.svgPlantStage = svg_stack.NewStack(r, stager.SubStackName("svgPlantStage"), "", "", "", true, true).Stage
	stager.svgVaseStage = svg_stack.NewStack(r, stager.SubStackName("svgVaseStage"), "", "", "", true, true).Stage
	stager.svgMusicStage = svg_stack.NewStack(r, stager.SubStackName("svgMusicStage"), "", "", "", true, true).Stage
	stager.svgStage = stager.svgPlantStage
	stager.buttonMusicStage = button_stack.NewStack(r, stager.SubStackName("buttonMusicStage"), "", "", "", true, true).Stage
	stager.toneStage = tone_stack.NewStack(r, stager.SubStackName("toneStage"), "", "", "", true, true).Stage
	stager.cursorStage = cursor_stack.NewStack(r, stager.SubStackName("cursorStage"), "", "", "", true, true).Stage
	stager.threejsStage = threejs_stack.NewStack(r, stager.SubStackName("threejs"), "", "", "", true, true).Stage
	stager.stool3dStage = threejs_stack.NewStack(r, stager.SubStackName("stool3d"), "", "", "", true, true).Stage
	stager.clockLegacy3dStage = threejs_stack.NewStack(r, stager.SubStackName("clockLegacy3d"), "", "", "", true, true).Stage
	stager.clock3dStage = threejs_stack.NewStack(r, stager.SubStackName("clock3d"), "", "", "", true, true).Stage
	stager.mirror3dStage = threejs_stack.NewStack(r, stager.SubStackName("mirror3d"), "", "", "", true, true).Stage
	stager.table3dStage = threejs_stack.NewStack(r, stager.SubStackName("table3d"), "", "", "", true, true).Stage
	stager.sofa3dStage = threejs_stack.NewStack(r, stager.SubStackName("sofa3d"), "", "", "", true, true).Stage
	stager.plant3dStage = threejs_stack.NewStack(r, stager.SubStackName("plant3d"), "", "", "", true, true).Stage
	stager.markdownStage = markdown_stack.NewStack(r, stager.SubStackName("markdown"), "", "", "", true, true).Stage
	stager.renderMarkdownStage = markdown_stack.NewStack(r, stager.SubStackName("renderMarkdown"), "", "", "", true, true).Stage
	stager.renderButtonStage = button_stack.NewStack(r, stager.SubStackName("renderButton"), "", "", "", true, true).Stage

	stager.cursor = new(cursor.Cursor).Stage(stager.cursorStage)
	stager.cursorStage.Commit()

	stager.treeStage2D = tree_stack.NewStack(r, stager.SubStackName("treeStage2D"), "", "", "", true, true).Stage
	stager.treeStage3D = tree_stack.NewStack(r, stager.SubStackName("treeStage3D"), "", "", "", true, true).Stage

	stager.createViews()

	beforeCommit := func(stage *Stage) {
		stager.enforceSemantic()
	}
	afterCommit := func(stage *Stage) {
		stager.RefreshViews()
		stager.NotifyEmbeddedCommit()
	}

	stager.stage.RegisterBeforeCommit(beforeCommit)
	stager.stage.RegisterAfterCommit(afterCommit)

	beforeCommit(stager.stage)
	stager.RefreshViews()

	if stager.probeForm != nil {
		for plant := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			if plant.IsSelected {
				stager.probeForm.FillUpFormFromGongstruct(plant, GetPointerToGongstructName[*PlantAbstract]())
				break
			}
		}
	}
	return
}

func (stager *Stager) RefreshViews() {
	stager.createViews()
	stager.ux_tree() // DSM mandatory name, to be changed
	if !stager.IsEmbedded() {
		stager.button()
		stager.load()
	}
	stager.ux_markdown()
	stager.ux_raytraced_render()
	stager.ux_button_render()
	stager.updateSelectedViewFromPlant(stager.GetCurrentPlant())
	stager.ux_slider()
	stager.ux_slider_stool()
	stager.ux_slider_clock_legacy()
	stager.ux_slider_clock()
	stager.ux_slider_mirror()
	stager.ux_slider_table()
	stager.ux_slider_sofa()
	stager.ux_slider_music()
	stager.ux_button_music()
	stager.ux_svg_plant_diagram()
	stager.ux_svg_music()
	stager.ux_tone_music()
	stager.ux_cursor_music()
	stager.UpdateThreeJSStage()
	stager.UpdateStool3DStage()
	stager.UpdateClockLegacy3DStage()
	stager.UpdateClock3DStage()
	stager.UpdateMirror3DStage()
	stager.UpdateTable3DStage()
	stager.UpdateSofa3DStage()
	stager.UpdatePlant3DStage()
	if stager.probeForm != nil {
		stager.probeForm.Refresh()
	}
}

func (stager *Stager) GetTreeStage() *tree.Stage {
	return stager.treeStage2D
}

func (stager *Stager) GetStage() *Stage {
	return stager.stage
}

func (stager *Stager) EnforceSemantic() {
	stager.enforceSemantic()
}

func (stager *Stager) UxSlider() {
	stager.ux_slider()
}

func (stager *Stager) UxSliderStool() {
	stager.ux_slider_stool()
}

func (stager *Stager) SetThreeJSUpdater(updater ThreeJSStageUpdaterInterface) {
	stager.threeJSUpdater = updater
}

func (stager *Stager) UpdateThreeJSStage() {
	if stager.threeJSUpdater != nil {
		stager.threeJSUpdater.UpdateThreeJSStage(stager)
	}
}

func (stager *Stager) UpdateCutoffPlane() {
	if stager.threeJSUpdater != nil {
		stager.threeJSUpdater.UpdateCutoffPlane(stager)
	}
}

func (stager *Stager) UpdateAmbientLight() {
	if stager.threeJSUpdater != nil {
		stager.threeJSUpdater.UpdateAmbientLight(stager)
	}
}

func (stager *Stager) SetStool3DUpdater(updater Stool3DStageUpdaterInterface) {
	stager.stool3DUpdater = updater
}

func (stager *Stager) UpdateStool3DStage() {
	if stager.stool3DUpdater != nil {
		stager.stool3DUpdater.UpdateStool3DStage(stager)
	}
}

func (stager *Stager) GenerateStoolOBJ(plant *PlantAbstract) string {
	if stager.stool3DUpdater != nil {
		return stager.stool3DUpdater.GenerateStoolOBJ(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateStoolSTL(plant *PlantAbstract) string {
	if stager.stool3DUpdater != nil {
		return stager.stool3DUpdater.GenerateStoolSTL(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateStoolCNCStackOBJ(plant *PlantAbstract) string {
	if stager.stool3DUpdater != nil {
		return stager.stool3DUpdater.GenerateStoolCNCStackOBJ(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateStoolCNCStackSTL(plant *PlantAbstract) string {
	if stager.stool3DUpdater != nil {
		return stager.stool3DUpdater.GenerateStoolCNCStackSTL(stager, plant)
	}
	return ""
}

func (stager *Stager) ComputeStoolCNCInsights(plant *PlantAbstract) (StoolCNCInsights, bool) {
	if stager.stool3DUpdater != nil {
		return stager.stool3DUpdater.ComputeStoolCNCInsights(stager, plant)
	}
	return StoolCNCInsights{}, false
}

func (stager *Stager) GenerateStool2DDWG(plant *PlantAbstract) []byte {
	if stager.stool3DUpdater != nil {
		return stager.stool3DUpdater.GenerateStool2DDWG(stager, plant)
	}
	return nil
}

func (stager *Stager) GenerateStool3DDWG(plant *PlantAbstract) []byte {
	if stager.stool3DUpdater != nil {
		return stager.stool3DUpdater.GenerateStool3DDWG(stager, plant)
	}
	return nil
}

func (stager *Stager) GenerateStoolHaussmannBlenderPy(plant *PlantAbstract) string {
	if stager.stool3DUpdater != nil {
		return stager.stool3DUpdater.GenerateStoolHaussmannBlenderPy(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateStoolManufacturingPDF(plant *PlantAbstract) []byte {
	if stager.stool3DUpdater != nil {
		return stager.stool3DUpdater.GenerateStoolManufacturingPDF(stager, plant)
	}
	return nil
}

func NewStagerForTest(stage *Stage) *Stager {
	stager := new(Stager)
	stager.stage = stage
	return stager
}

func (stager *Stager) EnforceSemanticForTest() {
	stager.enforceSemantic()
}

func (stager *Stager) StartMovieRecordingTubeVase3D(plant *PlantAbstract, tubeVase3DDiagram *TubeVase3DDiagram) {
	if stager.threeJSUpdater != nil {
		stager.threeJSUpdater.StartMovieRecordingTubeVase3D(stager, plant, tubeVase3DDiagram)
	}
}

func (stager *Stager) StopMovieRecording() {
	if stager.threeJSUpdater != nil {
		stager.threeJSUpdater.StopMovieRecording(stager)
	}
}

func (stager *Stager) IsMovieRecording() bool {
	if stager.threeJSUpdater != nil {
		return stager.threeJSUpdater.IsMovieRecording()
	}
	return false
}

func (stager *Stager) GetMovieRecordingFrameCount() int {
	if stager.threeJSUpdater != nil {
		return stager.threeJSUpdater.GetMovieRecordingFrameCount()
	}
	return 0
}

func (stager *Stager) GetSvgStage() *svg.Stage {
	return stager.svgStage
}

type BeforeCommitImplementation struct {
	stager *Stager
}

func (c *BeforeCommitImplementation) BeforeCommit(stage *Stage) {

}

func (stager *Stager) GetSvgObject() *svg.SVG {
	return stager.svgObject
}

func (stager *Stager) GetCurrentPlant() *PlantAbstract {
	return stager.selectedPlant
}

func (stager *Stager) SetCurrentPlant(plant *PlantAbstract) {
	stager.selectedPlant = plant
	if plant != nil {
		stager.selectedLibrary = nil
	}
}

func (stager *Stager) GetSelectedLibrary() *Library {
	return stager.selectedLibrary
}

func (stager *Stager) SetSelectedLibrary(library *Library) {
	stager.selectedLibrary = library
}

func (stager *Stager) ResolveLibraryRenderingPrecision(library *Library) RenderingPrecision {
	for lib := library; lib != nil; lib = lib.GetOwningLibrary() {
		if lib.RenderingPrecision != "" {
			return NormalizeRenderingPrecision(lib.RenderingPrecision)
		}
		if lib.IsRootLibrary {
			break
		}
	}
	if stager != nil && stager.stage != nil {
		if root := stager.GetRootLibrary(); root != nil && root.RenderingPrecision != "" {
			return NormalizeRenderingPrecision(root.RenderingPrecision)
		}
	}
	return DefaultRenderingPrecision
}

func (stager *Stager) GetRenderingPrecision() RenderingPrecision {
	if stager == nil || stager.stage == nil {
		return DefaultRenderingPrecision
	}
	return stager.ResolveLibraryRenderingPrecision(stager.GetRootLibrary())
}

func (stager *Stager) ResolvePlantRenderingPrecision(plant *PlantAbstract) RenderingPrecision {
	if plant != nil {
		if lib := plant.GetOwningLibrary(); lib != nil {
			return stager.ResolveLibraryRenderingPrecision(lib)
		}
		if stager != nil && stager.stage != nil {
			for _, lib := range stager.stage.GetInstancesSorted[*Library]() {
				for _, p := range lib.Plants {
					if p == plant {
						return stager.ResolveLibraryRenderingPrecision(lib)
					}
				}
			}
		}
	}
	return stager.GetRenderingPrecision()
}

func (stager *Stager) GetSliderStage() *form.Stage {
	return stager.sliderStage
}

func (stager *Stager) GetThreejsStage() *threejs.Stage {
	return stager.threejsStage
}

func (stager *Stager) SetThreejsStage(stage *threejs.Stage) {
	stager.threejsStage = stage
}

func (stager *Stager) GetStool3dStage() *threejs.Stage {
	return stager.stool3dStage
}

func (stager *Stager) GetSliderStoolStage() *form.Stage {
	return stager.sliderStoolStage
}

func (stager *Stager) SetClockLegacy3DUpdater(updater ClockLegacy3DStageUpdaterInterface) {
	stager.clockLegacy3DUpdater = updater
	stager.UpdateClockLegacy3DStage()
}

func (stager *Stager) UpdateClockLegacy3DStage() {
	if stager.clockLegacy3DUpdater != nil {
		stager.clockLegacy3DUpdater.UpdateClockLegacy3DStage(stager)
	}
}

func (stager *Stager) GetClockLegacy3dStage() *threejs.Stage {
	return stager.clockLegacy3dStage
}

func (stager *Stager) GetSliderClockLegacyStage() *form.Stage {
	return stager.sliderClockLegacyStage
}

func (stager *Stager) SetClock3DUpdater(updater Clock3DStageUpdaterInterface) {
	stager.clock3DUpdater = updater
}

func (stager *Stager) UpdateClock3DStage() {
	if stager.clock3DUpdater != nil {
		stager.clock3DUpdater.UpdateClock3DStage(stager)
	}
}

func (stager *Stager) GenerateClockOBJ(plant *PlantAbstract) string {
	if stager.clock3DUpdater != nil {
		return stager.clock3DUpdater.GenerateClockOBJ(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateClockSTL(plant *PlantAbstract) string {
	if stager.clock3DUpdater != nil {
		return stager.clock3DUpdater.GenerateClockSTL(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateClock2DDXF(plant *PlantAbstract) string {
	if stager.clock3DUpdater != nil {
		return stager.clock3DUpdater.GenerateClock2DDXF(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateClockMuseumBlenderPy(plant *PlantAbstract) string {
	if stager.clock3DUpdater != nil {
		return stager.clock3DUpdater.GenerateClockMuseumBlenderPy(stager, plant)
	}
	return ""
}

func (stager *Stager) GetClock3dStage() *threejs.Stage {
	return stager.clock3dStage
}

func (stager *Stager) GetSliderClockStage() *form.Stage {
	return stager.sliderClockStage
}

func (stager *Stager) SetMirror3DUpdater(updater Mirror3DStageUpdaterInterface) {
	stager.mirror3DUpdater = updater
	stager.UpdateMirror3DStage()
}

func (stager *Stager) UpdateMirror3DStage() {
	if stager.mirror3DUpdater != nil {
		stager.mirror3DUpdater.UpdateMirror3DStage(stager)
	}
}

func (stager *Stager) GenerateMirrorOBJ(plant *PlantAbstract) string {
	if stager.mirror3DUpdater != nil {
		return stager.mirror3DUpdater.GenerateMirrorOBJ(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateMirrorSTL(plant *PlantAbstract) string {
	if stager.mirror3DUpdater != nil {
		return stager.mirror3DUpdater.GenerateMirrorSTL(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateMirror2DDXF(plant *PlantAbstract) string {
	if stager.mirror3DUpdater != nil {
		return stager.mirror3DUpdater.GenerateMirror2DDXF(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateMirrorMuseumBlenderPy(plant *PlantAbstract) string {
	if stager.mirror3DUpdater != nil {
		return stager.mirror3DUpdater.GenerateMirrorMuseumBlenderPy(stager, plant)
	}
	return ""
}

func (stager *Stager) GetMirror3dStage() *threejs.Stage {
	return stager.mirror3dStage
}

func (stager *Stager) GetSliderMirrorStage() *form.Stage {
	return stager.sliderMirrorStage
}

func (stager *Stager) SetTable3DUpdater(updater Table3DStageUpdaterInterface) {
	stager.table3DUpdater = updater
	stager.UpdateTable3DStage()
}

func (stager *Stager) UpdateTable3DStage() {
	if stager.table3DUpdater != nil {
		stager.table3DUpdater.UpdateTable3DStage(stager)
	}
}

func (stager *Stager) GenerateTableOBJ(plant *PlantAbstract) string {
	if stager.table3DUpdater != nil {
		return stager.table3DUpdater.GenerateTableOBJ(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateTableSTL(plant *PlantAbstract) string {
	if stager.table3DUpdater != nil {
		return stager.table3DUpdater.GenerateTableSTL(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateTable2DDXF(plant *PlantAbstract) string {
	if stager.table3DUpdater != nil {
		return stager.table3DUpdater.GenerateTable2DDXF(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateTableMuseumBlenderPy(plant *PlantAbstract) string {
	if stager.table3DUpdater != nil {
		return stager.table3DUpdater.GenerateTableMuseumBlenderPy(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateTableStoolsDetachedBlenderPy(plant *PlantAbstract) string {
	if stager.table3DUpdater != nil {
		return stager.table3DUpdater.GenerateTableStoolsDetachedBlenderPy(stager, plant)
	}
	return ""
}

func (stager *Stager) GetTable3dStage() *threejs.Stage {
	return stager.table3dStage
}

func (stager *Stager) GetSliderTableStage() *form.Stage {
	return stager.sliderTableStage
}

func (stager *Stager) SetSofa3DUpdater(updater Sofa3DStageUpdaterInterface) {
	stager.sofa3DUpdater = updater
	stager.UpdateSofa3DStage()
}

func (stager *Stager) UpdateSofa3DStage() {
	if stager.sofa3DUpdater != nil {
		stager.sofa3DUpdater.UpdateSofa3DStage(stager)
	}
}

func (stager *Stager) GenerateSofaOBJ(plant *PlantAbstract) string {
	if stager.sofa3DUpdater != nil {
		return stager.sofa3DUpdater.GenerateSofaOBJ(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateSofaSTL(plant *PlantAbstract) string {
	if stager.sofa3DUpdater != nil {
		return stager.sofa3DUpdater.GenerateSofaSTL(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateSofa2DDXF(plant *PlantAbstract) string {
	if stager.sofa3DUpdater != nil {
		return stager.sofa3DUpdater.GenerateSofa2DDXF(stager, plant)
	}
	return ""
}

func (stager *Stager) GenerateSofaMuseumBlenderPy(plant *PlantAbstract) string {
	if stager.sofa3DUpdater != nil {
		return stager.sofa3DUpdater.GenerateSofaMuseumBlenderPy(stager, plant)
	}
	return ""
}

func (stager *Stager) GetSofa3dStage() *threejs.Stage {
	return stager.sofa3dStage
}

func (stager *Stager) GetSliderSofaStage() *form.Stage {
	return stager.sliderSofaStage
}

func (stager *Stager) GetMarkdownStage() *markdown.Stage {
	return stager.markdownStage
}

func (stager *Stager) GetSvgVaseStage() *svg.Stage {
	return stager.svgVaseStage
}

func (stager *Stager) SetPlant3DUpdater(updater Plant3DStageUpdaterInterface) {
	stager.plant3DUpdater = updater
}

func (stager *Stager) UpdatePlant3DStage() {
	if stager.plant3DUpdater != nil {
		stager.plant3DUpdater.UpdatePlant3DStage(stager)
	}
}

func (stager *Stager) GetPlant3dStage() *threejs.Stage {
	return stager.plant3dStage
}

func (stager *Stager) SetGalleryExporter(exporter GalleryExporterInterface) {
	stager.galleryExporter = exporter
}

func (stager *Stager) GenerateGalleryMuseumBlenderPy() string {
	if stager.galleryExporter != nil {
		return stager.galleryExporter.GenerateGalleryMuseumBlenderPy(stager)
	}
	return ""
}


