// generated code - do not edit
package models

// insertion point
// ControlPointOrchestrator
type ControlPointOrchestrator struct {
}

func (orchestrator *ControlPointOrchestrator) OnAfterUpdate(
	gongsvgStage *Stage,
	stagedControlPoint, backRepoControlPoint *ControlPoint) {

	stagedControlPoint.OnAfterUpdate(gongsvgStage, stagedControlPoint, backRepoControlPoint)
}

// LineOrchestrator
type LineOrchestrator struct {
}

func (orchestrator *LineOrchestrator) OnAfterUpdate(
	gongsvgStage *Stage,
	stagedLine, backRepoLine *Line) {

	stagedLine.OnAfterUpdate(gongsvgStage, stagedLine, backRepoLine)
}

// LinkOrchestrator
type LinkOrchestrator struct {
}

func (orchestrator *LinkOrchestrator) OnAfterUpdate(
	gongsvgStage *Stage,
	stagedLink, backRepoLink *Link) {

	stagedLink.OnAfterUpdate(gongsvgStage, stagedLink, backRepoLink)
}

// LinkAnchoredTextOrchestrator
type LinkAnchoredTextOrchestrator struct {
}

func (orchestrator *LinkAnchoredTextOrchestrator) OnAfterUpdate(
	gongsvgStage *Stage,
	stagedLinkAnchoredText, backRepoLinkAnchoredText *LinkAnchoredText) {

	stagedLinkAnchoredText.OnAfterUpdate(gongsvgStage, stagedLinkAnchoredText, backRepoLinkAnchoredText)
}

// MenuItemOrchestrator
type MenuItemOrchestrator struct {
}

func (orchestrator *MenuItemOrchestrator) OnAfterUpdate(
	gongsvgStage *Stage,
	stagedMenuItem, backRepoMenuItem *MenuItem) {

	stagedMenuItem.OnAfterUpdate(gongsvgStage, stagedMenuItem, backRepoMenuItem)
}

// PointOrchestrator
type PointOrchestrator struct {
}

func (orchestrator *PointOrchestrator) OnAfterUpdate(
	gongsvgStage *Stage,
	stagedPoint, backRepoPoint *Point) {

	stagedPoint.OnAfterUpdate(gongsvgStage, stagedPoint, backRepoPoint)
}

// RectOrchestrator
type RectOrchestrator struct {
}

func (orchestrator *RectOrchestrator) OnAfterUpdate(
	gongsvgStage *Stage,
	stagedRect, backRepoRect *Rect) {

	stagedRect.OnAfterUpdate(gongsvgStage, stagedRect, backRepoRect)
}

// SVGOrchestrator
type SVGOrchestrator struct {
}

func (orchestrator *SVGOrchestrator) OnAfterUpdate(
	gongsvgStage *Stage,
	stagedSVG, backRepoSVG *SVG) {

	stagedSVG.OnAfterUpdate(gongsvgStage, stagedSVG, backRepoSVG)
}

// SvgTextOrchestrator
type SvgTextOrchestrator struct {
}

func (orchestrator *SvgTextOrchestrator) OnAfterUpdate(
	gongsvgStage *Stage,
	stagedSvgText, backRepoSvgText *SvgText) {

	stagedSvgText.OnAfterUpdate(gongsvgStage, stagedSvgText, backRepoSvgText)
}

// SetOrchestratorOnAfterUpdate is the Stage method for setting orchestrators.
func (stage *Stage) SetOrchestratorOnAfterUpdate[Type Gongstruct]() {

	var ret Type

	switch any(ret).(type) {
	// insertion point
	case ControlPoint:
		stage.OnAfterControlPointUpdateCallback = new(ControlPointOrchestrator)
	case Line:
		stage.OnAfterLineUpdateCallback = new(LineOrchestrator)
	case Link:
		stage.OnAfterLinkUpdateCallback = new(LinkOrchestrator)
	case LinkAnchoredText:
		stage.OnAfterLinkAnchoredTextUpdateCallback = new(LinkAnchoredTextOrchestrator)
	case MenuItem:
		stage.OnAfterMenuItemUpdateCallback = new(MenuItemOrchestrator)
	case Point:
		stage.OnAfterPointUpdateCallback = new(PointOrchestrator)
	case Rect:
		stage.OnAfterRectUpdateCallback = new(RectOrchestrator)
	case SVG:
		stage.OnAfterSVGUpdateCallback = new(SVGOrchestrator)
	case SvgText:
		stage.OnAfterSvgTextUpdateCallback = new(SvgTextOrchestrator)
	}

}
