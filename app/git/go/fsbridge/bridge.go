package fsbridge

import (
	"errors"
	"time"

	"github.com/fullstack-lang/gong/app/git/go/gitengine"
)

// MaxRecentDirectories is the maximum number of recently accessed directories
// remembered by the provider (matching lib/load's 5-entry recent list across DSMs).
const MaxRecentDirectories = 5

// ErrBrowserGitWriteBlocked is returned when the browser (Chromium File System Access
// security policy) refuses a write. Chromium forbids web pages from creating the
// `.git` entry itself and from writing sensitive files such as `.git/config` or
// `.git/hooks/*`. Only data paths (objects/, refs/, index, HEAD, ...) of an
// already existing `.git` directory are writable.
var ErrBrowserGitWriteBlocked = errors.New("blocked by the browser security policy")

// RecentDirectory describes a recently accessed directory remembered across sessions.
type RecentDirectory struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Path       string    `json:"path,omitempty"`
	AccessedAt time.Time `json:"accessedAt"`
}

// DirectoryReadResult carries the outcome of opening or refreshing a directory.
type DirectoryReadResult struct {
	DirName string
	Files   map[string][]byte
	Aborted bool
	Err     error
}

// Provider abstracts directory picking, reading, incremental writing, recent directory memory,
// and author preferences across browser WASM (FileSystemDirectoryHandle via syscall/js) and native OS execution.
type Provider interface {
	HasActiveDirectory() bool
	ActiveDirectoryName() string
	ActiveDirectoryID() string
	SupportsInteractivePicker() bool

	// SetNativePath sets the directory path for native (!js) mode and reads it.
	// In WASM mode it returns an error prompting the user to use Open Directory.
	SetNativePath(dirPath string, onComplete func(DirectoryReadResult))

	// OpenDirectory must be invoked synchronously inside a UI click callback so WASM
	// can start window.showDirectoryPicker() while transient user activation is active.
	// File reading and onComplete execution happen asynchronously.
	OpenDirectory(onComplete func(DirectoryReadResult))

	// RefreshDirectory re-reads all files from the currently active directory.
	RefreshDirectory(onComplete func(DirectoryReadResult))

	// AdoptLoadStageDirectory adopts the active FileSystemDirectoryHandle persisted in IndexedDB
	// by lib/load for loadStackName (in WASM mode) and reads all files including .git/.
	AdoptLoadStageDirectory(loadStackName string, expectedDirName string, onComplete func(DirectoryReadResult))

	// RecentDirectories returns up to MaxRecentDirectories recently accessed directories,
	// ordered most-recently accessed first.
	RecentDirectories() []RecentDirectory

	// OpenRecentDirectory re-opens a remembered directory by its RecentDirectory.ID.
	// In WASM mode it must be invoked synchronously inside a UI click callback so
	// FileSystemDirectoryHandle.requestPermission() executes with transient user activation.
	OpenRecentDirectory(id string, onComplete func(DirectoryReadResult))

	// ForgetRecentDirectory removes a single directory from the recent list.
	ForgetRecentDirectory(id string)

	// ClearRecentDirectories removes all entries from the recent list.
	ClearRecentDirectories()

	// SetOnRecentDirectoriesChanged registers an optional callback invoked when asynchronous
	// storage initialization (such as browser IndexedDB) updates the recent directories list.
	SetOnRecentDirectoriesChanged(fn func())

	// ApplyDelta writes created/modified files and removes deleted files on the active directory.
	ApplyDelta(delta gitengine.DiskDelta, onComplete func(error))

	LoadAuthorPrefs() (name string, email string)
	SaveAuthorPrefs(name string, email string)
}
