package models

import "testing"

func TestEnforceAtLeastOneDiagram_UsesRootLibraryName(t *testing.T) {
	stage := NewStage("test_book_diag_name")
	stager := &Stager{stage: stage}

	root := (&Library{Name: "Systems Engineering Handbook", IsRootLibrary: true}).Stage(stage)
	if !stager.enforceAtLeastOneDiagram() {
		t.Fatal("expected changed=true on initial diagram creation")
	}
	if len(root.Diagrams) != 1 || root.Diagrams[0].Name != "Systems Engineering Handbook" {
		t.Fatalf("expected diagram named 'Systems Engineering Handbook', got %+v", root.Diagrams)
	}
}
