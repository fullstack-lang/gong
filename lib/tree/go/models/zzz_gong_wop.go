// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type Button_WOP struct {
	// insertion point

	Name string

	Icon string

	IsDisabled bool

	HasToolTip bool

	ToolTipText string

	ToolTipPosition ToolTipPositionEnum

	ClientOnX float64

	ClientOnY float64
}

func (from *Button) GongCopyBasicFields(to *Button) {
	// insertion point
	to.Name = from.Name
	to.Icon = from.Icon
	to.IsDisabled = from.IsDisabled
	to.HasToolTip = from.HasToolTip
	to.ToolTipText = from.ToolTipText
	to.ToolTipPosition = from.ToolTipPosition
	to.ClientOnX = from.ClientOnX
	to.ClientOnY = from.ClientOnY
}

type Menu_WOP struct {
	// insertion point

	Name string
}

func (from *Menu) GongCopyBasicFields(to *Menu) {
	// insertion point
	to.Name = from.Name
}

type Node_WOP struct {
	// insertion point

	Name string

	IsWithPrefix bool

	Prefix string

	FontStyle FontStyleEnum

	BackgroundColor string

	IsFocused bool

	IsExpanded bool

	HasCheckboxButton bool

	IsChecked bool

	IsCheckboxDisabled bool

	CheckboxHasToolTip bool

	CheckboxToolTipText string

	CheckboxToolTipPosition ToolTipPositionEnum

	HasSecondCheckboxButton bool

	IsSecondCheckboxChecked bool

	IsSecondCheckboxDisabled bool

	SecondCheckboxHasToolTip bool

	SecondCheckboxToolTipText string

	SecondCheckboxToolTipPosition ToolTipPositionEnum

	TextAfterSecondCheckbox string

	HasToolTip bool

	ToolTipText string

	ToolTipPosition ToolTipPositionEnum

	ClientOnY float64

	IsInEditMode bool

	IsNodeClickable bool

	IsWithPreceedingIcon bool

	PreceedingIcon string
}

func (from *Node) GongCopyBasicFields(to *Node) {
	// insertion point
	to.Name = from.Name
	to.IsWithPrefix = from.IsWithPrefix
	to.Prefix = from.Prefix
	to.FontStyle = from.FontStyle
	to.BackgroundColor = from.BackgroundColor
	to.IsFocused = from.IsFocused
	to.IsExpanded = from.IsExpanded
	to.HasCheckboxButton = from.HasCheckboxButton
	to.IsChecked = from.IsChecked
	to.IsCheckboxDisabled = from.IsCheckboxDisabled
	to.CheckboxHasToolTip = from.CheckboxHasToolTip
	to.CheckboxToolTipText = from.CheckboxToolTipText
	to.CheckboxToolTipPosition = from.CheckboxToolTipPosition
	to.HasSecondCheckboxButton = from.HasSecondCheckboxButton
	to.IsSecondCheckboxChecked = from.IsSecondCheckboxChecked
	to.IsSecondCheckboxDisabled = from.IsSecondCheckboxDisabled
	to.SecondCheckboxHasToolTip = from.SecondCheckboxHasToolTip
	to.SecondCheckboxToolTipText = from.SecondCheckboxToolTipText
	to.SecondCheckboxToolTipPosition = from.SecondCheckboxToolTipPosition
	to.TextAfterSecondCheckbox = from.TextAfterSecondCheckbox
	to.HasToolTip = from.HasToolTip
	to.ToolTipText = from.ToolTipText
	to.ToolTipPosition = from.ToolTipPosition
	to.ClientOnY = from.ClientOnY
	to.IsInEditMode = from.IsInEditMode
	to.IsNodeClickable = from.IsNodeClickable
	to.IsWithPreceedingIcon = from.IsWithPreceedingIcon
	to.PreceedingIcon = from.PreceedingIcon
}

type SVGIcon_WOP struct {
	// insertion point

	Name string

	SVG string
}

func (from *SVGIcon) GongCopyBasicFields(to *SVGIcon) {
	// insertion point
	*to = *from
}

type Tree_WOP struct {
	// insertion point

	Name string

	HaveSearch bool
}

func (from *Tree) GongCopyBasicFields(to *Tree) {
	// insertion point
	to.Name = from.Name
	to.HaveSearch = from.HaveSearch
}

// end of insertion point
