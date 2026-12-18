//go:build js && wasm

package fsbridge

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"syscall/js"
	"time"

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
		js.Global().Call("eval", fmt.Sprintf(`
(function() {
  if (window.__gongGitFS) return;

  const SKIP_DIRS = new Set(['node_modules', '.tmp_build']);
  const DB_NAME = 'gong_fs_store';
  const STORE_NAME = 'handles';
  const KEY_LAST_DIR = 'git_last_dir_handle';
  const KEY_RECENT_DIRS = 'git_recent_dir_entries';
  const MAX_RECENT = %d;

  let lastDirHandle = null;
  let recentEntries = [];
  let idSeq = 1;

  function makeEntryId() {
    return 'git_dir_' + Date.now() + '_' + (idSeq++);
  }

  function getStoredIDB(key) {
    return new Promise(function(resolve) {
      if (typeof indexedDB === 'undefined') {
        resolve(null);
        return;
      }
      try {
        const req = indexedDB.open(DB_NAME, 1);
        req.onupgradeneeded = function() {
          const db = req.result;
          if (!db.objectStoreNames.contains(STORE_NAME)) {
            db.createObjectStore(STORE_NAME);
          }
        };
        req.onsuccess = function() {
          const db = req.result;
          try {
            const tx = db.transaction(STORE_NAME, 'readonly');
            const store = tx.objectStore(STORE_NAME);
            const getReq = store.get(key);
            getReq.onsuccess = function() { resolve(getReq.result || null); };
            getReq.onerror = function() { resolve(null); };
          } catch (e) {
            resolve(null);
          }
        };
        req.onerror = function() { resolve(null); };
      } catch (e) {
        resolve(null);
      }
    });
  }

  function putStoredIDB(key, value) {
    return new Promise(function(resolve) {
      if (typeof indexedDB === 'undefined') {
        resolve();
        return;
      }
      try {
        const req = indexedDB.open(DB_NAME, 1);
        req.onupgradeneeded = function() {
          const db = req.result;
          if (!db.objectStoreNames.contains(STORE_NAME)) {
            db.createObjectStore(STORE_NAME);
          }
        };
        req.onsuccess = function() {
          const db = req.result;
          try {
            const tx = db.transaction(STORE_NAME, 'readwrite');
            const store = tx.objectStore(STORE_NAME);
            if (value === null || value === undefined) {
              store.delete(key);
            } else {
              store.put(value, key);
            }
            tx.oncomplete = function() { resolve(); };
            tx.onerror = function() { resolve(); };
          } catch (e) {
            resolve();
          }
        };
        req.onerror = function() { resolve(); };
      } catch (e) {
        resolve();
      }
    });
  }

  async function isSameDirHandle(a, b) {
    if (!a || !b) return false;
    if (a === b) return true;
    if (typeof a.isSameEntry === 'function') {
      try {
        return await a.isSameEntry(b);
      } catch (e) {
        // Fall back to name comparison
      }
    }
    return a.name === b.name;
  }

  function exportRecentMeta() {
    return recentEntries.map(function(e) {
      return {
        id: e.id,
        name: e.name || 'folder',
        accessedAtMs: e.accessedAt || Date.now()
      };
    });
  }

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
    initRecentFromIDB: async function() {
      const storedList = await getStoredIDB(KEY_RECENT_DIRS);
      const storedLast = await getStoredIDB(KEY_LAST_DIR);
      const loaded = [];
      if (Array.isArray(storedList)) {
        for (let i = 0; i < storedList.length && loaded.length < MAX_RECENT; i++) {
          const item = storedList[i];
          if (item && item.handle) {
            loaded.push({
              id: item.id || makeEntryId(),
              name: item.name || item.handle.name || 'folder',
              handle: item.handle,
              accessedAt: item.accessedAt || Date.now()
            });
          }
        }
      }
      if (loaded.length === 0 && storedLast) {
        loaded.push({
          id: makeEntryId(),
          name: storedLast.name || 'folder',
          handle: storedLast,
          accessedAt: Date.now()
        });
        putStoredIDB(KEY_RECENT_DIRS, loaded);
      }
      recentEntries = loaded;
      lastDirHandle = storedLast || (loaded.length > 0 ? loaded[0].handle : null);
      return exportRecentMeta();
    },
    recordRecentHandle: async function(dirHandle) {
      if (!dirHandle) {
        return { activeId: '', recent: exportRecentMeta() };
      }
      lastDirHandle = dirHandle;
      putStoredIDB(KEY_LAST_DIR, dirHandle);

      let matchedId = '';
      const kept = [];
      for (let i = 0; i < recentEntries.length; i++) {
        const entry = recentEntries[i];
        if (!matchedId && await isSameDirHandle(entry.handle, dirHandle)) {
          matchedId = entry.id;
          continue;
        }
        kept.push(entry);
      }
      const activeId = matchedId || makeEntryId();
      kept.unshift({
        id: activeId,
        name: dirHandle.name || 'repository',
        handle: dirHandle,
        accessedAt: Date.now()
      });
      recentEntries = kept.slice(0, MAX_RECENT);
      await putStoredIDB(KEY_RECENT_DIRS, recentEntries);
      return {
        activeId: activeId,
        recent: exportRecentMeta()
      };
    },
    forgetRecentById: function(id) {
      recentEntries = recentEntries.filter(function(e) { return e.id !== id; });
      putStoredIDB(KEY_RECENT_DIRS, recentEntries);
      if (recentEntries.length > 0) {
        lastDirHandle = recentEntries[0].handle;
        putStoredIDB(KEY_LAST_DIR, lastDirHandle);
      } else {
        lastDirHandle = null;
        putStoredIDB(KEY_LAST_DIR, null);
      }
      return exportRecentMeta();
    },
    clearRecent: function() {
      recentEntries = [];
      lastDirHandle = null;
      putStoredIDB(KEY_RECENT_DIRS, []);
      putStoredIDB(KEY_LAST_DIR, null);
      return exportRecentMeta();
    },
    pickDirectorySyncStart: function() {
      if (typeof window.showDirectoryPicker !== 'function') {
        return Promise.reject(new Error('This browser does not support window.showDirectoryPicker (use Chrome or Edge).'));
      }
      const opts = {
        id: 'gong-git-dir-picker',
        mode: 'readwrite'
      };
      if (lastDirHandle) {
        opts.startIn = lastDirHandle;
      }
      return window.showDirectoryPicker(opts).catch(function(err) {
        if (err && err.name === 'AbortError') {
          throw err;
        }
        if (opts.startIn) {
          delete opts.startIn;
          return window.showDirectoryPicker(opts);
        }
        throw err;
      });
    },
    openRecentSyncStart: function(id) {
      let target = null;
      for (let i = 0; i < recentEntries.length; i++) {
        if (recentEntries[i].id === id) {
          target = recentEntries[i];
          break;
        }
      }
      if (!target || !target.handle) {
        return Promise.reject(new Error('Recent folder entry is no longer available.'));
      }
      const handle = target.handle;
      if (typeof handle.requestPermission === 'function') {
        // Call requestPermission synchronously inside the user gesture before any await.
        const permPromise = handle.requestPermission({ mode: 'readwrite' });
        return permPromise.then(function(perm) {
          if (perm !== 'granted') {
            const err = new Error('Read/write permission was not granted for "' + (target.name || 'folder') + '/".');
            err.name = 'NotAllowedError';
            throw err;
          }
          return handle;
        });
      }
      return Promise.resolve(handle);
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
    },
    findLoadStageDirHandle: async function(loadStackName, expectedDirName) {
      const suffix = loadStackName || 'default';
      const directKey = 'last_dir_handle_' + suffix;
      const directHandle = await getStoredIDB(directKey);
      if (directHandle && (!expectedDirName || directHandle.name === expectedDirName)) {
        return directHandle;
      }
      const recentKey = 'recent_entries_' + suffix;
      const recentList = await getStoredIDB(recentKey);
      if (Array.isArray(recentList)) {
        for (let i = 0; i < recentList.length; i++) {
          const item = recentList[i];
          if (item && item.kind === 'directory' && item.handle) {
            if (!expectedDirName || item.handle.name === expectedDirName || item.name === expectedDirName) {
              return item.handle;
            }
          }
        }
      }
      if (directHandle && !expectedDirName) {
        return directHandle;
      }
      if (suffix !== 'default') {
        const fallbackHandle = await getStoredIDB('last_dir_handle_default');
        if (fallbackHandle && (!expectedDirName || fallbackHandle.name === expectedDirName)) {
          return fallbackHandle;
        }
      }
      return null;
    }
  };
})();
`, MaxRecentDirectories))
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

func parseJSRecentDirectories(arr js.Value) []RecentDirectory {
	if arr.IsUndefined() || arr.IsNull() {
		return nil
	}
	n := arr.Length()
	out := make([]RecentDirectory, 0, n)
	for i := 0; i < n; i++ {
		item := arr.Index(i)
		id := ""
		if v := item.Get("id"); v.Type() == js.TypeString {
			id = v.String()
		}
		name := "folder"
		if v := item.Get("name"); v.Type() == js.TypeString && v.String() != "" {
			name = v.String()
		}
		var accessed time.Time
		if v := item.Get("accessedAtMs"); v.Type() == js.TypeNumber {
			ms := int64(v.Float())
			if ms > 0 {
				accessed = time.UnixMilli(ms)
			}
		}
		if id != "" {
			out = append(out, RecentDirectory{
				ID:         id,
				Name:       name,
				AccessedAt: accessed,
			})
		}
	}
	return out
}

type wasmProvider struct {
	mu              sync.Mutex
	activeDirHandle js.Value
	hasHandle       bool
	dirName         string
	activeID        string
	recentDirs      []RecentDirectory
	recentLoaded    bool
	onRecentChanged func()
}

// NewDefaultProvider returns the browser FileSystemDirectoryHandle provider under WASM
// and asynchronously loads remembered recent directory handles from IndexedDB.
func NewDefaultProvider(initialPath string) Provider {
	ensureJsHelpersInstalled()
	p := &wasmProvider{}
	go p.loadInitialRecentFromIDB()
	return p
}

func (p *wasmProvider) loadInitialRecentFromIDB() {
	helper := js.Global().Get("__gongGitFS")
	if helper.IsUndefined() || helper.IsNull() {
		return
	}
	out := awaitPromise(helper.Call("initRecentFromIDB"))
	if out.err != nil {
		return
	}
	parsed := parseJSRecentDirectories(out.val)

	p.mu.Lock()
	// Only adopt initial snapshot if user hasn't already interacted with recentDirs
	if !p.recentLoaded && len(p.recentDirs) == 0 {
		p.recentDirs = parsed
	}
	p.recentLoaded = true
	cb := p.onRecentChanged
	hasItems := len(p.recentDirs) > 0
	p.mu.Unlock()

	if cb != nil && hasItems {
		cb()
	}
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

func (p *wasmProvider) ActiveDirectoryID() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.activeID
}

func (p *wasmProvider) SupportsInteractivePicker() bool {
	ensureJsHelpersInstalled()
	helper := js.Global().Get("__gongGitFS")
	if helper.IsUndefined() || helper.IsNull() {
		return false
	}
	return helper.Call("isSupported").Bool()
}

func (p *wasmProvider) RecentDirectories() []RecentDirectory {
	p.mu.Lock()
	defer p.mu.Unlock()
	cp := make([]RecentDirectory, len(p.recentDirs))
	copy(cp, p.recentDirs)
	return cp
}

func (p *wasmProvider) SetOnRecentDirectoriesChanged(fn func()) {
	p.mu.Lock()
	p.onRecentChanged = fn
	alreadyLoaded := p.recentLoaded && len(p.recentDirs) > 0
	p.mu.Unlock()

	if alreadyLoaded && fn != nil {
		go fn()
	}
}

func (p *wasmProvider) ForgetRecentDirectory(id string) {
	ensureJsHelpersInstalled()
	helper := js.Global().Get("__gongGitFS")
	if helper.IsUndefined() || helper.IsNull() {
		return
	}
	meta := helper.Call("forgetRecentById", id)
	parsed := parseJSRecentDirectories(meta)

	p.mu.Lock()
	p.recentDirs = parsed
	if p.activeID == id {
		p.activeID = ""
	}
	p.mu.Unlock()
}

func (p *wasmProvider) ClearRecentDirectories() {
	ensureJsHelpersInstalled()
	helper := js.Global().Get("__gongGitFS")
	if helper.IsUndefined() || helper.IsNull() {
		return
	}
	meta := helper.Call("clearRecent")
	parsed := parseJSRecentDirectories(meta)

	p.mu.Lock()
	p.recentDirs = parsed
	p.activeID = ""
	p.mu.Unlock()
}

func (p *wasmProvider) SetNativePath(dirPath string, onComplete func(DirectoryReadResult)) {
	go func() {
		onComplete(DirectoryReadResult{
			Err: errors.New("direct OS paths are unavailable in browser WASM mode; click 'Open Folder' instead"),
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
		p.activateAndReadHandle(dirHandle, "", onComplete)
	}()
}

func (p *wasmProvider) OpenRecentDirectory(id string, onComplete func(DirectoryReadResult)) {
	ensureJsHelpersInstalled()
	helper := js.Global().Get("__gongGitFS")

	p.mu.Lock()
	entryName := id
	for _, r := range p.recentDirs {
		if r.ID == id {
			entryName = r.Name
			break
		}
	}
	p.mu.Unlock()

	// Invoke requestPermission synchronously inside the UI click callback!
	openPromise := helper.Call("openRecentSyncStart", id)

	go func() {
		openOut := awaitPromise(openPromise)
		if openOut.err != nil {
			if openOut.errName == "AbortError" {
				onComplete(DirectoryReadResult{Aborted: true})
				return
			}
			if openOut.errName == "NotFoundError" {
				p.ForgetRecentDirectory(id)
				onComplete(DirectoryReadResult{
					Err: fmt.Errorf("folder '%s/' no longer exists and was removed from recent folders", entryName),
				})
				return
			}
			onComplete(DirectoryReadResult{Err: openOut.err})
			return
		}

		p.activateAndReadHandle(openOut.val, id, onComplete)
	}()
}

func (p *wasmProvider) activateAndReadHandle(dirHandle js.Value, recentIDIfAny string, onComplete func(DirectoryReadResult)) {
	helper := js.Global().Get("__gongGitFS")
	readPromise := helper.Call("readDirectoryHandle", dirHandle, maxWorktreeFileBytes, maxGitObjectFileBytes)
	out := awaitPromise(readPromise)
	if out.err != nil {
		if out.errName == "NotFoundError" && recentIDIfAny != "" {
			p.ForgetRecentDirectory(recentIDIfAny)
			name := "folder"
			if n := dirHandle.Get("name"); n.Type() == js.TypeString && n.String() != "" {
				name = n.String()
			}
			onComplete(DirectoryReadResult{
				Err: fmt.Errorf("folder '%s/' no longer exists and was removed from recent folders", name),
			})
			return
		}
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

	// Record handle in MRU recent list & IndexedDB
	recOut := awaitPromise(helper.Call("recordRecentHandle", dirHandle))
	activeID := recentIDIfAny
	var updatedRecent []RecentDirectory
	if recOut.err == nil && !recOut.val.IsUndefined() && !recOut.val.IsNull() {
		if aid := recOut.val.Get("activeId"); aid.Type() == js.TypeString && aid.String() != "" {
			activeID = aid.String()
		}
		updatedRecent = parseJSRecentDirectories(recOut.val.Get("recent"))
	}

	p.mu.Lock()
	p.activeDirHandle = dirHandle
	p.hasHandle = true
	p.dirName = dirName
	p.activeID = activeID
	if updatedRecent != nil {
		p.recentDirs = updatedRecent
		p.recentLoaded = true
	}
	p.mu.Unlock()

	onComplete(DirectoryReadResult{
		DirName: dirName,
		Files:   files,
	})
}

func (p *wasmProvider) RefreshDirectory(onComplete func(DirectoryReadResult)) {
	p.mu.Lock()
	has := p.hasHandle
	handle := p.activeDirHandle
	activeID := p.activeID
	p.mu.Unlock()

	if !has {
		go func() {
			onComplete(DirectoryReadResult{Err: errors.New("no directory is currently open; click 'Open Folder' first")})
		}()
		return
	}

	go func() {
		p.activateAndReadHandle(handle, activeID, onComplete)
	}()
}

func (p *wasmProvider) AdoptLoadStageDirectory(loadStackName string, expectedDirName string, onComplete func(DirectoryReadResult)) {
	ensureJsHelpersInstalled()
	helper := js.Global().Get("__gongGitFS")
	if helper.IsUndefined() || helper.IsNull() {
		go func() {
			onComplete(DirectoryReadResult{Err: errors.New("browser filesystem bridge is unavailable")})
		}()
		return
	}

	findPromise := helper.Call("findLoadStageDirHandle", strings.TrimSpace(loadStackName), strings.TrimSpace(expectedDirName))
	go func() {
		out := awaitPromise(findPromise)
		if out.err != nil {
			onComplete(DirectoryReadResult{Err: out.err})
			return
		}
		if out.val.IsUndefined() || out.val.IsNull() {
			label := strings.TrimSpace(expectedDirName)
			if label == "" {
				label = "folder"
			}
			onComplete(DirectoryReadResult{
				Err: fmt.Errorf("browser FileSystemDirectoryHandle is unavailable for '%s/' (open the folder via Chrome or Edge directory picker to enable in-place Git access)", label),
			})
			return
		}
		p.activateAndReadHandle(out.val, "", onComplete)
	}()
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
