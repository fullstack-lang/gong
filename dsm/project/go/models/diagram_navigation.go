package models

import (
	"fmt"
	"slices"
	"strings"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	"github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func appendUniquePtr[T comparable](slice *[]T, item T) {
	var zero T
	if item == zero {
		return
	}
	if !slices.Contains(*slice, item) {
		*slice = append(*slice, item)
	}
}

func (d *Diagram) expandProductAncestors(product *Product) {
	if product == nil {
		return
	}
	d.IsPBSNodeExpanded = true
	for p := product.parentProduct; p != nil; p = p.parentProduct {
		appendUniquePtr(&d.ProductsWhoseNodeIsExpanded, p)
	}
}

func (d *Diagram) expandTaskAncestors(task *Task) {
	if task == nil {
		return
	}
	d.IsWBSNodeExpanded = true
	for t := task.parentTask; t != nil; t = t.parentTask {
		appendUniquePtr(&d.TasksWhoseNodeIsExpanded, t)
	}
}

func (d *Diagram) expandResourceAncestors(resource *Resource) {
	if resource == nil {
		return
	}
	d.IsResourcesNodeExpanded = true
	for r := resource.parentResource; r != nil; r = r.parentResource {
		appendUniquePtr(&d.ResourcesWhoseNodeIsExpanded, r)
	}
}

// RevealElementInTree expands the minimal folder and ancestor path under d
// so element (under canonical "" role or a secondary role) is visible in the tree.
func (d *Diagram) RevealElementInTree(stager *Stager, element AbstractType, role string) {
	if d == nil || element == nil {
		return
	}
	d.IsExpanded = true

	switch elem := element.(type) {
	case *Product:
		d.expandProductAncestors(elem)

	case *Task:
		if strings.HasPrefix(role, "taskgroup:") {
			tgName := strings.TrimPrefix(role, "taskgroup:")
			d.IsWBSNodeExpanded = true
			d.IsTaskGroupsNodeExpanded = true
			for _, tg := range stager.stage.GetInstancesSorted[*TaskGroup]() {
				if tg.Name == tgName {
					appendUniquePtr(&d.TaskGroupsWhoseNodeIsExpanded, tg)
				}
			}
			for t := elem.parentTask; t != nil; t = t.parentTask {
				appendUniquePtr(&d.TasksWhoseNodeIsExpanded, t)
			}
			return
		}
		if strings.HasPrefix(role, "resource:") {
			resName := strings.TrimPrefix(role, "resource:")
			for _, res := range stager.stage.GetInstancesSorted[*Resource]() {
				if res.Name == resName {
					d.expandResourceAncestors(res)
					appendUniquePtr(&d.ResourcesWhoseNodeIsExpanded, res)
					appendUniquePtr(&d.ResourcesWhoseTaskNodeIsExpanded, res)
				}
			}
			return
		}
		d.expandTaskAncestors(elem)

	case *TaskGroup:
		d.IsWBSNodeExpanded = true
		d.IsTaskGroupsNodeExpanded = true

	case *Resource:
		d.expandResourceAncestors(elem)

	case *Note:
		d.IsNotesNodeExpanded = true

	case *ResourceTask:
		if elem.Task != nil {
			d.expandTaskAncestors(elem.Task)
			appendUniquePtr(&d.TasksWhoseNodeIsExpanded, elem.Task)
			appendUniquePtr(&d.TasksWhoseResourceNodeIsExpanded, elem.Task)
		} else if elem.Resource != nil {
			d.expandResourceAncestors(elem.Resource)
			appendUniquePtr(&d.ResourcesWhoseNodeIsExpanded, elem.Resource)
			appendUniquePtr(&d.ResourcesWhoseTaskNodeIsExpanded, elem.Resource)
		}
	}
}

// RevealAssociationInTree expands the minimal folder and relation sub-folder under d
// so assocShape's corresponding node is visible in the tree.
func (d *Diagram) RevealAssociationInTree(stager *Stager, assocShape AssociationConcreteType) {
	if d == nil || assocShape == nil {
		return
	}
	d.IsExpanded = true

	switch s := assocShape.(type) {
	case *ProductCompositionShape:
		if s.Product != nil {
			d.expandProductAncestors(s.Product)
		}
	case *ProductReferenceShape:
		if s.Product != nil {
			d.expandProductAncestors(s.Product)
			appendUniquePtr(&d.ProductsWhoseNodeIsExpanded, s.Product)
		}
	case *TaskCompositionShape:
		if s.Task != nil {
			d.expandTaskAncestors(s.Task)
		}
	case *TaskInputShape:
		if s.Task != nil {
			d.expandTaskAncestors(s.Task)
			appendUniquePtr(&d.TasksWhoseNodeIsExpanded, s.Task)
			appendUniquePtr(&d.TasksWhoseInputNodeIsExpanded, s.Task)
		}
	case *TaskOutputShape:
		if s.Task != nil {
			d.expandTaskAncestors(s.Task)
			appendUniquePtr(&d.TasksWhoseNodeIsExpanded, s.Task)
			appendUniquePtr(&d.TasksWhoseOutputNodeIsExpanded, s.Task)
		}
	case *TaskPredecessorShape:
		if s.Task != nil {
			d.expandTaskAncestors(s.Task)
			appendUniquePtr(&d.TasksWhoseNodeIsExpanded, s.Task)
			appendUniquePtr(&d.TasksWhosePredecessorNodeIsExpanded, s.Task)
		}
	case *ResourceCompositionShape:
		if s.Resource != nil {
			d.expandResourceAncestors(s.Resource)
		}
	case *ResourceTaskShape:
		if s.ResourceTask != nil && s.ResourceTask.Task != nil {
			d.expandTaskAncestors(s.ResourceTask.Task)
			appendUniquePtr(&d.TasksWhoseNodeIsExpanded, s.ResourceTask.Task)
			appendUniquePtr(&d.TasksWhoseResourceNodeIsExpanded, s.ResourceTask.Task)
		}
	case *NoteProductShape:
		if s.Note != nil {
			d.IsNotesNodeExpanded = true
			appendUniquePtr(&d.NotesWhoseNodeIsExpanded, s.Note)
		}
	case *NoteTaskShape:
		if s.Note != nil {
			d.IsNotesNodeExpanded = true
			appendUniquePtr(&d.NotesWhoseNodeIsExpanded, s.Note)
		}
	case *NoteResourceShape:
		if s.Note != nil {
			d.IsNotesNodeExpanded = true
			appendUniquePtr(&d.NotesWhoseNodeIsExpanded, s.Note)
		}
	}
}

// SecondaryTreeRolesForElement lists non-canonical tree occurrences of element under d
// (such as TaskGroups or assigned Resources for a Task).
func (d *Diagram) SecondaryTreeRolesForElement(stager *Stager, element AbstractType) []TreeRoleTarget {
	var roles []TreeRoleTarget
	task, ok := element.(*Task)
	if !ok || task == nil {
		return nil
	}
	for _, tg := range task.TaskGroups {
		if tg == nil {
			continue
		}
		roles = append(roles, TreeRoleTarget{
			Role:  "taskgroup:" + tg.Name,
			Label: "TaskGroup: " + tg.Name,
			Icon:  string(buttons.BUTTON_folder_open),
		})
	}
	for _, rt := range task.resourceTasks {
		if rt == nil || rt.Resource == nil {
			continue
		}
		roles = append(roles, TreeRoleTarget{
			Role:  "resource:" + rt.Resource.Name,
			Label: "Resource: " + rt.Resource.Name,
			Icon:  string(buttons.BUTTON_engineering),
		})
	}
	return roles
}

// CanLocateElementOnDiagram checks whether a checked element actually renders a visual shape on d.
func (d *Diagram) CanLocateElementOnDiagram(element AbstractType) (bool, string) {
	if d == nil || element == nil {
		return false, ""
	}
	if !d.IsTimeDiagram {
		if _, ok := element.(*TaskGroup); ok {
			return false, "TaskGroup swimlanes are only displayed when Time Diagram mode is enabled"
		}
	}
	if d.IsResourceContributionTimeDiagram() {
		if _, ok := element.(*TaskGroup); ok {
			return false, "TaskGroup swimlanes are only displayed on TaskGroup Time Diagrams"
		}
		if task, ok := element.(*Task); ok && task != nil {
			if d.map_Task_Rect != nil && d.map_Task_Rect[task] == nil {
				return false, "Task has no visible Resource contribution bar on this Resource Contribution Time Diagram"
			}
		}
		return true, ""
	}
	if d.IsTimeDiagram {
		if task, ok := element.(*Task); ok && task != nil {
			if d.map_Task_Rect != nil {
				if d.map_Task_Rect[task] == nil {
					return false, "Task is not assigned to any displayed TaskGroup lane on this Time Diagram"
				}
			}
		}
	}
	return true, ""
}

// wireAssociationNodeNavigation attaches highlight state and RMB/menu locate & jump actions
// to an association child node in the tree (e.g. Task In/Out/Predecessors/Resources, Product Type, Note links).
func wireAssociationNodeNavigation(
	stager *Stager,
	diagram *Diagram,
	node *tree.Node,
	assocShape GongstructIF,
	linkShape LinkShapeInterface,
	hasLinkOnDiagram bool,
	ownerElement AbstractType,
	targetElement AbstractType,
	targetElementHasShapeOnDiagram bool,
	secondaryRole string,
) {
	if stager == nil || diagram == nil || node == nil {
		return
	}

	if hasLinkOnDiagram && assocShape != nil {
		applyAssociationTreeNodeHighlight(stager, diagram, assocShape, node)
	}
	if secondaryRole != "" && targetElement != nil && node.BackgroundColor == "" {
		applyTreeNodeNavigationHighlight(stager, diagram, targetElement, secondaryRole, node)
	}

	if targetElement != nil {
		insertMenuButtonNearTop(node, &tree.Button{
			Name:            fmt.Sprintf("Show %q in tree", targetElement.GetName()),
			Icon:            string(buttons.BUTTON_account_tree),
			HasToolTip:      true,
			ToolTipText:     fmt.Sprintf("Jump to %q in the main hierarchy", targetElement.GetName()),
			ToolTipPosition: tree.Right,
			OnClick: func() {
				revealElementInTreeFromDiagram(stager, diagram, targetElement, nil, "")
			},
		})
	}

	if targetElement != nil && targetElementHasShapeOnDiagram {
		insertMenuButtonNearTop(node, &tree.Button{
			Name:            fmt.Sprintf("Locate %q on diagram", targetElement.GetName()),
			Icon:            string(buttons.BUTTON_my_location),
			HasToolTip:      true,
			ToolTipText:     fmt.Sprintf("Highlight %q on diagram", targetElement.GetName()),
			ToolTipPosition: tree.Right,
			OnClick: func() {
				if diagram.GetIsChecked() {
					locateElementOnCurrentDiagram(stager, targetElement, nil)
				} else {
					switchToDiagramAndLocateElement(stager, diagram, targetElement, nil)
				}
			},
		})
	}

	if hasLinkOnDiagram && assocShape != nil && linkShape != nil {
		btnLabel := "Locate link on diagram"
		btnIcon := string(buttons.BUTTON_center_focus_strong)
		if diagram.GetIsChecked() && linkShape.GetIsHidden() {
			btnLabel = "Unhide & locate link on diagram"
			btnIcon = string(buttons.BUTTON_visibility)
		} else if !diagram.GetIsChecked() {
			btnLabel = fmt.Sprintf("Locate link on diagram %q", diagram.GetName())
		}
		insertMenuButtonNearTop(node, &tree.Button{
			Name:            btnLabel,
			Icon:            btnIcon,
			HasToolTip:      true,
			ToolTipText:     "Highlight this link on the diagram",
			ToolTipPosition: tree.Right,
			OnClick: func() {
				locateAssociationOnDiagram(stager, diagram, assocShape, linkShape, ownerElement)
			},
		})
	}
}

// attachTimeDiagramTaskGroupLaneNavigation wires Sonar Halo and RMB context menu
// onto a Gantt Time Diagram swimlane header and full-width lane rect.
func attachTimeDiagramTaskGroupLaneNavigation(
	stager *Stager,
	diagram *Diagram,
	taskGroup *TaskGroup,
	taskGroupShape *TaskGroupShape,
	laneHeaderRect *svg.Rect,
	laneSVG *svg.Rect,
) {
	attachRectNavigationAndContextMenu(stager, diagram, taskGroup, taskGroupShape, laneHeaderRect)
	if laneSVG != nil && laneHeaderRect != nil {
		laneSVG.MenuItems = laneHeaderRect.MenuItems
		laneSVG.IsHighlighted = laneHeaderRect.IsHighlighted
	}
}

// attachTimeDiagramResourceLaneNavigation wires Sonar Halo and RMB context menu
// onto a Resource Contribution Time Diagram swimlane header and full-width lane rect.
func attachTimeDiagramResourceLaneNavigation(
	stager *Stager,
	diagram *Diagram,
	resource *Resource,
	resourceShape *ResourceShape,
	laneHeaderRect *svg.Rect,
	laneSVG *svg.Rect,
) {
	attachRectNavigationAndContextMenu(stager, diagram, resource, resourceShape, laneHeaderRect)
	if laneSVG != nil && laneHeaderRect != nil {
		laneSVG.MenuItems = laneHeaderRect.MenuItems
		laneSVG.IsHighlighted = laneHeaderRect.IsHighlighted
	}
}
