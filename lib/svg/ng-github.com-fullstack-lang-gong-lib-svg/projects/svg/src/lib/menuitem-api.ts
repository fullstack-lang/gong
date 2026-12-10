// generated code - do not edit
// insertion point for imports

// usefull for managing pointer ID values that can be nullable
import { NullInt64 } from './null-int64'

export class MenuItemAPI {

	static GONGSTRUCT_NAME = "MenuItem"

	ID: number = 0

	// insertion point for basic fields declarations
	Name: string = ""
	Icon: string = ""
	IsDisabled: boolean = false

	// insertion point for other decls

	MenuItemPointersEncoding: MenuItemPointersEncoding = new MenuItemPointersEncoding

	CreatedAt?: string
	DeletedAt?: string
}

export class MenuItemPointersEncoding {
	// insertion point for pointers and slices of pointers encoding fields
	SubItems: number[] = []
}
