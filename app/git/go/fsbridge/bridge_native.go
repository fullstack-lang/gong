//go:build !js

package fsbridge

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fullstack-lang/gong/app/git/go/gitengine"
)

const (
	nativeMaxWorktreeFileBytes  = 32 * 1024 * 1024
	nativeMaxGitObjectFileBytes = 128 * 1024 * 1024
)

type nativePrefsStorage struct {
	AuthorName  string            `json:"authorName,omitempty"`
	AuthorEmail string            `json:"authorEmail,omitempty"`
	RecentDirs  []RecentDirectory `json:"recentDirs,omitempty"`
}

type nativeProvider struct {
	mu              sync.Mutex
	dirPath         string
	dirName         string
	authorName      string
	authorEmail     string
	recentDirs      []RecentDirectory
	prefsFilePath   string
	onRecentChanged func()
}

func isRunningUnderGoTest() bool {
	if len(os.Args) == 0 {
		return false
	}
	base := filepath.Base(os.Args[0])
	return strings.HasSuffix(base, ".test") || strings.HasSuffix(base, ".test.exe")
}

func defaultNativePrefsFilePath() string {
	cfgDir, err := os.UserConfigDir()
	if err != nil || cfgDir == "" {
		return ""
	}
	return filepath.Join(cfgDir, "gong", "git_prefs.json")
}

// NewDefaultProvider returns a local OS filesystem provider for native execution and tests.
// In normal server execution (not under `go test`), preferences and recent directories are
// persisted in the user's OS configuration directory (`<UserConfigDir>/gong/git_prefs.json`).
func NewDefaultProvider(initialPath string) Provider {
	prefsFile := ""
	if strings.TrimSpace(initialPath) == "" && !isRunningUnderGoTest() {
		prefsFile = defaultNativePrefsFilePath()
	}
	return NewNativeProviderWithPrefsFile(initialPath, prefsFile)
}

// NewNativeProviderWithPrefsFile returns a local OS filesystem provider backed by an explicit
// JSON preferences file path (or in-memory only when prefsFilePath is empty).
func NewNativeProviderWithPrefsFile(initialPath string, prefsFilePath string) Provider {
	p := &nativeProvider{
		authorName:    strings.TrimSpace(os.Getenv("GIT_AUTHOR_NAME")),
		authorEmail:   strings.TrimSpace(os.Getenv("GIT_AUTHOR_EMAIL")),
		prefsFilePath: strings.TrimSpace(prefsFilePath),
	}
	p.loadPrefsLocked()

	if strings.TrimSpace(initialPath) != "" {
		if abs, err := filepath.Abs(strings.TrimSpace(initialPath)); err == nil {
			if info, errStat := os.Stat(abs); errStat == nil && info.IsDir() {
				p.dirPath = abs
				p.dirName = filepath.Base(abs)
			}
		}
	}
	return p
}

func (p *nativeProvider) loadPrefsLocked() {
	if p.prefsFilePath == "" {
		return
	}
	data, err := os.ReadFile(p.prefsFilePath)
	if err != nil {
		return
	}
	var stored nativePrefsStorage
	if err := json.Unmarshal(data, &stored); err != nil {
		return
	}
	if p.authorName == "" && strings.TrimSpace(stored.AuthorName) != "" {
		p.authorName = strings.TrimSpace(stored.AuthorName)
	}
	if p.authorEmail == "" && strings.TrimSpace(stored.AuthorEmail) != "" {
		p.authorEmail = strings.TrimSpace(stored.AuthorEmail)
	}
	if len(stored.RecentDirs) > 0 {
		limit := len(stored.RecentDirs)
		if limit > MaxRecentDirectories {
			limit = MaxRecentDirectories
		}
		p.recentDirs = append([]RecentDirectory(nil), stored.RecentDirs[:limit]...)
	}
}

func (p *nativeProvider) savePrefsLocked() {
	if p.prefsFilePath == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p.prefsFilePath), 0o755); err != nil {
		return
	}
	payload := nativePrefsStorage{
		AuthorName:  p.authorName,
		AuthorEmail: p.authorEmail,
		RecentDirs:  p.recentDirs,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(p.prefsFilePath, data, 0o600)
}

func (p *nativeProvider) recordRecentDirLocked(absPath string) {
	if absPath == "" {
		return
	}
	entry := RecentDirectory{
		ID:         absPath,
		Name:       filepath.Base(absPath),
		Path:       absPath,
		AccessedAt: time.Now().UTC(),
	}
	kept := make([]RecentDirectory, 0, MaxRecentDirectories)
	kept = append(kept, entry)
	for _, existing := range p.recentDirs {
		if existing.ID == absPath || existing.Path == absPath {
			continue
		}
		kept = append(kept, existing)
		if len(kept) >= MaxRecentDirectories {
			break
		}
	}
	p.recentDirs = kept
	p.savePrefsLocked()
}

func (p *nativeProvider) HasActiveDirectory() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dirPath != ""
}

func (p *nativeProvider) ActiveDirectoryName() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dirName
}

func (p *nativeProvider) ActiveDirectoryID() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dirPath
}

func (p *nativeProvider) SupportsInteractivePicker() bool {
	return false
}

func (p *nativeProvider) RecentDirectories() []RecentDirectory {
	p.mu.Lock()
	defer p.mu.Unlock()
	cp := make([]RecentDirectory, len(p.recentDirs))
	copy(cp, p.recentDirs)
	return cp
}

func (p *nativeProvider) SetOnRecentDirectoriesChanged(fn func()) {
	p.mu.Lock()
	p.onRecentChanged = fn
	p.mu.Unlock()
}

func (p *nativeProvider) ForgetRecentDirectory(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	kept := make([]RecentDirectory, 0, len(p.recentDirs))
	for _, r := range p.recentDirs {
		if r.ID == id || r.Path == id {
			continue
		}
		kept = append(kept, r)
	}
	p.recentDirs = kept
	p.savePrefsLocked()
}

func (p *nativeProvider) ClearRecentDirectories() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.recentDirs = nil
	p.savePrefsLocked()
}

func (p *nativeProvider) SetNativePath(dirPath string, onComplete func(DirectoryReadResult)) {
	cleaned := strings.TrimSpace(dirPath)
	if cleaned == "" {
		onComplete(DirectoryReadResult{Err: errors.New("directory path cannot be empty")})
		return
	}
	abs, err := filepath.Abs(cleaned)
	if err != nil {
		onComplete(DirectoryReadResult{Err: err})
		return
	}
	info, err := os.Stat(abs)
	if err != nil {
		onComplete(DirectoryReadResult{Err: err})
		return
	}
	if !info.IsDir() {
		onComplete(DirectoryReadResult{Err: fmt.Errorf("%s is not a directory", abs)})
		return
	}

	res := readOSDirectory(abs)
	if res.Err == nil {
		p.mu.Lock()
		p.dirPath = abs
		p.dirName = filepath.Base(abs)
		p.recordRecentDirLocked(abs)
		p.mu.Unlock()
	}

	onComplete(res)
}

func (p *nativeProvider) OpenRecentDirectory(id string, onComplete func(DirectoryReadResult)) {
	p.mu.Lock()
	targetPath := strings.TrimSpace(id)
	for _, r := range p.recentDirs {
		if r.ID == id && r.Path != "" {
			targetPath = r.Path
			break
		}
	}
	p.mu.Unlock()

	if targetPath == "" {
		onComplete(DirectoryReadResult{Err: errors.New("recent directory path is empty")})
		return
	}

	info, err := os.Stat(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			p.ForgetRecentDirectory(id)
			onComplete(DirectoryReadResult{
				Err: fmt.Errorf("folder '%s' no longer exists and was removed from recent folders", targetPath),
			})
			return
		}
		onComplete(DirectoryReadResult{Err: err})
		return
	}
	if !info.IsDir() {
		p.ForgetRecentDirectory(id)
		onComplete(DirectoryReadResult{Err: fmt.Errorf("%s is not a directory", targetPath)})
		return
	}

	p.SetNativePath(targetPath, onComplete)
}

func (p *nativeProvider) OpenDirectory(onComplete func(DirectoryReadResult)) {
	p.mu.Lock()
	curr := p.dirPath
	p.mu.Unlock()

	if curr != "" {
		res := readOSDirectory(curr)
		if res.Err == nil {
			p.mu.Lock()
			p.recordRecentDirLocked(curr)
			p.mu.Unlock()
		}
		onComplete(res)
		return
	}
	onComplete(DirectoryReadResult{
		Err: errors.New("browser showDirectoryPicker is only available in WASM portable mode; in native server mode, enter or select a local directory path in the right-hand form"),
	})
}

func (p *nativeProvider) RefreshDirectory(onComplete func(DirectoryReadResult)) {
	p.mu.Lock()
	curr := p.dirPath
	p.mu.Unlock()

	if curr == "" {
		onComplete(DirectoryReadResult{Err: errors.New("no directory is currently open")})
		return
	}
	onComplete(readOSDirectory(curr))
}

func (p *nativeProvider) AdoptLoadStageDirectory(loadStackName string, expectedDirName string, onComplete func(DirectoryReadResult)) {
	p.mu.Lock()
	curr := p.dirPath
	currName := p.dirName
	p.mu.Unlock()

	if curr != "" && (expectedDirName == "" || currName == expectedDirName) {
		onComplete(readOSDirectory(curr))
		return
	}
	onComplete(DirectoryReadResult{Aborted: true})
}

func readOSDirectory(rootDir string) DirectoryReadResult {
	files := make(map[string][]byte)
	err := filepath.WalkDir(rootDir, func(fullPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if fullPath == rootDir {
			return nil
		}
		rel, errRel := filepath.Rel(rootDir, fullPath)
		if errRel != nil {
			return errRel
		}
		relSlash := filepath.ToSlash(rel)
		insideGit := relSlash == ".git" || strings.HasPrefix(relSlash, ".git/")

		if d.IsDir() {
			if !insideGit && gitengine.ShouldSkipWorktreeDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		// Skip symlinks and irregular files safely
		if !d.Type().IsRegular() {
			return nil
		}
		info, errInfo := d.Info()
		if errInfo != nil {
			return nil
		}
		limit := int64(nativeMaxWorktreeFileBytes)
		if insideGit {
			limit = nativeMaxGitObjectFileBytes
		}
		if info.Size() > limit {
			return nil
		}
		data, errRead := os.ReadFile(fullPath)
		if errRead != nil {
			return errRead
		}
		files[relSlash] = data
		return nil
	})
	if err != nil {
		return DirectoryReadResult{Err: err}
	}
	return DirectoryReadResult{
		DirName: filepath.Base(rootDir),
		Files:   files,
	}
}

func (p *nativeProvider) ApplyDelta(delta gitengine.DiskDelta, onComplete func(error)) {
	if delta.IsEmpty() {
		onComplete(nil)
		return
	}

	p.mu.Lock()
	rootDir := p.dirPath
	p.mu.Unlock()

	if rootDir == "" {
		onComplete(errors.New("no active directory configured"))
		return
	}

	for _, dirSlash := range delta.Dirs {
		targetDir := filepath.Join(rootDir, filepath.FromSlash(dirSlash))
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			onComplete(err)
			return
		}
	}
	for relSlash, data := range delta.Writes {
		target := filepath.Join(rootDir, filepath.FromSlash(relSlash))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			onComplete(err)
			return
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			onComplete(err)
			return
		}
	}
	for _, delSlash := range delta.Deletes {
		target := filepath.Join(rootDir, filepath.FromSlash(delSlash))
		if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
			onComplete(err)
			return
		}
	}
	onComplete(nil)
}

func (p *nativeProvider) LoadAuthorPrefs() (name string, email string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.authorName, p.authorEmail
}

func (p *nativeProvider) SaveAuthorPrefs(name string, email string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	changed := false
	if strings.TrimSpace(name) != "" && strings.TrimSpace(name) != p.authorName {
		p.authorName = strings.TrimSpace(name)
		changed = true
	}
	if strings.TrimSpace(email) != "" && strings.TrimSpace(email) != p.authorEmail {
		p.authorEmail = strings.TrimSpace(email)
		changed = true
	}
	if changed {
		p.savePrefsLocked()
	}
}
