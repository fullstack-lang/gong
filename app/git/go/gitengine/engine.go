package gitengine

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/cache"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/format/index"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/filesystem"
)

// StagingGitDirName is the non-dot directory name created in-place in browser (WASM)
// mode so the user can manually rename it to ".git" (bypassing Chromium's File System
// Access security blocklist on creating ".git" and writing ".git/config").
const StagingGitDirName = "git"

// DiskDelta describes the incremental directory creations, file writes, and deletions
// needed to bring the underlying directory (browser FileSystemDirectoryHandle or local
// OS path) in sync with the in-memory repository state.
type DiskDelta struct {
	Dirs    []string
	Writes  map[string][]byte
	Deletes []string
	hashes  map[string][32]byte
}

func (d DiskDelta) IsEmpty() bool {
	return len(d.Dirs) == 0 && len(d.Writes) == 0 && len(d.Deletes) == 0
}

// InspectedFile holds status and diff information for a single file in Index or Worktree.
type InspectedFile struct {
	Path        string
	StatusCode  string
	IsStaged    bool
	IsBinary    bool
	Additions   int
	Deletions   int
	UnifiedDiff string
}

// InspectedCommit holds metadata and unified patch for a commit in repository history.
type InspectedCommit struct {
	Hash         string
	ShortHash    string
	Subject      string
	Message      string
	AuthorName   string
	AuthorEmail  string
	CommittedAt  time.Time
	FilesChanged int
	Additions    int
	Deletions    int
	UnifiedPatch string
}

// RepoInspection is an immutable snapshot of repository state for UI rendering.
type RepoInspection struct {
	DirName            string
	HasDirectory       bool
	IsInitialized      bool
	HasPreparedGitDir  bool
	BranchName         string
	HeadShortHash      string
	TotalWorktreeFiles int
	ConfigAuthorName   string
	ConfigAuthorEmail  string
	StagedFiles        []InspectedFile
	UnstagedFiles      []InspectedFile
	Commits            []InspectedCommit
}

// Engine manages an in-memory go-git repository mirrored against a user directory.
type Engine struct {
	mu         sync.Mutex
	dirName    string
	hasDir     bool
	isRepo     bool
	wtFS       billy.Filesystem
	dotGitFS   billy.Filesystem
	storer     *filesystem.Storage
	repo       *git.Repository
	diskHashes map[string][32]byte
}

func NewEngine() *Engine {
	return &Engine{
		diskHashes: make(map[string][32]byte),
	}
}

func normalizeRelPath(p string) string {
	norm := strings.ReplaceAll(strings.TrimSpace(p), "\\", "/")
	norm = strings.TrimPrefix(norm, "./")
	norm = strings.TrimPrefix(norm, "/")
	if norm == "" || norm == "." {
		return ""
	}
	cleaned := path.Clean(norm)
	if cleaned == "." || cleaned == "/" || strings.HasPrefix(cleaned, "../") {
		return ""
	}
	return cleaned
}

// ShouldSkipWorktreeDir filters heavy non-source directories during disk scans.
func ShouldSkipWorktreeDir(name string) bool {
	switch name {
	case "node_modules", ".tmp_build":
		return true
	}
	return false
}

// LoadDirectory replaces the in-memory filesystem with the provided relativePath -> content map.
func (e *Engine) LoadDirectory(dirName string, files map[string][]byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if dirName == "" {
		dirName = "workspace"
	}
	e.dirName = dirName
	e.hasDir = true
	e.isRepo = false
	e.repo = nil
	e.diskHashes = make(map[string][32]byte, len(files))

	wtFS := memfs.New()
	dotGitFS, err := wtFS.Chroot(git.GitDirName)
	if err != nil {
		return fmt.Errorf("failed creating .git chroot: %w", err)
	}

	gitFiles := make(map[string][]byte)
	workFiles := make(map[string][]byte)
	for rawPath, content := range files {
		norm := normalizeRelPath(rawPath)
		if norm == "" {
			continue
		}
		bufCopy := make([]byte, len(content))
		copy(bufCopy, content)
		e.diskHashes[norm] = sha256.Sum256(bufCopy)

		if norm == git.GitDirName {
			continue
		}
		if strings.HasPrefix(norm, git.GitDirName+"/") {
			sub := strings.TrimPrefix(norm, git.GitDirName+"/")
			if sub != "" {
				gitFiles[sub] = bufCopy
			}
		} else {
			workFiles[norm] = bufCopy
		}
	}

	// 1. Populate .git/** first so we can read index executable modes before writing worktree files.
	for subPath, data := range gitFiles {
		if dir := path.Dir(subPath); dir != "." && dir != "/" {
			if err := dotGitFS.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		if err := util.WriteFile(dotGitFS, subPath, data, 0o644); err != nil {
			return err
		}
	}

	storer := filesystem.NewStorage(dotGitFS, cache.NewObjectLRUDefault())

	execPaths := make(map[string]bool)
	if len(gitFiles) > 0 {
		if idx, errIdx := storer.Index(); errIdx == nil && idx != nil {
			for _, ent := range idx.Entries {
				if ent.Mode == filemode.Executable {
					execPaths[ent.Name] = true
				}
			}
		}
	}

	// 2. Populate worktree files preserving executable permissions from .git/index.
	for relPath, data := range workFiles {
		if dir := path.Dir(relPath); dir != "." && dir != "/" {
			if err := wtFS.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		perm := os.FileMode(0o644)
		if execPaths[relPath] {
			perm = 0o755
		}
		if err := util.WriteFile(wtFS, relPath, data, perm); err != nil {
			return err
		}
	}

	e.wtFS = wtFS
	e.dotGitFS = dotGitFS
	e.storer = storer

	if _, errHead := dotGitFS.Stat("HEAD"); errHead == nil {
		if repo, errOpen := git.Open(storer, wtFS); errOpen == nil {
			e.repo = repo
			e.isRepo = true
		}
	}

	return nil
}

// InitRepo initializes a new Git repository on the loaded directory with default branch "main".
func (e *Engine) InitRepo(defaultBranch string) (DiskDelta, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.hasDir || e.wtFS == nil {
		return DiskDelta{}, errors.New("no directory is currently loaded")
	}
	if e.isRepo && e.repo != nil {
		return DiskDelta{}, errors.New("repository is already initialized")
	}
	if strings.TrimSpace(defaultBranch) == "" {
		defaultBranch = "main"
	}

	repo, err := git.InitWithOptions(e.storer, e.wtFS, git.InitOptions{
		DefaultBranch: plumbing.NewBranchReferenceName(defaultBranch),
	})
	if err != nil {
		return DiskDelta{}, fmt.Errorf("git init failed: %w", err)
	}
	e.repo = repo
	e.isRepo = true

	return e.computePendingDeltaLocked()
}

func isStagingGitMetadataPath(relPath string) bool {
	switch relPath {
	case StagingGitDirName + "/HEAD",
		StagingGitDirName + "/config",
		StagingGitDirName + "/description":
		return true
	}
	return false
}

func (e *Engine) hasPreparedGitDirLocked() bool {
	if e.isRepo {
		return false
	}
	_, hasHead := e.diskHashes[StagingGitDirName+"/HEAD"]
	_, hasCfg := e.diskHashes[StagingGitDirName+"/config"]
	return hasHead && hasCfg
}

// PrepareStagingGitDir builds a DiskDelta that writes a complete, initialized Git
// metadata tree under "git/" (instead of ".git/") inside the opened directory.
// Because Chromium's File System Access blocklist only blocks the ".git" path segment,
// the browser can write "git/HEAD", "git/config", "git/description", "git/objects/*",
// and "git/refs/*" directly in-place; the user then renames "git" -> ".git" and clicks Refresh.
func (e *Engine) PrepareStagingGitDir(defaultBranch string) (DiskDelta, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.hasDir || e.wtFS == nil {
		return DiskDelta{}, errors.New("no directory is currently loaded")
	}
	if e.isRepo && e.repo != nil {
		return DiskDelta{}, errors.New("repository is already initialized")
	}
	defaultBranch = strings.TrimSpace(defaultBranch)
	if defaultBranch == "" {
		defaultBranch = "main"
	}

	// Refuse to clobber an existing project subfolder named "git/" that contains non-metadata files.
	for existingPath := range e.diskHashes {
		if existingPath == StagingGitDirName ||
			(strings.HasPrefix(existingPath, StagingGitDirName+"/") && !isStagingGitMetadataPath(existingPath)) {
			return DiskDelta{}, fmt.Errorf(
				"cannot create '%s/' because this folder already contains '%s'",
				StagingGitDirName, existingPath,
			)
		}
	}

	tmpWT := memfs.New()
	tmpDotGit, err := tmpWT.Chroot(git.GitDirName)
	if err != nil {
		return DiskDelta{}, fmt.Errorf("failed creating temporary git chroot: %w", err)
	}
	tmpStorer := filesystem.NewStorage(tmpDotGit, cache.NewObjectLRUDefault())
	if _, err := git.InitWithOptions(tmpStorer, tmpWT, git.InitOptions{
		DefaultBranch: plumbing.NewBranchReferenceName(defaultBranch),
	}); err != nil {
		return DiskDelta{}, fmt.Errorf("git init template failed: %w", err)
	}

	stagedFiles := make(map[string][]byte)
	if err := collectBillyFiles(tmpDotGit, "", StagingGitDirName, stagedFiles); err != nil {
		return DiskDelta{}, err
	}
	if _, hasCfg := stagedFiles[StagingGitDirName+"/config"]; !hasCfg {
		stagedFiles[StagingGitDirName+"/config"] = []byte(
			"[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = false\n\tlogallrefupdates = true\n",
		)
	}
	stagedFiles[StagingGitDirName+"/description"] = []byte(
		"Unnamed repository; edit this file 'description' to name the repository.\n",
	)

	delta := DiskDelta{
		Dirs: []string{
			StagingGitDirName + "/objects/info",
			StagingGitDirName + "/objects/pack",
			StagingGitDirName + "/refs/heads",
			StagingGitDirName + "/refs/tags",
		},
		Writes: make(map[string][]byte, len(stagedFiles)),
		hashes: make(map[string][32]byte, len(stagedFiles)),
	}
	for relPath, data := range stagedFiles {
		delta.Writes[relPath] = data
		delta.hashes[relPath] = sha256.Sum256(data)
	}
	return delta, nil
}

// StageFile stages a single relative file path (add, modification, or deletion) into the Git index.
func (e *Engine) StageFile(relPath string) (DiskDelta, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.isRepo || e.repo == nil {
		return DiskDelta{}, errors.New("repository is not initialized")
	}
	norm := normalizeRelPath(relPath)
	if norm == "" {
		return DiskDelta{}, errors.New("invalid file path")
	}
	wt, err := e.repo.Worktree()
	if err != nil {
		return DiskDelta{}, err
	}
	if _, err := wt.Add(norm); err != nil {
		return DiskDelta{}, fmt.Errorf("staging %s failed: %w", norm, err)
	}
	return e.computePendingDeltaLocked()
}

// StageAll stages all untracked, modified, and deleted worktree files into the Git index.
func (e *Engine) StageAll() (DiskDelta, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.isRepo || e.repo == nil {
		return DiskDelta{}, errors.New("repository is not initialized")
	}
	if err := e.stageAllLocked(); err != nil {
		return DiskDelta{}, err
	}
	return e.computePendingDeltaLocked()
}

func (e *Engine) stageAllLocked() error {
	wt, err := e.repo.Worktree()
	if err != nil {
		return err
	}
	status, err := wt.Status()
	if err != nil {
		return err
	}
	paths := make([]string, 0, len(status))
	for p, st := range status {
		if st.Worktree != git.Unmodified {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	for _, p := range paths {
		if _, err := wt.Add(p); err != nil {
			return fmt.Errorf("staging %s failed: %w", p, err)
		}
	}
	return nil
}

// UnstageFile resets a single path in the Git index back to HEAD (or removes it from index on unborn HEAD)
// without altering working-tree file contents.
func (e *Engine) UnstageFile(relPath string) (DiskDelta, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.isRepo || e.repo == nil {
		return DiskDelta{}, errors.New("repository is not initialized")
	}
	norm := normalizeRelPath(relPath)
	if norm == "" {
		return DiskDelta{}, errors.New("invalid file path")
	}

	idx, err := e.storer.Index()
	if err != nil {
		return DiskDelta{}, err
	}

	headTree := e.headTreeLocked()
	if err := resetIndexEntryToTree(idx, headTree, norm); err != nil {
		return DiskDelta{}, err
	}
	idx.Cache = nil
	if err := e.storer.SetIndex(idx); err != nil {
		return DiskDelta{}, err
	}

	return e.computePendingDeltaLocked()
}

// UnstageAll resets the entire Git index back to HEAD without modifying working-tree files.
func (e *Engine) UnstageAll() (DiskDelta, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.isRepo || e.repo == nil {
		return DiskDelta{}, errors.New("repository is not initialized")
	}

	headTree := e.headTreeLocked()
	newIdx := &index.Index{Version: 2}
	if headTree != nil {
		iter := headTree.Files()
		defer iter.Close()
		for {
			f, err := iter.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return DiskDelta{}, err
			}
			newIdx.Entries = append(newIdx.Entries, &index.Entry{
				Hash:       f.Hash,
				Name:       f.Name,
				CreatedAt:  time.Now(),
				ModifiedAt: time.Now(),
				Mode:       f.Mode,
				Size:       uint32(f.Size),
			})
		}
		sort.Slice(newIdx.Entries, func(i, j int) bool {
			return newIdx.Entries[i].Name < newIdx.Entries[j].Name
		})
	}
	if err := e.storer.SetIndex(newIdx); err != nil {
		return DiskDelta{}, err
	}

	return e.computePendingDeltaLocked()
}

func resetIndexEntryToTree(idx *index.Index, headTree *object.Tree, norm string) error {
	_, _ = idx.Remove(norm)
	if headTree == nil {
		return nil
	}
	f, err := headTree.File(norm)
	if errors.Is(err, object.ErrFileNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	idx.Entries = append(idx.Entries, &index.Entry{
		Hash:       f.Hash,
		Name:       norm,
		CreatedAt:  time.Now(),
		ModifiedAt: time.Now(),
		Mode:       f.Mode,
		Size:       uint32(f.Size),
	})
	sort.Slice(idx.Entries, func(i, j int) bool {
		return idx.Entries[i].Name < idx.Entries[j].Name
	})
	return nil
}

// DiscardFileChanges restores an unstaged tracked file from the Git index (or deletes an untracked file).
func (e *Engine) DiscardFileChanges(relPath string) (DiskDelta, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.isRepo || e.repo == nil {
		return DiskDelta{}, errors.New("repository is not initialized")
	}
	norm := normalizeRelPath(relPath)
	if norm == "" {
		return DiskDelta{}, errors.New("invalid file path")
	}

	idx, err := e.storer.Index()
	if err != nil {
		return DiskDelta{}, err
	}
	ent, errEnt := idx.Entry(norm)
	if errEnt == nil && ent != nil {
		blob, errBlob := object.GetBlob(e.storer, ent.Hash)
		if errBlob != nil {
			return DiskDelta{}, fmt.Errorf("reading index blob for %s failed: %w", norm, errBlob)
		}
		rc, errReader := blob.Reader()
		if errReader != nil {
			return DiskDelta{}, errReader
		}
		data, errRead := io.ReadAll(rc)
		_ = rc.Close()
		if errRead != nil {
			return DiskDelta{}, errRead
		}
		if dir := path.Dir(norm); dir != "." && dir != "/" {
			if err := e.wtFS.MkdirAll(dir, 0o755); err != nil {
				return DiskDelta{}, err
			}
		}
		perm := os.FileMode(0o644)
		if ent.Mode == filemode.Executable {
			perm = 0o755
		}
		if err := util.WriteFile(e.wtFS, norm, data, perm); err != nil {
			return DiskDelta{}, err
		}
	} else {
		// Untracked file: delete from worktree
		if err := e.wtFS.Remove(norm); err != nil && !errors.Is(err, os.ErrNotExist) {
			return DiskDelta{}, err
		}
	}

	return e.computePendingDeltaLocked()
}

// Commit creates a new commit on the current branch and returns the new commit hash plus disk delta.
func (e *Engine) Commit(authorName, authorEmail, message string, autoStageAll bool) (plumbing.Hash, DiskDelta, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.isRepo || e.repo == nil {
		return plumbing.ZeroHash, DiskDelta{}, errors.New("repository is not initialized")
	}
	authorName = strings.TrimSpace(authorName)
	authorEmail = strings.TrimSpace(authorEmail)
	message = strings.TrimSpace(message)
	if authorName == "" {
		return plumbing.ZeroHash, DiskDelta{}, errors.New("author name is required")
	}
	if authorEmail == "" {
		return plumbing.ZeroHash, DiskDelta{}, errors.New("author email is required")
	}
	if message == "" {
		return plumbing.ZeroHash, DiskDelta{}, errors.New("commit message is required")
	}

	if autoStageAll {
		if err := e.stageAllLocked(); err != nil {
			return plumbing.ZeroHash, DiskDelta{}, err
		}
	}

	wt, err := e.repo.Worktree()
	if err != nil {
		return plumbing.ZeroHash, DiskDelta{}, err
	}
	status, err := wt.Status()
	if err != nil {
		return plumbing.ZeroHash, DiskDelta{}, err
	}

	hasStaged := false
	for _, st := range status {
		if st.Staging != git.Unmodified && st.Staging != git.Untracked {
			hasStaged = true
			break
		}
	}
	if !hasStaged {
		return plumbing.ZeroHash, DiskDelta{}, errors.New("nothing staged to commit (stage files or enable 'Stage all changes before commit')")
	}

	// NOTE: the author is intentionally NOT persisted into .git/config.
	// Chromium's File System Access policy blocks writes to `.git/config`, which would
	// make every browser commit fail. Author preferences are kept by the fsbridge
	// provider instead (localStorage in WASM).

	now := time.Now()
	sig := &object.Signature{
		Name:  authorName,
		Email: authorEmail,
		When:  now,
	}
	hash, err := wt.Commit(message, &git.CommitOptions{
		Author:    sig,
		Committer: sig,
	})
	if err != nil {
		return plumbing.ZeroHash, DiskDelta{}, fmt.Errorf("commit failed: %w", err)
	}

	delta, err := e.computePendingDeltaLocked()
	if err != nil {
		return hash, DiskDelta{}, err
	}
	return hash, delta, nil
}

// MarkDeltaSynced records that a DiskDelta was successfully persisted to the underlying disk/handle.
func (e *Engine) MarkDeltaSynced(delta DiskDelta) {
	e.mu.Lock()
	defer e.mu.Unlock()

	for p, digest := range delta.hashes {
		e.diskHashes[p] = digest
	}
	for _, del := range delta.Deletes {
		delete(e.diskHashes, del)
	}
}

func (e *Engine) computePendingDeltaLocked() (DiskDelta, error) {
	currentFiles := make(map[string][]byte)

	if err := collectBillyFiles(e.dotGitFS, "", git.GitDirName, currentFiles); err != nil {
		return DiskDelta{}, err
	}
	if err := collectBillyFiles(e.wtFS, "", "", currentFiles); err != nil {
		return DiskDelta{}, err
	}

	delta := DiskDelta{
		Writes: make(map[string][]byte),
		hashes: make(map[string][32]byte),
	}

	for relPath, data := range currentFiles {
		digest := sha256.Sum256(data)
		prevDigest, existed := e.diskHashes[relPath]
		if !existed || prevDigest != digest {
			delta.Writes[relPath] = data
			delta.hashes[relPath] = digest
		}
	}

	for oldPath := range e.diskHashes {
		if _, stillExists := currentFiles[oldPath]; !stillExists {
			delta.Deletes = append(delta.Deletes, oldPath)
		}
	}
	sort.Strings(delta.Deletes)

	return delta, nil
}

// RootGoDirectoryFiles returns a snapshot of root-level Go module and stage files
// (go.mod, go.sum, *.go) currently present in the working tree.
func (e *Engine) RootGoDirectoryFiles() map[string][]byte {
	e.mu.Lock()
	defer e.mu.Unlock()

	out := make(map[string][]byte)
	if !e.hasDir || e.wtFS == nil {
		return out
	}
	entries, err := e.wtFS.ReadDir("")
	if err != nil {
		return out
	}
	for _, info := range entries {
		if info.IsDir() {
			continue
		}
		name := info.Name()
		if name == "go.mod" || name == "go.sum" || strings.HasSuffix(name, ".go") {
			if data, errRead := util.ReadFile(e.wtFS, name); errRead == nil {
				out[name] = data
			}
		}
	}
	return out
}

func collectBillyFiles(fsys billy.Filesystem, dir string, mountPrefix string, out map[string][]byte) error {
	if fsys == nil {
		return nil
	}
	entries, err := fsys.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, info := range entries {
		name := info.Name()
		if mountPrefix == "" && dir == "" && name == git.GitDirName {
			continue
		}
		sub := name
		if dir != "" {
			sub = path.Join(dir, name)
		}
		if info.IsDir() {
			if err := collectBillyFiles(fsys, sub, mountPrefix, out); err != nil {
				return err
			}
			continue
		}
		data, err := util.ReadFile(fsys, sub)
		if err != nil {
			return err
		}
		fullRel := sub
		if mountPrefix != "" {
			fullRel = path.Join(mountPrefix, sub)
		}
		out[fullRel] = data
	}
	return nil
}

func (e *Engine) headTreeLocked() *object.Tree {
	if e.repo == nil {
		return nil
	}
	headRef, err := e.repo.Head()
	if err != nil {
		return nil
	}
	headCommit, err := e.repo.CommitObject(headRef.Hash())
	if err != nil {
		return nil
	}
	tree, err := headCommit.Tree()
	if err != nil {
		return nil
	}
	return tree
}

// InspectState computes the full current repository status, file diffs, and commit history.
func (e *Engine) InspectState() (*RepoInspection, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	res := &RepoInspection{
		DirName:       e.dirName,
		HasDirectory:  e.hasDir,
		IsInitialized: e.isRepo,
	}
	if !e.hasDir || e.wtFS == nil {
		return res, nil
	}

	workFiles := make(map[string][]byte)
	if err := collectBillyFiles(e.wtFS, "", "", workFiles); err != nil {
		return nil, err
	}
	res.HasPreparedGitDir = e.hasPreparedGitDirLocked()
	totalWork := len(workFiles)
	if res.HasPreparedGitDir {
		for p := range workFiles {
			if isStagingGitMetadataPath(p) {
				totalWork--
			}
		}
	}
	res.TotalWorktreeFiles = totalWork

	if !e.isRepo || e.repo == nil {
		return res, nil
	}

	if cfg, err := e.repo.Config(); err == nil && cfg != nil {
		res.ConfigAuthorName = cfg.User.Name
		res.ConfigAuthorEmail = cfg.User.Email
	}

	// Branch & HEAD inspection (handles unborn branches cleanly)
	if symHead, err := e.repo.Reference(plumbing.HEAD, false); err == nil && symHead != nil {
		if symHead.Type() == plumbing.SymbolicReference {
			res.BranchName = symHead.Target().Short()
		} else {
			res.BranchName = "HEAD (detached)"
		}
	}
	var headCommit *object.Commit
	var headTree *object.Tree
	if resolvedHead, err := e.repo.Head(); err == nil && resolvedHead != nil {
		h := resolvedHead.Hash().String()
		if len(h) >= 7 {
			res.HeadShortHash = h[:7]
		} else {
			res.HeadShortHash = h
		}
		if c, errC := e.repo.CommitObject(resolvedHead.Hash()); errC == nil {
			headCommit = c
			headTree, _ = c.Tree()
		}
	}

	wt, err := e.repo.Worktree()
	if err != nil {
		return nil, err
	}
	status, err := wt.Status()
	if err != nil {
		return nil, err
	}

	idx, _ := e.storer.Index()
	indexEntries := make(map[string]*index.Entry)
	if idx != nil {
		for _, ent := range idx.Entries {
			indexEntries[ent.Name] = ent
		}
	}

	paths := make([]string, 0, len(status))
	for p := range status {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	for _, p := range paths {
		st := status[p]

		// 1. Staged changes: Index vs HEAD
		if st.Staging != git.Unmodified && st.Staging != git.Untracked {
			oldBytes, oldExists := readTreeFileBytes(headTree, p)
			newBytes, newExists := readIndexEntryBytes(e.storer, indexEntries[p])
			diffText, add, del, bin := ComputeUnifiedFileDiff(p, oldBytes, oldExists, newBytes, newExists)
			res.StagedFiles = append(res.StagedFiles, InspectedFile{
				Path:        p,
				StatusCode:  statusCodeString(st.Staging),
				IsStaged:    true,
				IsBinary:    bin,
				Additions:   add,
				Deletions:   del,
				UnifiedDiff: diffText,
			})
		}

		// 2. Unstaged / untracked changes: Worktree vs Index
		if st.Worktree != git.Unmodified {
			var oldBytes []byte
			var oldExists bool
			if st.Worktree != git.Untracked {
				oldBytes, oldExists = readIndexEntryBytes(e.storer, indexEntries[p])
			}
			newBytes, newExists := workFiles[p]
			diffText, add, del, bin := ComputeUnifiedFileDiff(p, oldBytes, oldExists, newBytes, newExists)
			res.UnstagedFiles = append(res.UnstagedFiles, InspectedFile{
				Path:        p,
				StatusCode:  statusCodeString(st.Worktree),
				IsStaged:    false,
				IsBinary:    bin,
				Additions:   add,
				Deletions:   del,
				UnifiedDiff: diffText,
			})
		}
	}

	// 3. Commit history (up to 100 commits from HEAD)
	if headCommit != nil {
		iter, errLog := e.repo.Log(&git.LogOptions{
			From:  headCommit.Hash,
			Order: git.LogOrderCommitterTime,
		})
		if errLog == nil {
			defer iter.Close()
			const maxCommits = 100
			for count := 0; count < maxCommits; count++ {
				c, errNext := iter.Next()
				if errNext == io.EOF || c == nil {
					break
				}
				if errNext != nil {
					break
				}
				res.Commits = append(res.Commits, inspectCommitObject(c))
			}
		}
	}

	return res, nil
}

func inspectCommitObject(c *object.Commit) InspectedCommit {
	hashStr := c.Hash.String()
	shortHash := hashStr
	if len(shortHash) > 7 {
		shortHash = shortHash[:7]
	}
	msg := strings.TrimRight(c.Message, "\r\n")
	subject := msg
	if nl := strings.IndexByte(msg, '\n'); nl >= 0 {
		subject = strings.TrimSpace(msg[:nl])
	}

	ic := InspectedCommit{
		Hash:        hashStr,
		ShortHash:   shortHash,
		Subject:     subject,
		Message:     msg,
		AuthorName:  c.Author.Name,
		AuthorEmail: c.Author.Email,
		CommittedAt: c.Author.When,
	}

	currTree, errTree := c.Tree()
	if errTree != nil {
		return ic
	}

	var parentTree *object.Tree
	if c.NumParents() > 0 {
		if parent, errP := c.Parent(0); errP == nil && parent != nil {
			parentTree, _ = parent.Tree()
		}
	}

	changes, errCh := object.DiffTree(parentTree, currTree)
	if errCh != nil {
		return ic
	}

	var patchBuilder strings.Builder
	for _, ch := range changes {
		var relPath string
		var oldBytes, newBytes []byte
		var oldExists, newExists bool

		if fromFile, toFile, errF := ch.Files(); errF == nil {
			if fromFile != nil {
				relPath = ch.From.Name
				if str, errC := fromFile.Contents(); errC == nil {
					oldBytes = []byte(str)
					oldExists = true
				}
			}
			if toFile != nil {
				relPath = ch.To.Name
				if str, errC := toFile.Contents(); errC == nil {
					newBytes = []byte(str)
					newExists = true
				}
			}
		}
		if relPath == "" {
			continue
		}

		fileDiff, add, del, _ := ComputeUnifiedFileDiff(relPath, oldBytes, oldExists, newBytes, newExists)
		ic.FilesChanged++
		ic.Additions += add
		ic.Deletions += del
		if fileDiff != "" {
			patchBuilder.WriteString(fileDiff)
		}
	}
	ic.UnifiedPatch = patchBuilder.String()
	return ic
}

func readTreeFileBytes(tree *object.Tree, relPath string) ([]byte, bool) {
	if tree == nil {
		return nil, false
	}
	f, err := tree.File(relPath)
	if err != nil || f == nil {
		return nil, false
	}
	rc, err := f.Reader()
	if err != nil {
		return nil, false
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return nil, false
	}
	return b, true
}

func readIndexEntryBytes(storer *filesystem.Storage, ent *index.Entry) ([]byte, bool) {
	if storer == nil || ent == nil {
		return nil, false
	}
	blob, err := object.GetBlob(storer, ent.Hash)
	if err != nil || blob == nil {
		return nil, false
	}
	rc, err := blob.Reader()
	if err != nil {
		return nil, false
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return nil, false
	}
	return b, true
}

func statusCodeString(code git.StatusCode) string {
	switch code {
	case git.Modified:
		return "M"
	case git.Added:
		return "A"
	case git.Deleted:
		return "D"
	case git.Renamed:
		return "R"
	case git.Copied:
		return "C"
	case git.UpdatedButUnmerged:
		return "U"
	case git.Untracked:
		return "?"
	default:
		return " "
	}
}
