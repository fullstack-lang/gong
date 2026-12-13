//go:build js && wasm

package fsbridge

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"syscall/js"

	"github.com/fullstack-lang/gong/app/git/go/gitengine"
)

const (
	localStorageAuthorNameKey  = "gong_git_author_name"
	localStorageAuthorEmailKey = "gong_git_author_email"
	maxWorktreeFileBytes       = 32 * 1024 * 1024
	maxGitObjectFileBytes      = 128 * 1024 * 1024
)

var installHelpersOnce sync.Once

func ensureJsHelpersInstalled() {
	installHelpersOnce.Do(func() {
		js.Global().Call("eval", `
(function() {
  if (window.__gongGitFS) return;

  const SKIP_DIRS = new Set(['node_modules', '.tmp_build']);

  async function walkDir(dirHandle, prefix, insideGit, maxWorkBytes, maxGitBytes, out) {
    for await (const [name, entry] of dirHandle.entries()) {
      if (!name) continue;
      const relPath = prefix ? (prefix + '/' + name) : name;
      if (entry.kind === 'directory') {
        const nextInsideGit = insideGit || (prefix === '' && name === '.git');
        if (!nextInsideGit && SKIP_DIRS.has(name)) {
          continue;
        }
        await walkDir(entry, relPath, nextInsideGit, maxWorkBytes, maxGitBytes, out);
      } else if (entry.kind === 'file') {
        const file = await entry.getFile();
        const limit = insideGit ? maxGitBytes : maxWorkBytes;
        if (file.size > limit) {
          continue;
        }
        const buf = await file.arrayBuffer();
        out.push({ path: relPath, bytes: new Uint8Array(buf) });
      }
    }
  }

  // Chromium treats { create: true } on a sensitive name such as '.git' as an attempt
  // to create that entry and rejects it with a SecurityError, even when the entry already
  // exists. Open existing entries with { create: false } and only create when missing.
  async function openOrCreateDir(parent, name) {
    try {
      return await parent.getDirectoryHandle(name, { create: false });
    } catch (e) {
      if (e && e.name === 'NotFoundError') {
        return await parent.getDirectoryHandle(name, { create: true });
      }
      throw e;
    }
  }

  async function openOrCreateFile(parent, name) {
    try {
      return await parent.getFileHandle(name, { create: false });
    } catch (e) {
      if (e && e.name === 'NotFoundError') {
        return await parent.getFileHandle(name, { create: true });
      }
      throw e;
    }
  }

  window.__gongGitFS = {
    isSupported: function() {
      return typeof window.showDirectoryPicker === 'function';
    },
    pickDirectorySyncStart: function() {
      if (typeof window.showDirectoryPicker !== 'function') {
        return Promise.reject(new Error('This browser does not support window.showDirectoryPicker (use Chrome or Edge).'));
      }
      return window.showDirectoryPicker({
        id: 'gong-git-dir-picker',
        mode: 'readwrite'
      });
    },
    readDirectoryHandle: async function(dirHandle, maxWorkBytes, maxGitBytes) {
      if (typeof dirHandle.queryPermission === 'function') {
        let perm = await dirHandle.queryPermission({ mode: 'readwrite' });
        if (perm !== 'granted' && typeof dirHandle.requestPermission === 'function') {
          perm = await dirHandle.requestPermission({ mode: 'readwrite' });
        }
      }
      const files = [];
      await walkDir(dirHandle, '', false, maxWorkBytes, maxGitBytes, files);
      return {
        name: dirHandle.name || 'repository',
        files: files
      };
    },
    applyDeltaToHandle: async function(dirHandle, dirs, writes, deletes) {
      if (typeof dirHandle.queryPermission === 'function') {
        let perm = await dirHandle.queryPermission({ mode: 'readwrite' });
        if (perm !== 'granted' && typeof dirHandle.requestPermission === 'function') {
          perm = await dirHandle.requestPermission({ mode: 'readwrite' });
        }
        if (perm !== 'granted') {
          throw new Error('Read/write permission was not granted for directory "' + (dirHandle.name || '') + '".');
        }
      }

      if (dirs && dirs.length) {
        for (let i = 0; i < dirs.length; i++) {
          const dirPath = dirs[i];
          const parts = dirPath.split('/').filter(Boolean);
          if (parts.length === 0) continue;
          try {
            let curr = dirHandle;
            for (let j = 0; j < parts.length; j++) {
              curr = await openOrCreateDir(curr, parts[j]);
            }
          } catch (e) {
            const wrapped = new Error('creating directory "' + dirPath + '" failed: ' + ((e && e.message) || String(e)));
            wrapped.name = (e && e.name) || 'Error';
            throw wrapped;
          }
        }
      }

      for (let i = 0; i < writes.length; i++) {
        const item = writes[i];
        const parts = item.path.split('/').filter(Boolean);
        if (parts.length === 0) continue;
        try {
          let curr = dirHandle;
          for (let j = 0; j < parts.length - 1; j++) {
            curr = await openOrCreateDir(curr, parts[j]);
          }
          const fileHandle = await openOrCreateFile(curr, parts[parts.length - 1]);
          const writable = await fileHandle.createWritable();
          await writable.write(item.bytes);
          await writable.close();
        } catch (e) {
          const wrapped = new Error('writing "' + item.path + '" failed: ' + ((e && e.message) || String(e)));
          wrapped.name = (e && e.name) || 'Error';
          throw wrapped;
        }
      }

      for (let i = 0; i < deletes.length; i++) {
        const delPath = deletes[i];
        const parts = delPath.split('/').filter(Boolean);
        if (parts.length === 0) continue;
        try {
          let curr = dirHandle;
          for (let j = 0; j < parts.length - 1; j++) {
            curr = await curr.getDirectoryHandle(parts[j], { create: false });
          }
          await curr.removeEntry(parts[parts.length - 1]);
        } catch (e) {
          // Ignore already removed entries
        }
      }
      return true;
    }
  };
})();
`)
	})
}

type promiseOutcome struct {
	val     js.Value
	err     error
	errName string
}

// awaitPromise must only be called from a spawned goroutine so the main WASM/JS event loop can run.
func awaitPromise(p js.Value) promiseOutcome {
	ch := make(chan promiseOutcome, 1)

	var thenFn, catchFn js.Func
	thenFn = js.FuncOf(func(this js.Value, args []js.Value) any {
		var v js.Value
		if len(args) > 0 {
			v = args[0]
		}
		ch <- promiseOutcome{val: v}
		return nil
	})
	catchFn = js.FuncOf(func(this js.Value, args []js.Value) any {
		msg := "JavaScript promise rejected"
		name := ""
		if len(args) > 0 && !args[0].IsUndefined() && !args[0].IsNull() {
			errVal := args[0]
			if n := errVal.Get("name"); n.Type() == js.TypeString {
				name = n.String()
			}
			if m := errVal.Get("message"); m.Type() == js.TypeString && m.String() != "" {
				msg = m.String()
			} else {
				msg = js.Global().Get("String").Invoke(errVal).String()
			}
		}
		ch <- promiseOutcome{err: errors.New(msg), errName: name}
		return nil
	})

	p.Call("then", thenFn).Call("catch", catchFn)
	res := <-ch
	thenFn.Release()
	catchFn.Release()
	return res
}

type wasmProvider struct {
	mu              sync.Mutex
	activeDirHandle js.Value
	hasHandle       bool
	dirName         string
}

// NewDefaultProvider returns the browser FileSystemDirectoryHandle provider under WASM.
func NewDefaultProvider(initialPath string) Provider {
	ensureJsHelpersInstalled()
	return &wasmProvider{}
}

func (p *wasmProvider) HasActiveDirectory() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.hasHandle
}

func (p *wasmProvider) ActiveDirectoryName() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dirName
}

func (p *wasmProvider) SupportsInteractivePicker() bool {
	ensureJsHelpersInstalled()
	helper := js.Global().Get("__gongGitFS")
	if helper.IsUndefined() || helper.IsNull() {
		return false
	}
	return helper.Call("isSupported").Bool()
}

func (p *wasmProvider) SetNativePath(dirPath string, onComplete func(DirectoryReadResult)) {
	go func() {
		onComplete(DirectoryReadResult{
			Err: errors.New("direct OS paths are unavailable in browser WASM mode; click 'Open Directory' instead"),
		})
	}()
}

func (p *wasmProvider) OpenDirectory(onComplete func(DirectoryReadResult)) {
	ensureJsHelpersInstalled()
	helper := js.Global().Get("__gongGitFS")

	// Start showDirectoryPicker synchronously while transient user activation is active!
	pickerPromise := helper.Call("pickDirectorySyncStart")

	go func() {
		pickOut := awaitPromise(pickerPromise)
		if pickOut.err != nil {
			if pickOut.errName == "AbortError" || strings.Contains(pickOut.err.Error(), "aborted") {
				onComplete(DirectoryReadResult{Aborted: true})
				return
			}
			onComplete(DirectoryReadResult{Err: pickOut.err})
			return
		}

		dirHandle := pickOut.val
		name := "repository"
		if n := dirHandle.Get("name"); n.Type() == js.TypeString && n.String() != "" {
			name = n.String()
		}

		p.mu.Lock()
		p.activeDirHandle = dirHandle
		p.hasHandle = true
		p.dirName = name
		p.mu.Unlock()

		p.readFromHandle(dirHandle, onComplete)
	}()
}

func (p *wasmProvider) RefreshDirectory(onComplete func(DirectoryReadResult)) {
	p.mu.Lock()
	has := p.hasHandle
	handle := p.activeDirHandle
	p.mu.Unlock()

	if !has {
		go func() {
			onComplete(DirectoryReadResult{Err: errors.New("no directory is currently open; click 'Open Directory' first")})
		}()
		return
	}

	go func() {
		p.readFromHandle(handle, onComplete)
	}()
}

func (p *wasmProvider) readFromHandle(dirHandle js.Value, onComplete func(DirectoryReadResult)) {
	ensureJsHelpersInstalled()
	helper := js.Global().Get("__gongGitFS")
	readPromise := helper.Call("readDirectoryHandle", dirHandle, maxWorktreeFileBytes, maxGitObjectFileBytes)
	out := awaitPromise(readPromise)
	if out.err != nil {
		onComplete(DirectoryReadResult{Err: fmt.Errorf("failed reading directory: %w", out.err)})
		return
	}

	dirName := "repository"
	if n := out.val.Get("name"); n.Type() == js.TypeString && n.String() != "" {
		dirName = n.String()
	}

	filesJS := out.val.Get("files")
	length := filesJS.Length()
	files := make(map[string][]byte, length)
	for i := 0; i < length; i++ {
		item := filesJS.Index(i)
		relPath := item.Get("path").String()
		u8 := item.Get("bytes")
		byteLen := u8.Get("byteLength").Int()
		buf := make([]byte, byteLen)
		if byteLen > 0 {
			js.CopyBytesToGo(buf, u8)
		}
		files[relPath] = buf
	}

	p.mu.Lock()
	p.dirName = dirName
	p.mu.Unlock()

	onComplete(DirectoryReadResult{
		DirName: dirName,
		Files:   files,
	})
}

func (p *wasmProvider) ApplyDelta(delta gitengine.DiskDelta, onComplete func(error)) {
	if delta.IsEmpty() {
		go func() {
			onComplete(nil)
		}()
		return
	}

	p.mu.Lock()
	has := p.hasHandle
	handle := p.activeDirHandle
	p.mu.Unlock()

	if !has {
		go func() {
			onComplete(errors.New("no active directory handle"))
		}()
		return
	}

	ensureJsHelpersInstalled()
	helper := js.Global().Get("__gongGitFS")

	// Build JS dirs, writes & deletes arrays
	dirsJS := js.Global().Get("Array").New(len(delta.Dirs))
	for i, dirPath := range delta.Dirs {
		dirsJS.SetIndex(i, dirPath)
	}

	writesJS := js.Global().Get("Array").New(len(delta.Writes))
	idx := 0
	for relPath, data := range delta.Writes {
		u8 := js.Global().Get("Uint8Array").New(len(data))
		if len(data) > 0 {
			js.CopyBytesToJS(u8, data)
		}
		obj := js.Global().Get("Object").New()
		obj.Set("path", relPath)
		obj.Set("bytes", u8)
		writesJS.SetIndex(idx, obj)
		idx++
	}

	deletesJS := js.Global().Get("Array").New(len(delta.Deletes))
	for i, delPath := range delta.Deletes {
		deletesJS.SetIndex(i, delPath)
	}

	applyPromise := helper.Call("applyDeltaToHandle", handle, dirsJS, writesJS, deletesJS)
	go func() {
		out := awaitPromise(applyPromise)
		if out.err != nil && (out.errName == "SecurityError" || strings.Contains(out.err.Error(), "security policy")) {
			onComplete(fmt.Errorf("%w: %v", ErrBrowserGitWriteBlocked, out.err))
			return
		}
		onComplete(out.err)
	}()
}

func (p *wasmProvider) LoadAuthorPrefs() (name string, email string) {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return "", ""
	}
	defer func() {
		_ = recover()
	}()
	nVal := ls.Call("getItem", localStorageAuthorNameKey)
	if nVal.Type() == js.TypeString {
		name = strings.TrimSpace(nVal.String())
	}
	eVal := ls.Call("getItem", localStorageAuthorEmailKey)
	if eVal.Type() == js.TypeString {
		email = strings.TrimSpace(eVal.String())
	}
	return name, email
}

func (p *wasmProvider) SaveAuthorPrefs(name string, email string) {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return
	}
	defer func() {
		_ = recover()
	}()
	if strings.TrimSpace(name) != "" {
		ls.Call("setItem", localStorageAuthorNameKey, strings.TrimSpace(name))
	}
	if strings.TrimSpace(email) != "" {
		ls.Call("setItem", localStorageAuthorEmailKey, strings.TrimSpace(email))
	}
}
