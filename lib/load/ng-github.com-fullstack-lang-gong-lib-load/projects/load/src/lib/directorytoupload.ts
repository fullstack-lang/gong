// generated code - do not edit

import { DirectoryToUploadAPI } from './directorytoupload-api'
import { FrontRepo } from './front-repo.service';

// insertion point for imports

// usefull for managing pointer ID values that can be nullable
import { NullInt64 } from './null-int64'

export class DirectoryToUpload {

	static GONGSTRUCT_NAME = "DirectoryToUpload"

	ID: number = 0

	// insertion point for basic fields declarations
	Name: string = ""
	EncodedFiles: string = ""

	// insertion point for pointers and slices of pointers declarations

	CreatedAt?: string
	DeletedAt?: string
}

export function CopyDirectoryToUploadToDirectoryToUploadAPI(directorytoupload: DirectoryToUpload, directorytouploadAPI: DirectoryToUploadAPI) {

	directorytouploadAPI.CreatedAt = directorytoupload.CreatedAt
	directorytouploadAPI.DeletedAt = directorytoupload.DeletedAt
	directorytouploadAPI.ID = directorytoupload.ID

	// insertion point for basic fields copy operations
	directorytouploadAPI.Name = directorytoupload.Name
	directorytouploadAPI.EncodedFiles = directorytoupload.EncodedFiles

	// insertion point for pointer fields encoding

	// insertion point for slice of pointers fields encoding
}

// CopyDirectoryToUploadAPIToDirectoryToUpload update basic, pointers and slice of pointers fields of directorytoupload
// from respectively the basic fields and encoded fields of pointers and slices of pointers of directorytouploadAPI
// this function uses frontRepo.map_ID_<structname> to decode the encoded fields
// a condition is that those maps has to be initialized before
export function CopyDirectoryToUploadAPIToDirectoryToUpload(directorytouploadAPI: DirectoryToUploadAPI, directorytoupload: DirectoryToUpload, frontRepo: FrontRepo) {

	directorytoupload.CreatedAt = directorytouploadAPI.CreatedAt
	directorytoupload.DeletedAt = directorytouploadAPI.DeletedAt
	directorytoupload.ID = directorytouploadAPI.ID

	// insertion point for basic fields copy operations
	directorytoupload.Name = directorytouploadAPI.Name
	directorytoupload.EncodedFiles = directorytouploadAPI.EncodedFiles

	// insertion point for pointer fields encoding

	// insertion point for slice of pointers fields encoding
}
