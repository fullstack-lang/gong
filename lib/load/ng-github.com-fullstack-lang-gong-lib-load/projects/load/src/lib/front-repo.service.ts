// generated code - do not edit
import { Injectable, NgZone } from '@angular/core'
import { HttpClient, HttpHeaders, HttpParams } from '@angular/common/http'

import { Observable, BehaviorSubject, of } from 'rxjs'
import { shareReplay } from 'rxjs/operators'

// insertion point sub template for services imports
import { DirectoryToSyncAPI } from './directorytosync-api'
import { DirectoryToSync, CopyDirectoryToSyncAPIToDirectoryToSync } from './directorytosync'

import { DirectoryToUploadAPI } from './directorytoupload-api'
import { DirectoryToUpload, CopyDirectoryToUploadAPIToDirectoryToUpload } from './directorytoupload'

import { FileToDownloadAPI } from './filetodownload-api'
import { FileToDownload, CopyFileToDownloadAPIToFileToDownload } from './filetodownload'

import { FileToUploadAPI } from './filetoupload-api'
import { FileToUpload, CopyFileToUploadAPIToFileToUpload } from './filetoupload'

import { MessageAPI } from './message-api'
import { Message, CopyMessageAPIToMessage } from './message'


import { BackRepoData } from './back-repo-data'

export const StackType = "github.com/fullstack-lang/gong/lib/load/go/models"

// FrontRepo stores all instances in a front repository (design pattern repository)
export class FrontRepo { // insertion point sub template
	array_DirectoryToSyncs = new Array<DirectoryToSync>() // array of front instances
	map_ID_DirectoryToSync = new Map<number, DirectoryToSync>() // map of front instances

	array_DirectoryToUploads = new Array<DirectoryToUpload>() // array of front instances
	map_ID_DirectoryToUpload = new Map<number, DirectoryToUpload>() // map of front instances

	array_FileToDownloads = new Array<FileToDownload>() // array of front instances
	map_ID_FileToDownload = new Map<number, FileToDownload>() // map of front instances

	array_FileToUploads = new Array<FileToUpload>() // array of front instances
	map_ID_FileToUpload = new Map<number, FileToUpload>() // map of front instances

	array_Messages = new Array<Message>() // array of front instances
	map_ID_Message = new Map<number, Message>() // map of front instances


	public GONG__Index = -1

	// getFrontArray allows for a get function that is robust to refactoring of the named struct name
	// for instance frontRepo.getArray<Astruct>( Astruct.GONGSTRUCT_NAME), is robust to a refactoring of Astruct identifier
	// contrary to frontRepo.Astructs_array which is not refactored when Astruct identifier is modified
	getFrontArray<Type>(gongStructName: string): Array<Type> {
		switch (gongStructName) {
			// insertion point
			case 'DirectoryToSync':
				return this.array_DirectoryToSyncs as unknown as Array<Type>
			case 'DirectoryToUpload':
				return this.array_DirectoryToUploads as unknown as Array<Type>
			case 'FileToDownload':
				return this.array_FileToDownloads as unknown as Array<Type>
			case 'FileToUpload':
				return this.array_FileToUploads as unknown as Array<Type>
			case 'Message':
				return this.array_Messages as unknown as Array<Type>
			default:
				throw new Error("Type not recognized")
		}
	}

	getFrontMap<Type>(gongStructName: string): Map<number, Type> {
		switch (gongStructName) {
			// insertion point
			case 'DirectoryToSync':
				return this.map_ID_DirectoryToSync as unknown as Map<number, Type>
			case 'DirectoryToUpload':
				return this.map_ID_DirectoryToUpload as unknown as Map<number, Type>
			case 'FileToDownload':
				return this.map_ID_FileToDownload as unknown as Map<number, Type>
			case 'FileToUpload':
				return this.map_ID_FileToUpload as unknown as Map<number, Type>
			case 'Message':
				return this.map_ID_Message as unknown as Map<number, Type>
			default:
				throw new Error("Type not recognized")
		}
	}
}

// the table component is called in different ways
//
// DISPLAY or ASSOCIATION MODE
//
// in ASSOCIATION MODE, it is invoked within a diaglo and a Dialog Data item is used to
// configure the component
// DialogData define the interface for information that is forwarded from the calling instance to 
// the select table
export class DialogData {
	ID: number = 0 // ID of the calling instance

	// the reverse pointer is the name of the generated field on the destination
	// struct of the ONE-MANY association
	ReversePointer: string = "" // field of {{Structname}} that serve as reverse pointer
	OrderingMode: boolean = false // if true, this is for ordering items

	// there are different selection mode : ONE_MANY or MANY_MANY
	SelectionMode: SelectionMode = SelectionMode.ONE_MANY_ASSOCIATION_MODE

	// used if SelectionMode is MANY_MANY_ASSOCIATION_MODE
	//
	// In Gong, a MANY-MANY association is implemented as a ONE-ZERO/ONE followed by a ONE_MANY association
	// 
	// in the MANY_MANY_ASSOCIATION_MODE case, we need also the Struct and the FieldName that are
	// at the end of the ONE-MANY association
	SourceStruct: string = ""	// The "Aclass"
	SourceField: string = "" // the "AnarrayofbUse"
	IntermediateStruct: string = "" // the "AclassBclassUse" 
	IntermediateStructField: string = "" // the "Bclass" as field
	NextAssociationStruct: string = "" // the "Bclass"

	Name: string = ""
}

export enum SelectionMode {
	ONE_MANY_ASSOCIATION_MODE = "ONE_MANY_ASSOCIATION_MODE",
	MANY_MANY_ASSOCIATION_MODE = "MANY_MANY_ASSOCIATION_MODE",
}

//
// observable that fetch all elements of the stack and store them in the FrontRepo
//
@Injectable({
	providedIn: 'root'
})
export class FrontRepoService {

	Name: string = ""

	httpOptions = {
		headers: new HttpHeaders({ 'Content-Type': 'application/json' })
	}

	//
	// Store of all instances of the stack
	//
	frontRepo = new (FrontRepo)

	// Manage open WebSocket connections
	private webSocketConnections = new Map<string, Observable<FrontRepo>>()


	constructor(
		private http: HttpClient,
		private ngZone: NgZone,
	) { }

	//
	// pull returns the FrontRepo Observable
	//
	pull(Name: string = ""): Observable<FrontRepo> {
		this.Name = Name
		return of(this.frontRepo)
	}

	public connectToWebSocket(Name: string): Observable<FrontRepo> {

		// console.log("github.com/fullstack-lang/gong/lib/load/go; connectToWebSocket: started", Name)

		// Check if a connection for this name already exists
		if (this.webSocketConnections.has(Name)) {
			// console.log("github.com/fullstack-lang/gong/lib/load/go; connectToWebSocket: returning existing connection")
			return this.webSocketConnections.get(Name)!
		}

		//
		// Create a new connection
		//
		let host = window.location.host
		const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'

		if (host === 'localhost:4200') {
			host = 'localhost:8080'
		}

		// Construct the base path using the dynamic host and protocol
		// The API path remains the same.
		let basePath = `${protocol}//${host}/api/github.com/fullstack-lang/gong/lib/load/go/v1/ws/stage`

		let params = new HttpParams().set("Name", Name)
		let paramString = params.toString()
		let url = `${basePath}?${paramString}`

		const newConnection$ = new Observable<FrontRepo>(observer => {
			// console.log("github.com/fullstack-lang/gong/lib/load/go; connectToWebSocket: new Observable created")

			let socket: WebSocket | undefined

			const isOfflineMode = window.location.protocol === 'file:' || window.document.getElementById('wasm-progress-container') !== null

			const processData = (dataString: string) => {
				// console.log("github.com/fullstack-lang/gong/lib/load/go; connectToWebSocket: processData called")
				const backRepoData = new BackRepoData(JSON.parse(dataString))
				let frontRepo = new (FrontRepo)()
				frontRepo.GONG__Index = backRepoData.GONG__Index

				// 
				// First Step: init map of instances
				// insertion point sub template for init 
				// init the arrays
				frontRepo.array_DirectoryToSyncs = []
				frontRepo.map_ID_DirectoryToSync.clear()

				backRepoData.DirectoryToSyncAPIs.forEach(
					directorytosyncAPI => {
						let directorytosync = new DirectoryToSync
						frontRepo.array_DirectoryToSyncs.push(directorytosync)
						frontRepo.map_ID_DirectoryToSync.set(directorytosyncAPI.ID, directorytosync)
					}
				)

				// init the arrays
				frontRepo.array_DirectoryToUploads = []
				frontRepo.map_ID_DirectoryToUpload.clear()

				backRepoData.DirectoryToUploadAPIs.forEach(
					directorytouploadAPI => {
						let directorytoupload = new DirectoryToUpload
						frontRepo.array_DirectoryToUploads.push(directorytoupload)
						frontRepo.map_ID_DirectoryToUpload.set(directorytouploadAPI.ID, directorytoupload)
					}
				)

				// init the arrays
				frontRepo.array_FileToDownloads = []
				frontRepo.map_ID_FileToDownload.clear()

				backRepoData.FileToDownloadAPIs.forEach(
					filetodownloadAPI => {
						let filetodownload = new FileToDownload
						frontRepo.array_FileToDownloads.push(filetodownload)
						frontRepo.map_ID_FileToDownload.set(filetodownloadAPI.ID, filetodownload)
					}
				)

				// init the arrays
				frontRepo.array_FileToUploads = []
				frontRepo.map_ID_FileToUpload.clear()

				backRepoData.FileToUploadAPIs.forEach(
					filetouploadAPI => {
						let filetoupload = new FileToUpload
						frontRepo.array_FileToUploads.push(filetoupload)
						frontRepo.map_ID_FileToUpload.set(filetouploadAPI.ID, filetoupload)
					}
				)

				// init the arrays
				frontRepo.array_Messages = []
				frontRepo.map_ID_Message.clear()

				backRepoData.MessageAPIs.forEach(
					messageAPI => {
						let message = new Message
						frontRepo.array_Messages.push(message)
						frontRepo.map_ID_Message.set(messageAPI.ID, message)
					}
				)


				// 
				// Second Step: reddeem front objects
				// insertion point sub template for redeem 
				// fill up front objects
				backRepoData.DirectoryToSyncAPIs.forEach(
					directorytosyncAPI => {
						let directorytosync = frontRepo.map_ID_DirectoryToSync.get(directorytosyncAPI.ID)
						CopyDirectoryToSyncAPIToDirectoryToSync(directorytosyncAPI, directorytosync!, frontRepo)
					}
				)

				// fill up front objects
				backRepoData.DirectoryToUploadAPIs.forEach(
					directorytouploadAPI => {
						let directorytoupload = frontRepo.map_ID_DirectoryToUpload.get(directorytouploadAPI.ID)
						CopyDirectoryToUploadAPIToDirectoryToUpload(directorytouploadAPI, directorytoupload!, frontRepo)
					}
				)

				// fill up front objects
				backRepoData.FileToDownloadAPIs.forEach(
					filetodownloadAPI => {
						let filetodownload = frontRepo.map_ID_FileToDownload.get(filetodownloadAPI.ID)
						CopyFileToDownloadAPIToFileToDownload(filetodownloadAPI, filetodownload!, frontRepo)
					}
				)

				// fill up front objects
				backRepoData.FileToUploadAPIs.forEach(
					filetouploadAPI => {
						let filetoupload = frontRepo.map_ID_FileToUpload.get(filetouploadAPI.ID)
						CopyFileToUploadAPIToFileToUpload(filetouploadAPI, filetoupload!, frontRepo)
					}
				)

				// fill up front objects
				backRepoData.MessageAPIs.forEach(
					messageAPI => {
						let message = frontRepo.map_ID_Message.get(messageAPI.ID)
						CopyMessageAPIToMessage(messageAPI, message!, frontRepo)
					}
				)


				this.ngZone.run(() => {
					observer.next(frontRepo)
				})
			}

			// 3. Connection Loop
			const attemptConnection = (retries: number): void => {
				// console.log("github.com/fullstack-lang/gong/lib/load/go; attemptConnection: retries =", retries, "isOfflineMode =", isOfflineMode)

				// A. WASM OFFLINE MODE (Check if Go is ready)
				if ((window as any).openWasmSocket) {
					// console.log("github.com/fullstack-lang/gong/lib/load/go; attemptConnection: openWasmSocket exists, calling it");
					(window as any).openWasmSocket("github.com/fullstack-lang/gong/lib/load/go", Name, processData);
					return;
				}

				// B. WAITING FOR WASM
				if (isOfflineMode && retries > 0) {
					// console.log("github.com/fullstack-lang/gong/lib/load/go; attemptConnection: WAITING FOR WASM. Retries left:", retries)
					setTimeout(() => attemptConnection(retries - 1), 100);
					return;
				}

				// C. STANDARD SERVER MODE
				if (!isOfflineMode) {
					// console.log("github.com/fullstack-lang/gong/lib/load/go; attemptConnection: STANDARD SERVER MODE. url =", url)
					socket = new WebSocket(url)
					socket.onopen = (event) => {
						// console.log("github.com/fullstack-lang/gong/lib/load/go; WebSocket: onopen", event)
					}
					socket.onmessage = event => {
						// console.log("github.com/fullstack-lang/gong/lib/load/go; WebSocket: onmessage")
						processData(event.data)
					}
					socket.onerror = event => {
						console.error("github.com/fullstack-lang/gong/lib/load/go WebSocket: onerror", event)
						observer.error(event)
					}
					socket.onclose = (event) => {
						// console.log("github.com/fullstack-lang/gong/lib/load/go; WebSocket: onclose", event)
						observer.complete()
					}
				} else {
					console.error("github.com/fullstack-lang/gong/lib/load/go, attemptConnection: Offline mode detected, but WASM backend failed to load.")
					observer.error("Offline mode detected, but WASM backend failed to load.");
				}
			};

			attemptConnection(50);

			// Teardown logic: Called when the last subscriber unsubscribes.
			return () => {
				this.webSocketConnections.delete(Name) // Remove from cache
				if (socket) {
					socket.close()
				}
			}
		}).pipe(
			// This is the key:
			// - shareReplay makes this a "multicast" observable, sharing the single WebSocket among subscribers.
			// - { bufferSize: 1, refCount: true } means:
			//   - bufferSize: 1 => new subscribers get the last emitted value immediately.
			//   - refCount: true => the connection starts with the first subscriber and stops with the last.
			shareReplay({ bufferSize: 1, refCount: true })
		)

		// Store the new connection observable in the map
		this.webSocketConnections.set(Name, newConnection$)
		return newConnection$
	}
}

// insertion point for get unique ID per struct 
export function getDirectoryToSyncUniqueID(id: number): number {
	return 31 * id
}
export function getDirectoryToUploadUniqueID(id: number): number {
	return 37 * id
}
export function getFileToDownloadUniqueID(id: number): number {
	return 41 * id
}
export function getFileToUploadUniqueID(id: number): number {
	return 43 * id
}
export function getMessageUniqueID(id: number): number {
	return 47 * id
}
