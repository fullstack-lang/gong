package models

import "testing"

func TestEnforceAtLeastOneDiagramPerProcess_InitialName(t *testing.T) {
	stage := NewStage("test_process_diag_name")
	stager := &Stager{stage: stage}

	proc := (&Process{Name: "Order Fulfillment"}).Stage(stage)
	if !stager.enforceAtLeastOneDiagramPerProcess() {
		t.Fatal("expected needCommit on initial diagram creation")
	}
	if len(proc.DiagramProcesss) != 1 || proc.DiagramProcesss[0].Name != "Order Fulfillment" {
		t.Fatalf("expected diagram named 'Order Fulfillment', got %+v", proc.DiagramProcesss)
	}
	if len(proc.DiagramProcesss[0].Process_Shapes) != 1 || proc.DiagramProcesss[0].Process_Shapes[0].Name != "Order Fulfillment-Order Fulfillment" {
		t.Fatalf("expected ProcessShape named 'Order Fulfillment-Order Fulfillment', got %+v", proc.DiagramProcesss[0].Process_Shapes)
	}

	// Interactive Process starting with empty Name -> placeholder -> synced after rename
	interactiveProc := (&Process{Name: ""}).Stage(stage)
	if !stager.enforceAtLeastOneDiagramPerProcess() {
		t.Fatal("expected needCommit for unnamed Process")
	}
	if len(interactiveProc.DiagramProcesss) != 1 || interactiveProc.DiagramProcesss[0].Name != "DiagramProcess" {
		t.Fatalf("expected placeholder 'DiagramProcess', got %+v", interactiveProc.DiagramProcesss)
	}
	interactiveProc.Name = "Incident Handling"
	if !stager.enforceAtLeastOneDiagramPerProcess() {
		t.Fatal("expected needCommit when syncing placeholder diagram name")
	}
	if interactiveProc.DiagramProcesss[0].Name != "Incident Handling" {
		t.Fatalf("expected synced diagram name 'Incident Handling', got %q", interactiveProc.DiagramProcesss[0].Name)
	}
	if interactiveProc.DiagramProcesss[0].Process_Shapes[0].Name != "Incident Handling-Incident Handling" {
		t.Fatalf("expected synced ProcessShape name 'Incident Handling-Incident Handling', got %q", interactiveProc.DiagramProcesss[0].Process_Shapes[0].Name)
	}
}
