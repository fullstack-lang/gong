// generated code - do not edit

//insertion point for imports
import { DirectoryToSyncAPI } from './directorytosync-api'

import { DirectoryToUploadAPI } from './directorytoupload-api'

import { FileToDownloadAPI } from './filetodownload-api'

import { FileToUploadAPI } from './filetoupload-api'

import { MessageAPI } from './message-api'


export class BackRepoData {
	// insertion point for declarations
	DirectoryToSyncAPIs = new Array<DirectoryToSyncAPI>()

	DirectoryToUploadAPIs = new Array<DirectoryToUploadAPI>()

	FileToDownloadAPIs = new Array<FileToDownloadAPI>()

	FileToUploadAPIs = new Array<FileToUploadAPI>()

	MessageAPIs = new Array<MessageAPI>()


	// index of the web socket for this stack type (unique among all stack instances)
	GONG__Index : number

	constructor(data?: Partial<BackRepoData>) {
		// insertion point for copies
		this.DirectoryToSyncAPIs = data?.DirectoryToSyncAPIs || [];

		this.DirectoryToUploadAPIs = data?.DirectoryToUploadAPIs || [];

		this.FileToDownloadAPIs = data?.FileToDownloadAPIs || [];

		this.FileToUploadAPIs = data?.FileToUploadAPIs || [];

		this.MessageAPIs = data?.MessageAPIs || [];

		this.GONG__Index = data?.GONG__Index ?? -1;   // Assign Index here
	}

}