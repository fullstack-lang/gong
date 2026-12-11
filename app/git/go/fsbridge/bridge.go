package fsbridge

import (
	"errors"

	"github.com/fullstack-lang/gong/app/git/go/gitengine"
)

// ErrBrowserGitWriteBlocked is returned when the browser (Chromium File System Access
// security policy) refuses a write. Chromium forbids web pages from creating the
// `.git` entry itself and from writing sensitive files such as `.git/config` or
// `.git/hooks/*`. Only data paths (objects/, refs/, index, HEAD, ...) of an
// already existing `.git` directory are writable.
var ErrBrowserGitWriteBlocked = errors.New("blocked by the browser security policy")

// DirectoryReadResult carries the outcome of opening or refreshing a directory.
type DirectoryReadResult struct {
	DirName string
	Files   map[string][]byte
	Aborted bool
	Err     error
}

// Provider abstracts directory picking, reading, incremental writing, and author preferences
// across browser WASM (FileSystemDirectoryHandle via syscall/js) and native OS execution.
type Provider interface {
	HasActiveDirectory() bool
	ActiveDirectoryName() string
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

	// ApplyDelta writes created/modified files and removes deleted files on the active directory.
	ApplyDelta(delta gitengine.DiskDelta, onComplete func(error))

	LoadAuthorPrefs() (name string, email string)
	SaveAuthorPrefs(name string, email string)
}
