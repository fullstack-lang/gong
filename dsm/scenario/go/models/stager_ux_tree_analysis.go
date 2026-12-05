package models

import (
	"slices"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	"github.com/fullstack-lang/maticons/maticons"
)

func (stager *Stager) treeAnalysis(analysis *Analysis, parentNode *tree.Node) {
	analysisNode := &tree.Node{
		Name:                 analysis.Name,
		IsWithPreceedingIcon: true,
		PreceedingIcon:       string(maticons.BUTTON_library_books),
		IsExpanded:           analysis.GetIsExpanded(),
		IsNodeClickable:      true,
		IsInEditMode:         analysis.GetIsInRenameMode(),
	}

	parentNode.Children = append(parentNode.Children, analysisNode)

	analysisNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&analysis.IsExpanded)
	analysisNode.OnClick = onNodeClicked(stager, analysis)
	analysisNode.OnNameChange = stager.onNameChange(analysis)
	addRenameButton(analysis, analysisNode, stager)

	//
	// Scenarios
	//
	scenariosNode := &tree.Node{
		Name:            "Scenarios",
		FontStyle:       tree.ITALIC,
		IsExpanded:      analysis.IsScenariosNodeExpanded,
		IsNodeClickable: true,
	}
	analysisNode.Children = append(analysisNode.Children, scenariosNode)
	scenariosNode.OnIsExpandedChange = stager.onIsExpandedChangeBool(&analysis.IsScenariosNodeExpanded)
	scenariosNode.OnClick = onNodeClicked(stager, analysis)

	confScenarios := ItemButtonConfiguration[
		Scenario, *Scenario,
		Analysis, *Analysis,
	]{
		parentNode:                         scenariosNode,
		sliceForNewAddedItem:               &analysis.Scenarios,
		isParentNodeExpandedByAddOperation: true,
		parentNodeExpansionType:            parentNodeExpansionTypeByBooleanValue,
		parentNodeExpansionBooleanValue:    &analysis.IsScenariosNodeExpanded,
	}
	itemAdderCallback := addCreateItemButton(stager, confScenarios)
	itemAdderCallback.OnBeforeCommit = func() {
		newScenario := itemAdderCallback.createdItem
		newScenario.IsExpanded = true
		newScenario.IsDiagramsNodeExpanded = true

		for d := range *stager.stage.GetInstancesSet[*Diagram]() {
			d.IsChecked = false
		}
		stager.enforceAtLeastOneDiagramPerScenario()
	}

	slices.SortFunc(analysis.Scenarios, GongCompareGongstructByName)
	for _, scenario := range analysis.Scenarios {
		stager.treeScenario(scenario, scenariosNode)
	}
}
