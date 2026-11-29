package models

import (
	"testing"

	gong "github.com/fullstack-lang/gong/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func findTreeNode(nodes []*tree.Node, name string) *tree.Node {
	for _, n := range nodes {
		if n.Name == name {
			return n
		}
		if found := findTreeNode(n.Children, name); found != nil {
			return found
		}
	}
	return nil
}

func TestInterfaceShapesAndLinksWorkflow(t *testing.T) {
	docStage := NewStage("test_doc_iface")
	treeStage := tree.NewStage("test_tree_iface")
	navStage := tree.NewStage("test_nav_iface")
	svgStage := svg.NewStage("test_svg_iface")
	formStage := form.NewStage("test_form_iface")
	gongStage := gong.NewStage("test_gong_iface")

	movement := (&gong.GongStruct{Name: "Movement"}).Stage(gongStage)
	artist := (&gong.GongStruct{Name: "Artist"}).Stage(gongStage)
	influence := (&gong.GongStruct{Name: "Influence"}).Stage(gongStage)

	mIsArt := (&gong.GongInterfaceMethod{Name: "IsArtElement", Signature: "IsArtElement()"}).Stage(gongStage)
	mGetName := (&gong.GongInterfaceMethod{Name: "GetName", Signature: "GetName() string"}).Stage(gongStage)
	artElement := (&gong.GongInterface{
		Name:                    "ArtElement",
		ImplementingGongStructs: []*gong.GongStruct{artist, movement},
		GongInterfaceMethods:    []*gong.GongInterfaceMethod{mIsArt, mGetName},
	}).Stage(gongStage)

	sourceField := (&gong.GongInterfaceField{
		Name:                    "Source",
		InterfaceName:           "ArtElement",
		GongInterface:           artElement,
		IsSlice:                 false,
		ImplementingGongStructs: []*gong.GongStruct{artist, movement},
	}).Stage(gongStage)
	influence.Fields = append(influence.Fields, sourceField)
	influence.GongInterfaceFields = append(influence.GongInterfaceFields, sourceField)

	classdiagram := (&Classdiagram{
		Name:                        "abstract syntax",
		ShowMultiplicity:            true,
		ShowLinkNames:               true,
		IsExpanded:                  true,
		NodeGongStructsIsExpanded:   true,
		NodeGongInterfacesIsExpanded: true,
	}).Stage(docStage)
	(&DiagramPackage{
		Name:                 "Pkg",
		SelectedClassdiagram: classdiagram,
		Classdiagrams:        []*Classdiagram{classdiagram},
	}).Stage(docStage)

	stager := initStager(docStage, treeStage, svgStage, gongStage, formStage, navStage, false, nil)
	stager.postInit()

	// Add Influence, Movement, and Artist structs via tree checkboxes
	for _, structName := range []string{"Influence", "Movement", "Artist"} {
		n := findTreeNode(stager.treeStage.GetInstancesSorted[*tree.Tree]()[0].RootNodes, structName)
		if n == nil {
			t.Fatalf("missing struct node %s", structName)
		}
		n.OnIsCheckedChanged(true)
	}

	// Before ArtElement is added, Influence.Source checkbox should be disabled
	infNode := findTreeNode(stager.treeStage.GetInstancesSorted[*tree.Tree]()[0].RootNodes, "Influence")
	srcNode := findTreeNode(infNode.Children, "Source")
	if srcNode == nil || !srcNode.IsCheckboxDisabled {
		t.Fatalf("expected Influence.Source checkbox to be disabled before ArtElement is in diagram")
	}

	// Add ArtElement interface via Gonginterfaces tree section
	ifaceCat := findTreeNode(stager.treeStage.GetInstancesSorted[*tree.Tree]()[0].RootNodes, "Gonginterfaces (0/1)")
	if ifaceCat == nil {
		t.Fatalf("missing 'Gonginterfaces (0/1)' category node in tree")
	}
	artNode := findTreeNode(ifaceCat.Children, "ArtElement")
	if artNode == nil {
		t.Fatalf("missing ArtElement node under Gonginterfaces")
	}
	artNode.OnIsCheckedChanged(true)

	if len(classdiagram.GongInterfaceShapes) != 1 {
		t.Fatalf("expected 1 GongInterfaceShape, got %d", len(classdiagram.GongInterfaceShapes))
	}

	// Now Influence.Source should be enabled; check it to create the association LinkShape
	infNode = findTreeNode(stager.treeStage.GetInstancesSorted[*tree.Tree]()[0].RootNodes, "Influence")
	srcNode = findTreeNode(infNode.Children, "Source")
	if srcNode == nil || srcNode.IsCheckboxDisabled {
		t.Fatalf("expected Influence.Source checkbox to be enabled once ArtElement is in diagram")
	}
	srcNode.OnIsCheckedChanged(true)

	// Check Movement (implements) from under ArtElement, and implements ArtElement from under Artist
	artNode = findTreeNode(stager.treeStage.GetInstancesSorted[*tree.Tree]()[0].RootNodes, "ArtElement")
	movImplNode := findTreeNode(artNode.Children, "Movement (implements)")
	if movImplNode == nil || movImplNode.IsCheckboxDisabled {
		t.Fatalf("expected enabled 'Movement (implements)' node under ArtElement")
	}
	movImplNode.OnIsCheckedChanged(true)

	artistNode := findTreeNode(stager.treeStage.GetInstancesSorted[*tree.Tree]()[0].RootNodes, "Artist")
	artistImplNode := findTreeNode(artistNode.Children, "implements ArtElement")
	if artistImplNode == nil || artistImplNode.IsCheckboxDisabled {
		t.Fatalf("expected enabled 'implements ArtElement' node under Artist")
	}
	artistImplNode.OnIsCheckedChanged(true)

	// Also check GetName() string method on ArtElement
	artNode = findTreeNode(stager.treeStage.GetInstancesSorted[*tree.Tree]()[0].RootNodes, "ArtElement")
	getNameNode := findTreeNode(artNode.Children, "GetName() string")
	if getNameNode == nil {
		t.Fatalf("expected 'GetName() string' method node under ArtElement")
	}
	getNameNode.OnIsCheckedChanged(true)

	// Verify SVG contains:
	// - «interface» rect for ArtElement
	// - Influence - to - ArtElement solid association link
	// - Movement - implements - ArtElement & Artist - implements - ArtElement dashed links
	var hasInterfaceRect, hasSourceLink, hasMovementImplLink, hasArtistImplLink bool
	for r := range *svgStage.GetInstancesSet[*svg.Rect]() {
		if r.Name == "ArtElement" {
			hasInterfaceRect = true
		}
	}
	for l := range *svgStage.GetInstancesSet[*svg.Link]() {
		switch l.Name {
		case "Influence - to - ArtElement":
			hasSourceLink = true
		case "Movement - implements - ArtElement":
			if l.StrokeDashArray == "6 4" {
				hasMovementImplLink = true
			}
		case "Artist - implements - ArtElement":
			if l.StrokeDashArray == "6 4" {
				hasArtistImplLink = true
			}
		}
	}
	if !hasInterfaceRect || !hasSourceLink || !hasMovementImplLink || !hasArtistImplLink {
		t.Fatalf("missing expected SVG elements: rect=%v sourceLink=%v movImpl=%v artistImpl=%v",
			hasInterfaceRect, hasSourceLink, hasMovementImplLink, hasArtistImplLink)
	}

	// Unchecking ArtElement removes interface shape, association LinkShapes, and ImplementsLinkShapes
	artNode = findTreeNode(stager.treeStage.GetInstancesSorted[*tree.Tree]()[0].RootNodes, "ArtElement")
	artNode.OnIsCheckedChanged(false)

	if len(classdiagram.GongInterfaceShapes) != 0 {
		t.Fatalf("expected 0 GongInterfaceShapes after unchecking ArtElement")
	}
	if len(*docStage.GetInstancesSet[*LinkShape]()) != 0 {
		t.Fatalf("expected 0 LinkShapes after unchecking ArtElement")
	}
	if len(*docStage.GetInstancesSet[*ImplementsLinkShape]()) != 0 {
		t.Fatalf("expected 0 ImplementsLinkShapes after unchecking ArtElement")
	}
}
