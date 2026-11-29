// generated code - do not edit

import { DirectoryToSyncAPI } from './directorytosync-api'
import { FrontRepo } from './front-repo.service';

// insertion point for imports

// usefull for managing pointer ID values that can be nullable
import { NullInt64 } from './null-int64'

export class DirectoryToSync {

	static GONGSTRUCT_NAME = "DirectoryToSync"

	ID: number = 0

	// insertion point for basic fields declarations
	Name: string = ""
	SyncToken: string = ""
	EncodedFiles: string = ""
	DeletedFiles: string = ""

	// insertion point for pointers and slices of pointers declarations

	CreatedAt?: string
	DeletedAt?: string
}

export function CopyDirectoryToSyncToDirectoryToSyncAPI(directorytosync: DirectoryToSync, directorytosyncAPI: DirectoryToSyncAPI) {

	directorytosyncAPI.CreatedAt = directorytosync.CreatedAt
	directorytosyncAPI.DeletedAt = directorytosync.DeletedAt
	directorytosyncAPI.ID = directorytosync.ID

	// insertion point for basic fields copy operations
	directorytosyncAPI.Name = directorytosync.Name
	directorytosyncAPI.SyncToken = directorytosync.SyncToken
	directorytosyncAPI.EncodedFiles = directorytosync.EncodedFiles
	directorytosyncAPI.DeletedFiles = directorytosync.DeletedFiles

	// insertion point for pointer fields encoding

	// insertion point for slice of pointers fields encoding
}

// CopyDirectoryToSyncAPIToDirectoryToSync update basic, pointers and slice of pointers fields of directorytosync
// from respectively the basic fields and encoded fields of pointers and slices of pointers of directorytosyncAPI
// this function uses frontRepo.map_ID_<structname> to decode the encoded fields
// a condition is that those maps has to be initialized before
export function CopyDirectoryToSyncAPIToDirectoryToSync(directorytosyncAPI: DirectoryToSyncAPI, directorytosync: DirectoryToSync, frontRepo: FrontRepo) {

	directorytosync.CreatedAt = directorytosyncAPI.CreatedAt
	directorytosync.DeletedAt = directorytosyncAPI.DeletedAt
	directorytosync.ID = directorytosyncAPI.ID

	// insertion point for basic fields copy operations
	directorytosync.Name = directorytosyncAPI.Name
	directorytosync.SyncToken = directorytosyncAPI.SyncToken
	directorytosync.EncodedFiles = directorytosyncAPI.EncodedFiles
	directorytosync.DeletedFiles = directorytosyncAPI.DeletedFiles

	// insertion point for pointer fields encoding

	// insertion point for slice of pointers fields encoding
}
