package models

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestMarshallAndUnmarshallEmbeddedName(t *testing.T) {
	stage := NewStage("test_marshall")

	g := (&Gstruct{Name: "embedded_name_test"}).Stage(stage)
	stage.Commit()

	if g.Name != "embedded_name_test" {
		t.Fatalf("expected Name to be 'embedded_name_test', got '%s'", g.Name)
	}

	marshalled, err := stage.MarshallToString("github.com/fullstack-lang/gong/test/test1/go/models", "main")
	if err != nil {
		t.Fatalf("MarshallToString failed: %v", err)
	}

	// Verify that the marshalled declaration includes the Name in the struct literal
	expectedDecl := "(&models.Gstruct{Name: `embedded_name_test`}).Stage(stage)"
	if !strings.Contains(marshalled, expectedDecl) {
		t.Fatalf("expected marshalled code to contain %q, but got:\n%s", expectedDecl, marshalled)
	}

	// Verify that unmarshalling that code back restores the stage correctly
	newStage := NewStage("test_unmarshall")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "stage.go", marshalled, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse marshalled code: %v", err)
	}

	err = newStage.ParseAstFileFromAst(file, fset, false)
	if err != nil {
		t.Fatalf("ParseAstFileFromAst failed: %v", err)
	}

	var found *Gstruct
	for item := range newStage.Gstructs {
		found = item
		break
	}

	if found == nil {
		t.Fatalf("expected to find Gstruct in unmarshalled stage, found none")
	}
	if found.Name != "embedded_name_test" {
		t.Fatalf("expected unmarshalled Gstruct Name to be 'embedded_name_test', got '%s'", found.Name)
	}
}

func TestGetAssociationNameWithPromotedFields(t *testing.T) {
	dstruct := GongGetAssociationName[Dstruct]()
	if dstruct == nil {
		t.Fatal("GongGetAssociationName[Dstruct]() returned nil")
	}

	if dstruct.Gstruct == nil {
		t.Fatal("expected dstruct.Gstruct to not be nil")
	}
	if dstruct.Gstruct.Name != "Gstruct" {
		t.Fatalf("expected dstruct.Gstruct.Name to be 'Gstruct', got '%s'", dstruct.Gstruct.Name)
	}

	if len(dstruct.Gstructs) != 1 {
		t.Fatalf("expected 1 Gstruct in dstruct.Gstructs, got %d", len(dstruct.Gstructs))
	}

	if dstruct.Gstructs[0].Name != "Gstructs" {
		t.Fatalf("expected dstruct.Gstructs[0].Name to be 'Gstructs', got '%s'", dstruct.Gstructs[0].Name)
	}
}

func TestGongInterfaceFieldRoundTripCleanAndDelta(t *testing.T) {
	stage := NewStage("test_interface")

	b1 := (&Bstruct{Name: "B1"}).Stage(stage)
	b2 := (&Bstruct{Name: "B2"}).Stage(stage)
	d1 := (&Dstruct{Name: "D1"}).Stage(stage)
	g1 := (&Gstruct{Bstruct: Bstruct{Name: "G1"}}).Stage(stage)

	a1 := (&Astruct{
		Name:             "A1",
		AnInterface:      d1,
		AnInterfaceSlice: []TelementsIF{b1, d1, g1, b2},
	}).Stage(stage)
	stage.Commit()

	// 1. MarshallToString + ParseAstFileFromAst round-trip
	marshalled, err := stage.MarshallToString("github.com/fullstack-lang/gong/test/test1/go/models", "main")
	if err != nil {
		t.Fatalf("MarshallToString failed: %v", err)
	}
	if !strings.Contains(marshalled, ".AnInterface = ") || !strings.Contains(marshalled, ".AnInterfaceSlice = append(") {
		t.Fatalf("expected AnInterface and AnInterfaceSlice statements in marshalled output:\n%s", marshalled)
	}

	restored := NewStage("restored")
	if err := restored.ParseAstString(marshalled, true); err != nil {
		t.Fatalf("ParseAstString failed: %v", err)
	}
	restoredA1 := restored.Astructs_mapString["A1"]
	if restoredA1 == nil {
		t.Fatal("expected restored A1")
	}
	if restoredA1.AnInterface == nil || restoredA1.AnInterface.GetName() != "D1" {
		t.Fatalf("expected restoredA1.AnInterface to be D1, got %#v", restoredA1.AnInterface)
	}
	if _, ok := restoredA1.AnInterface.(*Dstruct); !ok {
		t.Fatalf("expected restoredA1.AnInterface concrete type *Dstruct, got %T", restoredA1.AnInterface)
	}
	if len(restoredA1.AnInterfaceSlice) != 4 {
		t.Fatalf("expected 4 items in restoredA1.AnInterfaceSlice, got %d", len(restoredA1.AnInterfaceSlice))
	}
	wantNames := []string{"B1", "D1", "G1", "B2"}
	for i, want := range wantNames {
		if got := restoredA1.AnInterfaceSlice[i].GetName(); got != want {
			t.Errorf("AnInterfaceSlice[%d]: got %q, want %q", i, got, want)
		}
	}

	// 2. Typed-nil guard & Clean()
	var typedNilB *Bstruct
	a2 := (&Astruct{
		Name:             "A2_typed_nil",
		AnInterface:      typedNilB,
		AnInterfaceSlice: []TelementsIF{typedNilB, b1},
	}).Stage(stage)

	// GongGetFieldValue and MarshallToString must not panic on typed-nil
	fv := a2.GongGetFieldValue("AnInterface", stage)
	if fv.GetValueString() != "" {
		t.Errorf("expected empty string value for typed-nil AnInterface, got %q", fv.GetValueString())
	}
	if _, err := stage.MarshallToString("github.com/fullstack-lang/gong/test/test1/go/models", "main"); err != nil {
		t.Fatalf("MarshallToString with typed-nil failed: %v", err)
	}

	// Unstage d1 and b1, then Clean()
	d1.Unstage(stage)
	b1.Unstage(stage)
	if !stage.Clean() {
		t.Fatal("expected stage.Clean() to report modifications")
	}
	if a1.AnInterface != nil {
		t.Errorf("expected a1.AnInterface to be nil after unstaging d1, got %#v", a1.AnInterface)
	}
	if a2.AnInterface != nil {
		t.Errorf("expected typed-nil a2.AnInterface to be normalized to untyped nil, got %#v", a2.AnInterface)
	}
	if len(a1.AnInterfaceSlice) != 2 || a1.AnInterfaceSlice[0].GetName() != "G1" || a1.AnInterfaceSlice[1].GetName() != "B2" {
		t.Errorf("unexpected a1.AnInterfaceSlice after Clean: %#v", a1.AnInterfaceSlice)
	}
	if len(a2.AnInterfaceSlice) != 0 {
		t.Errorf("expected empty a2.AnInterfaceSlice after Clean, got %#v", a2.AnInterfaceSlice)
	}

	// 3. Delta mode commit / undo / redo
	deltaStage := NewStage("delta_interface")
	deltaStage.SetDeltaMode(true)
	db1 := (&Bstruct{Name: "DB1"}).Stage(deltaStage)
	dd1 := (&Dstruct{Name: "DD1"}).Stage(deltaStage)
	da := (&Astruct{
		Name:             "DA",
		AnInterface:      db1,
		AnInterfaceSlice: []TelementsIF{db1, dd1},
	}).Stage(deltaStage)
	deltaStage.Commit()

	// Mutate scalar to dd1 and reverse slice order
	da.AnInterface = dd1
	da.AnInterfaceSlice = []TelementsIF{dd1}
	deltaStage.Commit()

	if err := deltaStage.ApplyBackwardCommit(); err != nil {
		t.Fatalf("ApplyBackwardCommit failed: %v", err)
	}
	if da.AnInterface != db1 || len(da.AnInterfaceSlice) != 2 || da.AnInterfaceSlice[0] != db1 || da.AnInterfaceSlice[1] != dd1 {
		t.Fatalf("unexpected state after undo: scalar=%#v slice=%#v", da.AnInterface, da.AnInterfaceSlice)
	}
	if err := deltaStage.ApplyForwardCommit(); err != nil {
		t.Fatalf("ApplyForwardCommit failed: %v", err)
	}
	if da.AnInterface != dd1 || len(da.AnInterfaceSlice) != 1 || da.AnInterfaceSlice[0] != dd1 {
		t.Fatalf("unexpected state after redo: scalar=%#v slice=%#v", da.AnInterface, da.AnInterfaceSlice)
	}

	// 4. Legacy field fallback (//gong:legacy LegacyInterfaceB LegacyInterfaceD)
	legacySrc := `package main
import "github.com/fullstack-lang/gong/test/test1/go/models"
func _(stage *models.Stage) {
	__models__Astruct__00000000_ := (&models.Astruct{Name: "LegacyA"}).Stage(stage)
	__models__Dstruct__00000000_ := (&models.Dstruct{Name: "LegacyD"}).Stage(stage)
	__models__Astruct__00000000_.LegacyInterfaceB = nil
	__models__Astruct__00000000_.LegacyInterfaceD = __models__Dstruct__00000000_
}
`
	legacyStage := NewStage("legacy_interface")
	if err := legacyStage.ParseAstString(legacySrc, true); err != nil {
		t.Fatalf("ParseAstString legacy failed: %v", err)
	}
	la := legacyStage.Astructs_mapString["LegacyA"]
	if la == nil || la.AnInterface == nil || la.AnInterface.GetName() != "LegacyD" {
		t.Fatalf("expected LegacyA.AnInterface to resolve LegacyD via //gong:legacy, got %#v", la)
	}
}
