// generated code - do not edit
// insertion point for imports
import { SVGIconAPI } from './svgicon-api'
import { ButtonAPI } from './button-api'
import { MenuAPI } from './menu-api'

// usefull for managing pointer ID values that can be nullable
import { NullInt64 } from './null-int64'

export class NodeAPI {

	static GONGSTRUCT_NAME = "Node"

	ID: number = 0

	// insertion point for basic fields declarations
	Name: string = ""
	IsWithPrefix: boolean = false
	Prefix: string = ""
	FontStyle: string = ""
	BackgroundColor: string = ""
	IsFocused: boolean = false
	IsExpanded: boolean = false
	HasCheckboxButton: boolean = false
	IsChecked: boolean = false
	IsCheckboxDisabled: boolean = false
	CheckboxHasToolTip: boolean = false
	CheckboxToolTipText: string = ""
	CheckboxToolTipPosition: string = ""
	HasSecondCheckboxButton: boolean = false
	IsSecondCheckboxChecked: boolean = false
	IsSecondCheckboxDisabled: boolean = false
	SecondCheckboxHasToolTip: boolean = false
	SecondCheckboxToolTipText: string = ""
	SecondCheckboxToolTipPosition: string = ""
	TextAfterSecondCheckbox: string = ""
	HasToolTip: boolean = false
	ToolTipText: string = ""
	ToolTipPosition: string = ""
	ClientOnY: number = 0
	IsInEditMode: boolean = false
	IsNodeClickable: boolean = false
	IsWithPreceedingIcon: boolean = false
	PreceedingIcon: string = ""

	// insertion point for other decls

	NodePointersEncoding: NodePointersEncoding = new NodePointersEncoding

	CreatedAt?: string
	DeletedAt?: string
}

export class NodePointersEncoding {
	// insertion point for pointers and slices of pointers encoding fields
	PreceedingSVGIconID: NullInt64 = new NullInt64 // if pointer is null, PreceedingSVGIcon.ID = 0

	Children: number[] = []
	Buttons: number[] = []
	MenuID: NullInt64 = new NullInt64 // if pointer is null, Menu.ID = 0

}
