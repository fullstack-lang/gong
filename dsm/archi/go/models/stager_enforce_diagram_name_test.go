package models

import "testing"

func TestEnforceAtLeastOneDiagram_UsesRootLibraryName(t *testing.T) {
	stage := NewStage("test_archi_diag_name")
	stager := &Stager{stage: stage}

	root := (&Library{Name: "ATCC Architecture", IsRootLibrary: true}).Stage(stage)
	if !stager.enforceAtLeastOneDiagram() {
		t.Fatal("expected changed=true on initial diagram creation")
	}
	if len(root.Diagrams) != 1 || root.Diagrams[0].Name != "ATCC Architecture" {
		t.Fatalf("expected diagram named 'ATCC Architecture', got %+v", root.Diagrams)
	}
}
