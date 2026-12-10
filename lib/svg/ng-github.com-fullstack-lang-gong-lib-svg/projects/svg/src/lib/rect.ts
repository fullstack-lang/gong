// generated code - do not edit

import { RectAPI } from './rect-api'
import { FrontRepo } from './front-repo.service';

// insertion point for imports
import { Condition } from './condition'
import { Animate } from './animate'
import { MenuItem } from './menuitem'
import { RectAnchoredText } from './rectanchoredtext'
import { RectAnchoredRect } from './rectanchoredrect'
import { RectAnchoredPath } from './rectanchoredpath'
import { RectAnchoredPngImage } from './rectanchoredpngimage'

// usefull for managing pointer ID values that can be nullable
import { NullInt64 } from './null-int64'

export class Rect {

	static GONGSTRUCT_NAME = "Rect"

	ID: number = 0

	// insertion point for basic fields declarations
	Name: string = ""
	X: number = 0
	Y: number = 0
	Width: number = 0
	Height: number = 0
	RX: number = 0
	Color: string = ""
	FillOpacity: number = 0
	Stroke: string = ""
	StrokeOpacity: number = 0
	StrokeWidth: number = 0
	StrokeDashArray: string = ""
	StrokeDashArrayWhenSelected: string = ""
	Transform: string = ""
	IsSelectable: boolean = false
	IsSelected: boolean = false
	IsHighlighted: boolean = false
	IsFocused: boolean = false
	CanHaveLeftHandle: boolean = false
	HasLeftHandle: boolean = false
	CanHaveRightHandle: boolean = false
	HasRightHandle: boolean = false
	CanHaveTopHandle: boolean = false
	HasTopHandle: boolean = false
	IsScalingProportionally: boolean = false
	CanHaveBottomHandle: boolean = false
	HasBottomHandle: boolean = false
	CanMoveHorizontaly: boolean = false
	CanMoveVerticaly: boolean = false
	ChangeColorWhenHovered: boolean = false
	ColorWhenHovered: string = ""
	OriginalColor: string = ""
	FillOpacityWhenHovered: number = 0
	OriginalFillOpacity: number = 0
	HasToolTip: boolean = false
	ToolTipText: string = ""
	ToolTipPosition: string = ""
	MouseX: number = 0
	MouseY: number = 0
	MouseEventKey: string = ""
	URLPath: string = ""
	URLTarget: string = ""

	// insertion point for pointers and slices of pointers declarations
	Peers: Array<Rect> = []
	EnclosingRect?: Rect

	Obstacles: Array<Rect> = []
	AnchoredTo?: Rect

	HoveringTrigger: Array<Condition> = []
	DisplayConditions: Array<Condition> = []
	Animations: Array<Animate> = []
	MenuItems: Array<MenuItem> = []
	RectAnchoredTexts: Array<RectAnchoredText> = []
	RectAnchoredRects: Array<RectAnchoredRect> = []
	RectAnchoredPaths: Array<RectAnchoredPath> = []
	RectAnchoredPngImages: Array<RectAnchoredPngImage> = []

	CreatedAt?: string
	DeletedAt?: string
}

export function CopyRectToRectAPI(rect: Rect, rectAPI: RectAPI) {

	rectAPI.CreatedAt = rect.CreatedAt
	rectAPI.DeletedAt = rect.DeletedAt
	rectAPI.ID = rect.ID

	// insertion point for basic fields copy operations
	rectAPI.Name = rect.Name
	rectAPI.X = rect.X
	rectAPI.Y = rect.Y
	rectAPI.Width = rect.Width
	rectAPI.Height = rect.Height
	rectAPI.RX = rect.RX
	rectAPI.Color = rect.Color
	rectAPI.FillOpacity = rect.FillOpacity
	rectAPI.Stroke = rect.Stroke
	rectAPI.StrokeOpacity = rect.StrokeOpacity
	rectAPI.StrokeWidth = rect.StrokeWidth
	rectAPI.StrokeDashArray = rect.StrokeDashArray
	rectAPI.StrokeDashArrayWhenSelected = rect.StrokeDashArrayWhenSelected
	rectAPI.Transform = rect.Transform
	rectAPI.IsSelectable = rect.IsSelectable
	rectAPI.IsSelected = rect.IsSelected
	rectAPI.IsHighlighted = rect.IsHighlighted
	rectAPI.IsFocused = rect.IsFocused
	rectAPI.CanHaveLeftHandle = rect.CanHaveLeftHandle
	rectAPI.HasLeftHandle = rect.HasLeftHandle
	rectAPI.CanHaveRightHandle = rect.CanHaveRightHandle
	rectAPI.HasRightHandle = rect.HasRightHandle
	rectAPI.CanHaveTopHandle = rect.CanHaveTopHandle
	rectAPI.HasTopHandle = rect.HasTopHandle
	rectAPI.IsScalingProportionally = rect.IsScalingProportionally
	rectAPI.CanHaveBottomHandle = rect.CanHaveBottomHandle
	rectAPI.HasBottomHandle = rect.HasBottomHandle
	rectAPI.CanMoveHorizontaly = rect.CanMoveHorizontaly
	rectAPI.CanMoveVerticaly = rect.CanMoveVerticaly
	rectAPI.ChangeColorWhenHovered = rect.ChangeColorWhenHovered
	rectAPI.ColorWhenHovered = rect.ColorWhenHovered
	rectAPI.OriginalColor = rect.OriginalColor
	rectAPI.FillOpacityWhenHovered = rect.FillOpacityWhenHovered
	rectAPI.OriginalFillOpacity = rect.OriginalFillOpacity
	rectAPI.HasToolTip = rect.HasToolTip
	rectAPI.ToolTipText = rect.ToolTipText
	rectAPI.ToolTipPosition = rect.ToolTipPosition
	rectAPI.MouseX = rect.MouseX
	rectAPI.MouseY = rect.MouseY
	rectAPI.MouseEventKey = rect.MouseEventKey
	rectAPI.URLPath = rect.URLPath
	rectAPI.URLTarget = rect.URLTarget

	// insertion point for pointer fields encoding
	rectAPI.RectPointersEncoding.EnclosingRectID.Valid = true
	if (rect.EnclosingRect != undefined) {
		rectAPI.RectPointersEncoding.EnclosingRectID.Int64 = rect.EnclosingRect.ID  
	} else {
		rectAPI.RectPointersEncoding.EnclosingRectID.Int64 = 0 		
	}

	rectAPI.RectPointersEncoding.AnchoredToID.Valid = true
	if (rect.AnchoredTo != undefined) {
		rectAPI.RectPointersEncoding.AnchoredToID.Int64 = rect.AnchoredTo.ID  
	} else {
		rectAPI.RectPointersEncoding.AnchoredToID.Int64 = 0 		
	}


	// insertion point for slice of pointers fields encoding
	rectAPI.RectPointersEncoding.Peers = []
	for (let _rect of rect.Peers) {
		rectAPI.RectPointersEncoding.Peers.push(_rect.ID)
	}

	rectAPI.RectPointersEncoding.Obstacles = []
	for (let _rect of rect.Obstacles) {
		rectAPI.RectPointersEncoding.Obstacles.push(_rect.ID)
	}

	rectAPI.RectPointersEncoding.HoveringTrigger = []
	for (let _condition of rect.HoveringTrigger) {
		rectAPI.RectPointersEncoding.HoveringTrigger.push(_condition.ID)
	}

	rectAPI.RectPointersEncoding.DisplayConditions = []
	for (let _condition of rect.DisplayConditions) {
		rectAPI.RectPointersEncoding.DisplayConditions.push(_condition.ID)
	}

	rectAPI.RectPointersEncoding.Animations = []
	for (let _animate of rect.Animations) {
		rectAPI.RectPointersEncoding.Animations.push(_animate.ID)
	}

	rectAPI.RectPointersEncoding.MenuItems = []
	for (let _menuitem of rect.MenuItems) {
		rectAPI.RectPointersEncoding.MenuItems.push(_menuitem.ID)
	}

	rectAPI.RectPointersEncoding.RectAnchoredTexts = []
	for (let _rectanchoredtext of rect.RectAnchoredTexts) {
		rectAPI.RectPointersEncoding.RectAnchoredTexts.push(_rectanchoredtext.ID)
	}

	rectAPI.RectPointersEncoding.RectAnchoredRects = []
	for (let _rectanchoredrect of rect.RectAnchoredRects) {
		rectAPI.RectPointersEncoding.RectAnchoredRects.push(_rectanchoredrect.ID)
	}

	rectAPI.RectPointersEncoding.RectAnchoredPaths = []
	for (let _rectanchoredpath of rect.RectAnchoredPaths) {
		rectAPI.RectPointersEncoding.RectAnchoredPaths.push(_rectanchoredpath.ID)
	}

	rectAPI.RectPointersEncoding.RectAnchoredPngImages = []
	for (let _rectanchoredpngimage of rect.RectAnchoredPngImages) {
		rectAPI.RectPointersEncoding.RectAnchoredPngImages.push(_rectanchoredpngimage.ID)
	}

}

// CopyRectAPIToRect update basic, pointers and slice of pointers fields of rect
// from respectively the basic fields and encoded fields of pointers and slices of pointers of rectAPI
// this function uses frontRepo.map_ID_<structname> to decode the encoded fields
// a condition is that those maps has to be initialized before
export function CopyRectAPIToRect(rectAPI: RectAPI, rect: Rect, frontRepo: FrontRepo) {

	rect.CreatedAt = rectAPI.CreatedAt
	rect.DeletedAt = rectAPI.DeletedAt
	rect.ID = rectAPI.ID

	// insertion point for basic fields copy operations
	rect.Name = rectAPI.Name
	rect.X = rectAPI.X
	rect.Y = rectAPI.Y
	rect.Width = rectAPI.Width
	rect.Height = rectAPI.Height
	rect.RX = rectAPI.RX
	rect.Color = rectAPI.Color
	rect.FillOpacity = rectAPI.FillOpacity
	rect.Stroke = rectAPI.Stroke
	rect.StrokeOpacity = rectAPI.StrokeOpacity
	rect.StrokeWidth = rectAPI.StrokeWidth
	rect.StrokeDashArray = rectAPI.StrokeDashArray
	rect.StrokeDashArrayWhenSelected = rectAPI.StrokeDashArrayWhenSelected
	rect.Transform = rectAPI.Transform
	rect.IsSelectable = rectAPI.IsSelectable
	rect.IsSelected = rectAPI.IsSelected
	rect.IsHighlighted = rectAPI.IsHighlighted
	rect.IsFocused = rectAPI.IsFocused
	rect.CanHaveLeftHandle = rectAPI.CanHaveLeftHandle
	rect.HasLeftHandle = rectAPI.HasLeftHandle
	rect.CanHaveRightHandle = rectAPI.CanHaveRightHandle
	rect.HasRightHandle = rectAPI.HasRightHandle
	rect.CanHaveTopHandle = rectAPI.CanHaveTopHandle
	rect.HasTopHandle = rectAPI.HasTopHandle
	rect.IsScalingProportionally = rectAPI.IsScalingProportionally
	rect.CanHaveBottomHandle = rectAPI.CanHaveBottomHandle
	rect.HasBottomHandle = rectAPI.HasBottomHandle
	rect.CanMoveHorizontaly = rectAPI.CanMoveHorizontaly
	rect.CanMoveVerticaly = rectAPI.CanMoveVerticaly
	rect.ChangeColorWhenHovered = rectAPI.ChangeColorWhenHovered
	rect.ColorWhenHovered = rectAPI.ColorWhenHovered
	rect.OriginalColor = rectAPI.OriginalColor
	rect.FillOpacityWhenHovered = rectAPI.FillOpacityWhenHovered
	rect.OriginalFillOpacity = rectAPI.OriginalFillOpacity
	rect.HasToolTip = rectAPI.HasToolTip
	rect.ToolTipText = rectAPI.ToolTipText
	rect.ToolTipPosition = rectAPI.ToolTipPosition
	rect.MouseX = rectAPI.MouseX
	rect.MouseY = rectAPI.MouseY
	rect.MouseEventKey = rectAPI.MouseEventKey
	rect.URLPath = rectAPI.URLPath
	rect.URLTarget = rectAPI.URLTarget

	// insertion point for pointer fields encoding
	rect.EnclosingRect = frontRepo.map_ID_Rect.get(rectAPI.RectPointersEncoding.EnclosingRectID.Int64)
	rect.AnchoredTo = frontRepo.map_ID_Rect.get(rectAPI.RectPointersEncoding.AnchoredToID.Int64)

	// insertion point for slice of pointers fields encoding
	if (!Array.isArray(rectAPI.RectPointersEncoding.Peers)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.Peers);
		return;
	}

	rect.Peers = new Array<Rect>()
	for (let _id of rectAPI.RectPointersEncoding.Peers) {
		let _rect = frontRepo.map_ID_Rect.get(_id)
		if (_rect != undefined) {
			rect.Peers.push(_rect!)
		}
	}
	if (!Array.isArray(rectAPI.RectPointersEncoding.Obstacles)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.Obstacles);
		return;
	}

	rect.Obstacles = new Array<Rect>()
	for (let _id of rectAPI.RectPointersEncoding.Obstacles) {
		let _rect = frontRepo.map_ID_Rect.get(_id)
		if (_rect != undefined) {
			rect.Obstacles.push(_rect!)
		}
	}
	if (!Array.isArray(rectAPI.RectPointersEncoding.HoveringTrigger)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.HoveringTrigger);
		return;
	}

	rect.HoveringTrigger = new Array<Condition>()
	for (let _id of rectAPI.RectPointersEncoding.HoveringTrigger) {
		let _condition = frontRepo.map_ID_Condition.get(_id)
		if (_condition != undefined) {
			rect.HoveringTrigger.push(_condition!)
		}
	}
	if (!Array.isArray(rectAPI.RectPointersEncoding.DisplayConditions)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.DisplayConditions);
		return;
	}

	rect.DisplayConditions = new Array<Condition>()
	for (let _id of rectAPI.RectPointersEncoding.DisplayConditions) {
		let _condition = frontRepo.map_ID_Condition.get(_id)
		if (_condition != undefined) {
			rect.DisplayConditions.push(_condition!)
		}
	}
	if (!Array.isArray(rectAPI.RectPointersEncoding.Animations)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.Animations);
		return;
	}

	rect.Animations = new Array<Animate>()
	for (let _id of rectAPI.RectPointersEncoding.Animations) {
		let _animate = frontRepo.map_ID_Animate.get(_id)
		if (_animate != undefined) {
			rect.Animations.push(_animate!)
		}
	}
	if (!Array.isArray(rectAPI.RectPointersEncoding.MenuItems)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.MenuItems);
		return;
	}

	rect.MenuItems = new Array<MenuItem>()
	for (let _id of rectAPI.RectPointersEncoding.MenuItems) {
		let _menuitem = frontRepo.map_ID_MenuItem.get(_id)
		if (_menuitem != undefined) {
			rect.MenuItems.push(_menuitem!)
		}
	}
	if (!Array.isArray(rectAPI.RectPointersEncoding.RectAnchoredTexts)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.RectAnchoredTexts);
		return;
	}

	rect.RectAnchoredTexts = new Array<RectAnchoredText>()
	for (let _id of rectAPI.RectPointersEncoding.RectAnchoredTexts) {
		let _rectanchoredtext = frontRepo.map_ID_RectAnchoredText.get(_id)
		if (_rectanchoredtext != undefined) {
			rect.RectAnchoredTexts.push(_rectanchoredtext!)
		}
	}
	if (!Array.isArray(rectAPI.RectPointersEncoding.RectAnchoredRects)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.RectAnchoredRects);
		return;
	}

	rect.RectAnchoredRects = new Array<RectAnchoredRect>()
	for (let _id of rectAPI.RectPointersEncoding.RectAnchoredRects) {
		let _rectanchoredrect = frontRepo.map_ID_RectAnchoredRect.get(_id)
		if (_rectanchoredrect != undefined) {
			rect.RectAnchoredRects.push(_rectanchoredrect!)
		}
	}
	if (!Array.isArray(rectAPI.RectPointersEncoding.RectAnchoredPaths)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.RectAnchoredPaths);
		return;
	}

	rect.RectAnchoredPaths = new Array<RectAnchoredPath>()
	for (let _id of rectAPI.RectPointersEncoding.RectAnchoredPaths) {
		let _rectanchoredpath = frontRepo.map_ID_RectAnchoredPath.get(_id)
		if (_rectanchoredpath != undefined) {
			rect.RectAnchoredPaths.push(_rectanchoredpath!)
		}
	}
	if (!Array.isArray(rectAPI.RectPointersEncoding.RectAnchoredPngImages)) {
		console.error('Rects is not an array:', rectAPI.RectPointersEncoding.RectAnchoredPngImages);
		return;
	}

	rect.RectAnchoredPngImages = new Array<RectAnchoredPngImage>()
	for (let _id of rectAPI.RectPointersEncoding.RectAnchoredPngImages) {
		let _rectanchoredpngimage = frontRepo.map_ID_RectAnchoredPngImage.get(_id)
		if (_rectanchoredpngimage != undefined) {
			rect.RectAnchoredPngImages.push(_rectanchoredpngimage!)
		}
	}
}
