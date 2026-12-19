// generated code (do not edit)
package models

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/fullstack-lang/gong/app/git/go/fsbridge"
	git_models "github.com/fullstack-lang/gong/app/git/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	gong_runtime "github.com/fullstack-lang/gong/pkg/runtime"
)

const dsmGitViewName = "Git"

var (
	map_Stager_gitStager          = make(map[*Stager]*git_models.Stager)
	map_Stager_splitGitHookBound  = make(map[*Stager]bool)
	map_Stager_lastNonGitViewName = make(map[*Stager]string)
	map_Stager_wrappedSplitViews  = make(map[*Stager]map[*split.View]bool)
)

// GetActiveNativeDirectoryPath returns the local filesystem directory path when
// this DSM Stager is backed by native directory persistence (e.g. `edit --dir <path>`),
// or "" when running without native directory persistence.
func (stager *Stager) GetActiveNativeDirectoryPath() string {
	if stager == nil || stager.stage == nil || stager.stage.OnInitCommitCallback == nil {
		return ""
	}
	if provider, ok := any(stager.stage.OnInitCommitCallback).(interface{ GetMarshallOnCommit() string }); ok {
		p := strings.TrimSpace(provider.GetMarshallOnCommit())
		if p != "" && gong_runtime.IsDirectoryPath(p) {
			return p
		}
	}
	return ""
}

// GetActiveNativeFilePath returns the local filesystem .go file path when
// this DSM Stager is backed by native file persistence (e.g. `edit data/stage.go`),
// or "" when running without native file persistence.
func (stager *Stager) GetActiveNativeFilePath() string {
	if stager == nil || stager.stage == nil || stager.stage.OnInitCommitCallback == nil {
		return ""
	}
	if provider, ok := any(stager.stage.OnInitCommitCallback).(interface{ GetMarshallOnCommit() string }); ok {
		p := strings.TrimSpace(provider.GetMarshallOnCommit())
		if p != "" && !gong_runtime.IsDirectoryPath(p) {
			if !strings.HasSuffix(p, ".go") {
				p = p + ".go"
			}
			return p
		}
	}
	return ""
}

// HasActiveDirectory reports whether a directory is currently loaded or connected
// on this standalone DSM Stager (either via native CLI directory persistence or
// via browser/WASM directory load/save).
func (stager *Stager) HasActiveDirectory() bool {
	if stager == nil || stager.IsEmbedded() {
		return false
	}
	if stager.GetActiveNativeDirectoryPath() != "" {
		return true
	}
	stagerStateMutex.Lock()
	isDir := map_Stager_isDirMode[stager]
	stagerStateMutex.Unlock()
	return isDir
}

// ActiveDirectoryDisplayName returns a short display name for the active directory.
func (stager *Stager) ActiveDirectoryDisplayName() string {
	if nativeDir := stager.GetActiveNativeDirectoryPath(); nativeDir != "" {
		cleaned := filepath.Clean(strings.TrimRight(nativeDir, "/\\"))
		base := filepath.Base(cleaned)
		if base != "" && base != "." && base != string(filepath.Separator) {
			return base
		}
		return nativeDir
	}
	stagerStateMutex.Lock()
	dirName := map_Stager_dirName[stager]
	stagerStateMutex.Unlock()
	return dirName
}

func (stager *Stager) getProbeMux() *http.ServeMux {
	if stager == nil {
		return nil
	}
	extractMux := func(candidate any) *http.ServeMux {
		if candidate == nil {
			return nil
		}
		if ew, ok := candidate.(*embeddedProbeWrapper); ok && ew.GongProbeIF != nil {
			candidate = ew.GongProbeIF
		}
		if bp, ok := candidate.(*probeButtonProxy); ok && bp.GongProbeIF != nil {
			candidate = bp.GongProbeIF
		}
		if mp, ok := candidate.(interface{ GetMux() *http.ServeMux }); ok {
			return mp.GetMux()
		}
		return nil
	}
	if mux := extractMux(stager.probeForm); mux != nil {
		return mux
	}
	if stager.stage != nil {
		if mux := extractMux(stager.stage.GetProbeIF()); mux != nil {
			return mux
		}
	}
	return nil
}

func (stager *Stager) hasUnsyncedInMemoryDirChanges() bool {
	if stager == nil || stager.stage == nil {
		return false
	}
	// In native CLI directory persistence mode, BeforeCommit writes directly to disk on every commit.
	if stager.GetActiveNativeDirectoryPath() != "" {
		return false
	}
	stagerStateMutex.Lock()
	defer stagerStateMutex.Unlock()
	if !map_Stager_isDirMode[stager] || !map_Stager_initialized[stager] {
		return false
	}
	activeCommits := len(stager.stage.GetForwardCommits()) - stager.stage.GetCommitsBehind()
	return activeCommits != map_Stager_savedCommit[stager]
}

func (stager *Stager) marshallAndMarkDirSynced() (map[string][]byte, error) {
	if stager == nil || stager.stage == nil {
		return nil, fmt.Errorf("DSM stage is not initialized")
	}

	stagerStateMutex.Lock()
	dirName := map_Stager_dirName[stager]
	existingGoMod := map_Stager_dirGoMod[stager]
	dirSkipGoMod := map_Stager_dirSkipGoMod[stager]
	stagerStateMutex.Unlock()

	targetDirName := dirName
	if targetDirName == "" {
		pkgName := stager.GetPkgName()
		if pkgName == "" {
			pkgName = "gong"
		}
		targetDirName = pkgName + "_data"
	}

	skipGoMod := stager.stage.GetSkipGoMod() || dirSkipGoMod
	files, err := stager.stage.MarshallDirectoryFiles(targetDirName, existingGoMod, skipGoMod)
	if err != nil {
		return nil, err
	}

	stagerStateMutex.Lock()
	if goModBytes, ok := files["go.mod"]; ok {
		map_Stager_dirGoMod[stager] = goModBytes
	}
	activeCommits := len(stager.stage.GetForwardCommits()) - stager.stage.GetCommitsBehind()
	map_Stager_savedCommit[stager] = activeCommits
	map_Stager_isDirMode[stager] = true
	stagerStateMutex.Unlock()

	stager.button()
	return files, nil
}

func (stager *Stager) reloadFromGitWorktreeFiles(worktreeGoFiles map[string][]byte) {
	if stager == nil || stager.stage == nil || len(worktreeGoFiles) == 0 {
		return
	}

	savedHook := stager.stage.OnInitCommitCallback
	stager.stage.OnInitCommitCallback = nil
	defer func() {
		stager.stage.OnInitCommitCallback = savedHook
	}()

	stager.stage.Reset()
	if err := stager.stage.ParseAstDirectoryFiles(worktreeGoFiles, false); err != nil {
		fmt.Println("reloadFromGitWorktreeFiles: ParseAstDirectoryFiles failed:", err)
		return
	}

	stagerStateMutex.Lock()
	if rawGoMod, hasGoMod := worktreeGoFiles["go.mod"]; hasGoMod {
		map_Stager_dirGoMod[stager] = rawGoMod
	}
	map_Stager_resetOnNextCommit[stager] = true
	stagerStateMutex.Unlock()

	stager.stage.Commit()
}

// GetGitStager returns the embedded Git Explorer Stager if already initialized, or nil.
func (stager *Stager) GetGitStager() *git_models.Stager {
	if stager == nil {
		return nil
	}
	stagerStateMutex.Lock()
	gs := map_Stager_gitStager[stager]
	stagerStateMutex.Unlock()
	return gs
}

// GetOrCreateGitStager lazily creates and wires the embedded Git Explorer Stager for this DSM.
func (stager *Stager) GetOrCreateGitStager() *git_models.Stager {
	if stager == nil {
		return nil
	}
	stagerStateMutex.Lock()
	existing := map_Stager_gitStager[stager]
	stagerStateMutex.Unlock()
	if existing != nil {
		return existing
	}

	nativeDir := stager.GetActiveNativeDirectoryPath()
	gitPrefix := stager.SubStackName("git")
	gitStage := git_models.NewStage(gitPrefix)
	provider := fsbridge.NewDefaultProvider(nativeDir)

	cfg := git_models.EmbeddedConfig{
		StackPrefix:       gitPrefix,
		HideDirectoryOpen: true,
		BackButtonLabel:   "Back",
		OnBackToHost:      stager.SwitchBackFromGitView,
		HasUnsyncedHost:   stager.hasUnsyncedInMemoryDirChanges,
		OnSyncHostToDisk:  stager.marshallAndMarkDirSynced,
		OnWorktreeDiscard: stager.reloadFromGitWorktreeFiles,
	}
	gs := git_models.NewEmbeddedStagerWithProvider(stager.getProbeMux(), gitStage, provider, cfg)

	stagerStateMutex.Lock()
	if raceWinner := map_Stager_gitStager[stager]; raceWinner != nil {
		stagerStateMutex.Unlock()
		return raceWinner
	}
	map_Stager_gitStager[stager] = gs
	stagerStateMutex.Unlock()

	stager.SyncGitDirectory()
	return gs
}

// SyncGitDirectory loads or refreshes the active DSM directory inside the embedded Git Explorer.
func (stager *Stager) SyncGitDirectory() {
	if stager == nil || !stager.HasActiveDirectory() {
		return
	}
	gs := stager.GetOrCreateGitStager()
	if gs == nil {
		return
	}
	if nativeDir := stager.GetActiveNativeDirectoryPath(); nativeDir != "" {
		gs.SetAndLoadNativeDirectory(nativeDir)
		gs.RefreshViews()
		return
	}

	loadStackName := ""
	if stager.loadStage != nil {
		loadStackName = stager.loadStage.GetName()
	}
	stagerStateMutex.Lock()
	dirName := map_Stager_dirName[stager]
	stagerStateMutex.Unlock()

	gs.AdoptAndLoadWasmDirectory(loadStackName, dirName)
	gs.RefreshViews()
}

func findGitView(spStage *split.Stage) *split.View {
	if spStage == nil {
		return nil
	}
	for _, v := range spStage.GetInstancesByOrder[*split.View]() {
		if v != nil && v.Name == dsmGitViewName && !v.IsSecondaryView {
			return v
		}
	}
	return nil
}

func (stager *Stager) ensureSplitGitHook() {
	if stager == nil || stager.IsEmbedded() || stager.splitStage == nil {
		return
	}

	stagerStateMutex.Lock()
	alreadyBound := map_Stager_splitGitHookBound[stager]
	map_Stager_splitGitHookBound[stager] = true
	stagerStateMutex.Unlock()

	if !alreadyBound {
		stager.splitStage.RegisterBeforeCommit(func(spStage *split.Stage) {
			stager.beforeSplitStageCommit(spStage)
		})
		// If a native directory was already active during initial createViews() before
		// this hook was registered, commit splitStage once so the Git view tab appears.
		if stager.HasActiveDirectory() && findGitView(stager.splitStage) == nil {
			stager.splitStage.Commit()
		}
	}
}

func (stager *Stager) syncGitViewPresenceOnSplitStage() {
	if stager == nil || stager.IsEmbedded() || stager.splitStage == nil {
		return
	}
	hasDir := stager.HasActiveDirectory()
	existingGitView := findGitView(stager.splitStage)
	if hasDir && existingGitView == nil {
		stager.splitStage.Commit()
		return
	}
	if !hasDir && existingGitView != nil {
		wasSelected := existingGitView.IsSelectedView
		existingGitView.Unstage(stager.splitStage)
		if wasSelected {
			for _, v := range stager.splitStage.GetInstancesByOrder[*split.View]() {
				if v != nil && !v.IsSecondaryView {
					v.IsSelectedView = true
					break
				}
			}
		}
		stager.splitStage.Commit()
	}
}

func (stager *Stager) beforeSplitStageCommit(spStage *split.Stage) {
	if stager == nil || stager.IsEmbedded() || spStage == nil {
		return
	}

	if stager.HasActiveDirectory() && findGitView(spStage) == nil {
		gs := stager.GetOrCreateGitStager()
		if gs != nil {
			spStage.StageBranch(&split.View{
				Name:      dsmGitViewName,
				Direction: split.Horizontal,
				RootAsSplitAreas: []*split.AsSplitArea{
					gs.BuildMainSplitArea(),
				},
			})
		}
	}

	views := spStage.GetInstancesByOrder[*split.View]()
	stagerStateMutex.Lock()
	wrapped := map_Stager_wrappedSplitViews[stager]
	if wrapped == nil {
		wrapped = make(map[*split.View]bool)
		map_Stager_wrappedSplitViews[stager] = wrapped
	}
	// Prune unstaged views from wrapped tracking map
	activeSet := make(map[*split.View]bool, len(views))
	for _, v := range views {
		if v != nil {
			activeSet[v] = true
			if v.IsSelectedView && v.Name != dsmGitViewName && map_Stager_lastNonGitViewName[stager] == "" {
				map_Stager_lastNonGitViewName[stager] = v.Name
			}
		}
	}
	for oldV := range wrapped {
		if !activeSet[oldV] {
			delete(wrapped, oldV)
		}
	}

	for _, v := range views {
		if v == nil || wrapped[v] {
			continue
		}
		wrapped[v] = true
		viewRef := v
		origOnClick := viewRef.OnClick
		if viewRef.Name == dsmGitViewName && !viewRef.IsSecondaryView {
			viewRef.OnClick = func() {
				for _, other := range spStage.GetInstancesByOrder[*split.View]() {
					if other != nil {
						if other.IsSelectedView && other != viewRef && other.Name != dsmGitViewName {
							stagerStateMutex.Lock()
							map_Stager_lastNonGitViewName[stager] = other.Name
							stagerStateMutex.Unlock()
						}
						other.IsSelectedView = (other == viewRef)
					}
				}
				if origOnClick != nil {
					origOnClick()
				}
				stager.SyncGitDirectory()
			}
		} else {
			viewRef.OnClick = func() {
				stagerStateMutex.Lock()
				map_Stager_lastNonGitViewName[stager] = viewRef.Name
				stagerStateMutex.Unlock()
				for _, other := range spStage.GetInstancesByOrder[*split.View]() {
					if other != nil {
						other.IsSelectedView = (other == viewRef)
					}
				}
				if origOnClick != nil {
					origOnClick()
				}
			}
		}
	}
	stagerStateMutex.Unlock()
}

// OpenGitView switches the active root split view to the Git Explorer view and refreshes
// repository state from the currently loaded directory.
func (stager *Stager) OpenGitView() {
	if stager == nil || stager.IsEmbedded() || stager.splitStage == nil || !stager.HasActiveDirectory() {
		return
	}
	stager.ensureSplitGitHook()
	stager.SyncGitDirectory()

	views := stager.splitStage.GetInstancesByOrder[*split.View]()
	for _, v := range views {
		if v != nil && v.IsSelectedView && v.Name != dsmGitViewName {
			stagerStateMutex.Lock()
			map_Stager_lastNonGitViewName[stager] = v.Name
			stagerStateMutex.Unlock()
			break
		}
	}

	gitView := findGitView(stager.splitStage)
	if gitView == nil {
		gs := stager.GetOrCreateGitStager()
		if gs == nil {
			return
		}
		gitView = &split.View{
			Name:      dsmGitViewName,
			Direction: split.Horizontal,
			RootAsSplitAreas: []*split.AsSplitArea{
				gs.BuildMainSplitArea(),
			},
		}
		stager.splitStage.StageBranch(gitView)
		views = stager.splitStage.GetInstancesByOrder[*split.View]()
	}

	for _, v := range views {
		if v != nil {
			v.IsSelectedView = (v == gitView)
		}
	}
	stager.splitStage.Commit()
}

// SwitchBackFromGitView returns from the Git Explorer view to the previously selected DSM view.
func (stager *Stager) SwitchBackFromGitView() {
	if stager == nil || stager.IsEmbedded() || stager.splitStage == nil {
		return
	}
	stagerStateMutex.Lock()
	desiredName := map_Stager_lastNonGitViewName[stager]
	stagerStateMutex.Unlock()

	views := stager.splitStage.GetInstancesByOrder[*split.View]()
	var target *split.View
	if desiredName != "" {
		for _, v := range views {
			if v != nil && v.Name == desiredName && v.Name != dsmGitViewName {
				target = v
				break
			}
		}
	}
	if target == nil {
		for _, v := range views {
			if v != nil && !v.IsSecondaryView && v.Name != dsmGitViewName {
				target = v
				break
			}
		}
	}
	if target == nil {
		return
	}

	for _, v := range views {
		if v != nil {
			v.IsSelectedView = (v == target)
		}
	}
	stager.splitStage.Commit()
}
