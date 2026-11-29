package tests

import (
	"net/http"
	"slices"
	"testing"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	embeddedgo "github.com/fullstack-lang/gong/test/test1/go"
	"github.com/fullstack-lang/gong/test/test1/go/models"
	"github.com/fullstack-lang/gong/test/test1/go/models/probe"
)

func TestProbeGongInterfaceSelectors(t *testing.T) {
	mux := http.NewServeMux()
	stage := models.NewStage("probe_interface_test")

	b1 := (&models.Bstruct{Name: "B1"}).Stage(stage)
	d1 := (&models.Dstruct{Name: "D1"}).Stage(stage)
	g1 := (&models.Gstruct{Bstruct: models.Bstruct{Name: "G1"}}).Stage(stage)
	a1 := (&models.Astruct{
		Name:             "A1",
		AnInterface:      b1,
		AnInterfaceSlice: []models.TelementsIF{d1, b1},
	}).Stage(stage)
	stage.Commit()

	p := probe.NewProbe(mux, embeddedgo.GoModelsDir, embeddedgo.GoDiagramsDir, true, stage)
	p.FillUpFormFromGongstruct(a1, probe.FormName)

	formStage := p.GetFormStage()
	var fg *form.FormGroup
	for g := range formStage.FormGroups {
		fg = g
	}
	if fg == nil {
		t.Fatal("expected FormGroup in probe formStage")
	}

	var scalarDiv, sliceDiv *form.FormDiv
	for _, div := range fg.FormDivs {
		switch div.Name {
		case "AnInterface":
			scalarDiv = div
		case "AnInterfaceSlice":
			sliceDiv = div
		}
	}
	if scalarDiv == nil {
		t.Fatal("expected FormDiv for AnInterface")
	}
	if sliceDiv == nil {
		t.Fatal("expected FormDiv for AnInterfaceSlice")
	}

	// Verify scalar dropdown options come from all implementing concrete GongStructs via modelPkg.Implements
	sel := scalarDiv.FormFields[0].FormFieldSelect
	if sel == nil {
		t.Fatal("expected FormFieldSelect on AnInterface")
	}
	var gotOpts []string
	var d1Opt *form.Option
	for _, opt := range sel.Options {
		gotOpts = append(gotOpts, opt.Name)
		if opt.Name == "[Dstruct] D1" {
			d1Opt = opt
		}
	}
	wantOpts := []string{"[Bstruct] B1", "[Dstruct] D1", "[Gstruct] G1"}
	if !slices.Equal(gotOpts, wantOpts) {
		t.Fatalf("expected polymorphic options %v, got %v", wantOpts, gotOpts)
	}
	if sel.Value == nil || sel.Value.Name != "[Bstruct] B1" {
		t.Fatalf("expected initial selected option '[Bstruct] B1', got %#v", sel.Value)
	}

	// Verify initial slice encoding reflects [d1 (idx 1), b1 (idx 0)] -> "[1,0]"
	if sliceDiv.FormEditAssocButton == nil {
		t.Fatal("expected FormEditAssocButton on AnInterfaceSlice")
	}
	if sliceDiv.FormEditAssocButton.AssociationStorage != "[1,0]" {
		t.Fatalf("expected initial AssociationStorage '[1,0]', got %q", sliceDiv.FormEditAssocButton.AssociationStorage)
	}
	if sliceDiv.FormSortAssocButton == nil {
		t.Fatal("expected FormSortAssocButton on AnInterfaceSlice")
	}

	// Simulate user selecting [Dstruct] D1 for scalar and [Gstruct G1, Bstruct B1, Dstruct D1] ([2,0,1]) for slice
	sel.Value = d1Opt
	sliceDiv.FormEditAssocButton.AssociationStorage = "[2,0,1]"
	formStage.Commit()

	fg.OnSave.OnSave()

	if a1.AnInterface != d1 {
		t.Fatalf("expected a1.AnInterface to be updated to d1, got %#v", a1.AnInterface)
	}
	if len(a1.AnInterfaceSlice) != 3 || a1.AnInterfaceSlice[0] != g1 || a1.AnInterfaceSlice[1] != b1 || a1.AnInterfaceSlice[2] != d1 {
		t.Fatalf("expected a1.AnInterfaceSlice = [g1, b1, d1], got %#v", a1.AnInterfaceSlice)
	}

	// Also verify clearing scalar to nil via Probe
	p.FillUpFormFromGongstruct(a1, probe.FormName)
	for g := range formStage.FormGroups {
		fg = g
	}
	for _, div := range fg.FormDivs {
		if div.Name == "AnInterface" {
			div.FormFields[0].FormFieldSelect.Value = nil
		}
	}
	formStage.Commit()
	fg.OnSave.OnSave()

	if a1.AnInterface != nil {
		t.Fatalf("expected a1.AnInterface to be cleared to nil, got %#v", a1.AnInterface)
	}
}
