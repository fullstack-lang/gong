package models

import "testing"

func TestEnforceLibraryHasAtLeastOneDiagram_InitialName(t *testing.T) {
	stage := NewStage("test_project_lib_diag_name")
	stager := &Stager{stage: stage}

	namedLib := (&Library{Name: "Avionics Program", IsRootLibrary: true}).Stage(stage)
	subLib := (&Library{Name: ""}).Stage(stage)
	namedLib.SubLibraries = append(namedLib.SubLibraries, subLib)

	if !stager.enforceLibraryHasAtLeastOneDiagram() {
		t.Fatal("expected needCommit on initial diagram creation")
	}
	if len(namedLib.Diagrams) != 1 || namedLib.Diagrams[0].Name != "Avionics Program" {
		t.Fatalf("expected diagram named 'Avionics Program', got %+v", namedLib.Diagrams)
	}
	if len(subLib.Diagrams) != 1 || subLib.Diagrams[0].Name != "Default Diagram" {
		t.Fatalf("expected unnamed sub-library diagram placeholder 'Default Diagram', got %+v", subLib.Diagrams)
	}

	subLib.Name = "Flight Control Work Package"
	if !stager.enforceLibraryHasAtLeastOneDiagram() {
		t.Fatal("expected needCommit when syncing sub-library diagram name")
	}
	if subLib.Diagrams[0].Name != "Flight Control Work Package" {
		t.Fatalf("expected synced diagram name 'Flight Control Work Package', got %q", subLib.Diagrams[0].Name)
	}
}
