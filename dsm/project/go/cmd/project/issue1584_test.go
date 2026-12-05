package main

import (
	"testing"

	"github.com/fullstack-lang/gong/dsm/project/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/project/go/models"
	tree_models "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestIssue1584_AddResourceToSubLibraryAndClickField(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_issue_1584", "", "", true, false, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
		"",
	)
	stage := stack.Stage
	treeStage := stager.GetTreeStage()

	rootLib := stager.GetRootLibrary()
	rootLib.Name = "RootLib"
	rootLib.IsExpanded = true

	// Create a sub-library with a set of products, matching the issue sequence
	subLib := (&models.Library{
		Name:       "SubLib",
		IsExpanded: true,
	}).Stage(stage)
	rootLib.SubLibraries = append(rootLib.SubLibraries, subLib)

	p1 := (&models.Product{Name: "Prod A"}).Stage(stage)
	p2 := (&models.Product{Name: "Prod B"}).Stage(stage)
	subLib.RootProducts = []*models.Product{p1, p2}
	stage.Commit()

	// Locate SubLib's tree node and invoke "Add Resource" from its menu (library node, NOT diagram node)
	var subLibNode *tree_models.Node
	for node := range *treeStage.GetInstancesSet[*tree_models.Node]() {
		if node.Name == "SubLib" && node.Menu != nil {
			subLibNode = node
			break
		}
	}
	if subLibNode == nil {
		t.Fatal("expected to find SubLib node in tree")
	}

	var addResourceBtn *tree_models.Button
	for _, btn := range subLibNode.Menu.Buttons {
		if btn.Name == "Add Resource" {
			addResourceBtn = btn
			break
		}
	}
	if addResourceBtn == nil || addResourceBtn.OnClick == nil {
		t.Fatal("expected 'Add Resource' button in SubLib node menu")
	}

	addResourceBtn.OnClick()

	// Find the blank rename field node for the newly created Resource under SubLib's diagram -> "Ressources"
	var blankResourceNode *tree_models.Node
	for node := range *treeStage.GetInstancesSet[*tree_models.Node]() {
		if node.Name == "Ressources" {
			for _, child := range node.Children {
				if child.Name == "" && child.IsInEditMode {
					blankResourceNode = child
					break
				}
			}
		}
	}
	if blankResourceNode == nil {
		t.Fatal("expected blank Resource node in edit mode under 'Ressources'")
	}
	if blankResourceNode.IsChecked {
		t.Fatal("Resource added from library node should not be checked in diagram")
	}

	// Simulate clicking inside the blank field (frontend onNodeClick -> Node.OnAfterUpdate -> node.OnClick).
	// Before the fix, this panicked with a nil-pointer dereference in fillUpShapeAppearanceForm
	// because shapesMap[resource] returned a typed-nil (*ResourceShape)(nil).
	frontClickNode := *blankResourceNode
	blankResourceNode.OnAfterUpdate(treeStage, blankResourceNode, &frontClickNode)

	// Simulate typing a name and confirming rename
	frontRenameNode := *blankResourceNode
	frontRenameNode.Name = "Backend Engineer"
	frontRenameNode.IsInEditMode = false
	blankResourceNode.OnAfterUpdate(treeStage, blankResourceNode, &frontRenameNode)

	if len(subLib.RootResources) != 1 {
		t.Fatalf("expected 1 Resource in subLib.RootResources, got %d", len(subLib.RootResources))
	}
	createdRes := subLib.RootResources[0]
	if createdRes.Name != "Backend Engineer" {
		t.Errorf("expected renamed Resource to be %q, got %q", "Backend Engineer", createdRes.Name)
	}
	if createdRes.GetOwningLibrary() != subLib {
		t.Errorf("expected Resource owningLibrary to be SubLib, got %v", createdRes.GetOwningLibrary())
	}

	// Also verify clicking an unchecked TaskGroup node (setCallbacksElementInDiagramWithoutLink path)
	var addTaskGroupBtn *tree_models.Button
	for node := range *treeStage.GetInstancesSet[*tree_models.Node]() {
		if node.Name == "SubLib" && node.Menu != nil {
			for _, btn := range node.Menu.Buttons {
				if btn.Name == "Add Task Group" {
					addTaskGroupBtn = btn
					break
				}
			}
		}
	}
	if addTaskGroupBtn == nil || addTaskGroupBtn.OnClick == nil {
		t.Fatal("expected 'Add Task Group' button in SubLib node menu")
	}
	addTaskGroupBtn.OnClick()

	var blankTaskGroupNode *tree_models.Node
	for node := range *treeStage.GetInstancesSet[*tree_models.Node]() {
		if node.Name == "TaskGroups" {
			for _, child := range node.Children {
				if child.Name == "" && child.IsInEditMode {
					blankTaskGroupNode = child
					break
				}
			}
		}
	}
	if blankTaskGroupNode == nil {
		t.Fatal("expected blank TaskGroup node in edit mode under 'TaskGroups'")
	}
	frontTGClick := *blankTaskGroupNode
	blankTaskGroupNode.OnAfterUpdate(treeStage, blankTaskGroupNode, &frontTGClick)

	// Verify "Assign Task" on a Resource in SubLib attaches ResourceTask to SubLib (not RootLib)
	var resTreeNode *tree_models.Node
	for node := range *treeStage.GetInstancesSet[*tree_models.Node]() {
		if node.Name == "Backend Engineer" && node.Menu != nil {
			resTreeNode = node
			break
		}
	}
	if resTreeNode == nil {
		t.Fatal("expected 'Backend Engineer' node in tree")
	}
	var assignTaskBtn *tree_models.Button
	for _, btn := range resTreeNode.Menu.Buttons {
		if btn.Name == "Assign Task" {
			assignTaskBtn = btn
			break
		}
	}
	if assignTaskBtn == nil || assignTaskBtn.OnClick == nil {
		t.Fatal("expected 'Assign Task' button in Resource node menu")
	}
	assignTaskBtn.OnClick()

	if len(subLib.ResourceTasks) != 1 {
		t.Errorf("expected 1 ResourceTask in SubLib.ResourceTasks, got %d (RootLib has %d)",
			len(subLib.ResourceTasks), len(rootLib.ResourceTasks))
	}

	// Defense-in-depth: typed-nil pointer passed directly to FillUpFormFromGongstruct must not panic
	var typedNilRes *models.Resource
	stack.Probe.FillUpFormFromGongstruct(typedNilRes, "Resource")
}
