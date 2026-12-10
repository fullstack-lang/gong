// generated code - do not edit

import { LinkAPI } from './link-api'
import { FrontRepo } from './front-repo.service';

// insertion point for imports
import { Rect } from './rect'
import { LinkAnchoredText } from './linkanchoredtext'
import { LinkAnchoredPath } from './linkanchoredpath'
import { ControlPoint } from './controlpoint'
import { MenuItem } from './menuitem'

// usefull for managing pointer ID values that can be nullable
import { NullInt64 } from './null-int64'

export class Link {

	static GONGSTRUCT_NAME = "Link"

	ID: number = 0

	// insertion point for basic fields declarations
	Name: string = ""
	Type: string = ""
	IsBezierCurve: boolean = false
	StartAnchorType: string = ""
	EndAnchorType: string = ""
	StartOrientation: string = ""
	StartRatio: number = 0
	EndOrientation: string = ""
	EndRatio: number = 0
	CornerOffsetRatio: number = 0
	CornerRadius: number = 0
	HasEndArrow: boolean = false
	EndArrowSize: number = 0
	EndArrowOffset: number = 0
	HasStartArrow: boolean = false
	StartArrowSize: number = 0
	StartArrowOffset: number = 0
	Color: string = ""
	FillOpacity: number = 0
	Stroke: string = ""
	StrokeOpacity: number = 0
	StrokeWidth: number = 0
	StrokeDashArray: string = ""
	StrokeDashArrayWhenSelected: string = ""
	Transform: string = ""
	IsHighlighted: boolean = false
	IsFocused: boolean = false
	MouseX: number = 0
	MouseY: number = 0
	MouseEventKey: string = ""

	// insertion point for pointers and slices of pointers declarations
	Start?: Rect

	End?: Rect

	TextAtArrowStart: Array<LinkAnchoredText> = []
	TextAtArrowEnd: Array<LinkAnchoredText> = []
	TextAtCorner: Array<LinkAnchoredText> = []
	PathAtArrowStart: Array<LinkAnchoredPath> = []
	PathAtArrowEnd: Array<LinkAnchoredPath> = []
	PathAtCorner: Array<LinkAnchoredPath> = []
	ControlPoints: Array<ControlPoint> = []
	MenuItems: Array<MenuItem> = []

	CreatedAt?: string
	DeletedAt?: string
}

export function CopyLinkToLinkAPI(link: Link, linkAPI: LinkAPI) {

	linkAPI.CreatedAt = link.CreatedAt
	linkAPI.DeletedAt = link.DeletedAt
	linkAPI.ID = link.ID

	// insertion point for basic fields copy operations
	linkAPI.Name = link.Name
	linkAPI.Type = link.Type
	linkAPI.IsBezierCurve = link.IsBezierCurve
	linkAPI.StartAnchorType = link.StartAnchorType
	linkAPI.EndAnchorType = link.EndAnchorType
	linkAPI.StartOrientation = link.StartOrientation
	linkAPI.StartRatio = link.StartRatio
	linkAPI.EndOrientation = link.EndOrientation
	linkAPI.EndRatio = link.EndRatio
	linkAPI.CornerOffsetRatio = link.CornerOffsetRatio
	linkAPI.CornerRadius = link.CornerRadius
	linkAPI.HasEndArrow = link.HasEndArrow
	linkAPI.EndArrowSize = link.EndArrowSize
	linkAPI.EndArrowOffset = link.EndArrowOffset
	linkAPI.HasStartArrow = link.HasStartArrow
	linkAPI.StartArrowSize = link.StartArrowSize
	linkAPI.StartArrowOffset = link.StartArrowOffset
	linkAPI.Color = link.Color
	linkAPI.FillOpacity = link.FillOpacity
	linkAPI.Stroke = link.Stroke
	linkAPI.StrokeOpacity = link.StrokeOpacity
	linkAPI.StrokeWidth = link.StrokeWidth
	linkAPI.StrokeDashArray = link.StrokeDashArray
	linkAPI.StrokeDashArrayWhenSelected = link.StrokeDashArrayWhenSelected
	linkAPI.Transform = link.Transform
	linkAPI.IsHighlighted = link.IsHighlighted
	linkAPI.IsFocused = link.IsFocused
	linkAPI.MouseX = link.MouseX
	linkAPI.MouseY = link.MouseY
	linkAPI.MouseEventKey = link.MouseEventKey

	// insertion point for pointer fields encoding
	linkAPI.LinkPointersEncoding.StartID.Valid = true
	if (link.Start != undefined) {
		linkAPI.LinkPointersEncoding.StartID.Int64 = link.Start.ID  
	} else {
		linkAPI.LinkPointersEncoding.StartID.Int64 = 0 		
	}

	linkAPI.LinkPointersEncoding.EndID.Valid = true
	if (link.End != undefined) {
		linkAPI.LinkPointersEncoding.EndID.Int64 = link.End.ID  
	} else {
		linkAPI.LinkPointersEncoding.EndID.Int64 = 0 		
	}


	// insertion point for slice of pointers fields encoding
	linkAPI.LinkPointersEncoding.TextAtArrowStart = []
	for (let _linkanchoredtext of link.TextAtArrowStart) {
		linkAPI.LinkPointersEncoding.TextAtArrowStart.push(_linkanchoredtext.ID)
	}

	linkAPI.LinkPointersEncoding.TextAtArrowEnd = []
	for (let _linkanchoredtext of link.TextAtArrowEnd) {
		linkAPI.LinkPointersEncoding.TextAtArrowEnd.push(_linkanchoredtext.ID)
	}

	linkAPI.LinkPointersEncoding.TextAtCorner = []
	for (let _linkanchoredtext of link.TextAtCorner) {
		linkAPI.LinkPointersEncoding.TextAtCorner.push(_linkanchoredtext.ID)
	}

	linkAPI.LinkPointersEncoding.PathAtArrowStart = []
	for (let _linkanchoredpath of link.PathAtArrowStart) {
		linkAPI.LinkPointersEncoding.PathAtArrowStart.push(_linkanchoredpath.ID)
	}

	linkAPI.LinkPointersEncoding.PathAtArrowEnd = []
	for (let _linkanchoredpath of link.PathAtArrowEnd) {
		linkAPI.LinkPointersEncoding.PathAtArrowEnd.push(_linkanchoredpath.ID)
	}

	linkAPI.LinkPointersEncoding.PathAtCorner = []
	for (let _linkanchoredpath of link.PathAtCorner) {
		linkAPI.LinkPointersEncoding.PathAtCorner.push(_linkanchoredpath.ID)
	}

	linkAPI.LinkPointersEncoding.ControlPoints = []
	for (let _controlpoint of link.ControlPoints) {
		linkAPI.LinkPointersEncoding.ControlPoints.push(_controlpoint.ID)
	}

	linkAPI.LinkPointersEncoding.MenuItems = []
	for (let _menuitem of link.MenuItems) {
		linkAPI.LinkPointersEncoding.MenuItems.push(_menuitem.ID)
	}

}

// CopyLinkAPIToLink update basic, pointers and slice of pointers fields of link
// from respectively the basic fields and encoded fields of pointers and slices of pointers of linkAPI
// this function uses frontRepo.map_ID_<structname> to decode the encoded fields
// a condition is that those maps has to be initialized before
export function CopyLinkAPIToLink(linkAPI: LinkAPI, link: Link, frontRepo: FrontRepo) {

	link.CreatedAt = linkAPI.CreatedAt
	link.DeletedAt = linkAPI.DeletedAt
	link.ID = linkAPI.ID

	// insertion point for basic fields copy operations
	link.Name = linkAPI.Name
	link.Type = linkAPI.Type
	link.IsBezierCurve = linkAPI.IsBezierCurve
	link.StartAnchorType = linkAPI.StartAnchorType
	link.EndAnchorType = linkAPI.EndAnchorType
	link.StartOrientation = linkAPI.StartOrientation
	link.StartRatio = linkAPI.StartRatio
	link.EndOrientation = linkAPI.EndOrientation
	link.EndRatio = linkAPI.EndRatio
	link.CornerOffsetRatio = linkAPI.CornerOffsetRatio
	link.CornerRadius = linkAPI.CornerRadius
	link.HasEndArrow = linkAPI.HasEndArrow
	link.EndArrowSize = linkAPI.EndArrowSize
	link.EndArrowOffset = linkAPI.EndArrowOffset
	link.HasStartArrow = linkAPI.HasStartArrow
	link.StartArrowSize = linkAPI.StartArrowSize
	link.StartArrowOffset = linkAPI.StartArrowOffset
	link.Color = linkAPI.Color
	link.FillOpacity = linkAPI.FillOpacity
	link.Stroke = linkAPI.Stroke
	link.StrokeOpacity = linkAPI.StrokeOpacity
	link.StrokeWidth = linkAPI.StrokeWidth
	link.StrokeDashArray = linkAPI.StrokeDashArray
	link.StrokeDashArrayWhenSelected = linkAPI.StrokeDashArrayWhenSelected
	link.Transform = linkAPI.Transform
	link.IsHighlighted = linkAPI.IsHighlighted
	link.IsFocused = linkAPI.IsFocused
	link.MouseX = linkAPI.MouseX
	link.MouseY = linkAPI.MouseY
	link.MouseEventKey = linkAPI.MouseEventKey

	// insertion point for pointer fields encoding
	link.Start = frontRepo.map_ID_Rect.get(linkAPI.LinkPointersEncoding.StartID.Int64)
	link.End = frontRepo.map_ID_Rect.get(linkAPI.LinkPointersEncoding.EndID.Int64)

	// insertion point for slice of pointers fields encoding
	if (!Array.isArray(linkAPI.LinkPointersEncoding.TextAtArrowStart)) {
		console.error('Rects is not an array:', linkAPI.LinkPointersEncoding.TextAtArrowStart);
		return;
	}

	link.TextAtArrowStart = new Array<LinkAnchoredText>()
	for (let _id of linkAPI.LinkPointersEncoding.TextAtArrowStart) {
		let _linkanchoredtext = frontRepo.map_ID_LinkAnchoredText.get(_id)
		if (_linkanchoredtext != undefined) {
			link.TextAtArrowStart.push(_linkanchoredtext!)
		}
	}
	if (!Array.isArray(linkAPI.LinkPointersEncoding.TextAtArrowEnd)) {
		console.error('Rects is not an array:', linkAPI.LinkPointersEncoding.TextAtArrowEnd);
		return;
	}

	link.TextAtArrowEnd = new Array<LinkAnchoredText>()
	for (let _id of linkAPI.LinkPointersEncoding.TextAtArrowEnd) {
		let _linkanchoredtext = frontRepo.map_ID_LinkAnchoredText.get(_id)
		if (_linkanchoredtext != undefined) {
			link.TextAtArrowEnd.push(_linkanchoredtext!)
		}
	}
	if (!Array.isArray(linkAPI.LinkPointersEncoding.TextAtCorner)) {
		console.error('Rects is not an array:', linkAPI.LinkPointersEncoding.TextAtCorner);
		return;
	}

	link.TextAtCorner = new Array<LinkAnchoredText>()
	for (let _id of linkAPI.LinkPointersEncoding.TextAtCorner) {
		let _linkanchoredtext = frontRepo.map_ID_LinkAnchoredText.get(_id)
		if (_linkanchoredtext != undefined) {
			link.TextAtCorner.push(_linkanchoredtext!)
		}
	}
	if (!Array.isArray(linkAPI.LinkPointersEncoding.PathAtArrowStart)) {
		console.error('Rects is not an array:', linkAPI.LinkPointersEncoding.PathAtArrowStart);
		return;
	}

	link.PathAtArrowStart = new Array<LinkAnchoredPath>()
	for (let _id of linkAPI.LinkPointersEncoding.PathAtArrowStart) {
		let _linkanchoredpath = frontRepo.map_ID_LinkAnchoredPath.get(_id)
		if (_linkanchoredpath != undefined) {
			link.PathAtArrowStart.push(_linkanchoredpath!)
		}
	}
	if (!Array.isArray(linkAPI.LinkPointersEncoding.PathAtArrowEnd)) {
		console.error('Rects is not an array:', linkAPI.LinkPointersEncoding.PathAtArrowEnd);
		return;
	}

	link.PathAtArrowEnd = new Array<LinkAnchoredPath>()
	for (let _id of linkAPI.LinkPointersEncoding.PathAtArrowEnd) {
		let _linkanchoredpath = frontRepo.map_ID_LinkAnchoredPath.get(_id)
		if (_linkanchoredpath != undefined) {
			link.PathAtArrowEnd.push(_linkanchoredpath!)
		}
	}
	if (!Array.isArray(linkAPI.LinkPointersEncoding.PathAtCorner)) {
		console.error('Rects is not an array:', linkAPI.LinkPointersEncoding.PathAtCorner);
		return;
	}

	link.PathAtCorner = new Array<LinkAnchoredPath>()
	for (let _id of linkAPI.LinkPointersEncoding.PathAtCorner) {
		let _linkanchoredpath = frontRepo.map_ID_LinkAnchoredPath.get(_id)
		if (_linkanchoredpath != undefined) {
			link.PathAtCorner.push(_linkanchoredpath!)
		}
	}
	if (!Array.isArray(linkAPI.LinkPointersEncoding.ControlPoints)) {
		console.error('Rects is not an array:', linkAPI.LinkPointersEncoding.ControlPoints);
		return;
	}

	link.ControlPoints = new Array<ControlPoint>()
	for (let _id of linkAPI.LinkPointersEncoding.ControlPoints) {
		let _controlpoint = frontRepo.map_ID_ControlPoint.get(_id)
		if (_controlpoint != undefined) {
			link.ControlPoints.push(_controlpoint!)
		}
	}
	if (!Array.isArray(linkAPI.LinkPointersEncoding.MenuItems)) {
		console.error('Rects is not an array:', linkAPI.LinkPointersEncoding.MenuItems);
		return;
	}

	link.MenuItems = new Array<MenuItem>()
	for (let _id of linkAPI.LinkPointersEncoding.MenuItems) {
		let _menuitem = frontRepo.map_ID_MenuItem.get(_id)
		if (_menuitem != undefined) {
			link.MenuItems.push(_menuitem!)
		}
	}
}
