import { Component, Input, OnInit, OnDestroy, EventEmitter, Output, signal, ChangeDetectorRef } from '@angular/core';
import { Subject } from 'rxjs';
import { takeUntil } from 'rxjs/operators';

import * as load from '../../../../load/src/public-api';
import { MatIconModule } from '@angular/material/icon';

const DB_NAME = 'gong_fs_store';
const STORE_NAME = 'handles';
const KEY_LAST_SAVE = 'last_save_handle';
const KEY_LAST_DIR = 'last_dir_handle';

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
  imports: [MatIconModule],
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
  private cachedSaveHandle: any = null;
  private activeDirHandle: any = null;
  public cachedDirHandle: any = null;
  private lastProcessedSyncToken: string = '';

  public connectedDirName = signal<string>('');
  public dirHasWritePerm = signal<boolean>(false);
  public dirSyncPromptReady = signal<boolean>(false);
  public pendingDirSync: load.DirectoryToSync | null = null;

  private getStorageKey(): string {
    return `${KEY_LAST_SAVE}_${this.Name || 'default'}`;
  }

  private getDirStorageKey(): string {
    return `${KEY_LAST_DIR}_${this.Name || 'default'}`;
  }

  constructor(
    private frontRepoService: load.FrontRepoService,
    private fileToUploadService: load.FileToUploadService,
    private directoryToUploadService: load.DirectoryToUploadService,
    private cdr: ChangeDetectorRef,
  ) { }

  ngOnInit(): void {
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

          if (this.directoryToSync && this.directoryToSync.SyncToken && this.directoryToSync.SyncToken !== this.lastProcessedSyncToken) {
            this.lastProcessedSyncToken = this.directoryToSync.SyncToken;
            this.saveAsReady.set(false);
            this.handleIncomingDirectorySync(this.directoryToSync);
            this.cdr.markForCheck();
            return;
          }

          if (this.dirSyncPromptReady() && this.directoryToSync === undefined && !this.fileToDownload) {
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

            if (filename.startsWith("PROMPT_SAVE_FILE_DIALOG_")) {
              filename = filename.substring("PROMPT_SAVE_FILE_DIALOG_".length);
              this.saveAsBlob = blob;
              this.saveAsName = filename;
              this.saveAsReady.set(true);
            } else {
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
    fileInput.click();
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

    this.activeDirHandle = dirHandle;
    this.cachedDirHandle = dirHandle;
    storeHandle(this.getDirStorageKey(), dirHandle).catch(() => {});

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

      this.activeDirHandle = targetHandle;
      this.cachedDirHandle = targetHandle;
      this.dirHasWritePerm.set(true);
      this.connectedDirName.set(targetHandle.name || syncPayload.Name || 'folder');
      storeHandle(this.getDirStorageKey(), targetHandle).catch(() => {});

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

      if (this.cachedSaveHandle) {
        pickerOptions.startIn = this.cachedSaveHandle;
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
      storeHandle(this.getStorageKey(), handle).catch(() => {});

      const writable = await handle.createWritable();
      await writable.write(this.saveAsBlob);
      await writable.close();
      this.uploadStatus.set("File saved successfully.");
      this.saveAsReady.set(false);
    } catch (err: any) {
      if (err.name !== 'AbortError') {
        console.error(err);
        const url = URL.createObjectURL(this.saveAsBlob);
        const link = document.createElement('a');
        link.href = url;
        link.download = this.saveAsName;
        link.click();
        URL.revokeObjectURL(url);
        this.saveAsReady.set(false);
        this.uploadStatus.set("File downloaded.");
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

    if (this.directoryToUpload !== undefined && firstItem && typeof (firstItem as any).getAsFileSystemHandle === 'function') {
      try {
        const handle = await (firstItem as any).getAsFileSystemHandle();
        if (handle && handle.kind === 'directory') {
          if (typeof handle.requestPermission === 'function') {
            try {
              await handle.requestPermission({ mode: 'readwrite' });
            } catch {
              // Browser may defer write permission prompt until explicit click
            }
          }
          await this.activateAndUploadDirectoryHandle(handle);
          return;
        } else if (handle && handle.kind === 'file') {
          const file = await handle.getFile();
          this.handleFile(file);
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

  private handleFile(file: File): void {
    if (!file) {
      this.uploadStatus.set("No file selected.");
      return;
    }

    // Clear active directory binding and previous file save handle when a new standalone file is loaded
    this.activeDirHandle = null;
    this.dirHasWritePerm.set(false);
    this.connectedDirName.set('');
    this.cachedSaveHandle = null;
    deleteStoredHandle(this.getStorageKey()).catch(() => {});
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
