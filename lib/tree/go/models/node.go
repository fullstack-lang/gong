package models

// Node is a node in the tree for selecting items to display
// Node implements the visual artifacts of a node (the name, the buttons, the checkbocks, ...)
// The font end read the fields of the node and display the node accordingly
//
// when a user interacts with a node in front, it propagates the action to the back end and
// it is propagated to the [Impl] implementation.
// Conversly, the implementation can set the configuration of the node
type Node struct {
	Name string

	IsWithPrefix bool
	Prefix       string

	FontStyle FontStyleEnum

	// Impl is the pointer to the implementation of the node in the models of interest
	// Deprecated, Uses OnUpdate instead
	Impl NodeImplInterface

	// OnUpdate is a callback called each time a node is modified from the front
	// Deprecated
	OnUpdate func(stage *Stage, stagedNode, frontNode *Node)

	OnClick                          func(frontNode *Node)
	OnIsExpandedChange               func(isExpanded bool)
	OnIsCheckedChanged               func(isChecked bool)
	OnIsSecondCheckboxCheckedChanged func(isChecked bool)
	OnNameChange                     func(newName string)

	// BackgroundColor, if zero value will have the color to default, therwise, the node
	// will have this color
	BackgroundColor string

	// IsFocused requests the frontend tree to scroll this node into vertical center
	// and display a focus accent indicator.
	IsFocused bool

	IsExpanded bool

	// fields related to the selection of the node by a check box
	HasCheckboxButton  bool
	IsChecked          bool
	IsCheckboxDisabled bool

	CheckboxHasToolTip      bool
	CheckboxToolTipText     string
	CheckboxToolTipPosition ToolTipPositionEnum

	// fields related to the selection of the node by a check box
	HasSecondCheckboxButton       bool
	IsSecondCheckboxChecked       bool
	IsSecondCheckboxDisabled      bool
	SecondCheckboxHasToolTip      bool
	SecondCheckboxToolTipText     string
	SecondCheckboxToolTipPosition ToolTipPositionEnum
	TextAfterSecondCheckbox       string

	HasToolTip      bool
	ToolTipText     string
	ToolTipPosition ToolTipPositionEnum

	ClientOnY float64

	// in case the user wants to change the name of the node
	IsInEditMode bool

	// when the user hover on the node, it can click
	IsNodeClickable bool

	// IsWithPreceedingIcon indicates if the node have an icon preceeding the name
	IsWithPreceedingIcon bool

	// PreceedingIcon is the angular material name if [models.IsWithPreceedingIcon] is true
	PreceedingIcon string

	PreceedingSVGIcon *SVGIcon

	Children []*Node

	Buttons []*Button

	Menu *Menu
}

// OnAfterUpdate, notice that node == stagedNode
func (node *Node) OnAfterUpdate(stage *Stage, _, frontNode *Node) {

	node.ClientOnY = frontNode.ClientOnY

	if frontNode.IsExpanded != node.IsExpanded && node.OnIsExpandedChange != nil {
		node.IsExpanded = frontNode.IsExpanded // update staged node to avoid stale comparisons on next update
		node.OnIsExpandedChange(frontNode.IsExpanded)
		return
	}
	if frontNode.IsChecked != node.IsChecked && node.OnIsCheckedChanged != nil {
		node.IsChecked = frontNode.IsChecked // update staged node to avoid stale comparisons on next update
		node.OnIsCheckedChanged(frontNode.IsChecked)
		return
	}
	if frontNode.IsSecondCheckboxChecked != node.IsSecondCheckboxChecked && node.OnIsSecondCheckboxCheckedChanged != nil {
		node.IsSecondCheckboxChecked = frontNode.IsSecondCheckboxChecked // update staged node to avoid stale comparisons on next update
		node.OnIsSecondCheckboxCheckedChanged(frontNode.IsSecondCheckboxChecked)
		return
	}
	if frontNode.Name != node.Name && node.OnNameChange != nil {
		node.Name = frontNode.Name // update staged node to avoid stale comparisons on next update
		node.OnNameChange(frontNode.Name)
		return
	}

	if node.Impl != nil {
		node.Impl.OnAfterUpdate(stage, node, frontNode)
	}
	if node.OnUpdate != nil {
		node.OnUpdate(stage, node, frontNode)
	}
	if node.OnClick != nil {
		node.OnClick(frontNode)
	}
}
