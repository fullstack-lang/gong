// generated code (do not edit)
package models

import (
	"strings"

	split "github.com/fullstack-lang/gong/lib/split/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"
)

// EmbeddedStagerIF is implemented by any DSM Stager so a composing DSM can
// coordinate cross-stager live refreshes without importing concrete internals.
type EmbeddedStagerIF interface {
	RefreshViews()
	SetOnEmbeddedCommit(fn func())
}

var (
	map_Stager_isEmbedded       = make(map[*Stager]bool)
	map_Stager_onEmbeddedCommit = make(map[*Stager]func())
	map_Stager_inRootCommit     = make(map[*Stager]bool)
	map_Stager_rootHookBound    = make(map[*Stager]bool)
)

// SubStackName prefixes a UI sub-stack suffix with stager.stage.GetName()
// (e.g. "process-tree", "composite_structure-shapeForm") so multiple DSM Stagers
// can share a single http.ServeMux and WASM socket registry without collision.
func (stager *Stager) SubStackName(suffix string) string {
	prefix := ""
	if stager != nil && stager.stage != nil {
		prefix = stager.stage.GetName()
	}
	if prefix == "" {
		return suffix
	}
	if suffix == "" {
		return prefix
	}
	return prefix + "-" + suffix
}

// RootOrEmbeddedSplitStackName returns "" for a standalone root Stager (which owns
// the Angular root <lib-split-specific> view) and "<stageName>-split" for an
// embedded child Stager so it never overwrites the root "" split stack.
func (stager *Stager) RootOrEmbeddedSplitStackName() string {
	if stager.IsEmbedded() {
		name := stager.SubStackName("split")
		if name == "" {
			return "embedded-split"
		}
		return name
	}
	return ""
}

func (stager *Stager) SetEmbedded(embedded bool) {
	if stager == nil {
		return
	}
	stagerStateMutex.Lock()
	map_Stager_isEmbedded[stager] = embedded
	stagerStateMutex.Unlock()
}

func (stager *Stager) IsEmbedded() bool {
	if stager == nil {
		return false
	}
	stagerStateMutex.Lock()
	v := map_Stager_isEmbedded[stager]
	stagerStateMutex.Unlock()
	return v
}

func (stager *Stager) SetOnEmbeddedCommit(fn func()) {
	if stager == nil {
		return
	}
	stagerStateMutex.Lock()
	map_Stager_onEmbeddedCommit[stager] = fn
	stagerStateMutex.Unlock()
}

// NotifyEmbeddedCommit notifies the parent composing Stager (if any) when an
// embedded DSM stage commits directly from an interactive event in its own view.
func (stager *Stager) NotifyEmbeddedCommit() {
	if stager == nil || !stager.IsEmbedded() {
		return
	}
	stagerStateMutex.Lock()
	fn := map_Stager_onEmbeddedCommit[stager]
	stagerStateMutex.Unlock()
	if fn != nil {
		fn()
	}
}

// BindEmbeddedStagers wires one or more embedded imported DSM Stagers to this
// composing root Stager so direct edits inside any embedded DSM view clean/sync
// cross-stage reverse interfaces, persist/update unified undo-redo & dirty Save
// cues, and refresh the composing & sibling DSM views without cascading commits.
func (stager *Stager) BindEmbeddedStagers(children ...EmbeddedStagerIF) {
	if stager == nil || stager.stage == nil || len(children) == 0 {
		return
	}

	stagerStateMutex.Lock()
	alreadyBound := map_Stager_rootHookBound[stager]
	map_Stager_rootHookBound[stager] = true
	stagerStateMutex.Unlock()

	if !alreadyBound {
		stager.stage.RegisterBeforeCommit(func(*Stage) {
			stagerStateMutex.Lock()
			map_Stager_inRootCommit[stager] = true
			stagerStateMutex.Unlock()
		})
		stager.stage.RegisterAfterCommit(func(*Stage) {
			stagerStateMutex.Lock()
			map_Stager_inRootCommit[stager] = false
			stagerStateMutex.Unlock()
		})
	}

	for _, child := range children {
		if child == nil {
			continue
		}
		currentChild := child
		currentChild.SetOnEmbeddedCommit(func() {
			stagerStateMutex.Lock()
			if map_Stager_inRootCommit[stager] {
				stagerStateMutex.Unlock()
				return
			}
			map_Stager_inRootCommit[stager] = true
			stagerStateMutex.Unlock()

			defer func() {
				stagerStateMutex.Lock()
				map_Stager_inRootCommit[stager] = false
				stagerStateMutex.Unlock()
			}()

			stager.stage.Clean()
			if sri, ok := any(stager.stage).(interface{ SyncReverseInterfaces() }); ok {
				sri.SyncReverseInterfaces()
			}
			if sem, ok := any(stager).(interface{ enforceSemantic() bool }); ok {
				sem.enforceSemantic()
			} else {
				stager.stage.StageCore.RunBeforeCommitHooks()
			}
			if sri, ok := any(stager.stage).(interface{ SyncReverseInterfaces() }); ok {
				sri.SyncReverseInterfaces()
			}

			// Persist directory/file & record unified delta commit without re-firing AfterCommit hooks
			stager.stage.CommitWithSuspendedCallbacks()

			if rv, ok := any(stager).(interface{ RefreshViews() }); ok {
				rv.RefreshViews()
			} else {
				stager.stage.StageCore.RunAfterCommitHooks()
			}

			for _, sibling := range children {
				if sibling != nil && sibling != currentChild {
					sibling.RefreshViews()
				}
			}
		})
	}
}

type embeddedProbeWrapper struct {
	GongProbeIF
	stager *Stager
}

func (w *embeddedProbeWrapper) SetUpdateSliceOfPointersCallback(cb func(instance any, fieldName string, slicePtr any)) {
	if w.GongProbeIF == nil {
		return
	}
	if reg, ok := any(w.GongProbeIF).(interface {
		RegisterUpdateSliceOfPointersCallback(key any, cb func(instance any, fieldName string, slicePtr any))
	}); ok {
		reg.RegisterUpdateSliceOfPointersCallback(w.stager, cb)
		return
	}
	w.GongProbeIF.SetUpdateSliceOfPointersCallback(cb)
}

// WrapEmbeddedProbe isolates per-stager slice update callbacks when multiple
// embedded Stagers share a single StageSet Probe.
func (stager *Stager) WrapEmbeddedProbe(probeForm ProbeIF) ProbeIF {
	if probeForm == nil {
		return nil
	}
	return &embeddedProbeWrapper{
		GongProbeIF: probeForm,
		stager:      stager,
	}
}

func (stager *Stager) GetSplitStage() *split.Stage {
	if stager == nil {
		return nil
	}
	return stager.splitStage
}

func (stager *Stager) GetProbeForm() ProbeIF {
	if stager == nil {
		return nil
	}
	return stager.probeForm
}

func getPrimaryTreeStackName(stager *Stager) string {
	if stager == nil {
		return ""
	}
	if ts, ok := any(stager).(interface{ GetTreeStage() *tree.Stage }); ok {
		if stage := ts.GetTreeStage(); stage != nil {
			return stage.GetName()
		}
	}
	return stager.SubStackName("tree")
}

func (stager *Stager) buildSidebarAreas(treeStackName string, treePct float64, loadPct float64, buttonPct float64) []*split.AsSplitArea {
	if stager.IsEmbedded() || stager.loadStage == nil || stager.buttonStage == nil {
		return []*split.AsSplitArea{
			{
				Name:             "Libraries",
				Size:             100,
				ShowNameInHeader: false,
				Tree: &split.Tree{
					StackName: treeStackName,
				},
			},
		}
	}
	if buttonPct > 0 && buttonPct < 12 {
		delta := 12 - buttonPct
		if treePct > delta+20 {
			treePct -= delta
			buttonPct = 12
		}
	}
	return []*split.AsSplitArea{
		{
			Name:             "Libraries",
			Size:             treePct,
			ShowNameInHeader: false,
			Tree: &split.Tree{
				StackName: treeStackName,
			},
		},
		{
			Size: loadPct,
			Load: &split.Load{
				StackName: stager.loadStage.GetName(),
			},
		},
		{
			Size: buttonPct,
			Button: &split.Button{
				StackName: stager.buttonStage.GetName(),
			},
		},
	}
}

func (stager *Stager) buildFormsAsSplit() *split.AsSplit {
	formStackName := ""
	if stager.probeForm != nil && stager.probeForm.GetFormStage() != nil {
		formStackName = stager.probeForm.GetFormStage().GetName()
	} else if stager.stage != nil {
		formStackName = stager.stage.GetProbeFormStageName()
	}
	shapeFormStackName := ""
	if sfs := getShapeFormStage(stager); sfs != nil {
		shapeFormStackName = sfs.GetName()
	} else {
		shapeFormStackName = stager.SubStackName("shapeForm")
	}
	return gongprobe.CreateFormsLayout(formStackName, shapeFormStackName)
}

func (stager *Stager) buildStandardMainEditSplitArea(
	svgStackName string,
	sidebarPct float64,
	mainPct float64,
	formsPct float64,
) *split.AsSplitArea {
	treeStackName := getPrimaryTreeStackName(stager)
	svgPct := 100 - sidebarPct
	return &split.AsSplitArea{
		Name:             stager.SubStackName("main-edit"),
		ShowNameInHeader: false,
		Size:             100,
		AsSplit: &split.AsSplit{
			Name:      "main edit split",
			Direction: split.Horizontal,
			AsSplitAreas: []*split.AsSplitArea{
				{
					Name:             "Sidebar with tree and diagram",
					ShowNameInHeader: false,
					Size:             mainPct,
					AsSplit: &split.AsSplit{
						Name:      "as split",
						Direction: split.Horizontal,
						AsSplitAreas: []*split.AsSplitArea{
							{
								Size: sidebarPct,
								AsSplit: &split.AsSplit{
									Direction:    split.Vertical,
									AsSplitAreas: stager.buildSidebarAreas(treeStackName, 84, 8, 8),
								},
							},
							{
								Size: svgPct,
								Svg: &split.Svg{
									StackName: svgStackName,
								},
							},
						},
					},
				},
				{
					Size:    formsPct,
					AsSplit: stager.buildFormsAsSplit(),
				},
			},
		},
	}
}

// GetPersistenceLabel returns the active persistence file/directory path when
// backed by a marshall-on-commit hook, the uploaded file/directory name when
// loaded in-browser, or "no persistance" otherwise.
func (stager *Stager) GetPersistenceLabel() string {
	if stager == nil {
		return "no persistance"
	}
	if stager.stage != nil && stager.stage.OnInitCommitCallback != nil {
		if provider, ok := any(stager.stage.OnInitCommitCallback).(interface{ GetMarshallOnCommit() string }); ok {
			if p := provider.GetMarshallOnCommit(); p != "" {
				return p
			}
		}
	}
	stagerStateMutex.Lock()
	isDir := map_Stager_isDirMode[stager]
	dirName := map_Stager_dirName[stager]
	stagerStateMutex.Unlock()
	if isDir && dirName != "" {
		return dirName
	}
	if stager.fileName != "" {
		return stager.fileName
	}
	return "no persistance"
}

// StageTabTitle stages a browser tab split.Title ("<name> (<persistence>)") onto
// stager.splitStage when running as a standalone (non-embedded) DSM.
func (stager *Stager) StageTabTitle(dsmDisplayName string) {
	if stager == nil || stager.IsEmbedded() || stager.splitStage == nil {
		return
	}
	if dsmDisplayName == "" {
		dsmDisplayName = stager.GetPkgName()
		if dsmDisplayName == "" && stager.stage != nil {
			dsmDisplayName = stager.stage.GetName()
		}
		if dsmDisplayName == "" {
			dsmDisplayName = "DSM"
		} else {
			dsmDisplayName = strings.ToUpper(dsmDisplayName[:1]) + dsmDisplayName[1:]
		}
	}
	(&split.Title{
		Name: dsmDisplayName + " (" + stager.GetPersistenceLabel() + ")",
	}).Stage(stager.splitStage)
}

func (stager *Stager) buildStandardDiagramAndTreeSplitArea(
	svgStackName string,
	sidebarPct float64,
) *split.AsSplitArea {
	treeStackName := getPrimaryTreeStackName(stager)
	svgPct := 100 - sidebarPct
	return &split.AsSplitArea{
		Name:             stager.SubStackName("diagram-and-tree"),
		ShowNameInHeader: false,
		Size:             100,
		AsSplit: &split.AsSplit{
			Name:      "diagram and tree split",
			Direction: split.Horizontal,
			AsSplitAreas: []*split.AsSplitArea{
				{
					Size: sidebarPct,
					AsSplit: &split.AsSplit{
						Direction:    split.Vertical,
						AsSplitAreas: stager.buildSidebarAreas(treeStackName, 84, 8, 8),
					},
				},
				{
					Size: svgPct,
					Svg: &split.Svg{
						StackName: svgStackName,
					},
				},
			},
		},
	}
}
