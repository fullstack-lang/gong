package models_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/fullstack-lang/gong/dsm/barrgraph/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/barrgraph/go/models"
	"github.com/fullstack-lang/gong/dsm/barrgraph/go/models/probe"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
)

func TestBarrgraphMigratedDataFiles(t *testing.T) {
	cases := []struct {
		filename       string
		wantInfluences int
	}{
		{"aviva_stool.go", 0},
		{"cubism_and_abstract_art.go", 49},
		{"modern_design.go", 15},
		{"netherland_golden_century.go", 19},
		{"renaissance.go", 13},
	}

	for _, tc := range cases {
		t.Run(tc.filename, func(t *testing.T) {
			path := filepath.Join("..", "cmd", "barrgraph", "data", tc.filename)
			stage := models.NewStage("")
			if err := stage.ParseAstFile(path, true); err != nil {
				t.Fatalf("ParseAstFile(%q) failed: %v", path, err)
			}

			influences := stage.GetInstancesSorted[*models.Influence]()
			if len(influences) != tc.wantInfluences {
				t.Fatalf("got %d influences, want %d", len(influences), tc.wantInfluences)
			}

			for _, inf := range influences {
				if _, ok := models.GongUnwrapInterface(inf.Source); !ok {
					t.Errorf("Influence %q has nil Source", inf.Name)
					continue
				}
				if _, ok := models.GongUnwrapInterface(inf.Target); !ok {
					t.Errorf("Influence %q has nil Target", inf.Name)
					continue
				}
				wantName := inf.Source.GetName() + " to " + inf.Target.GetName()
				if inf.Name != wantName {
					t.Errorf("Influence Name = %q, want %q", inf.Name, wantName)
				}
			}
		})
	}
}

func TestBarrgraphLegacyAstFallbackAndClean(t *testing.T) {
	legacySrc := `package main

import (
	__stage_0__ "github.com/fullstack-lang/gong/dsm/barrgraph/go/models"
)

func _(stage *__stage_0__.Stage) {
	__stage_0__Artist__00000000_ := (&__stage_0__.Artist{Name: "Cezanne"}).Stage(stage)
	__stage_0__Movement__00000000_ := (&__stage_0__.Movement{Name: "CUBISM"}).Stage(stage)
	__stage_0__Influence__00000000_ := (&__stage_0__.Influence{Name: "Cezanne to CUBISM"}).Stage(stage)

	__stage_0__Influence__00000000_.SourceMovement = nil
	__stage_0__Influence__00000000_.SourceArtist = __stage_0__Artist__00000000_
	__stage_0__Influence__00000000_.SourceArtefactType = nil
	__stage_0__Influence__00000000_.TargetMovement = __stage_0__Movement__00000000_
	__stage_0__Influence__00000000_.TargetArtefactType = nil
	__stage_0__Influence__00000000_.TargetArtist = nil
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "legacy.go", legacySrc, parser.ParseComments)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	stage := models.NewStage("")
	if err := stage.ParseAstFileFromAst(file, fset, true); err != nil {
		t.Fatalf("ParseAstFileFromAst failed: %v", err)
	}

	influences := stage.GetInstancesSorted[*models.Influence]()
	if len(influences) != 1 {
		t.Fatalf("got %d influences, want 1", len(influences))
	}
	inf := influences[0]
	srcArtist, ok := inf.Source.(*models.Artist)
	if !ok || srcArtist == nil || srcArtist.Name != "Cezanne" {
		t.Fatalf("expected Source = *Artist(Cezanne), got %#v", inf.Source)
	}
	tgtMovement, ok := inf.Target.(*models.Movement)
	if !ok || tgtMovement == nil || tgtMovement.Name != "CUBISM" {
		t.Fatalf("expected Target = *Movement(CUBISM), got %#v", inf.Target)
	}

	// Unstage Cezanne and verify Clean clears inf.Source
	srcArtist.Unstage(stage)
	if !stage.Clean() {
		t.Fatalf("expected stage.Clean() to report modification after unstaging Source")
	}
	if inf.Source != nil {
		t.Fatalf("expected inf.Source to be nil after Clean(), got %#v", inf.Source)
	}
}

func TestBarrgraphProbePolymorphicArtElementSelector(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("barrgraph_probe_test", "", "", true, false, true, true)
	stage := stack.Stage

	m := (&models.Movement{Name: "BAUHAUS"}).Stage(stage)
	a := (&models.Artist{Name: "Gropius"}).Stage(stage)
	at := (&models.ArtefactType{Name: "CRAFTSMANSHIP"}).Stage(stage)
	p := (&models.Place{Name: "Weimar"}).Stage(stage)
	_ = p

	inf := (&models.Influence{
		Name:   "Gropius to BAUHAUS",
		Source: a,
		Target: m,
	}).Stage(stage)
	stage.Commit()

	stack.Probe.FillUpFormFromGongstruct(inf, probe.FormName)
	formStage := stack.Probe.GetFormStage()

	var fg *form.FormGroup
	for g := range formStage.FormGroups {
		fg = g
	}
	if fg == nil {
		t.Fatalf("missing FormGroup in Influence probe form")
	}

	var sourceDiv, targetDiv *form.FormDiv
	for _, fd := range fg.FormDivs {
		switch fd.Name {
		case "Source":
			sourceDiv = fd
		case "Target":
			targetDiv = fd
		}
	}
	if sourceDiv == nil || sourceDiv.FormFields[0].FormFieldSelect == nil {
		t.Fatalf("missing Source FormFieldSelect in Influence probe form")
	}
	if targetDiv == nil || targetDiv.FormFields[0].FormFieldSelect == nil {
		t.Fatalf("missing Target FormFieldSelect in Influence probe form")
	}

	opts := sourceDiv.FormFields[0].FormFieldSelect.Options
	if len(opts) != 3 {
		t.Fatalf("expected 3 ArtElement options (Movement, Artist, ArtefactType), got %d", len(opts))
	}

	// Switch Source to ArtefactType via Probe form submission
	var craftOpt *form.Option
	for _, opt := range opts {
		if opt.Name == "[ArtefactType] "+at.Name {
			craftOpt = opt
			break
		}
	}
	if craftOpt == nil {
		t.Fatalf("expected CRAFTSMANSHIP option in Source selector")
	}
	sourceDiv.FormFields[0].FormFieldSelect.Value = craftOpt
	formStage.Commit()
	fg.OnSave.OnSave()

	if inf.Source != at {
		t.Fatalf("expected inf.Source == CRAFTSMANSHIP after probe OnSave, got %#v", inf.Source)
	}
}
