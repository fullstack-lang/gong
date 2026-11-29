// generated code - do not edit
// insertion point for imports

// usefull for managing pointer ID values that can be nullable
import { NullInt64 } from './null-int64'

export class DirectoryToSyncAPI {

	static GONGSTRUCT_NAME = "DirectoryToSync"

	ID: number = 0

	// insertion point for basic fields declarations
	Name: string = ""
	SyncToken: string = ""
	EncodedFiles: string = ""
	DeletedFiles: string = ""

	// insertion point for other decls

	DirectoryToSyncPointersEncoding: DirectoryToSyncPointersEncoding = new DirectoryToSyncPointersEncoding

	CreatedAt?: string
	DeletedAt?: string
}

export class DirectoryToSyncPointersEncoding {
	// insertion point for pointers and slices of pointers encoding fields
}
