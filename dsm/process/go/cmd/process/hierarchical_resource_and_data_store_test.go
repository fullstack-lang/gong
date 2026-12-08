package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/process/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/process/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func hrFindAnchoredTextByContent(r *svg.Rect, content string) *svg.RectAnchoredText {
	if r == nil {
		return nil
	}
	for _, txt := range r.RectAnchoredTexts {
		if strings.TrimSpace(txt.Content) == content {
			return txt
		}
	}
	return nil
}

func hrHasResourceConnector(r *svg.Rect, resourceName string) bool {
	if r == nil {
		return false
	}
	wantName := resourceName + "_hierarchy_connector"
	for _, p := range r.RectAnchoredPaths {
		if p.Name == wantName {
			return p.StrokeOpacity == 1.0 && p.Color == "none" && !p.ScalePropotionnally
		}
	}
	return false
}

func TestIssue1593_HierarchicalResourceEndToEnd(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_hierarchical_resource_process", "", "", true, true, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
	)
	stage := stack.Stage
	rootLib := stager.GetRootLibrary()
	rootLib.Name = "RootLib"
	rootLib.IsResourcesNodeExpanded = true

	// 1. Build Resource hierarchy:
	//    ATS Directorate -> [ATC Unit -> [Tower Controller, Approach Controller], FIS Unit]
	//    plus an orphan Resource.
	//    Deliberately put ATC Unit in RootResources to verify strict-tree exclusivity removes it from RootResources.
	towerRes := (&models.Resource{Name: "Tower Controller", Acronym: "TWR"}).Stage(stage)
	approachRes := (&models.Resource{Name: "Approach Controller", Acronym: "APP"}).Stage(stage)
	atcUnit := (&models.Resource{
		Name:         "ATC Unit",
		Acronym:      "ATC",
		SubResources: []*models.Resource{towerRes, approachRes},
	}).Stage(stage)
	fisUnit := (&models.Resource{Name: "FIS Unit", Acronym: "FIS"}).Stage(stage)
	atsDir := (&models.Resource{
		Name:         "ATS Directorate",
		Acronym:      "ATS",
		SubResources: []*models.Resource{atcUnit, fisUnit},
	}).Stage(stage)
	orphanRes := (&models.Resource{Name: "Orphan Tool"}).Stage(stage)

	rootLib.RootResources = append(rootLib.RootResources, atsDir, atcUnit)

	// 2. Build Process, Participant, ExternalParticipant, and DiagramProcess
	proc := (&models.Process{Name: "Airspace Operations"}).Stage(stage)
	rootLib.RootProcesses = append(rootLib.RootProcesses, proc)

	participant := (&models.Participant{
		Name:      "Control Center",
		Resources: []*models.Resource{atsDir},
	}).Stage(stage)
	proc.Participants = append(proc.Participants, participant)

	extParticipant := (&models.ExternalParticipant{
		Name:      "Partner ANSP",
		Resources: []*models.Resource{atcUnit},
	}).Stage(stage)
	proc.ExternalParticipants = append(proc.ExternalParticipants, extParticipant)

	diag := (&models.DiagramProcess{
		Name:        "OpsDiag",
		IsChecked:   true,
		IsEditable_: true,
		Width:       1200,
		Height:      900,
	}).Stage(stage)
	proc.DiagramProcesss = append(proc.DiagramProcesss, diag)

	procShape := (&models.ProcessShape{
		Name:    "Airspace Operations",
		Process: proc,
		X:       50,
		Y:       50,
		Width:   700,
		Height:  500,
	}).Stage(stage)
	diag.Process_Shapes = append(diag.Process_Shapes, procShape)

	pShape := (&models.ParticipantShape{
		Name:        "Control Center",
		Participant: participant,
		RectShape:   models.RectShape{Width: 350, Height: 400},
	}).Stage(stage)
	diag.Participant_Shapes = append(diag.Participant_Shapes, pShape)

	epShape := (&models.ExternalParticipantShape{
		Name:                "Partner ANSP",
		ExternalParticipant: extParticipant,
		RectShape:           models.RectShape{X: 820, Y: 80, Width: 260, Height: 60},
		TailHeigth:          300,
	}).Stage(stage)
	diag.ExternalParticipant_Shapes = append(diag.ExternalParticipant_Shapes, epShape)

	stage.Commit()

	// Verify semantic enforcement:
	// - ATC Unit removed from RootResources because it is a SubResource of ATS Directorate
	// - Orphan Tool reattached to RootResources
	if slices.Contains(rootLib.RootResources, atcUnit) {
		t.Fatalf("expected sub-resource ATC Unit to be removed from RootResources")
	}
	if !slices.Contains(rootLib.RootResources, atsDir) || !slices.Contains(rootLib.RootResources, orphanRes) {
		t.Fatalf("expected ATS Directorate and Orphan Tool in RootResources, got %v", rootLib.RootResources)
	}

	// Verify strict-tree enforcement: self-loop, cycle, duplicate, and multi-parent are broken
	fisUnit.SubResources = append(fisUnit.SubResources, fisUnit)         // self-loop
	towerRes.SubResources = append(towerRes.SubResources, atsDir)        // cycle Tower -> ATS Directorate
	atsDir.SubResources = append(atsDir.SubResources, atcUnit)           // duplicate child
	fisUnit.SubResources = append(fisUnit.SubResources, approachRes)     // second parent (ATC Unit already owns Approach)
	stage.Commit()

	if len(fisUnit.SubResources) != 0 {
		t.Fatalf("expected self-loop and second-parent edge removed from FIS Unit.SubResources, got %v", fisUnit.SubResources)
	}
	if len(towerRes.SubResources) != 0 {
		t.Fatalf("expected cycle edge removed from Tower Controller.SubResources, got %v", towerRes.SubResources)
	}
	if len(atsDir.SubResources) != 2 {
		t.Fatalf("expected duplicate ATC Unit removed from ATS Directorate.SubResources (len 2), got %d", len(atsDir.SubResources))
	}
	if !slices.Contains(atcUnit.SubResources, approachRes) {
		t.Fatalf("expected Approach Controller to remain under its first parent ATC Unit")
	}

	// 3. Verify Library UX tree shows hierarchy and "Add SubResource" creates a child Resource
	trees := stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	if len(trees) == 0 {
		t.Fatalf("expected UX tree to be populated")
	}
	atsLibNode := findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Resources", "ATS Directorate")
	if atsLibNode == nil {
		t.Fatalf("expected ATS Directorate under RootLib -> Resources")
	}
	if !atsLibNode.IsWithPrefix || !strings.Contains(atsLibNode.Prefix, "ATS /") {
		t.Fatalf("expected acronym prefix 'ATS /' on ATS Directorate tree node, got %q", atsLibNode.Prefix)
	}
	towerLibNode := findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Resources", "ATS Directorate", "Sub Resources", "ATC Unit", "Sub Resources", "Tower Controller")
	if towerLibNode == nil {
		t.Fatalf("expected Tower Controller nested under Sub Resources hierarchy in Library tree")
	}

	fisLibNode := findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Resources", "ATS Directorate", "Sub Resources", "FIS Unit")
	if fisLibNode == nil {
		t.Fatalf("expected FIS Unit under ATS Directorate -> Sub Resources")
	}
	addSubResBtn := findMenuButton(fisLibNode, "Add SubResource")
	if addSubResBtn == nil {
		t.Fatalf("expected Add SubResource button on FIS Unit menu")
	}
	addSubResBtn.OnClick()
	if len(fisUnit.SubResources) != 1 || !fisUnit.IsSubResourcesNodeExpanded {
		t.Fatalf("expected 1 new SubResource under FIS Unit and IsSubResourcesNodeExpanded=true, got len=%d expanded=%v",
			len(fisUnit.SubResources), fisUnit.IsSubResourcesNodeExpanded)
	}
	fisOperator := fisUnit.SubResources[0]
	fisOperator.Name = "FIS Operator"
	fisOperator.SetIsInRenameMode(false)
	stage.Commit()

	// 4. Diagram UX tree: check ATS Directorate, ATC Unit, Tower Controller, FIS Unit on Participant
	checkParticipantResource := func(pathFromAllocated ...string) {
		t.Helper()
		trees = stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
		fullPath := append([]string{"RootLib", "Processes", "Airspace Operations", "OpsDiag", "Participants", "Control Center", "Allocated Resources"}, pathFromAllocated...)
		targetNode := findTreeNodeByPath(trees[0].RootNodes, fullPath...)
		if targetNode == nil || !targetNode.HasCheckboxButton {
			t.Fatalf("expected checkable Resource node at path %v, got %v", fullPath, targetNode)
		}
		targetNode.OnIsCheckedChanged(!targetNode.IsChecked)
	}

	checkParticipantResource("ATS Directorate")
	checkParticipantResource("ATS Directorate", "ATC Unit")
	checkParticipantResource("ATS Directorate", "ATC Unit", "Tower Controller")
	checkParticipantResource("ATS Directorate", "FIS Unit")

	// Also check sub-resource Tower Controller directly on ExternalParticipant (without checking parent ATC Unit)
	trees = stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	extTowerNode := findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Processes", "Airspace Operations", "OpsDiag", "External Participants", "Partner ANSP", "Allocated Resources", "ATC Unit", "Tower Controller")
	if extTowerNode == nil || !extTowerNode.HasCheckboxButton {
		t.Fatalf("expected Tower Controller under Partner ANSP -> Allocated Resources -> ATC Unit")
	}
	extTowerNode.OnIsCheckedChanged(true)

	svgObj := stager.GetSvgObject()
	partRect := hdProcessFindRectByName(svgObj, "Control Center")
	extRect := hdProcessFindRectByName(svgObj, "Partner ANSP")
	if partRect == nil || extRect == nil {
		t.Fatalf("expected SVG rects for Control Center and Partner ANSP; got %v / %v", partRect, extRect)
	}

	atsTxt := hrFindAnchoredTextByContent(partRect, "ATS Directorate")
	atcTxt := hrFindAnchoredTextByContent(partRect, "ATC Unit")
	twrTxt := hrFindAnchoredTextByContent(partRect, "Tower Controller")
	fisTxt := hrFindAnchoredTextByContent(partRect, "FIS Unit")
	if atsTxt == nil || atcTxt == nil || twrTxt == nil || fisTxt == nil {
		t.Fatalf("expected anchored texts for ATS Directorate, ATC Unit, Tower Controller, FIS Unit; got %v %v %v %v",
			atsTxt, atcTxt, twrTxt, fisTxt)
	}
	if hrFindAnchoredTextByContent(partRect, "Approach Controller") != nil {
		t.Fatalf("did not expect unchecked Approach Controller in Participant SVG")
	}

	// Verify pre-order vertical stacking: ATS Directorate < ATC Unit < Tower Controller < FIS Unit
	if !(atsTxt.Y_Offset < atcTxt.Y_Offset && atcTxt.Y_Offset < twrTxt.Y_Offset && twrTxt.Y_Offset < fisTxt.Y_Offset) {
		t.Fatalf("expected pre-order Y_Offsets ATS(%.1f) < ATC(%.1f) < TWR(%.1f) < FIS(%.1f)",
			atsTxt.Y_Offset, atcTxt.Y_Offset, twrTxt.Y_Offset, fisTxt.Y_Offset)
	}

	// Verify 16px indentation per visible hierarchy level
	if math.Abs((atcTxt.X_Offset-atsTxt.X_Offset)-16.0) > 0.01 {
		t.Fatalf("expected ATC Unit indented 16px from ATS Directorate, got %.2f", atcTxt.X_Offset-atsTxt.X_Offset)
	}
	if math.Abs((twrTxt.X_Offset-atsTxt.X_Offset)-32.0) > 0.01 {
		t.Fatalf("expected Tower Controller indented 32px from ATS Directorate, got %.2f", twrTxt.X_Offset-atsTxt.X_Offset)
	}
	if math.Abs((fisTxt.X_Offset-atsTxt.X_Offset)-16.0) > 0.01 {
		t.Fatalf("expected FIS Unit indented 16px from ATS Directorate, got %.2f", fisTxt.X_Offset-atsTxt.X_Offset)
	}

	// Verify hierarchy connectors with StrokeOpacity == 1.0
	if hrHasResourceConnector(partRect, "ATS Directorate") {
		t.Fatalf("did not expect connector on root ATS Directorate")
	}
	if !hrHasResourceConnector(partRect, "ATC Unit") || !hrHasResourceConnector(partRect, "Tower Controller") || !hrHasResourceConnector(partRect, "FIS Unit") {
		t.Fatalf("expected hierarchy connectors on ATC Unit, Tower Controller, and FIS Unit")
	}

	// Verify sparse promotion on ExternalParticipant (ATC Unit unchecked, Tower Controller checked -> depth 0, no connector)
	extTwrTxt := hrFindAnchoredTextByContent(extRect, "Tower Controller")
	if extTwrTxt == nil || math.Abs(extTwrTxt.X_Offset-35.0) > 0.01 {
		t.Fatalf("expected sparse Tower Controller at depth-0 X_Offset=35 on Partner ANSP, got %+v", extTwrTxt)
	}
	if hrHasResourceConnector(extRect, "Tower Controller") {
		t.Fatalf("did not expect connector on promoted depth-0 Tower Controller on Partner ANSP")
	}

	// 5. Bulk display & remove via menu buttons on ATS Directorate in Diagram tree
	trees = stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	atsDiagNode := findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Processes", "Airspace Operations", "OpsDiag", "Participants", "Control Center", "Allocated Resources", "ATS Directorate")
	displayAllBtn := findMenuButton(atsDiagNode, "Display resource & sub-resources")
	if displayAllBtn == nil {
		t.Fatalf("expected 'Display resource & sub-resources' menu button on ATS Directorate")
	}
	displayAllBtn.OnClick()

	partResShapes := 0
	for _, ars := range diag.AllocatedResourceShapes {
		if ars.Participant == participant {
			partResShapes++
		}
	}
	if partResShapes != 6 {
		t.Fatalf("expected all 6 Resources in ATS Directorate hierarchy displayed on Control Center, got %d", partResShapes)
	}

	// 6. Probe form update on Participant.Resources preserves checked SubResource shapes
	//    and auto-adds a shape only for newly added top-level Orphan Tool.
	stack.Probe.FillUpFormFromGongstruct(participant, "Participant")
	formStage := stack.Probe.GetFormStage()
	fg := formStage.GetInstancesSorted[*form.FormGroup]()[0]
	setFormAssocSelection(t, stage, fg, "Resources", []*models.Resource{atsDir, orphanRes})
	formStage.Commit()
	fg.OnSave.OnSave()

	atsHierarchyShapes := 0
	foundOrphanShape := false
	for _, ars := range diag.AllocatedResourceShapes {
		if ars.Participant != participant {
			continue
		}
		if ars.Resource == orphanRes {
			foundOrphanShape = true
		} else {
			atsHierarchyShapes++
		}
	}
	if atsHierarchyShapes != 6 || !foundOrphanShape {
		t.Fatalf("expected 6 ATS hierarchy shapes preserved and Orphan Tool shape added, got ats=%d orphan=%v",
			atsHierarchyShapes, foundOrphanShape)
	}

	// 7. Website page generation includes Parent Resource and Sub Resources links
	atcPage := atcUnit.GeneratePage(stager)
	if !strings.Contains(atcPage.MardownContent, "**Parent Resource:** [ATS Directorate]") ||
		!strings.Contains(atcPage.MardownContent, "##### Sub Resources") ||
		!strings.Contains(atcPage.MardownContent, "[Tower Controller]") {
		t.Fatalf("expected Parent Resource and Sub Resources in ATC Unit website page, got:\n%s", atcPage.MardownContent)
	}

	// 8. Bulk remove via menu button removes all 6 ATS hierarchy shapes from Control Center
	trees = stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	atsDiagNode = findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Processes", "Airspace Operations", "OpsDiag", "Participants", "Control Center", "Allocated Resources", "ATS Directorate")
	removeAllBtn := findMenuButton(atsDiagNode, "Remove resource & sub-resources")
	if removeAllBtn == nil {
		t.Fatalf("expected 'Remove resource & sub-resources' menu button on ATS Directorate")
	}
	removeAllBtn.OnClick()

	for _, ars := range diag.AllocatedResourceShapes {
		if ars.Participant == participant && ars.Resource != orphanRes {
			t.Fatalf("expected ATS hierarchy shape %s removed after bulk remove", ars.Name)
		}
	}
}

func TestIssue1593_HierarchicalDataStoreEndToEnd(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_hierarchical_datastore_process", "", "", true, true, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
	)
	stage := stack.Stage
	rootLib := stager.GetRootLibrary()
	rootLib.Name = "RootLib"
	rootLib.IsDataStoresNodeExpanded = true

	// 1. Build DataStore hierarchy:
	//    Enterprise Data Platform -> [Operational DB -> [Flight Plans Table, Clearances Table], Archive Warehouse]
	//    plus an orphan DataStore.
	//    Put Operational DB in RootDataStores too to verify strict-tree exclusivity removes it from RootDataStores.
	fplData := (&models.Data{Name: "Flight Plan Record"}).Stage(stage)
	rootLib.RootDatas = append(rootLib.RootDatas, fplData)

	fplTable := (&models.DataStore{
		Name:    "Flight Plans Table",
		Acronym: "FPL_TBL",
		Datas:   []*models.Data{fplData},
	}).Stage(stage)
	clrTable := (&models.DataStore{Name: "Clearances Table"}).Stage(stage)
	opsDB := (&models.DataStore{
		Name:          "Operational DB",
		Acronym:       "OPS_DB",
		SubDataStores: []*models.DataStore{fplTable, clrTable},
	}).Stage(stage)
	archiveDW := (&models.DataStore{Name: "Archive Warehouse"}).Stage(stage)
	edp := (&models.DataStore{
		Name:          "Enterprise Data Platform",
		Acronym:       "EDP",
		SubDataStores: []*models.DataStore{opsDB, archiveDW},
	}).Stage(stage)
	orphanStore := (&models.DataStore{Name: "Orphan Cache"}).Stage(stage)

	rootLib.RootDataStores = append(rootLib.RootDataStores, edp, opsDB)

	proc := (&models.Process{Name: "Flight Management"}).Stage(stage)
	rootLib.RootProcesses = append(rootLib.RootProcesses, proc)

	diag := (&models.DiagramProcess{
		Name:                     "StorageDiag",
		IsChecked:                true,
		IsEditable_:              true,
		IsDataStoresNodeExpanded: true,
		Width:                    1200,
		Height:                   900,
	}).Stage(stage)
	proc.DiagramProcesss = append(proc.DiagramProcesss, diag)

	stage.Commit()

	// Verify semantic enforcement:
	// - Operational DB removed from RootDataStores because it is a SubDataStore of Enterprise Data Platform
	// - Orphan Cache reattached to RootDataStores
	if slices.Contains(rootLib.RootDataStores, opsDB) {
		t.Fatalf("expected sub-datastore Operational DB removed from RootDataStores")
	}
	if !slices.Contains(rootLib.RootDataStores, edp) || !slices.Contains(rootLib.RootDataStores, orphanStore) {
		t.Fatalf("expected Enterprise Data Platform and Orphan Cache in RootDataStores, got %v", rootLib.RootDataStores)
	}

	// Verify strict-tree enforcement: self-loop, cycle, duplicate, and multi-parent are broken
	archiveDW.SubDataStores = append(archiveDW.SubDataStores, archiveDW) // self-loop
	fplTable.SubDataStores = append(fplTable.SubDataStores, edp)         // cycle
	edp.SubDataStores = append(edp.SubDataStores, opsDB)                 // duplicate child
	archiveDW.SubDataStores = append(archiveDW.SubDataStores, clrTable)  // second parent
	stage.Commit()

	if len(archiveDW.SubDataStores) != 0 {
		t.Fatalf("expected self-loop and second-parent edge removed from Archive Warehouse.SubDataStores, got %v", archiveDW.SubDataStores)
	}
	if len(fplTable.SubDataStores) != 0 {
		t.Fatalf("expected cycle edge removed from Flight Plans Table.SubDataStores, got %v", fplTable.SubDataStores)
	}
	if len(edp.SubDataStores) != 2 {
		t.Fatalf("expected duplicate Operational DB removed from Enterprise Data Platform.SubDataStores (len 2), got %d", len(edp.SubDataStores))
	}
	if !slices.Contains(opsDB.SubDataStores, clrTable) {
		t.Fatalf("expected Clearances Table to remain under its first parent Operational DB")
	}

	// 2. Verify Library UX tree shows Sub Data Stores hierarchy and "Add SubDataStore" menu action
	trees := stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	fplTableLibNode := findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Data Stores", "Enterprise Data Platform", "Sub Data Stores", "Operational DB", "Sub Data Stores", "Flight Plans Table")
	if fplTableLibNode == nil {
		t.Fatalf("expected Flight Plans Table nested under Sub Data Stores hierarchy in Library tree")
	}

	archiveLibNode := findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Data Stores", "Enterprise Data Platform", "Sub Data Stores", "Archive Warehouse")
	if archiveLibNode == nil {
		t.Fatalf("expected Archive Warehouse under Enterprise Data Platform -> Sub Data Stores")
	}
	addSubDSBtn := findMenuButton(archiveLibNode, "Add SubDataStore")
	if addSubDSBtn == nil {
		t.Fatalf("expected Add SubDataStore menu button on Archive Warehouse in Library tree")
	}
	addSubDSBtn.OnClick()
	if len(archiveDW.SubDataStores) != 1 || !archiveDW.IsSubDataStoresNodeExpanded {
		t.Fatalf("expected 1 new SubDataStore under Archive Warehouse and IsSubDataStoresNodeExpanded=true")
	}
	coldPartition := archiveDW.SubDataStores[0]
	coldPartition.Name = "Cold Partition"
	coldPartition.SetIsInRenameMode(false)
	stage.Commit()

	// 3. Verify Diagram UX tree:
	//    - Only top-level DataStores appear directly under StorageDiag -> Data Stores
	//    - SubDataStores appear nested under Sub Data Stores
	//    - Bulk display/remove creates and removes DataStoreShapes across the subtree
	trees = stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	diagDataStoresFolder := findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Processes", "Flight Management", "StorageDiag", "Data Stores")
	if diagDataStoresFolder == nil {
		t.Fatalf("expected Data Stores folder under StorageDiag")
	}
	for _, ch := range diagDataStoresFolder.Children {
		if ch.Name == "Operational DB" || ch.Name == "Flight Plans Table" {
			t.Fatalf("did not expect sub-datastore %q directly at top level of StorageDiag -> Data Stores", ch.Name)
		}
	}

	edpDiagNode := findTreeNodeByPath(diagDataStoresFolder.Children, "Enterprise Data Platform")
	if edpDiagNode == nil {
		t.Fatalf("expected Enterprise Data Platform under StorageDiag -> Data Stores")
	}
	displayAllDSBtn := findMenuButton(edpDiagNode, "Display data store & sub-data stores")
	if displayAllDSBtn == nil {
		t.Fatalf("expected 'Display data store & sub-data stores' menu button on Enterprise Data Platform")
	}
	displayAllDSBtn.OnClick()

	if len(diag.DataStore_Shapes) != 6 {
		t.Fatalf("expected all 6 DataStores in Enterprise Data Platform subtree to have DataStoreShapes, got %d", len(diag.DataStore_Shapes))
	}
	svgObj := stager.GetSvgObject()
	if hdProcessFindRectByName(svgObj, "Enterprise Data Platform") == nil ||
		hdProcessFindRectByName(svgObj, "Operational DB") == nil ||
		hdProcessFindRectByName(svgObj, "Flight Plans Table") == nil ||
		hdProcessFindRectByName(svgObj, "Cold Partition") == nil {
		t.Fatalf("expected BPMN cylinder SVG rects for parent and sub-datastores")
	}

	// 4. Website page generation includes Parent Data Store, Sub Data Stores, and Stored Data
	opsPage := opsDB.GeneratePage(stager)
	if !strings.Contains(opsPage.MardownContent, "**Parent Data Store:** [Enterprise Data Platform]") ||
		!strings.Contains(opsPage.MardownContent, "##### Sub Data Stores") ||
		!strings.Contains(opsPage.MardownContent, "[Flight Plans Table]") {
		t.Fatalf("expected Parent Data Store and Sub Data Stores in Operational DB website page, got:\n%s", opsPage.MardownContent)
	}
	fplPage := fplTable.GeneratePage(stager)
	if !strings.Contains(fplPage.MardownContent, "**Parent Data Store:** [Operational DB]") ||
		!strings.Contains(fplPage.MardownContent, "##### Stored Data") ||
		!strings.Contains(fplPage.MardownContent, "[Flight Plan Record]") {
		t.Fatalf("expected Parent Data Store and Stored Data in Flight Plans Table website page, got:\n%s", fplPage.MardownContent)
	}

	// 5. Bulk remove removes all 6 DataStoreShapes in Enterprise Data Platform subtree
	trees = stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	edpDiagNode = findTreeNodeByPath(trees[0].RootNodes, "RootLib", "Processes", "Flight Management", "StorageDiag", "Data Stores", "Enterprise Data Platform")
	removeAllDSBtn := findMenuButton(edpDiagNode, "Remove data store & sub-data stores")
	if removeAllDSBtn == nil {
		t.Fatalf("expected 'Remove data store & sub-data stores' menu button on Enterprise Data Platform")
	}
	removeAllDSBtn.OnClick()

	if len(diag.DataStore_Shapes) != 0 {
		t.Fatalf("expected 0 DataStore_Shapes after bulk remove, got %d", len(diag.DataStore_Shapes))
	}
}
