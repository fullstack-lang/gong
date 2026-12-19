import { Component, Input, OnInit, OnDestroy, EventEmitter, Output, signal, computed, ChangeDetectorRef } from '@angular/core';
import { Subject } from 'rxjs';
import { takeUntil } from 'rxjs/operators';

import * as load from '../../../../load/src/public-api';
import { MatIconModule } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';
import { NgTemplateOutlet } from '@angular/common';

const DB_NAME = 'gong_fs_store';
const STORE_NAME = 'handles';
const KEY_LAST_SAVE = 'last_save_handle';
const KEY_LAST_DIR = 'last_dir_handle';
const KEY_RECENT = 'recent_entries';
const MAX_RECENT_ENTRIES = 5;

// RecentEntry is a recently accessed file or directory, persisted in IndexedDB
// (FileSystemHandle objects are structured-cloneable)
export interface RecentEntry {
  kind: 'file' | 'directory';
  name: string;
  handle: any;
  accessedAt: number;
}

async function isSameHandle(a: any, b: any): Promise<boolean> {
  if (!a || !b) {
    return false;
  }
  if (typeof a.isSameEntry === 'function') {
    try {
      return await a.isSameEntry(b);
    } catch {
      // fall through to name comparison
    }
  }
  return a.kind === b.kind && a.name === b.name;
}

function getStoredHandle(key: string): Promise<any> {
  return new Promise((resolve) => {
    if (typeof indexedDB === 'undefined') {
      resolve(null);
      return;
    }
    try {
      const request = indexedDB.open(DB_NAME, 1);
      request.onupgradeneeded = () => {
        const db = request.result;
        if (!db.objectStoreNames.contains(STORE_NAME)) {
          db.createObjectStore(STORE_NAME);
        }
      };
      request.onsuccess = () => {
        const db = request.result;
        try {
          const tx = db.transaction(STORE_NAME, 'readonly');
          const store = tx.objectStore(STORE_NAME);
          const getReq = store.get(key);
          getReq.onsuccess = () => resolve(getReq.result || null);
          getReq.onerror = () => resolve(null);
        } catch {
          resolve(null);
        }
      };
      request.onerror = () => resolve(null);
    } catch {
      resolve(null);
    }
  });
}

function storeHandle(key: string, handle: any): Promise<void> {
  return new Promise((resolve) => {
    if (typeof indexedDB === 'undefined') {
      resolve();
      return;
    }
    try {
      const request = indexedDB.open(DB_NAME, 1);
      request.onupgradeneeded = () => {
        const db = request.result;
        if (!db.objectStoreNames.contains(STORE_NAME)) {
          db.createObjectStore(STORE_NAME);
        }
      };
      request.onsuccess = () => {
        const db = request.result;
        try {
          const tx = db.transaction(STORE_NAME, 'readwrite');
          const store = tx.objectStore(STORE_NAME);
          store.put(handle, key);
          tx.oncomplete = () => resolve();
          tx.onerror = () => resolve();
        } catch {
          resolve();
        }
      };
      request.onerror = () => resolve();
    } catch {
      resolve();
    }
  });
}

function deleteStoredHandle(key: string): Promise<void> {
  return new Promise((resolve) => {
    if (typeof indexedDB === 'undefined') {
      resolve();
      return;
    }
    try {
      const request = indexedDB.open(DB_NAME, 1);
      request.onupgradeneeded = () => {
        const db = request.result;
        if (!db.objectStoreNames.contains(STORE_NAME)) {
          db.createObjectStore(STORE_NAME);
        }
      };
      request.onsuccess = () => {
        const db = request.result;
        try {
          const tx = db.transaction(STORE_NAME, 'readwrite');
          const store = tx.objectStore(STORE_NAME);
          store.delete(key);
          tx.oncomplete = () => resolve();
          tx.onerror = () => resolve();
        } catch {
          resolve();
        }
      };
      request.onerror = () => resolve();
    } catch {
      resolve();
    }
  });
}

@Component({
  selector: 'lib-load-specific',
  imports: [MatIconModule, MatMenuModule, NgTemplateOutlet],
  templateUrl: './load-specific.component.html',
  styleUrl: './load-specific.component.css'
})
export class LoadSpecificComponent implements OnInit, OnDestroy {
  @Output() fileDropped = new EventEmitter<File>();
  isDragging = false;

  @Input() Name: string = "";

  public frontRepo?: load.FrontRepo;
  public fileToDownload?: load.FileToDownload;
  public fileToUpload?: load.FileToUpload;
  public directoryToUpload?: load.DirectoryToUpload;
  public directoryToSync?: load.DirectoryToSync;
  public message?: load.Message;

  private readonly destroy$ = new Subject<void>();
  private activeFileHandle: any = null;
  private cachedSaveHandle: any = null;
  private activeDirHandle: any = null;
  public cachedDirHandle: any = null;
  private lastProcessedSyncToken: string = '';
  private lastProcessedFileToken: string = '';

  public connectedDirName = signal<string>('');
  public dirHasWritePerm = signal<boolean>(false);
  public dirSyncPromptReady = signal<boolean>(false);
  public pendingDirSync: load.DirectoryToSync | null = null;

  public fileInPlacePromptReady = signal<boolean>(false);
  public pendingInPlaceBlob: Blob | null = null;
  public pendingInPlaceName: string = '';
  public pendingInPlaceHandle: any = null;

  private getStorageKey(): string {
    return `${KEY_LAST_SAVE}_${this.Name || 'default'}`;
  }

  private getDirStorageKey(): string {
    return `${KEY_LAST_DIR}_${this.Name || 'default'}`;
  }

  private getRecentStorageKey(): string {
    return `${KEY_RECENT}_${this.Name || 'default'}`;
  }

  // recentEntries is the list of the last MAX_RECENT_ENTRIES accessed files / directories (most recent first)
  public recentEntries = signal<RecentEntry[]>([]);
  // filtered according to what the backend accepts (file upload and/or directory upload)
  public visibleRecentEntries = computed(() => {
    this.uploadKindsTick();
    return this.recentEntries().filter((e) =>
      (e.kind === 'file' && this.fileToUpload !== undefined) ||
      (e.kind === 'directory' && this.directoryToUpload !== undefined));
  });
  // bumped when fileToUpload / directoryToUpload availability changes so that the computed is re-evaluated
  private uploadKindsTick = signal(0);

  private async loadRecentEntries(): Promise<RecentEntry[]> {
    const list = await getStoredHandle(this.getRecentStorageKey());
    if (!Array.isArray(list)) {
      return [];
    }
    return list.filter((e: any) => e && e.handle && (e.kind === 'file' || e.kind === 'directory'));
  }

  private async saveRecentEntries(list: RecentEntry[]): Promise<void> {
    this.recentEntries.set(list);
    this.cdr.markForCheck();
    await storeHandle(this.getRecentStorageKey(), list);
  }

  // addRecentEntry pushes the handle at the top of the recent list (deduplicated, capped)
  private async addRecentEntry(kind: 'file' | 'directory', handle: any): Promise<void> {
    if (!handle) {
      return;
    }
    try {
      const current = await this.loadRecentEntries();
      const kept: RecentEntry[] = [];
      for (const entry of current) {
        if (entry.kind === kind && await isSameHandle(entry.handle, handle)) {
          continue;
        }
        kept.push(entry);
      }
      kept.unshift({ kind, name: handle.name || (kind === 'directory' ? 'folder' : 'file'), handle, accessedAt: Date.now() });
      await this.saveRecentEntries(kept.slice(0, MAX_RECENT_ENTRIES));
    } catch (err) {
      console.warn("Cannot record recent entry:", err);
    }
  }

  private async removeRecentEntry(target: RecentEntry): Promise<void> {
    const current = await this.loadRecentEntries();
    const kept: RecentEntry[] = [];
    for (const entry of current) {
      if (entry.kind === target.kind && await isSameHandle(entry.handle, target.handle)) {
        continue;
      }
      kept.push(entry);
    }
    await this.saveRecentEntries(kept);
  }

  async clearRecentEntries(event?: Event): Promise<void> {
    event?.stopPropagation();
    await this.saveRecentEntries([]);
  }

  async forgetRecentEntry(entry: RecentEntry, event: Event): Promise<void> {
    event.preventDefault();
    event.stopPropagation();
    await this.removeRecentEntry(entry);
  }

  recentEntryTooltip(entry: RecentEntry): string {
    const when = new Date(entry.accessedAt).toLocaleString();
    return `${entry.kind === 'directory' ? 'Folder' : 'File'} ${entry.name}${entry.kind === 'directory' ? '/' : ''} — last accessed ${when}`;
  }

  // openRecentEntry re-opens a recently accessed file / directory.
  // It is called from a user click, which is required for requestPermission.
  async openRecentEntry(entry: RecentEntry): Promise<void> {
    const handle = entry.handle;
    try {
      if (typeof handle.requestPermission === 'function') {
        let perm = await handle.requestPermission({ mode: 'readwrite' });
        if (perm !== 'granted' && entry.kind === 'file') {
          perm = await handle.requestPermission({ mode: 'read' });
        }
        if (perm !== 'granted') {
          this.uploadStatus.set(`Access to ${entry.name} was not granted.`);
          this.cdr.markForCheck();
          return;
        }
      }
      if (entry.kind === 'directory') {
        await this.activateAndUploadDirectoryHandle(handle);
      } else {
        await this.openFileHandle(handle);
      }
    } catch (err: any) {
      if (err?.name === 'AbortError') {
        return;
      }
      console.error("Cannot open recent entry:", err);
      if (err?.name === 'NotFoundError') {
        await this.removeRecentEntry(entry);
        this.uploadStatus.set(`${entry.name} no longer exists, removed from recent list.`);
      } else {
        this.uploadStatus.set(`Cannot open ${entry.name}: ${err?.message || 'Unknown error'}`);
      }
      this.cdr.markForCheck();
    }
  }

  // openFileHandle reads a file from a FileSystemFileHandle, uploads it and records it in the recent list
  private async openFileHandle(handle: any): Promise<void> {
    const file: File = await handle.getFile();
    // the opened file becomes the starting point of the next "Save As"
    this.handleFile(file, handle);
    this.addRecentEntry('file', handle);
  }

  constructor(
    private frontRepoService: load.FrontRepoService,
    private fileToUploadService: load.FileToUploadService,
    private directoryToUploadService: load.DirectoryToUploadService,
    private cdr: ChangeDetectorRef,
  ) { }

  ngOnInit(): void {
    this.loadRecentEntries().then(async (list) => {
      if (list.length === 0) {
        // seed the recent list with the last directory, if any (handles stored before the recent list existed)
        const lastDir = await getStoredHandle(this.getDirStorageKey());
        if (lastDir) {
          list = [{ kind: 'directory', name: lastDir.name || 'folder', handle: lastDir, accessedAt: Date.now() }];
          storeHandle(this.getRecentStorageKey(), list).catch(() => {});
        }
      }
      this.recentEntries.set(list);
      this.cdr.markForCheck();
    });

    if (!this.cachedSaveHandle) {
      getStoredHandle(this.getStorageKey()).then((h) => {
        if (h && !this.cachedSaveHandle) {
          this.cachedSaveHandle = h;
        }
      });
    }

    if (!this.cachedDirHandle) {
      getStoredHandle(this.getDirStorageKey()).then(async (h) => {
        if (h && !this.cachedDirHandle) {
          this.cachedDirHandle = h;
          this.connectedDirName.set(h.name || '');
          if (typeof h.queryPermission === 'function') {
            try {
              const perm = await h.queryPermission({ mode: 'readwrite' });
              if (perm === 'granted') {
                this.activeDirHandle = h;
                this.dirHasWritePerm.set(true);
              }
            } catch {
              // Ignore permission query failure
            }
          }
          this.cdr.markForCheck();
        }
      });
    }

    this.frontRepoService.connectToWebSocket(this.Name)
      .pipe(takeUntil(this.destroy$))
      .subscribe({
        next: (frontRepo) => {
          this.frontRepo = frontRepo;
          this.fileToDownload = undefined;
          this.fileToUpload = undefined;
          this.directoryToUpload = undefined;
          this.directoryToSync = undefined;
          this.message = undefined;

          for (let message_ of this.frontRepo.getFrontArray<load.Message>(load.Message.GONGSTRUCT_NAME)) {
            this.message = message_;
          }

          for (let file_ of this.frontRepo.getFrontArray<load.FileToDownload>(load.FileToDownload.GONGSTRUCT_NAME)) {
            this.fileToDownload = file_;
          }

          for (let file_ of this.frontRepo.getFrontArray<load.FileToUpload>(load.FileToUpload.GONGSTRUCT_NAME)) {
            this.fileToUpload = file_;
          }

          for (let dir_ of this.frontRepo.getFrontArray<load.DirectoryToUpload>(load.DirectoryToUpload.GONGSTRUCT_NAME)) {
            this.directoryToUpload = dir_;
          }

          for (let sync_ of this.frontRepo.getFrontArray<load.DirectoryToSync>(load.DirectoryToSync.GONGSTRUCT_NAME)) {
            this.directoryToSync = sync_;
          }

          this.uploadKindsTick.update((n) => n + 1);

          if (this.directoryToSync && this.directoryToSync.SyncToken && this.directoryToSync.SyncToken !== this.lastProcessedSyncToken) {
            this.lastProcessedSyncToken = this.directoryToSync.SyncToken;
            this.saveAsReady.set(false);
            this.fileInPlacePromptReady.set(false);
            this.handleIncomingDirectorySync(this.directoryToSync);
            this.cdr.markForCheck();
            return;
          }

          if (this.dirSyncPromptReady() && this.directoryToSync === undefined && !this.fileToDownload) {
            this.cdr.markForCheck();
            return;
          }

          if (this.fileInPlacePromptReady() && this.fileToDownload === undefined) {
            this.cdr.markForCheck();
            return;
          }

          if (this.fileToDownload == undefined && this.fileToUpload == undefined && this.directoryToUpload == undefined) {
            this.cdr.markForCheck();
            return;
          }

          if (this.frontRepo.getFrontArray<load.FileToDownload>(load.FileToDownload.GONGSTRUCT_NAME).length > 1) {
            this.cdr.markForCheck();
            return;
          }

          if (this.frontRepo.getFrontArray<load.FileToUpload>(load.FileToUpload.GONGSTRUCT_NAME).length > 1) {
            this.cdr.markForCheck();
            return;
          }

          // Preserve pending Save As prompt across backend loadStage resets
          if (this.saveAsReady() && this.fileToDownload === undefined) {
            this.cdr.markForCheck();
            return;
          }

          if (this.fileToDownload) {
            this.dirSyncPromptReady.set(false);
            const bytes = this.base64ToBytes(this.fileToDownload.Base64EncodedContent);
            const blob = new Blob([bytes.buffer as ArrayBuffer], { type: 'application/octet-stream' });
            let filename = this.fileToDownload.Name;

            const inPlaceDirective = this.parseTokenizedFileDirective(filename, "SAVE_FILE_IN_PLACE_");
            const saveAsDirective = this.parseTokenizedFileDirective(filename, "PROMPT_SAVE_AS_FILE_");

            if (inPlaceDirective) {
              if (inPlaceDirective.token !== this.lastProcessedFileToken) {
                this.lastProcessedFileToken = inPlaceDirective.token;
                this.handleIncomingFileInPlaceSave(blob, inPlaceDirective.filename);
              }
            } else if (saveAsDirective) {
              if (saveAsDirective.token !== this.lastProcessedFileToken) {
                this.lastProcessedFileToken = saveAsDirective.token;
                this.fileInPlacePromptReady.set(false);
                this.saveAsBlob = blob;
                this.saveAsName = saveAsDirective.filename;
                this.saveAsBindsActiveHandle = true;
                this.saveAsReady.set(true);
              }
            } else if (filename.startsWith("PROMPT_SAVE_FILE_DIALOG_")) {
              filename = filename.substring("PROMPT_SAVE_FILE_DIALOG_".length);
              this.fileInPlacePromptReady.set(false);
              this.saveAsBlob = blob;
              this.saveAsName = filename;
              this.saveAsBindsActiveHandle = false;
              this.saveAsReady.set(true);
            } else {
              this.fileInPlacePromptReady.set(false);
              this.saveAsReady.set(false);
              const url = URL.createObjectURL(blob);
              const link = document.createElement('a');
              link.href = url;
              link.download = filename;
              link.click();
              URL.revokeObjectURL(url);
            }
          } else {
            this.saveAsReady.set(false);
          }
          this.cdr.markForCheck();
        }
      });
  }

  public saveAsReady = signal(false);
  public saveAsBlob: Blob | null = null;
  public saveAsName: string = '';
  public saveAsBindsActiveHandle: boolean = false;

  private parseTokenizedFileDirective(raw: string, prefix: string): { token: string; filename: string } | null {
    if (!raw.startsWith(prefix)) {
      return null;
    }
    const rest = raw.substring(prefix.length);
    const sepIdx = rest.indexOf('_');
    if (sepIdx <= 0) {
      return null;
    }
    return {
      token: rest.substring(0, sepIdx),
      filename: rest.substring(sepIdx + 1),
    };
  }

  private bytesToBase64(bytes: Uint8Array): string {
    let binary = '';
    const chunkSize = 0x8000;
    for (let i = 0; i < bytes.length; i += chunkSize) {
      const sub = bytes.subarray(i, Math.min(i + chunkSize, bytes.length));
      for (let j = 0; j < sub.length; j++) {
        binary += String.fromCharCode(sub[j]);
      }
    }
    return window.btoa(binary);
  }

  private base64ToBytes(b64: string): Uint8Array {
    if (!b64) {
      return new Uint8Array(0);
    }
    const binaryString = window.atob(b64);
    const len = binaryString.length;
    const bytes = new Uint8Array(len);
    for (let i = 0; i < len; i++) {
      bytes[i] = binaryString.charCodeAt(i);
    }
    return bytes;
  }

  private shouldReadDirectoryEntry(name: string): boolean {
    return name === 'go.mod' || name === 'go.sum' || name.endsWith('.go');
  }

  private async pickDirectoryWithRetry(): Promise<any> {
    const pickerOptions: any = {
      id: 'gong-dir-picker',
      mode: 'readwrite',
    };
    if (this.cachedDirHandle) {
      pickerOptions.startIn = this.cachedDirHandle;
    }
    try {
      return await (window as any).showDirectoryPicker(pickerOptions);
    } catch (pickerErr: any) {
      if (pickerErr.name === 'AbortError') {
        throw pickerErr;
      }
      if (pickerOptions.startIn) {
        delete pickerOptions.startIn;
        return await (window as any).showDirectoryPicker(pickerOptions);
      }
      throw pickerErr;
    }
  }

  async browseFile(event: Event, fileInput: HTMLInputElement): Promise<void> {
    event.preventDefault();
    event.stopPropagation();

    // without the File System Access API, the file cannot be remembered: use the plain input
    if (!(window as any).showOpenFilePicker) {
      fileInput.click();
      return;
    }

    const pickerOptions: any = { id: 'gong-open-file-picker' };
    const lastFile = this.recentEntries().find((e) => e.kind === 'file');
    if (lastFile) {
      pickerOptions.startIn = lastFile.handle;
    }
    try {
      let handles: any[];
      try {
        handles = await (window as any).showOpenFilePicker(pickerOptions);
      } catch (pickerErr: any) {
        if (pickerErr?.name === 'AbortError' || !pickerOptions.startIn) {
          throw pickerErr;
        }
        delete pickerOptions.startIn;
        handles = await (window as any).showOpenFilePicker(pickerOptions);
      }
      if (handles && handles.length > 0) {
        await this.openFileHandle(handles[0]);
      }
    } catch (err: any) {
      if (err?.name !== 'AbortError') {
        console.error("File picker error:", err);
        this.uploadStatus.set(`File open failed: ${err?.message || 'Unknown error'}`);
      }
    }
  }

  async browseDirectory(event: Event, dirInput: HTMLInputElement): Promise<void> {
    event.preventDefault();
    event.stopPropagation();

    if (!(window as any).showDirectoryPicker) {
      dirInput.click();
      return;
    }

    try {
      if (!this.cachedDirHandle) {
        this.cachedDirHandle = await getStoredHandle(this.getDirStorageKey());
      }
      const dirHandle = await this.pickDirectoryWithRetry();
      await this.activateAndUploadDirectoryHandle(dirHandle);
    } catch (err: any) {
      if (err?.name !== 'AbortError') {
        console.error("Directory picker error:", err);
        this.uploadStatus.set(`Folder open failed: ${err?.message || 'Unknown error'}`);
      }
    }
  }

  async reconnectCachedDirectory(event: Event): Promise<void> {
    event.preventDefault();
    event.stopPropagation();
    if (!this.cachedDirHandle) {
      return;
    }
    try {
      if (typeof this.cachedDirHandle.requestPermission === 'function') {
        const perm = await this.cachedDirHandle.requestPermission({ mode: 'readwrite' });
        if (perm !== 'granted') {
          return;
        }
      }
      await this.activateAndUploadDirectoryHandle(this.cachedDirHandle);
    } catch (err: any) {
      if (err?.name !== 'AbortError') {
        console.error("Reconnect directory error:", err);
        this.uploadStatus.set(`Cannot access folder: ${err?.message || 'Permission denied'}`);
      }
    }
  }

  private async activateAndUploadDirectoryHandle(dirHandle: any): Promise<void> {
    if (!this.directoryToUpload) {
      this.uploadStatus.set("Directory upload not ready.");
      return;
    }

    this.activeFileHandle = null;
    this.activeDirHandle = dirHandle;
    this.cachedDirHandle = dirHandle;
    storeHandle(this.getDirStorageKey(), dirHandle).catch(() => {});
    this.addRecentEntry('directory', dirHandle);

    let perm = 'prompt';
    if (typeof dirHandle.queryPermission === 'function') {
      try {
        perm = await dirHandle.queryPermission({ mode: 'readwrite' });
      } catch {
        perm = 'prompt';
      }
    }
    this.dirHasWritePerm.set(perm === 'granted');
    this.connectedDirName.set(dirHandle.name || 'folder');

    this.isUploading.set(true);
    this.uploadStatus.set(`Reading folder ${dirHandle.name}/...`);
    this.cdr.markForCheck();

    try {
      let encodedLines = '';
      let count = 0;
      for await (const [name, entry] of dirHandle.entries()) {
        if (!name || name.startsWith('.') || name === 'node_modules') {
          continue;
        }
        if (entry.kind === 'file' && this.shouldReadDirectoryEntry(name)) {
          const file: File = await entry.getFile();
          const buf = await file.arrayBuffer();
          const b64 = this.bytesToBase64(new Uint8Array(buf));
          encodedLines += `${name}\t${b64}\n`;
          count++;
        }
      }

      this.uploadDirectoryPayload(dirHandle.name || 'gong_data', encodedLines, count);
    } catch (err: any) {
      this.isUploading.set(false);
      this.uploadStatus.set(`Error reading ${dirHandle.name}/: ${err?.message || 'Failed'}`);
      console.error("Error reading directory entries:", err);
      this.cdr.markForCheck();
    }
  }

  async onDirectoryInputSelected(event: Event): Promise<void> {
    const element = event.currentTarget as HTMLInputElement;
    const fileList = element.files;
    if (!fileList || fileList.length === 0 || !this.directoryToUpload) {
      element.value = '';
      return;
    }

    this.isUploading.set(true);
    try {
      let folderName = 'gong_data';
      let encodedLines = '';
      let count = 0;

      for (let i = 0; i < fileList.length; i++) {
        const f = fileList[i];
        const rel = ((f as any).webkitRelativePath || f.name).replace(/\\/g, '/');
        const parts = rel.split('/').filter(Boolean);
        if (parts.length >= 2) {
          folderName = parts[0];
          // Only read root-level Go module/stage files, skipping .git and subdirectories
          if (parts.length === 2 && !parts[1].startsWith('.') && this.shouldReadDirectoryEntry(parts[1])) {
            const buf = await f.arrayBuffer();
            encodedLines += `${parts[1]}\t${this.bytesToBase64(new Uint8Array(buf))}\n`;
            count++;
          }
        }
      }

      this.activeFileHandle = null;
      this.connectedDirName.set(folderName);
      this.dirHasWritePerm.set(false);
      this.uploadDirectoryPayload(folderName, encodedLines, count);
    } catch (err: any) {
      this.isUploading.set(false);
      this.uploadStatus.set(`Error reading folder: ${err?.message || 'Failed'}`);
    } finally {
      element.value = '';
    }
  }

  private uploadDirectoryPayload(dirName: string, encodedFiles: string, fileCount: number): void {
    if (!this.directoryToUpload) {
      this.isUploading.set(false);
      return;
    }

    this.directoryToUpload.Name = dirName;
    this.directoryToUpload.EncodedFiles = encodedFiles;

    this.uploadStatus.set(`Loading ${dirName}/ (${fileCount} file${fileCount === 1 ? '' : 's'})...`);
    this.directoryToUploadService.updateFront(this.directoryToUpload, this.Name).subscribe({
      next: () => {
        this.isUploading.set(false);
        this.uploadStatus.set(`Folder "${dirName}/" loaded.`);
        this.cdr.markForCheck();
      },
      error: (serviceError: any) => {
        this.isUploading.set(false);
        this.uploadStatus.set(`Folder load failed: ${serviceError?.message || 'Server error'}`);
        this.cdr.markForCheck();
      }
    });
  }

  private async handleIncomingDirectorySync(syncPayload: load.DirectoryToSync): Promise<void> {
    if (!this.cachedDirHandle) {
      this.cachedDirHandle = await getStoredHandle(this.getDirStorageKey());
    }
    const handle = this.activeDirHandle || this.cachedDirHandle;
    if (handle && typeof handle.queryPermission === 'function') {
      try {
        const perm = await handle.queryPermission({ mode: 'readwrite' });
        if (perm === 'granted') {
          this.activeDirHandle = handle;
          this.dirHasWritePerm.set(true);
          this.connectedDirName.set(handle.name || syncPayload.Name || 'folder');
          await this.writeSyncPayloadToHandle(handle, syncPayload);
          this.cdr.markForCheck();
          return;
        }
      } catch {
        // Fall through to user-gesture prompt
      }
    }

    this.pendingDirSync = syncPayload;
    this.dirSyncPromptReady.set(true);
    this.cdr.markForCheck();
  }

  async confirmDirectorySync(pickNewFolder: boolean, event?: Event): Promise<void> {
    if (event) {
      event.preventDefault();
      event.stopPropagation();
    }
    if (!this.pendingDirSync) {
      this.dirSyncPromptReady.set(false);
      return;
    }

    const syncPayload = this.pendingDirSync;

    try {
      if (!(window as any).showDirectoryPicker && (pickNewFolder || !this.cachedDirHandle)) {
        // Fallback for browsers without File System Access API: download stage_*.go file(s)
        this.downloadDirectoryFilesFallback(syncPayload);
        this.pendingDirSync = null;
        this.dirSyncPromptReady.set(false);
        return;
      }

      let targetHandle: any = null;
      if (!pickNewFolder && this.cachedDirHandle) {
        if (typeof this.cachedDirHandle.requestPermission === 'function') {
          const perm = await this.cachedDirHandle.requestPermission({ mode: 'readwrite' });
          if (perm === 'granted') {
            targetHandle = this.cachedDirHandle;
          } else {
            return;
          }
        }
      } else {
        targetHandle = await this.pickDirectoryWithRetry();
      }

      if (!targetHandle) {
        return;
      }

      this.activeFileHandle = null;
      this.activeDirHandle = targetHandle;
      this.cachedDirHandle = targetHandle;
      this.dirHasWritePerm.set(true);
      this.connectedDirName.set(targetHandle.name || syncPayload.Name || 'folder');
      storeHandle(this.getDirStorageKey(), targetHandle).catch(() => {});
      this.addRecentEntry('directory', targetHandle);

      await this.writeSyncPayloadToHandle(targetHandle, syncPayload);
      this.pendingDirSync = null;
      this.dirSyncPromptReady.set(false);
      this.cdr.markForCheck();
    } catch (err: any) {
      if (err?.name !== 'AbortError') {
        console.error("Directory sync failed:", err);
        this.uploadStatus.set(`Sync failed: ${err?.message || 'Write error'}`);
        this.cdr.markForCheck();
      }
    }
  }

  cancelDirectorySync(event: Event): void {
    event.preventDefault();
    event.stopPropagation();
    this.pendingDirSync = null;
    this.dirSyncPromptReady.set(false);
  }

  private async writeSyncPayloadToHandle(dirHandle: any, syncPayload: load.DirectoryToSync): Promise<void> {
    let writtenCount = 0;
    const encoded = syncPayload.EncodedFiles || '';
    for (const rawLine of encoded.split('\n')) {
      const line = rawLine.replace(/\r$/, '');
      if (!line) {
        continue;
      }
      const tabIdx = line.indexOf('\t');
      if (tabIdx <= 0) {
        continue;
      }
      const relPath = line.substring(0, tabIdx).replace(/\\/g, '/');
      const b64 = line.substring(tabIdx + 1).trim();
      const parts = relPath.split('/').filter(Boolean);
      if (parts.length === 0) {
        continue;
      }

      let currDir = dirHandle;
      for (let i = 0; i < parts.length - 1; i++) {
        currDir = await currDir.getDirectoryHandle(parts[i], { create: true });
      }
      const fileHandle = await currDir.getFileHandle(parts[parts.length - 1], { create: true });
      const writable = await fileHandle.createWritable();
      const bytes = this.base64ToBytes(b64);
      await writable.write(bytes);
      await writable.close();
      writtenCount++;
    }

    const deleted = syncPayload.DeletedFiles || '';
    for (const rawDel of deleted.split('\n')) {
      const delPath = rawDel.trim().replace(/\\/g, '/');
      if (!delPath) {
        continue;
      }
      const parts = delPath.split('/').filter(Boolean);
      if (parts.length === 0) {
        continue;
      }
      try {
        let currDir = dirHandle;
        for (let i = 0; i < parts.length - 1; i++) {
          currDir = await currDir.getDirectoryHandle(parts[i], { create: false });
        }
        await currDir.removeEntry(parts[parts.length - 1]);
      } catch {
        // Ignore missing entry
      }
    }

    this.uploadStatus.set(`Synced ${writtenCount} file(s) in-place to ${dirHandle.name}/`);
  }

  private downloadDirectoryFilesFallback(syncPayload: load.DirectoryToSync): void {
    const encoded = syncPayload.EncodedFiles || '';
    for (const rawLine of encoded.split('\n')) {
      const line = rawLine.replace(/\r$/, '');
      const tabIdx = line.indexOf('\t');
      if (tabIdx <= 0) {
        continue;
      }
      const relPath = line.substring(0, tabIdx);
      const bytes = this.base64ToBytes(line.substring(tabIdx + 1).trim());
      const blob = new Blob([bytes.buffer as ArrayBuffer], { type: 'text/plain' });
      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = relPath.split('/').pop() || 'stage.go';
      link.click();
      URL.revokeObjectURL(url);
    }
    this.uploadStatus.set("Downloaded directory files.");
  }

  private async writeBlobToFileHandle(handle: any, blob: Blob): Promise<void> {
    const writable = await handle.createWritable();
    await writable.write(blob);
    await writable.close();
    this.uploadStatus.set(`Saved "${handle.name || 'file'}".`);
  }

  private notifySavedFileName(savedName: string): void {
    if (!savedName || !this.fileToUpload) {
      return;
    }
    this.fileToUpload.Name = `__GONG_SAVED_FILE_NAME__:${savedName}`;
    this.fileToUpload.Base64EncodedContent = '';
    this.fileToUploadService.updateFront(this.fileToUpload, this.Name).subscribe({
      error: (err: any) => {
        console.warn("Could not notify backend of saved filename:", err);
      }
    });
  }

  private async handleIncomingFileInPlaceSave(blob: Blob, targetFilename: string): Promise<void> {
    if (!this.cachedSaveHandle) {
      this.cachedSaveHandle = await getStoredHandle(this.getStorageKey());
    }

    let handle = this.activeFileHandle;
    if (!handle && this.cachedSaveHandle && this.cachedSaveHandle.name === targetFilename) {
      handle = this.cachedSaveHandle;
    }

    if (!handle) {
      // No active/matching FileSystemFileHandle -> fall back to Save As prompt
      this.fileInPlacePromptReady.set(false);
      this.saveAsBlob = blob;
      this.saveAsName = targetFilename;
      this.saveAsBindsActiveHandle = true;
      this.saveAsReady.set(true);
      this.cdr.markForCheck();
      return;
    }

    let perm = 'granted';
    if (typeof handle.queryPermission === 'function') {
      try {
        perm = await handle.queryPermission({ mode: 'readwrite' });
      } catch {
        perm = 'prompt';
      }
    }

    if (perm === 'granted') {
      try {
        await this.writeBlobToFileHandle(handle, blob);
        this.activeFileHandle = handle;
        this.cachedSaveHandle = handle;
        storeHandle(this.getStorageKey(), handle).catch(() => {});
        this.addRecentEntry('file', handle);
        this.saveAsReady.set(false);
        this.fileInPlacePromptReady.set(false);
        if (handle.name && handle.name !== targetFilename) {
          this.notifySavedFileName(handle.name);
        }
        this.cdr.markForCheck();
        return;
      } catch (err: any) {
        console.warn("Direct file write failed, falling back to prompt:", err);
      }
    }

    this.saveAsReady.set(false);
    this.pendingInPlaceBlob = blob;
    this.pendingInPlaceName = handle.name || targetFilename;
    this.pendingInPlaceHandle = handle;
    this.fileInPlacePromptReady.set(true);
    this.cdr.markForCheck();
  }

  async confirmInPlaceFileSave(pickNewFile: boolean, event?: Event): Promise<void> {
    if (event) {
      event.preventDefault();
      event.stopPropagation();
    }
    const blob = this.pendingInPlaceBlob;
    const filename = this.pendingInPlaceName;
    const handle = this.pendingInPlaceHandle;

    if (!blob || !filename) {
      this.fileInPlacePromptReady.set(false);
      return;
    }

    if (pickNewFile || !handle) {
      this.pendingInPlaceBlob = null;
      this.pendingInPlaceHandle = null;
      this.fileInPlacePromptReady.set(false);
      this.saveAsBlob = blob;
      this.saveAsName = filename;
      this.saveAsBindsActiveHandle = true;
      this.saveAsReady.set(true);
      await this.saveAs();
      return;
    }

    try {
      if (typeof handle.requestPermission === 'function') {
        const perm = await handle.requestPermission({ mode: 'readwrite' });
        if (perm !== 'granted') {
          return;
        }
      }
      await this.writeBlobToFileHandle(handle, blob);
      this.activeFileHandle = handle;
      this.cachedSaveHandle = handle;
      storeHandle(this.getStorageKey(), handle).catch(() => {});
      this.addRecentEntry('file', handle);
      this.pendingInPlaceBlob = null;
      this.pendingInPlaceHandle = null;
      this.fileInPlacePromptReady.set(false);
      this.cdr.markForCheck();
    } catch (err: any) {
      if (err?.name !== 'AbortError') {
        console.error("In-place file save failed:", err);
        this.uploadStatus.set(`Save failed: ${err?.message || 'Write error'}`);
        this.cdr.markForCheck();
      }
    }
  }

  cancelInPlaceFileSave(event: Event): void {
    event.preventDefault();
    event.stopPropagation();
    this.pendingInPlaceBlob = null;
    this.pendingInPlaceHandle = null;
    this.fileInPlacePromptReady.set(false);
  }

  cancelSaveAs(event: Event): void {
    event.preventDefault();
    event.stopPropagation();
    this.saveAsBlob = null;
    this.saveAsReady.set(false);
    this.saveAsBindsActiveHandle = false;
  }

  async saveAs() {
    if (!this.saveAsBlob || !this.saveAsName) {
      return;
    }
    try {
      if (!(window as any).showSaveFilePicker) {
        throw new Error("Your browser does not support the File System Access API. Downloading file directly instead.");
      }

      if (!this.cachedSaveHandle) {
        this.cachedSaveHandle = await getStoredHandle(this.getStorageKey());
      }

      const pickerOptions: any = {
        suggestedName: this.saveAsName,
        id: 'gong-save-file-picker',
      };

      const startHandle = this.activeFileHandle || this.cachedSaveHandle;
      if (startHandle) {
        pickerOptions.startIn = startHandle;
      }

      if (this.saveAsName.endsWith('.go')) {
        pickerOptions.types = [
          {
            description: 'Go Source File (*.go)',
            accept: { 'text/plain': ['.go'] },
          },
        ];
      } else if (this.saveAsName.endsWith('.html')) {
        pickerOptions.types = [
          {
            description: 'HTML Document (*.html)',
            accept: { 'text/html': ['.html'] },
          },
        ];
      }

      let handle: any;
      try {
        handle = await (window as any).showSaveFilePicker(pickerOptions);
      } catch (pickerErr: any) {
        if (pickerErr.name === 'AbortError') {
          return;
        }
        if (pickerOptions.startIn) {
          delete pickerOptions.startIn;
          try {
            handle = await (window as any).showSaveFilePicker(pickerOptions);
          } catch (retryErr: any) {
            if (retryErr.name === 'AbortError') {
              return;
            }
            throw retryErr;
          }
        } else {
          throw pickerErr;
        }
      }

      this.cachedSaveHandle = handle;
      if (this.saveAsBindsActiveHandle) {
        this.activeFileHandle = handle;
        this.activeDirHandle = null;
        this.dirHasWritePerm.set(false);
        this.connectedDirName.set('');
      }
      storeHandle(this.getStorageKey(), handle).catch(() => {});
      this.addRecentEntry('file', handle);

      await this.writeBlobToFileHandle(handle, this.saveAsBlob);
      if (this.saveAsBindsActiveHandle) {
        this.notifySavedFileName(handle.name || this.saveAsName);
      }
      this.saveAsReady.set(false);
      this.saveAsBindsActiveHandle = false;
      this.cdr.markForCheck();
    } catch (err: any) {
      if (err.name !== 'AbortError') {
        console.error(err);
        const url = URL.createObjectURL(this.saveAsBlob);
        const link = document.createElement('a');
        link.href = url;
        link.download = this.saveAsName;
        link.click();
        URL.revokeObjectURL(url);
        if (this.saveAsBindsActiveHandle) {
          this.notifySavedFileName(this.saveAsName);
        }
        this.saveAsReady.set(false);
        this.saveAsBindsActiveHandle = false;
        this.uploadStatus.set("File downloaded.");
        this.cdr.markForCheck();
      }
    }
  }

  ngOnDestroy(): void {
    this.destroy$.next();
    this.destroy$.complete();
  }

  isDragOver = signal(false);
  isUploading = signal(false);
  uploadStatus = signal<string>('');

  onDragOver(event: DragEvent): void {
    event.preventDefault();
    event.stopPropagation();
    this.isDragOver.set(true);
  }

  onDragLeave(event: DragEvent): void {
    event.preventDefault();
    event.stopPropagation();
    this.isDragOver.set(false);
  }

  async onDrop(event: DragEvent): Promise<void> {
    event.preventDefault();
    event.stopPropagation();
    this.isDragOver.set(false);

    // Capture fallback File synchronously before any await clears DataTransfer
    const fallbackFile = event.dataTransfer?.files?.[0] || null;
    const firstItem = event.dataTransfer?.items?.[0];

    if ((this.directoryToUpload !== undefined || this.fileToUpload !== undefined) && firstItem && typeof (firstItem as any).getAsFileSystemHandle === 'function') {
      try {
        const handle = await (firstItem as any).getAsFileSystemHandle();
        if (handle && handle.kind === 'directory' && this.directoryToUpload !== undefined) {
          if (typeof handle.requestPermission === 'function') {
            try {
              await handle.requestPermission({ mode: 'readwrite' });
            } catch {
              // Browser may defer write permission prompt until explicit click
            }
          }
          await this.activateAndUploadDirectoryHandle(handle);
          return;
        } else if (handle && handle.kind === 'file' && this.fileToUpload !== undefined) {
          if (typeof handle.requestPermission === 'function') {
            try {
              await handle.requestPermission({ mode: 'readwrite' });
            } catch {
              // Browser may defer write permission prompt until explicit click
            }
          }
          await this.openFileHandle(handle);
          return;
        }
      } catch (err) {
        console.warn("getAsFileSystemHandle fallback to FileList:", err);
      }
    }

    if (fallbackFile) {
      this.handleFile(fallbackFile);
    }
  }

  onFileSelected(event: Event): void {
    const element = event.currentTarget as HTMLInputElement;
    const fileList: FileList | null = element.files;
    if (fileList && fileList.length > 0) {
      this.handleFile(fileList[0]);
    }
    element.value = '';
  }

  // handleFile uploads the file. fileHandle, if known (File System Access API), becomes the
  // starting point of the next "Save As", otherwise the previous save handle is forgotten
  private handleFile(file: File, fileHandle: any = null): void {
    if (!file) {
      this.uploadStatus.set("No file selected.");
      return;
    }

    // Clear active directory binding and previous file save handle when a new standalone file is loaded
    this.activeDirHandle = null;
    this.dirHasWritePerm.set(false);
    this.connectedDirName.set('');
    this.activeFileHandle = fileHandle;
    this.cachedSaveHandle = fileHandle;
    if (fileHandle) {
      storeHandle(this.getStorageKey(), fileHandle).catch(() => {});
    } else {
      deleteStoredHandle(this.getStorageKey()).catch(() => {});
    }
    deleteStoredHandle(KEY_LAST_SAVE).catch(() => {});

    this.isUploading.set(true);
    this.uploadStatus.set(`Preparing to upload ${file.name}...`);

    const reader = new FileReader();
    reader.readAsArrayBuffer(file);

    reader.onload = (e: ProgressEvent<FileReader>) => {
      if (e.target?.result) {
        const fileContent = e.target.result as ArrayBuffer;
        this.uploadFileInternal(file.name, fileContent);
      } else {
        this.isUploading.set(false);
        this.uploadStatus.set(`Error reading file ${file.name}.`);
      }
    };

    reader.onerror = () => {
      this.isUploading.set(false);
      this.uploadStatus.set(`Error reading file ${file.name}: ${reader.error?.message}`);
    };
  }

  private uploadFileInternal(fileName: string, fileContent: string | ArrayBuffer): void {
    if (this.fileToUpload == undefined) {
      this.isUploading.set(false);
      this.uploadStatus.set("Upload cancelled: component not ready.");
      return;
    }

    this.uploadStatus.set(`Encoding ${fileName}...`);

    try {
      let bytes: Uint8Array;
      if (typeof fileContent === 'string') {
        bytes = new TextEncoder().encode(fileContent);
      } else {
        bytes = new Uint8Array(fileContent);
      }
      const base64EncodedContent = this.bytesToBase64(bytes);

      this.fileToUpload.Name = fileName;
      this.fileToUpload.Base64EncodedContent = base64EncodedContent;

      this.uploadStatus.set(`Uploading ${fileName}...`);
      this.fileToUploadService.updateFront(this.fileToUpload, this.Name).subscribe({
        next: () => {
          this.isUploading.set(false);
          this.uploadStatus.set(`File "${fileName}" has been successfully uploaded.`);
          this.cdr.markForCheck();
        },
        error: (serviceError: any) => {
          this.isUploading.set(false);
          this.uploadStatus.set(`Upload failed for "${fileName}": ${serviceError?.message || 'Server error'}`);
          this.cdr.markForCheck();
        }
      });
    } catch (error: any) {
      this.isUploading.set(false);
      this.uploadStatus.set(`Error processing file "${fileName}": ${error?.message || 'Encoding failed'}`);
    }
  }
}
