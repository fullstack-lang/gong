// generated code - do not edit

import { MenuItemAPI } from './menuitem-api'
import { FrontRepo } from './front-repo.service';

// insertion point for imports

// usefull for managing pointer ID values that can be nullable
import { NullInt64 } from './null-int64'

export class MenuItem {

	static GONGSTRUCT_NAME = "MenuItem"

	ID: number = 0

	// insertion point for basic fields declarations
	Name: string = ""
	Icon: string = ""
	IsDisabled: boolean = false

	// insertion point for pointers and slices of pointers declarations
	SubItems: Array<MenuItem> = []

	CreatedAt?: string
	DeletedAt?: string
}

export function CopyMenuItemToMenuItemAPI(menuitem: MenuItem, menuitemAPI: MenuItemAPI) {

	menuitemAPI.CreatedAt = menuitem.CreatedAt
	menuitemAPI.DeletedAt = menuitem.DeletedAt
	menuitemAPI.ID = menuitem.ID

	// insertion point for basic fields copy operations
	menuitemAPI.Name = menuitem.Name
	menuitemAPI.Icon = menuitem.Icon
	menuitemAPI.IsDisabled = menuitem.IsDisabled

	// insertion point for pointer fields encoding

	// insertion point for slice of pointers fields encoding
	menuitemAPI.MenuItemPointersEncoding.SubItems = []
	for (let _menuitem of menuitem.SubItems) {
		menuitemAPI.MenuItemPointersEncoding.SubItems.push(_menuitem.ID)
	}

}

// CopyMenuItemAPIToMenuItem update basic, pointers and slice of pointers fields of menuitem
// from respectively the basic fields and encoded fields of pointers and slices of pointers of menuitemAPI
// this function uses frontRepo.map_ID_<structname> to decode the encoded fields
// a condition is that those maps has to be initialized before
export function CopyMenuItemAPIToMenuItem(menuitemAPI: MenuItemAPI, menuitem: MenuItem, frontRepo: FrontRepo) {

	menuitem.CreatedAt = menuitemAPI.CreatedAt
	menuitem.DeletedAt = menuitemAPI.DeletedAt
	menuitem.ID = menuitemAPI.ID

	// insertion point for basic fields copy operations
	menuitem.Name = menuitemAPI.Name
	menuitem.Icon = menuitemAPI.Icon
	menuitem.IsDisabled = menuitemAPI.IsDisabled

	// insertion point for pointer fields encoding

	// insertion point for slice of pointers fields encoding
	if (!Array.isArray(menuitemAPI.MenuItemPointersEncoding.SubItems)) {
		console.error('Rects is not an array:', menuitemAPI.MenuItemPointersEncoding.SubItems);
		return;
	}

	menuitem.SubItems = new Array<MenuItem>()
	for (let _id of menuitemAPI.MenuItemPointersEncoding.SubItems) {
		let _menuitem = frontRepo.map_ID_MenuItem.get(_id)
		if (_menuitem != undefined) {
			menuitem.SubItems.push(_menuitem!)
		}
	}
}
