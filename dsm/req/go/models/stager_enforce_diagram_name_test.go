package models

import "testing"

func TestEnforceAtLeastOneDiagram_UsesRootLibraryName(t *testing.T) {
	stage := NewStage("test_req_diag_name")
	stager := &Stager{stage: stage}

	root := (&Library{Name: "System Requirements Spec", IsRootLibrary: true}).Stage(stage)
	if !stager.enforceAtLeastOneDiagram() {
		t.Fatal("expected changed=true on initial diagram creation")
	}
	if len(root.Diagrams) != 1 || root.Diagrams[0].Name != "System Requirements Spec" {
		t.Fatalf("expected diagram named 'System Requirements Spec', got %+v", root.Diagrams)
	}
}
