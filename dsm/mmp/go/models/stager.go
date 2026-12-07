package models

import (
	"net/http"
	"strings"

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"

	split "github.com/fullstack-lang/gong/lib/split/go/models"
	split_stack "github.com/fullstack-lang/gong/lib/split/go/stack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	form_stack "github.com/fullstack-lang/gong/lib/form/go/stack"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	tree_stack "github.com/fullstack-lang/gong/lib/tree/go/stack"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	svg_stack "github.com/fullstack-lang/gong/lib/svg/go/stack"

	load_fullstack "github.com/fullstack-lang/gong/lib/load/go/fullstack"
	load "github.com/fullstack-lang/gong/lib/load/go/models"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"
)

type Stager struct {
	stage               *Stage
	splitStage          *split.Stage
	wbCaptureSplitStage *split.Stage
	corrSplitStage      *split.Stage
	wbBookSplitStage    *split.Stage
	probeForm           ProbeIF

	treeStage           *tree.Stage
	svgStage            *svg.Stage
	loadStage           *load.Stage
	loadStageMultistage *load.Stage
	buttonStage         *button.Stage
	shapeFormStage      *form.Stage

	// Embedded base DSM Stagers when running as the root composing Multi-DSM
	captureStager *capture.Stager
	bookStager    *book.Stager

	svgObject  *svg.SVG
	diagramMmp *DiagramMmp
	fileName   string

	map_Element_Diagrams map[AbstractType][]DiagramIF
	map_SvgRect_Target   map[*svg.Rect]any
	expandedTreeKeys     map[string]bool
}

func (stager *Stager) GetShapeFormStage() *form.Stage {
	return stager.shapeFormStage
}

func (stager *Stager) GetSvgObject() *svg.SVG {
	return stager.svgObject
}

func (stager *Stager) GetTreeStage() *tree.Stage {
	return stager.treeStage
}

func (stager *Stager) GetSvgStage() *svg.Stage {
	return stager.svgStage
}

func (stager *Stager) GetCaptureStager() *capture.Stager {
	return stager.captureStager
}

func (stager *Stager) GetBookStager() *book.Stager {
	return stager.bookStager
}

func (stager *Stager) GetCorrSplitStage() *split.Stage {
	return stager.corrSplitStage
}

func (stager *Stager) GetWbCaptureSplitStage() *split.Stage {
	return stager.wbCaptureSplitStage
}

func (stager *Stager) GetWbBookSplitStage() *split.Stage {
	return stager.wbBookSplitStage
}

func (stager *Stager) exportWebsite() {
	_, _ = stager.ExportBookWebsite()
}

// ExportBookWebsite synchronizes reverse interfaces and rendered Capture diagram SVGs,
// then delegates static HTML website generation (lib/ssg) to the Book DSM Stager.
func (stager *Stager) ExportBookWebsite() (string, error) {
	if stager.stage != nil {
		stager.stage.SyncReverseInterfaces()
		stager.stage.SyncContentCorrespondences()
	}
	stager.syncDiagramCorrespondenceSVGs()
	if stager.bookStager != nil {
		return stager.bookStager.ExportWebsite()
	}
	return "", nil
}

// ExportBookMarkdown synchronizes reverse interfaces and rendered Capture diagram SVGs,
// then delegates standalone Markdown (.md) export to the Book DSM Stager.
func (stager *Stager) ExportBookMarkdown() (string, error) {
	if stager.stage != nil {
		stager.stage.SyncReverseInterfaces()
		stager.stage.SyncContentCorrespondences()
	}
	stager.syncDiagramCorrespondenceSVGs()
	if stager.bookStager != nil {
		return stager.bookStager.ExportMarkdown()
	}
	return "", nil
}

// ExportBookDocx synchronizes reverse interfaces, dynamic Capture concept-set Markdown tables,
// and rendered Capture diagram SVGs, then delegates Microsoft Word (.docx) export to the Book DSM Stager.
func (stager *Stager) ExportBookDocx() (string, error) {
	if stager.stage != nil {
		stager.stage.SyncReverseInterfaces()
		stager.stage.SyncContentCorrespondences()
	}
	stager.syncDiagramCorrespondenceSVGs()
	if stager.bookStager != nil {
		return stager.bookStager.ExportDocx()
	}
	return "", nil
}

// syncDiagramCorrespondenceSVGs renders linked Capture diagrams into DiagramCorrespondence.renderedSVG
// (and syncs empty TargetImages[i].SvgContent) so Book website exports always reflect live diagrams.
func (stager *Stager) syncDiagramCorrespondenceSVGs() {
	if stager == nil || stager.stage == nil || stager.captureStager == nil {
		return
	}
	stager.stage.SyncContentCorrespondences()
	for _, dc := range stager.stage.GetInstancesByOrder[*DiagramCorrespondence]() {
		if dc == nil {
			continue
		}
		var svgs []string
		for _, diag := range dc.effectiveDiagrams() {
			if diag == nil {
				continue
			}
			if stager.stage.CaptureStage != nil && !stager.stage.CaptureStage.IsStaged(diag) {
				continue
			}
			if rendered := strings.TrimSpace(stager.captureStager.RenderDiagramSVGString(diag)); rendered != "" {
				svgs = append(svgs, rendered)
			}
		}
		dc.renderedSVG = strings.Join(svgs, "\n")
		if len(svgs) > 0 {
			for _, img := range dc.TargetImages {
				if img != nil && img.Format == book.IMAGE_SVG {
					img.SvgContent = svgs[0]
				}
			}
		}
	}
}

func (stager *Stager) RefreshViews() {
	if stager.stage != nil {
		stager.stage.SyncContentCorrespondences()
	}
	stager.syncDiagramCorrespondenceSVGs()
	stager.ux_tree()
	stager.svg()
	if !stager.IsEmbedded() {
		stager.button()
		stager.load()
	}
	if stager.probeForm != nil {
		stager.probeForm.Refresh()
	}
}

func (stager *Stager) getCurrentDiagram() *DiagramMmp {
	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramMmp]() {
		if diagram.IsChecked {
			return diagram
		}
	}
	return nil
}

func NewStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
) (stager *Stager) {
	return newStager(r, stage, probeForm, false)
}

func NewEmbeddedStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
) (stager *Stager) {
	return newStager(r, stage, probeForm, true)
}

func newStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
	embedded bool,
) (stager *Stager) {
	stager = new(Stager)

	stager.stage = stage
	stager.map_SvgRect_Target = make(map[*svg.Rect]any)
	stager.expandedTreeKeys = make(map[string]bool)
	stager.SetEmbedded(embedded)
	if embedded {
		stager.probeForm = stager.WrapEmbeddedProbe(probeForm)
	} else {
		stager.probeForm = probeForm
		stage.SetDeltaMode(true)
	}

	if stage != nil {
		stage.SyncReverseInterfaces()
		stage.SyncContentCorrespondences()
	}

	stager.splitStage = split_stack.NewStack(r, stager.RootOrEmbeddedSplitStackName(), "", "", "", false, false).Stage
	stager.wbCaptureSplitStage = split_stack.NewStack(r, stager.SubStackName("wb-capture-split"), "", "", "", false, false).Stage
	stager.corrSplitStage = split_stack.NewStack(r, stager.SubStackName("corr-split"), "", "", "", false, false).Stage
	stager.wbBookSplitStage = split_stack.NewStack(r, stager.SubStackName("wb-book-split"), "", "", "", false, false).Stage
	stager.treeStage = tree_stack.NewStack(r, stager.SubStackName("tree"), "", "", "", true, true).Stage
	stager.treeStage.RegisterBeforeCommit(func(treeStage *tree.Stage) {
		for node := range *treeStage.GetInstancesSet[*tree.Node]() {
			EnsureRenameIsFirst(node)
		}
	})
	stager.svgStage = svg_stack.NewStack(r, stager.SubStackName("svg"), "", "", "", true, true).Stage
	stager.loadStage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("load"))
	stager.loadStageMultistage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("multistage"))
	stager.buttonStage = button_stack.NewStack(r, stager.SubStackName("button"), "", "", "", true, true).Stage
	stager.shapeFormStage = form_stack.NewStack(r, stager.SubStackName("shapeForm"), "", "", "", true, true).Stage

	if !embedded && stage != nil {
		if stage.CaptureStage != nil {
			stager.captureStager = capture.NewEmbeddedStager(r, stage.CaptureStage, probeForm)
		}
		if stage.BookStage != nil {
			stager.bookStager = book.NewEmbeddedStager(r, stage.BookStage, probeForm)
			stager.bookStager.SetExternalLoadStage(stager.loadStage)
		}
		stager.BindEmbeddedStagers(stager.captureStager, stager.bookStager)
	}

	stager.createViews()

	beforeCommit := func(stage *Stage) {
		stager.enforceSemantic()
	}
	afterCommit := func(stage *Stage) {
		stage.SyncReverseInterfaces()
		stage.SyncContentCorrespondences()
		stager.RefreshViews()
		if !stager.IsEmbedded() {
			if stager.captureStager != nil {
				stager.captureStager.RefreshViews()
			}
			if stager.bookStager != nil {
				stager.bookStager.RefreshViews()
			}
		}
		stager.NotifyEmbeddedCommit()
	}

	stager.stage.RegisterBeforeCommit(beforeCommit)
	stager.stage.RegisterAfterCommit(afterCommit)
	beforeCommit(stager.stage)
	if stage != nil {
		stage.SyncReverseInterfaces()
		stage.SyncContentCorrespondences()
	}
	stager.RefreshViews()
	if !embedded {
		if stager.captureStager != nil {
			stager.captureStager.RefreshViews()
		}
		if stager.bookStager != nil {
			stager.bookStager.RefreshViews()
		}
	}

	return stager
}
