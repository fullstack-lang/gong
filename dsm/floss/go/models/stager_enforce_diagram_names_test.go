package models

import "testing"

func TestEnforceAtLeastOneDiagram_InitialNames(t *testing.T) {
	stage := NewStage("test_floss_diag_names")
	stager := &Stager{stage: stage}

	sysNamed := (&System{Name: "ERP Core"}).Stage(stage)
	sysInteractive := (&System{Name: ""}).Stage(stage)
	cmpNamed := (&CompareAnalysis{Name: "Build vs OSS"}).Stage(stage)
	cmpInteractive := (&CompareAnalysis{Name: ""}).Stage(stage)

	if !stager.enforceAtLeastOneDiagramPerSystem() {
		t.Fatal("expected needCommit for systems")
	}
	if !stager.enforceAtLeastOneDiagramPerCompareAnalysis() {
		t.Fatal("expected needCommit for compare analyses")
	}

	if sysNamed.DiagramFlossEquations[0].Name != "ERP Core" {
		t.Fatalf("expected 'ERP Core', got %q", sysNamed.DiagramFlossEquations[0].Name)
	}
	if sysInteractive.DiagramFlossEquations[0].Name != "DiagramFlossEquation" {
		t.Fatalf("expected placeholder 'DiagramFlossEquation', got %q", sysInteractive.DiagramFlossEquations[0].Name)
	}
	if cmpNamed.DiagramFlossEquations[0].Name != "Build vs OSS" {
		t.Fatalf("expected 'Build vs OSS', got %q", cmpNamed.DiagramFlossEquations[0].Name)
	}
	if cmpInteractive.DiagramFlossEquations[0].Name != "DiagramFlossEquation" {
		t.Fatalf("expected placeholder 'DiagramFlossEquation', got %q", cmpInteractive.DiagramFlossEquations[0].Name)
	}

	sysInteractive.Name = "Analytics Engine"
	cmpInteractive.Name = "Cloud vs On-Prem"
	if !stager.enforceAtLeastOneDiagramPerSystem() {
		t.Fatal("expected needCommit syncing system diagram name")
	}
	if !stager.enforceAtLeastOneDiagramPerCompareAnalysis() {
		t.Fatal("expected needCommit syncing compare analysis diagram name")
	}
	if sysInteractive.DiagramFlossEquations[0].Name != "Analytics Engine" {
		t.Fatalf("expected 'Analytics Engine', got %q", sysInteractive.DiagramFlossEquations[0].Name)
	}
	if cmpInteractive.DiagramFlossEquations[0].Name != "Cloud vs On-Prem" {
		t.Fatalf("expected 'Cloud vs On-Prem', got %q", cmpInteractive.DiagramFlossEquations[0].Name)
	}
}
