//go:build !js

package fsbridge

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fullstack-lang/gong/app/git/go/gitengine"
)

const (
	nativeMaxWorktreeFileBytes  = 32 * 1024 * 1024
	nativeMaxGitObjectFileBytes = 128 * 1024 * 1024
)

type nativeProvider struct {
	mu          sync.Mutex
	dirPath     string
	dirName     string
	authorName  string
	authorEmail string
}

// NewDefaultProvider returns a local OS filesystem provider for native execution and tests.
func NewDefaultProvider(initialPath string) Provider {
	p := &nativeProvider{
		authorName:  strings.TrimSpace(os.Getenv("GIT_AUTHOR_NAME")),
		authorEmail: strings.TrimSpace(os.Getenv("GIT_AUTHOR_EMAIL")),
	}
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

func (p *nativeProvider) SupportsInteractivePicker() bool {
	return false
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

	p.mu.Lock()
	p.dirPath = abs
	p.dirName = filepath.Base(abs)
	p.mu.Unlock()

	onComplete(readOSDirectory(abs))
}

func (p *nativeProvider) OpenDirectory(onComplete func(DirectoryReadResult)) {
	p.mu.Lock()
	curr := p.dirPath
	p.mu.Unlock()

	if curr != "" {
		onComplete(readOSDirectory(curr))
		return
	}
	onComplete(DirectoryReadResult{
		Err: errors.New("browser showDirectoryPicker is only available in WASM portable mode; in native server mode, enter a local directory path in the right-hand form"),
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
	if strings.TrimSpace(name) != "" {
		p.authorName = strings.TrimSpace(name)
	}
	if strings.TrimSpace(email) != "" {
		p.authorEmail = strings.TrimSpace(email)
	}
}
