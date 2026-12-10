//go:build !js

package main

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fullstack-lang/gong/dsm/capture/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type noopCaptureProbe struct {
	formStage *form.Stage
}

func newNoopCaptureProbe() *noopCaptureProbe {
	return &noopCaptureProbe{formStage: form.NewStage("captureExamplesProbe")}
}

func (p *noopCaptureProbe) Refresh()                                         {}
func (p *noopCaptureProbe) GetFormStage() *form.Stage                        { return p.formStage }
func (p *noopCaptureProbe) GetDataEditor() *split.AsSplit                    { return &split.AsSplit{} }
func (p *noopCaptureProbe) GetDiagramEditor() *split.AsSplitArea             { return &split.AsSplitArea{} }
func (p *noopCaptureProbe) FillUpFormFromGongstruct(any, string)             {}
func (p *noopCaptureProbe) AddNotification(time.Time, string)                {}
func (p *noopCaptureProbe) CommitNotificationTable()                         {}
func (p *noopCaptureProbe) ResetNotifications()                              {}
func (p *noopCaptureProbe) SetMaxElementsNbPerGongStructNode(int)            {}
func (p *noopCaptureProbe) GetMaxElementsNbPerGongStructNode() int           { return 100 }
func (p *noopCaptureProbe) AddCommitNavigationNode(func(models.GongNodeIF))  {}
func (p *noopCaptureProbe) SetCommitMode(bool)                               {}
func (p *noopCaptureProbe) RefreshNavigationTree()                           {}
func (p *noopCaptureProbe) GetProbeLoadStageName() string                    { return "probeLoad" }
func (p *noopCaptureProbe) UpdateSliceOfPointersCallback(any, string, any)   {}
func (p *noopCaptureProbe) SetUpdateSliceOfPointersCallback(func(any, string, any)) {
}

func settleAndWriteCaptureStage(t *testing.T, stage *models.Stage, outPath string) {
	t.Helper()
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	mux := http.NewServeMux()
	models.NewStager(mux, stage, newNoopCaptureProbe())
	stage.Commit()

	stage.SetGongMarshallingMode(models.GongMarshallingNormal)
	if err := os.Remove(outPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("failed removing %s: %v", outPath, err)
	}
	stage.MarshallFile(outPath)
}

func addStakeholderShape(stage *models.Stage, diag *models.Diagram, s *models.Stakeholder, x, y, w, h float64) *models.StakeholderShape {
	sh := (&models.StakeholderShape{
		Name:        s.Name + "-" + diag.Name,
		Stakeholder: s,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.Stakeholder_Shapes = append(diag.Stakeholder_Shapes, sh)
	return sh
}

func addConcernShape(stage *models.Stage, diag *models.Diagram, c *models.Concern, x, y, w, h float64) *models.ConcernShape {
	sh := (&models.ConcernShape{
		Name:    c.Name + "-" + diag.Name,
		Concern: c,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.Concern_Shapes = append(diag.Concern_Shapes, sh)
	return sh
}

func addDeliverableShape(stage *models.Stage, diag *models.Diagram, d *models.Deliverable, x, y, w, h float64) *models.DeliverableShape {
	sh := (&models.DeliverableShape{
		Name:        d.Name + "-" + diag.Name,
		Deliverable: d,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.Deliverable_Shapes = append(diag.Deliverable_Shapes, sh)
	return sh
}

func addViewShape(stage *models.Stage, diag *models.Diagram, v *models.View, x, y, w, h float64) *models.ViewShape {
	sh := (&models.ViewShape{
		Name: v.Name + "-" + diag.Name,
		View: v,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.View_Shapes = append(diag.View_Shapes, sh)
	return sh
}

func addConceptShape(stage *models.Stage, diag *models.Diagram, c *models.Concept, x, y, w, h float64) *models.ConceptShape {
	sh := (&models.ConceptShape{
		Name:    c.Name + "-" + diag.Name,
		Concept: c,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.Concept_Shapes = append(diag.Concept_Shapes, sh)
	return sh
}

func addRequirementShape(stage *models.Stage, diag *models.Diagram, r *models.Requirement, x, y, w, h float64) *models.RequirementShape {
	sh := (&models.RequirementShape{
		Name:        r.Name + "-" + diag.Name,
		Requirement: r,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.Requirement_Shapes = append(diag.Requirement_Shapes, sh)
	return sh
}

func addNoteShape(stage *models.Stage, diag *models.Diagram, n *models.Note, x, y, w, h float64) *models.NoteShape {
	sh := (&models.NoteShape{
		Name: n.Name + "-" + diag.Name,
		Note: n,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.Note_Shapes = append(diag.Note_Shapes, sh)
	return sh
}

func defaultCaptureLinkShape() models.LinkShape {
	return models.LinkShape{
		StartRatio:        0.5,
		EndRatio:          0.5,
		StartOrientation:  models.ORIENTATION_HORIZONTAL,
		EndOrientation:    models.ORIENTATION_HORIZONTAL,
		CornerOffsetRatio: 1.2,
	}
}

func linkStakeholderConcern(stage *models.Stage, diag *models.Diagram, s *models.Stakeholder, c *models.Concern) {
	if !slices.Contains(s.Concerns, c) {
		s.Concerns = append(s.Concerns, c)
	}
	if diag != nil {
		sh := (&models.StakeholderConcernShape{
			Name:        s.Name + " to " + c.Name,
			Stakeholder: s,
			Concern:     c,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.StakeholderConcernShapes = append(diag.StakeholderConcernShapes, sh)
	}
}

func linkStakeholderSub(stage *models.Stage, diag *models.Diagram, parent, sub *models.Stakeholder) {
	if !slices.Contains(parent.SubStakeholders, sub) {
		parent.SubStakeholders = append(parent.SubStakeholders, sub)
	}
	if diag != nil {
		sh := (&models.StakeholderCompositionShape{
			Name:        parent.Name + " to " + sub.Name,
			Stakeholder: sub,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.ResourceComposition_Shapes = append(diag.ResourceComposition_Shapes, sh)
	}
}

func linkConcernSub(stage *models.Stage, diag *models.Diagram, parent, sub *models.Concern) {
	if !slices.Contains(parent.SubConcerns, sub) {
		parent.SubConcerns = append(parent.SubConcerns, sub)
	}
	if diag != nil {
		sh := (&models.ConcernCompositionShape{
			Name:      parent.Name + " to " + sub.Name,
			Concern:   sub,
			LinkShape: defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.ConcernComposition_Shapes = append(diag.ConcernComposition_Shapes, sh)
	}
}

func linkDeliverableSub(stage *models.Stage, diag *models.Diagram, parent, sub *models.Deliverable) {
	if !slices.Contains(parent.SubDeliverables, sub) {
		parent.SubDeliverables = append(parent.SubDeliverables, sub)
	}
	if diag != nil {
		sh := (&models.DeliverableCompositionShape{
			Name:        parent.Name + " to " + sub.Name,
			Deliverable: sub,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.DeliverableComposition_Shapes = append(diag.DeliverableComposition_Shapes, sh)
	}
}

func linkConcernOutput(stage *models.Stage, diag *models.Diagram, c *models.Concern, d *models.Deliverable) {
	if !slices.Contains(c.Outputs, d) {
		c.Outputs = append(c.Outputs, d)
	}
	if diag != nil {
		sh := (&models.ConcernOutputShape{
			Name:        c.Name + " to " + d.Name,
			Concern:     c,
			Deliverable: d,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.ConcernOutputShapes = append(diag.ConcernOutputShapes, sh)
	}
}

func linkConcernInput(stage *models.Stage, diag *models.Diagram, d *models.Deliverable, c *models.Concern) {
	if !slices.Contains(c.Inputs, d) {
		c.Inputs = append(c.Inputs, d)
	}
	if diag != nil {
		sh := (&models.ConcernInputShape{
			Name:        d.Name + " to " + c.Name,
			Deliverable: d,
			Concern:     c,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.ConcernInputShapes = append(diag.ConcernInputShapes, sh)
	}
}

func linkDeliverableView(stage *models.Stage, diag *models.Diagram, d *models.Deliverable, v *models.View) {
	if !slices.Contains(d.Views, v) {
		d.Views = append(d.Views, v)
	}
	if diag != nil {
		sh := (&models.DeliverableViewShape{
			Name:        d.Name + " to " + v.Name,
			Deliverable: d,
			View:        v,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.DeliverableViewShapes = append(diag.DeliverableViewShapes, sh)
	}
}

func linkDeliverableConcept(stage *models.Stage, diag *models.Diagram, d *models.Deliverable, cpt *models.Concept) {
	if !slices.Contains(d.Concepts, cpt) {
		d.Concepts = append(d.Concepts, cpt)
	}
	if diag != nil {
		sh := (&models.DeliverableConceptShape{
			Name:        d.Name + " to " + cpt.Name,
			Deliverable: d,
			Concept:     cpt,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.DeliverableConceptShapes = append(diag.DeliverableConceptShapes, sh)
	}
}

func linkViewConcept(stage *models.Stage, diag *models.Diagram, v *models.View, cpt *models.Concept) {
	if !slices.Contains(v.Concepts, cpt) {
		v.Concepts = append(v.Concepts, cpt)
	}
	if diag != nil {
		sh := (&models.ViewConceptShape{
			Name:      v.Name + " to " + cpt.Name,
			View:      v,
			Concept:   cpt,
			LinkShape: defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.ViewConceptShapes = append(diag.ViewConceptShapes, sh)
	}
}

func linkRequirementConcern(stage *models.Stage, diag *models.Diagram, r *models.Requirement, c *models.Concern) {
	if !slices.Contains(r.Concerns, c) {
		r.Concerns = append(r.Concerns, c)
	}
	if diag != nil {
		sh := (&models.RequirementConcernShape{
			Name:        r.Name + " to " + c.Name,
			Requirement: r,
			Concern:     c,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.RequirementConcernShapes = append(diag.RequirementConcernShapes, sh)
	}
}

func linkRequirementView(stage *models.Stage, diag *models.Diagram, r *models.Requirement, v *models.View) {
	if !slices.Contains(r.Views, v) {
		r.Views = append(r.Views, v)
	}
	if diag != nil {
		sh := (&models.RequirementViewShape{
			Name:        r.Name + " to " + v.Name,
			Requirement: r,
			View:        v,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.RequirementViewShapes = append(diag.RequirementViewShapes, sh)
	}
}

func linkRequirementConcept(stage *models.Stage, diag *models.Diagram, r *models.Requirement, cpt *models.Concept) {
	if !slices.Contains(r.Concepts, cpt) {
		r.Concepts = append(r.Concepts, cpt)
	}
	if diag != nil {
		sh := (&models.RequirementConceptShape{
			Name:        r.Name + " to " + cpt.Name,
			Requirement: r,
			Concept:     cpt,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.RequirementConceptShapes = append(diag.RequirementConceptShapes, sh)
	}
}

func linkNoteStakeholder(stage *models.Stage, diag *models.Diagram, n *models.Note, s *models.Stakeholder) {
	if !slices.Contains(n.Resources, s) {
		n.Resources = append(n.Resources, s)
	}
	if diag != nil {
		sh := (&models.NoteStakeholderShape{
			Name:        n.Name + " to " + s.Name,
			Note:        n,
			Stakeholder: s,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.NoteResourceShapes = append(diag.NoteResourceShapes, sh)
	}
}

func linkNoteConcern(stage *models.Stage, diag *models.Diagram, n *models.Note, c *models.Concern) {
	if !slices.Contains(n.Tasks, c) {
		n.Tasks = append(n.Tasks, c)
	}
	if diag != nil {
		sh := (&models.NoteTaskShape{
			Name:      n.Name + " to " + c.Name,
			Note:      n,
			Task:      c,
			LinkShape: defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.NoteTaskShapes = append(diag.NoteTaskShapes, sh)
	}
}

func linkNoteDeliverable(stage *models.Stage, diag *models.Diagram, n *models.Note, d *models.Deliverable) {
	if !slices.Contains(n.Deliverables, d) {
		n.Deliverables = append(n.Deliverables, d)
	}
	if diag != nil {
		sh := (&models.NoteDeliverableShape{
			Name:        n.Name + " to " + d.Name,
			Note:        n,
			Deliverable: d,
			LinkShape:   defaultCaptureLinkShape(),
		}).Stage(stage)
		diag.NoteDeliverableShapes = append(diag.NoteDeliverableShapes, sh)
	}
}

// buildSimpleDroneCapture builds Simple Example 1: Medical Delivery Drone Stakeholder & Needs Capture.
func buildSimpleDroneCapture() *models.Stage {
	stage := models.NewStage("simple_drone_capture")

	lib := (&models.Library{
		Name:              "Medical Delivery Drone Needs Capture",
		IsRootLibrary:     true,
		NbPixPerCharacter: 8,
	}).Stage(stage)
	lib.IsExpanded = true

	diag := (&models.Diagram{
		Name:                       "Medical Drone Needs & Ontology Overview",
		IsChecked:                  true,
		IsEditable_:                true,
		ShowPrefix:                 true,
		DefaultBoxWidth:            250,
		DefaultBoxHeigth:           70,
		Width:                      1600,
		Height:                     900,
		IsStakeholdersNodeExpanded: true,
		IsConcernsNodeExpanded:     true,
		IsPBSNodeExpanded:          true,
		IsViewsNodeExpanded:        true,
		IsConceptsNodeExpanded:     true,
		IsRequirementsNodeExpanded: true,
		IsNotesNodeExpanded:        true,
	}).Stage(stage)
	diag.IsExpanded = true
	lib.Diagrams = append(lib.Diagrams, diag)

	// Tools & SupportLevels
	toolCapture := (&models.Tool{Name: "Gong Capture & ReqIF"}).Stage(stage)
	supFull := (&models.SupportLevel{Name: "Full Digital Traceability", Tool: toolCapture}).Stage(stage)

	// Stakeholders
	stkHosp := (&models.Stakeholder{
		Name:        "Hospital Logistics Coordinator",
		IDAirbus:    "STK-01",
		Description: "Dispatches urgent blood, plasma, and cold-chain vaccine payloads between regional hub and clinics.",
	}).Stage(stage)
	stkPilot := (&models.Stakeholder{
		Name:        "Remote Drone Pilot (RPIC)",
		IDAirbus:    "STK-02",
		Description: "Supervises BVLOS multi-drone sorties, airspace alerts, and contingency abort execution.",
	}).Stage(stage)
	stkEasa := (&models.Stakeholder{
		Name:        "Civil Aviation Authority (EASA SORA)",
		IDAirbus:    "STK-03",
		Description: "Approves Specific Category SAIL-III operational safety case and containment compliance.",
	}).Stage(stage)
	stkClinic := (&models.Stakeholder{
		Name:        "Rural Clinic Paramedic",
		IDAirbus:    "STK-04",
		Description: "Secures clinic landing pad, retrieves medical capsule, and verifies thermal logger status.",
	}).Stage(stage)
	lib.RootStakeholders = append(lib.RootStakeholders, stkHosp, stkPilot, stkEasa, stkClinic)

	// Concerns
	conCold := (&models.Concern{
		Name:             "Ensure Cold-Chain Payload Integrity",
		IDAirbus:         "CON-01",
		Priority:         models.High,
		Description:      "Maintain 2-8 C payload thermal envelope and shock isolation across 45-minute BVLOS flights.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_075,
	}).Stage(stage)
	conBvlos := (&models.Concern{
		Name:             "Guarantee Safe BVLOS Flight & Geo-Caging",
		IDAirbus:         "CON-02",
		Priority:         models.High,
		Description:      "Prevent excursion outside operational volume using dual-GNSS geo-caging and independent FTS.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_050,
	}).Stage(stage)
	conPad := (&models.Concern{
		Name:             "Automate Pad Precision Landing & Handover",
		IDAirbus:         "CON-03",
		Priority:         models.Medium,
		Description:      "Guide optical fiducial descent onto 2x2 m clinic pad with authenticated capsule release.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_075,
	}).Stage(stage)
	conSora := (&models.Concern{
		Name:             "Demonstrate SORA SAIL-III Compliance",
		IDAirbus:         "CON-04",
		Priority:         models.High,
		Description:      "Assemble Operational Safety Objectives (OSOs) and ground/air risk mitigations for regulator approval.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_025,
	}).Stage(stage)
	lib.RootConcerns = append(lib.RootConcerns, conCold, conBvlos, conPad, conSora)

	// Deliverables
	delConops := (&models.Deliverable{
		Name:        "Medical Drone CONOPS",
		Description: "End-to-end operational scenarios, dispatch workflows, weather minima, and pad turnaround procedures.",
	}).Stage(stage)
	delCapsule := (&models.Deliverable{
		Name:        "Insulated Medical Capsule ICD",
		Description: "Mechanicalbay interface, active Peltier telemetry, and tamper-evident smart lock specification.",
	}).Stage(stage)
	delEnvelope := (&models.Deliverable{
		Name:        "BVLOS Flight Envelope & Contingency Spec",
		Description: "Flight geography, contingency volume, C2 link loss logic, and parachute termination thresholds.",
	}).Stage(stage)
	delSora := (&models.Deliverable{
		Name:        "SORA Safety Case Dossier",
		Description: "Consolidated EASA SORA v2.5 SAIL-III risk assessment, ERP, and airworthiness evidence.",
	}).Stage(stage)
	lib.RootDeliverables = append(lib.RootDeliverables, delConops, delCapsule, delEnvelope, delSora)

	// Views
	viewOps := (&models.View{
		Name:        "Operational Mission Viewpoint",
		Description: "Frames dispatch, flight corridor routing, and clinic capsule handover activities.",
	}).Stage(stage)
	viewSafety := (&models.View{
		Name:        "Airspace Safety & SORA Viewpoint",
		Description: "Frames ground/air risk buffers, geo-cage containment, and emergency flight termination.",
	}).Stage(stage)
	lib.RootViews = append(lib.RootViews, viewOps, viewSafety)

	// Ontology Concepts
	cptMission := (&models.Concept{Name: "Cold-Chain Mission", Tools: []*models.Tool{toolCapture}}).Stage(stage)
	cptPad := (&models.Concept{Name: "Clinic Landing Zone", Tools: []*models.Tool{toolCapture}}).Stage(stage)
	cptVolume := (&models.Concept{Name: "Contingency Volume", Tools: []*models.Tool{toolCapture}}).Stage(stage)
	cptFts := (&models.Concept{Name: "Flight Termination System", Tools: []*models.Tool{toolCapture}}).Stage(stage)
	lib.RootConcepts = append(lib.RootConcepts, cptMission, cptPad, cptVolume, cptFts)

	// Requirements
	reqTemp := (&models.Requirement{
		Name:          "REQ-DRN-01: Maintain 2-8 C Payload Temperature for 45 min",
		SupportLevels: []*models.SupportLevel{supFull},
	}).Stage(stage)
	reqFts := (&models.Requirement{
		Name:          "REQ-DRN-02: Independent Parachute & Geo-Cage Termination",
		SupportLevels: []*models.SupportLevel{supFull},
	}).Stage(stage)
	lib.RootRequirements = append(lib.RootRequirements, reqTemp, reqFts)

	// Note & AnalysisNeed
	note := (&models.Note{
		Name: "Mission baseline: 25 km rural hospital-to-clinic radius, 3 kg blood/vaccine payload, EASA Specific Category SAIL-III.",
	}).Stage(stage)
	lib.Notes = append(lib.Notes, note)

	need := (&models.AnalysisNeed{
		Name: "Thermal Holdover Margin Analysis under +38 C Ambient Summer Ramp Delay",
	}).Stage(stage)
	lib.AnalysisNeeds = append(lib.AnalysisNeeds, need)

	// Shapes (4 clean columns + top requirement/note header row)
	addNoteShape(stage, diag, note, 40, 20, 300, 80)
	addRequirementShape(stage, diag, reqTemp, 400, 20, 290, 70)
	addRequirementShape(stage, diag, reqFts, 780, 20, 290, 70)

	addStakeholderShape(stage, diag, stkHosp, 40, 140, 270, 75)
	addStakeholderShape(stage, diag, stkPilot, 40, 280, 270, 75)
	addStakeholderShape(stage, diag, stkEasa, 40, 420, 270, 75)
	addStakeholderShape(stage, diag, stkClinic, 40, 560, 270, 75)

	addConcernShape(stage, diag, conCold, 400, 140, 290, 75)
	addConcernShape(stage, diag, conBvlos, 400, 280, 290, 75)
	addConcernShape(stage, diag, conPad, 400, 420, 290, 75)
	addConcernShape(stage, diag, conSora, 400, 560, 290, 75)

	addDeliverableShape(stage, diag, delConops, 780, 140, 290, 75)
	addDeliverableShape(stage, diag, delCapsule, 780, 280, 290, 75)
	addDeliverableShape(stage, diag, delEnvelope, 780, 420, 290, 75)
	addDeliverableShape(stage, diag, delSora, 780, 560, 290, 75)

	addViewShape(stage, diag, viewOps, 1160, 130, 270, 70)
	addConceptShape(stage, diag, cptMission, 1160, 230, 270, 65)
	addConceptShape(stage, diag, cptPad, 1160, 320, 270, 65)
	addViewShape(stage, diag, viewSafety, 1160, 430, 270, 70)
	addConceptShape(stage, diag, cptVolume, 1160, 530, 270, 65)
	addConceptShape(stage, diag, cptFts, 1160, 620, 270, 65)

	// Links
	linkNoteStakeholder(stage, diag, note, stkHosp)
	linkRequirementConcern(stage, diag, reqTemp, conCold)
	linkRequirementConcern(stage, diag, reqFts, conBvlos)
	linkRequirementView(stage, diag, reqFts, viewSafety)

	linkStakeholderConcern(stage, diag, stkHosp, conCold)
	linkStakeholderConcern(stage, diag, stkClinic, conCold)
	linkStakeholderConcern(stage, diag, stkPilot, conBvlos)
	linkStakeholderConcern(stage, diag, stkEasa, conBvlos)
	linkStakeholderConcern(stage, diag, stkPilot, conPad)
	linkStakeholderConcern(stage, diag, stkClinic, conPad)
	linkStakeholderConcern(stage, diag, stkEasa, conSora)

	linkConcernOutput(stage, diag, conCold, delConops)
	linkConcernOutput(stage, diag, conCold, delCapsule)
	linkConcernOutput(stage, diag, conBvlos, delEnvelope)
	linkConcernOutput(stage, diag, conPad, delCapsule)
	linkConcernInput(stage, diag, delConops, conSora)
	linkConcernInput(stage, diag, delEnvelope, conSora)
	linkConcernOutput(stage, diag, conSora, delSora)

	linkDeliverableView(stage, diag, delConops, viewOps)
	linkDeliverableConcept(stage, diag, delCapsule, cptMission)
	linkViewConcept(stage, diag, viewOps, cptMission)
	linkViewConcept(stage, diag, viewOps, cptPad)

	linkDeliverableView(stage, diag, delEnvelope, viewSafety)
	linkDeliverableView(stage, diag, delSora, viewSafety)
	linkViewConcept(stage, diag, viewSafety, cptVolume)
	linkViewConcept(stage, diag, viewSafety, cptFts)

	return stage
}

// buildSimpleDSMWorkbench builds Simple Example 2: Domain-Specific Modelling Workbench Capture.
func buildSimpleDSMWorkbench() *models.Stage {
	stage := models.NewStage("simple_dsm_workbench")

	lib := (&models.Library{
		Name:              "Domain-Specific Modelling Workbench Capture",
		IsRootLibrary:     true,
		NbPixPerCharacter: 8,
	}).Stage(stage)
	lib.IsExpanded = true

	diag := (&models.Diagram{
		Name:                       "DSM Workbench Stakeholders, Concerns & Architecture",
		IsChecked:                  true,
		IsEditable_:                true,
		ShowPrefix:                 true,
		DefaultBoxWidth:            250,
		DefaultBoxHeigth:           70,
		Width:                      1600,
		Height:                     900,
		IsStakeholdersNodeExpanded: true,
		IsConcernsNodeExpanded:     true,
		IsPBSNodeExpanded:          true,
		IsViewsNodeExpanded:        true,
		IsConceptsNodeExpanded:     true,
		IsRequirementsNodeExpanded: true,
		IsNotesNodeExpanded:        true,
	}).Stage(stage)
	diag.IsExpanded = true
	lib.Diagrams = append(lib.Diagrams, diag)

	toolGong := (&models.Tool{Name: "Gong Code Generator"}).Stage(stage)
	supNative := (&models.SupportLevel{Name: "Compile-Time Enforced", Tool: toolGong}).Stage(stage)

	// Stakeholders
	stkDesigner := (&models.Stakeholder{
		Name:        "DSM Language Designer",
		IDAirbus:    "DSM-01",
		Description: "Authors Go abstract domain structs, concrete diagram shapes, and multi-pass semantic rules.",
	}).Stage(stage)
	stkExpert := (&models.Stakeholder{
		Name:        "Systems Domain Expert",
		IDAirbus:    "DSM-02",
		Description: "Defines authentic engineering ontology, visual notation semantics, and validation constraints.",
	}).Stage(stage)
	stkUser := (&models.Stakeholder{
		Name:        "Project Modelling End-User",
		IDAirbus:    "DSM-03",
		Description: "Creates, navigates, and reviews domain models interactively via tree, SVG canvas, and data forms.",
	}).Stage(stage)
	stkToolchain := (&models.Stakeholder{
		Name:        "MBSE Toolchain Architect",
		IDAirbus:    "DSM-04",
		Description: "Integrates Git-versioned Go model snapshots, ReqIF/PPTX exports, and portable WASM bundles.",
	}).Stage(stage)
	lib.RootStakeholders = append(lib.RootStakeholders, stkDesigner, stkExpert, stkUser, stkToolchain)

	// Concerns
	conSeparation := (&models.Concern{
		Name:             "Separate Abstract Ontology from Concrete Shapes",
		IDAirbus:         "C-DSM-01",
		Priority:         models.High,
		Description:      "Decouple domain graph truth from multi-diagram SVG placements and visual styling overrides.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_100,
	}).Stage(stage)
	conSemantic := (&models.Concern{
		Name:             "Enforce Multi-Pass Semantic Consistency",
		IDAirbus:         "C-DSM-02",
		Priority:         models.High,
		Description:      "Automatically clean orphan shapes, validate DAG/Tree invariants, and compute WBS/PBS prefixes.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_100,
	}).Stage(stage)
	conUX := (&models.Concern{
		Name:             "Synchronize Tree, SVG Canvas & Form UX",
		IDAirbus:         "C-DSM-03",
		Priority:         models.High,
		Description:      "Guarantee single-commit reactive UI updates across navigation trees, editable diagrams, and forms.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_075,
	}).Stage(stage)
	conPersist := (&models.Concern{
		Name:             "Persist Models as Typed Go Code & Portable Apps",
		IDAirbus:         "C-DSM-04",
		Priority:         models.Medium,
		Description:      "Store domain datasets as deterministic Go source files supporting gopls refactoring and Git diffs.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_075,
	}).Stage(stage)
	lib.RootConcerns = append(lib.RootConcerns, conSeparation, conSemantic, conUX, conPersist)

	// Deliverables
	delMetamodel := (&models.Deliverable{
		Name:        "Abstract & Concrete Metamodel Package",
		Description: "Typed Go structs for domain entities, RectShape/LinkShape projections, and generated boilerplate.",
	}).Stage(stage)
	delSemantic := (&models.Deliverable{
		Name:        "Semantic Enforcement & Orphan Cleanup Engine",
		Description: "Idempotent before-commit enforcement loop guaranteeing referential and visual consistency.",
	}).Stage(stage)
	delWorkbench := (&models.Deliverable{
		Name:        "Interactive Split-View Modelling Workbench",
		Description: "Browser-based split workspace combining hierarchical tree checklists, SVG canvas, and probe.",
	}).Stage(stage)
	delSnapshots := (&models.Deliverable{
		Name:        "Git-Versioned Go Stage Snapshots & Exports",
		Description: "Single-snapshot Go stage files, static HTML/WASM bundles, and standard engineering exports.",
	}).Stage(stage)
	lib.RootDeliverables = append(lib.RootDeliverables, delMetamodel, delSemantic, delWorkbench, delSnapshots)

	// Views & Concepts
	viewMeta := (&models.View{
		Name:        "Language Metamodel Viewpoint",
		Description: "Captures abstract domain types, concrete diagram projections, and invariant rules.",
	}).Stage(stage)
	viewUX := (&models.View{
		Name:        "Interactive Workbench UX Viewpoint",
		Description: "Captures tree-to-diagram projection toggles, delta undo/redo, and Go code marshalling.",
	}).Stage(stage)
	lib.RootViews = append(lib.RootViews, viewMeta, viewUX)

	cptAbstract := (&models.Concept{Name: "Abstract Domain Element", Tools: []*models.Tool{toolGong}}).Stage(stage)
	cptConcrete := (&models.Concept{Name: "Concrete Diagram Shape", Tools: []*models.Tool{toolGong}}).Stage(stage)
	cptDiagram := (&models.Concept{Name: "Diagram Projection", Tools: []*models.Tool{toolGong}}).Stage(stage)
	cptSnapshot := (&models.Concept{Name: "Deterministic Go Snapshot", Tools: []*models.Tool{toolGong}}).Stage(stage)
	lib.RootConcepts = append(lib.RootConcepts, cptAbstract, cptConcrete, cptDiagram, cptSnapshot)

	// Requirements & Note
	reqNoReflect := (&models.Requirement{
		Name:          "REQ-DSM-01: Zero-Reflect Compile-Time Safe Introspection",
		SupportLevels: []*models.SupportLevel{supNative},
	}).Stage(stage)
	reqSingleCommit := (&models.Requirement{
		Name:          "REQ-DSM-02: Idempotent Single-Commit Stage Settlement",
		SupportLevels: []*models.SupportLevel{supNative},
	}).Stage(stage)
	lib.RootRequirements = append(lib.RootRequirements, reqNoReflect, reqSingleCommit)

	note := (&models.Note{
		Name: "Focused DSM workbenches avoid monolithic notation bloat while preserving strict metamodel typing and Git-native collaboration.",
	}).Stage(stage)
	lib.Notes = append(lib.Notes, note)

	// Shapes
	addNoteShape(stage, diag, note, 40, 20, 300, 80)
	addRequirementShape(stage, diag, reqNoReflect, 400, 20, 290, 70)
	addRequirementShape(stage, diag, reqSingleCommit, 780, 20, 290, 70)

	addStakeholderShape(stage, diag, stkDesigner, 40, 140, 270, 75)
	addStakeholderShape(stage, diag, stkExpert, 40, 280, 270, 75)
	addStakeholderShape(stage, diag, stkUser, 40, 420, 270, 75)
	addStakeholderShape(stage, diag, stkToolchain, 40, 560, 270, 75)

	addConcernShape(stage, diag, conSeparation, 400, 140, 290, 75)
	addConcernShape(stage, diag, conSemantic, 400, 280, 290, 75)
	addConcernShape(stage, diag, conUX, 400, 420, 290, 75)
	addConcernShape(stage, diag, conPersist, 400, 560, 290, 75)

	addDeliverableShape(stage, diag, delMetamodel, 780, 140, 290, 75)
	addDeliverableShape(stage, diag, delSemantic, 780, 280, 290, 75)
	addDeliverableShape(stage, diag, delWorkbench, 780, 420, 290, 75)
	addDeliverableShape(stage, diag, delSnapshots, 780, 560, 290, 75)

	addViewShape(stage, diag, viewMeta, 1160, 130, 270, 70)
	addConceptShape(stage, diag, cptAbstract, 1160, 230, 270, 65)
	addConceptShape(stage, diag, cptConcrete, 1160, 320, 270, 65)
	addViewShape(stage, diag, viewUX, 1160, 430, 270, 70)
	addConceptShape(stage, diag, cptDiagram, 1160, 530, 270, 65)
	addConceptShape(stage, diag, cptSnapshot, 1160, 620, 270, 65)

	// Links
	linkNoteStakeholder(stage, diag, note, stkDesigner)
	linkRequirementConcern(stage, diag, reqNoReflect, conSeparation)
	linkRequirementConcern(stage, diag, reqSingleCommit, conSemantic)

	linkStakeholderConcern(stage, diag, stkDesigner, conSeparation)
	linkStakeholderConcern(stage, diag, stkExpert, conSeparation)
	linkStakeholderConcern(stage, diag, stkDesigner, conSemantic)
	linkStakeholderConcern(stage, diag, stkExpert, conUX)
	linkStakeholderConcern(stage, diag, stkUser, conUX)
	linkStakeholderConcern(stage, diag, stkUser, conPersist)
	linkStakeholderConcern(stage, diag, stkToolchain, conPersist)

	linkConcernOutput(stage, diag, conSeparation, delMetamodel)
	linkConcernInput(stage, diag, delMetamodel, conSemantic)
	linkConcernOutput(stage, diag, conSemantic, delSemantic)
	linkConcernInput(stage, diag, delSemantic, conUX)
	linkConcernOutput(stage, diag, conUX, delWorkbench)
	linkConcernOutput(stage, diag, conPersist, delSnapshots)

	linkDeliverableView(stage, diag, delMetamodel, viewMeta)
	linkDeliverableView(stage, diag, delSemantic, viewMeta)
	linkViewConcept(stage, diag, viewMeta, cptAbstract)
	linkViewConcept(stage, diag, viewMeta, cptConcrete)

	linkDeliverableView(stage, diag, delWorkbench, viewUX)
	linkDeliverableView(stage, diag, delSnapshots, viewUX)
	linkViewConcept(stage, diag, viewUX, cptDiagram)
	linkViewConcept(stage, diag, viewUX, cptSnapshot)

	return stage
}

// buildSesarTboConops builds Complex Example 2: EUROCONTROL / SESAR Trajectory-Based Operations (TBO) Capture.
func buildSesarTboConops() *models.Stage {
	stage := models.NewStage("sesar_tbo_conops")

	lib := (&models.Library{
		Name:              "EUROCONTROL SESAR Trajectory-Based Operations (TBO) Capture",
		IsRootLibrary:     true,
		NbPixPerCharacter: 8,
	}).Stage(stage)
	lib.IsExpanded = true

	diag1 := (&models.Diagram{
		Name:                       "1. TBO Stakeholder & Operational Needs Overview",
		IsChecked:                  true,
		IsEditable_:                true,
		ShowPrefix:                 true,
		DefaultBoxWidth:            250,
		DefaultBoxHeigth:           70,
		Width:                      1800,
		Height:                     1050,
		IsStakeholdersNodeExpanded: true,
		IsConcernsNodeExpanded:     true,
		IsPBSNodeExpanded:          true,
		IsRequirementsNodeExpanded: true,
		IsNotesNodeExpanded:        true,
	}).Stage(stage)
	diag1.IsExpanded = true

	diag2 := (&models.Diagram{
		Name:                   "2. 4D Trajectory & Civil-Military WBS-PBS Thread",
		IsChecked:              false,
		IsEditable_:            true,
		ShowPrefix:             true,
		DefaultBoxWidth:        250,
		DefaultBoxHeigth:       70,
		Width:                  1800,
		Height:                 1050,
		IsConcernsNodeExpanded: true,
		IsPBSNodeExpanded:      true,
		IsNotesNodeExpanded:    true,
	}).Stage(stage)
	diag2.IsExpanded = false

	diag3 := (&models.Diagram{
		Name:                       "3. NAF Viewpoints, SWIM Ontology & Requirements",
		IsChecked:                  false,
		IsEditable_:                true,
		ShowPrefix:                 true,
		DefaultBoxWidth:            250,
		DefaultBoxHeigth:           70,
		Width:                      1800,
		Height:                     1050,
		IsPBSNodeExpanded:          true,
		IsViewsNodeExpanded:        true,
		IsConceptsNodeExpanded:     true,
		IsRequirementsNodeExpanded: true,
	}).Stage(stage)
	diag3.IsExpanded = false

	lib.Diagrams = append(lib.Diagrams, diag1, diag2, diag3)

	// Tools & SupportLevels
	toolNaf := (&models.Tool{Name: "EUROCONTROL NAF v4 & Gong Capture"}).Stage(stage)
	toolSwim := (&models.Tool{Name: "SWIM FIXM v4.3 / AIXM 5.1 Registry"}).Stage(stage)
	supMandatory := (&models.SupportLevel{Name: "CP1 EU 2021/116 AF6 Mandate", Tool: toolNaf}).Stage(stage)
	supIop := (&models.SupportLevel{Name: "ED-133 / EUROCAE IOP Validated", Tool: toolSwim}).Stage(stage)

	// Stakeholders & RBS SubStakeholders
	stkAnsp := (&models.Stakeholder{
		Name:        "Air Navigation Service Providers (ANSPs)",
		IDAirbus:    "ATM-STK-01",
		Description: "Provide en-route and TMA separation, Cross-Border Flight Object IOP, and STAM execution.",
	}).Stage(stage)
	stkAcc := (&models.Stakeholder{
		Name:        "En-Route Area Control Centre (ACC)",
		IDAirbus:    "ATM-STK-01A",
		Description: "Executes medium-term conflict detection using downlinked ADS-C EPP 4D trajectories.",
	}).Stage(stage)
	stkTma := (&models.Stakeholder{
		Name:        "Extended AMAN & TMA Approach Control",
		IDAirbus:    "ATM-STK-01B",
		Description: "Sequences arrival streams up to 200 NM upstream via CTA/CTO metering constraints.",
	}).Stage(stage)

	stkAirline := (&models.Stakeholder{
		Name:        "Airline Flight Operations (FOC / WOC)",
		IDAirbus:    "ATM-STK-02",
		Description: "Negotiates Reference Business Trajectory (RBT) cost-index and weather re-routing via FF-ICE.",
	}).Stage(stage)
	stkCrew := (&models.Stakeholder{
		Name:        "Flight Crew & ATN-B2 FMS Avionics",
		IDAirbus:    "ATM-STK-02A",
		Description: "Executes CPDLC clearances and downlinks Extended Projected Profile (EPP) up to 128 waypoints.",
	}).Stage(stage)

	stkMil := (&models.Stakeholder{
		Name:        "Military Airspace Users & AMC Cell",
		IDAirbus:    "ATM-STK-03",
		Description: "Requests dynamic Automated Airspace Reservations (ARES) and Mission Trajectory protection.",
	}).Stage(stage)
	stkNm := (&models.Stakeholder{
		Name:        "EUROCONTROL Network Manager (NMOC)",
		IDAirbus:    "ATM-STK-04",
		Description: "Maintains pan-European demand-capacity balance (dDCB), FF-ICE/R1 filing, and A-FUA release.",
	}).Stage(stage)
	stkEasa := (&models.Stakeholder{
		Name:        "EASA & National Supervisory Authorities",
		IDAirbus:    "ATM-STK-05",
		Description: "Oversees EU 2017/373 safety arguments, Part-IS cyber risk management, and CP1 compliance.",
	}).Stage(stage)

	lib.RootStakeholders = append(lib.RootStakeholders, stkAnsp, stkAirline, stkMil, stkNm, stkEasa)

	// Concerns & WBS SubConcerns
	con4D := (&models.Concern{
		Name:             "Synchronize 4D Trajectory Air-Ground Baseline",
		IDAirbus:         "TBO-C01",
		Priority:         models.High,
		Description:      "Align airborne FMS predictions, ANSP ground Flight Objects, and NM trajectory views in real time.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_075,
	}).Stage(stage)
	conEpp := (&models.Concern{
		Name:             "Downlink ADS-C EPP 4D Trajectory Predictions",
		IDAirbus:         "TBO-C01.1",
		Priority:         models.High,
		Description:      "Ingest airborne gross-mass estimates, speed schedules, and Lateral/Vertical/Time predictions via ATN B2.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_075,
	}).Stage(stage)
	conCta := (&models.Concern{
		Name:             "Negotiate Cross-Border E-AMAN CTA Constraints",
		IDAirbus:         "TBO-C01.2",
		Priority:         models.High,
		Description:      "Propagate Controlled Time of Arrival constraints across upstream multi-ANSP sectors via IOP.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_050,
	}).Stage(stage)

	conCivMil := (&models.Concern{
		Name:             "Coordinate Dynamic Civil-Military CDM (A-FUA)",
		IDAirbus:         "TBO-C02",
		Priority:         models.High,
		Description:      "Share real-time ARES activation/deactivation via ASM-SWIM to minimize civil flight-plan circumnavigation.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_075,
	}).Stage(stage)
	conAres := (&models.Concern{
		Name:             "Automate Real-Time ARES Release to FOCs & NM",
		IDAirbus:         "TBO-C02.1",
		Priority:         models.Medium,
		Description:      "Publish AIXM 5.1 airspace reservation updates with sub-minute lead times for tactical trajectory revision.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_050,
	}).Stage(stage)

	conCyber := (&models.Concern{
		Name:             "Harden SWIM Yellow Profile Cyber Resilience",
		IDAirbus:         "TBO-C03",
		Priority:         models.High,
		Description:      "Enforce EACP mutual-TLS PKI authentication, schema validation, and Part-IS intrusion containment.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_050,
	}).Stage(stage)
	conDdcb := (&models.Concern{
		Name:             "Optimize Network Demand-Capacity Balancing",
		IDAirbus:         "TBO-C04",
		Priority:         models.Medium,
		Description:      "Replace coarse CASA ground delays with surgical STAM cherry-picking and FF-ICE pre-departure negotiation.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_075,
	}).Stage(stage)
	conCert := (&models.Concern{
		Name:             "Certify IOP Safety & Mixed-Equipage Operations",
		IDAirbus:         "TBO-C05",
		Priority:         models.High,
		Description:      "Demonstrate ED-153 SWAL-3 assurance and safe coexistence of ATN-B2 and legacy voice/B1 traffic.",
		IsWithCompletion: true,
		Completion:       models.PERCENT_025,
	}).Stage(stage)

	lib.RootConcerns = append(lib.RootConcerns, con4D, conCivMil, conCyber, conDdcb, conCert)

	// Deliverables & PBS SubDeliverables
	delConops := (&models.Deliverable{
		Name:        "SESAR TBO Concept of Operations",
		Description: "Pan-European operational concept covering FF-ICE planning, RBT execution, and E-AMAN horizon.",
	}).Stage(stage)
	delRbt := (&models.Deliverable{
		Name:        "Reference Business Trajectory Lifecycle Spec",
		Description: "State transitions from Shared Business Trajectory (SBT) to agreed RBT and tactical updates.",
	}).Stage(stage)
	delAfua := (&models.Deliverable{
		Name:        "Dynamic A-FUA & ARES Operational Procedures",
		Description: "Civil-military collaborative decision-making workflow across AMC, Wing Ops, NMOC, and ACCs.",
	}).Stage(stage)

	delSwim := (&models.Deliverable{
		Name:        "SWIM Trajectory & ASM Service Specification",
		Description: "Yellow Profile AMQP 1.0 pub/sub service definitions for flight object and airspace status exchange.",
	}).Stage(stage)
	delFixm := (&models.Deliverable{
		Name:        "FIXM v4.3 Flight & 4D Trajectory Schema",
		Description: "Canonical XML/JSON trajectory constraints, 4D points, and CTA tolerances across IOP peers.",
	}).Stage(stage)
	delAixm := (&models.Deliverable{
		Name:        "AIXM 5.1 Dynamic Airspace Reservation ICD",
		Description: "Digital NOTAM and ARES temporal volume encoding for automated FOC/NM consumption.",
	}).Stage(stage)

	delAtn := (&models.Deliverable{
		Name:        "ATN B2 ADS-C & CPDLC Air-Ground ICD",
		Description: "EUROCAE ED-228A / ED-229A datalink message sets over VDL Mode 2 and Iris Satcom.",
	}).Stage(stage)
	delSafety := (&models.Deliverable{
		Name:        "TBO Safety & Part-IS Cyber Assurance Case",
		Description: "Consolidated FHA/PSSA/SSA safety argument and EASA Part-IS cybersecurity risk dossier.",
	}).Stage(stage)

	lib.RootDeliverables = append(lib.RootDeliverables, delConops, delSwim, delAtn, delSafety)

	// Viewpoints (NAF v4)
	viewNov := (&models.View{
		Name:        "NOV-2 Operational Trajectory CDM Viewpoint",
		Description: "Describes operational nodes, RBT negotiation exchanges, and civil-military airspace coordination.",
	}).Stage(stage)
	viewNsv := (&models.View{
		Name:        "NSV-1 SWIM & ATN-B2 System Interface Viewpoint",
		Description: "Describes IOP Flight Object peers, SWIM Yellow Profile brokers, and ATN-B2 air-ground routers.",
	}).Stage(stage)
	viewAssure := (&models.View{
		Name:        "Safety & Part-IS Cyber Assurance Viewpoint",
		Description: "Describes hazard mitigations, PKI trust boundaries, and degraded mixed-equipage fallback modes.",
	}).Stage(stage)
	lib.RootViews = append(lib.RootViews, viewNov, viewNsv, viewAssure)

	// Ontology Concepts
	cptRbt := (&models.Concept{Name: "Reference Business Trajectory (RBT)", Tools: []*models.Tool{toolNaf, toolSwim}}).Stage(stage)
	cptEpp := (&models.Concept{Name: "Extended Projected Profile (EPP)", Tools: []*models.Tool{toolNaf}}).Stage(stage)
	cptCta := (&models.Concept{Name: "Controlled Time of Arrival (CTA)", Tools: []*models.Tool{toolNaf}}).Stage(stage)
	cptAres := (&models.Concept{Name: "Automated Airspace Reservation (ARES)", Tools: []*models.Tool{toolSwim}}).Stage(stage)
	cptPki := (&models.Concept{Name: "EACP SWIM PKI Trust Anchor", Tools: []*models.Tool{toolSwim}}).Stage(stage)
	cptStam := (&models.Concept{Name: "Short-Term ATFCM Measure (STAM)", Tools: []*models.Tool{toolNaf}}).Stage(stage)
	lib.RootConcepts = append(lib.RootConcepts, cptRbt, cptEpp, cptCta, cptAres, cptPki, cptStam)

	// Requirements
	reqIop := (&models.Requirement{
		Name:          "REQ-TBO-01: Cross-Border Flight Object Sync Latency <= 2.0 s",
		SupportLevels: []*models.SupportLevel{supMandatory, supIop},
	}).Stage(stage)
	reqPki := (&models.Requirement{
		Name:          "REQ-TBO-02: Mutual-TLS EACP PKI Auth on All SWIM Subscriptions",
		SupportLevels: []*models.SupportLevel{supMandatory},
	}).Stage(stage)
	reqAres := (&models.Requirement{
		Name:          "REQ-TBO-03: Civil Plume/ARES Re-Routing Opportunity within 60 s",
		SupportLevels: []*models.SupportLevel{supIop},
	}).Stage(stage)
	reqMix := (&models.Requirement{
		Name:          "REQ-TBO-04: Safe Separation under 30%-85% Mixed ATN-B2 Equipage",
		SupportLevels: []*models.SupportLevel{supMandatory},
	}).Stage(stage)
	lib.RootRequirements = append(lib.RootRequirements, reqIop, reqPki, reqAres, reqMix)

	// Notes & AnalysisNeeds
	noteCp1 := (&models.Note{
		Name: "EU Regulation 2021/116 (Common Project One - AF5 SWIM & AF6 Initial TBO) mandates ADS-C EPP ground ingestion and FF-ICE R1 services.",
	}).Stage(stage)
	noteIop := (&models.Note{
		Name: "WBS concerns consume upstream CONOPS/ICD deliverables and produce downstream FIXM/AIXM schemas and Part-IS safety cases.",
	}).Stage(stage)
	lib.Notes = append(lib.Notes, noteCp1, noteIop)

	needSat := (&models.AnalysisNeed{Name: "VDL Mode 2 vs Iris Satcom Datalink Channel Saturation Simulation in Core European Airspace"}).Stage(stage)
	needEaman := (&models.AnalysisNeed{Name: "Multi-Airport E-AMAN Horizon Overlap & CTA Absorption Trade-Off Study"}).Stage(stage)
	lib.AnalysisNeeds = append(lib.AnalysisNeeds, needSat, needEaman)

	// =========================================================================
	// Diagram 1: TBO Stakeholder & Operational Needs Overview
	// =========================================================================
	addNoteShape(stage, diag1, noteCp1, 40, 20, 330, 80)
	addRequirementShape(stage, diag1, reqIop, 430, 20, 310, 70)
	addRequirementShape(stage, diag1, reqPki, 810, 20, 310, 70)
	addRequirementShape(stage, diag1, reqMix, 1190, 20, 310, 70)

	addStakeholderShape(stage, diag1, stkAnsp, 40, 140, 280, 75)
	addStakeholderShape(stage, diag1, stkAcc, 80, 245, 260, 70)
	addStakeholderShape(stage, diag1, stkTma, 80, 345, 260, 70)
	addStakeholderShape(stage, diag1, stkAirline, 40, 455, 280, 75)
	addStakeholderShape(stage, diag1, stkCrew, 80, 560, 260, 70)
	addStakeholderShape(stage, diag1, stkMil, 40, 670, 280, 75)
	addStakeholderShape(stage, diag1, stkNm, 40, 780, 280, 75)
	addStakeholderShape(stage, diag1, stkEasa, 40, 890, 280, 75)

	addConcernShape(stage, diag1, con4D, 450, 180, 300, 75)
	addConcernShape(stage, diag1, conCivMil, 450, 350, 300, 75)
	addConcernShape(stage, diag1, conCyber, 450, 520, 300, 75)
	addConcernShape(stage, diag1, conDdcb, 450, 690, 300, 75)
	addConcernShape(stage, diag1, conCert, 450, 860, 300, 75)

	addDeliverableShape(stage, diag1, delConops, 870, 210, 300, 75)
	addDeliverableShape(stage, diag1, delSwim, 870, 420, 300, 75)
	addDeliverableShape(stage, diag1, delAtn, 870, 630, 300, 75)
	addDeliverableShape(stage, diag1, delSafety, 870, 840, 300, 75)

	addViewShape(stage, diag1, viewNov, 1280, 250, 280, 75)
	addViewShape(stage, diag1, viewNsv, 1280, 520, 280, 75)
	addViewShape(stage, diag1, viewAssure, 1280, 800, 280, 75)

	linkNoteStakeholder(stage, diag1, noteCp1, stkAnsp)
	linkStakeholderSub(stage, diag1, stkAnsp, stkAcc)
	linkStakeholderSub(stage, diag1, stkAnsp, stkTma)
	linkStakeholderSub(stage, diag1, stkAirline, stkCrew)

	linkStakeholderConcern(stage, diag1, stkAcc, con4D)
	linkStakeholderConcern(stage, diag1, stkTma, con4D)
	linkStakeholderConcern(stage, diag1, stkCrew, con4D)
	linkStakeholderConcern(stage, diag1, stkAirline, conDdcb)
	linkStakeholderConcern(stage, diag1, stkMil, conCivMil)
	linkStakeholderConcern(stage, diag1, stkNm, conCivMil)
	linkStakeholderConcern(stage, diag1, stkNm, conDdcb)
	linkStakeholderConcern(stage, diag1, stkAnsp, conCyber)
	linkStakeholderConcern(stage, diag1, stkEasa, conCyber)
	linkStakeholderConcern(stage, diag1, stkEasa, conCert)

	linkRequirementConcern(stage, diag1, reqIop, con4D)
	linkRequirementConcern(stage, diag1, reqPki, conCyber)
	linkRequirementConcern(stage, diag1, reqMix, conCert)

	linkConcernOutput(stage, diag1, con4D, delConops)
	linkConcernOutput(stage, diag1, con4D, delAtn)
	linkConcernOutput(stage, diag1, conCivMil, delSwim)
	linkConcernOutput(stage, diag1, conCyber, delSwim)
	linkConcernOutput(stage, diag1, conDdcb, delConops)
	linkConcernInput(stage, diag1, delConops, conCert)
	linkConcernInput(stage, diag1, delSwim, conCert)
	linkConcernInput(stage, diag1, delAtn, conCert)
	linkConcernOutput(stage, diag1, conCert, delSafety)

	linkDeliverableView(stage, diag1, delConops, viewNov)
	linkDeliverableView(stage, diag1, delSwim, viewNsv)
	linkDeliverableView(stage, diag1, delAtn, viewNsv)
	linkDeliverableView(stage, diag1, delSafety, viewAssure)

	// =========================================================================
	// Diagram 2: 4D Trajectory & Civil-Military WBS-PBS Thread
	// =========================================================================
	addNoteShape(stage, diag2, noteIop, 40, 30, 360, 80)

	addConcernShape(stage, diag2, con4D, 40, 170, 290, 75)
	addConcernShape(stage, diag2, conEpp, 410, 120, 300, 75)
	addConcernShape(stage, diag2, conCta, 410, 240, 300, 75)

	addConcernShape(stage, diag2, conCivMil, 40, 430, 290, 75)
	addConcernShape(stage, diag2, conAres, 410, 430, 300, 75)
	addConcernShape(stage, diag2, conCyber, 410, 600, 300, 75)
	addConcernShape(stage, diag2, conCert, 410, 760, 300, 75)

	addDeliverableShape(stage, diag2, delAtn, 820, 110, 300, 75)
	addDeliverableShape(stage, diag2, delConops, 820, 260, 300, 75)
	addDeliverableShape(stage, diag2, delSwim, 820, 490, 300, 75)
	addDeliverableShape(stage, diag2, delSafety, 820, 760, 300, 75)

	addDeliverableShape(stage, diag2, delRbt, 1230, 200, 300, 75)
	addDeliverableShape(stage, diag2, delAfua, 1230, 320, 300, 75)
	addDeliverableShape(stage, diag2, delFixm, 1230, 450, 300, 75)
	addDeliverableShape(stage, diag2, delAixm, 1230, 570, 300, 75)

	linkNoteConcern(stage, diag2, noteIop, con4D)
	linkConcernSub(stage, diag2, con4D, conEpp)
	linkConcernSub(stage, diag2, con4D, conCta)
	linkConcernSub(stage, diag2, conCivMil, conAres)

	linkDeliverableSub(stage, diag2, delConops, delRbt)
	linkDeliverableSub(stage, diag2, delConops, delAfua)
	linkDeliverableSub(stage, diag2, delSwim, delFixm)
	linkDeliverableSub(stage, diag2, delSwim, delAixm)

	linkConcernOutput(stage, diag2, conEpp, delAtn)
	linkConcernOutput(stage, diag2, conCta, delRbt)
	linkConcernOutput(stage, diag2, conCta, delFixm)
	linkConcernOutput(stage, diag2, conAres, delAfua)
	linkConcernOutput(stage, diag2, conAres, delAixm)
	linkConcernOutput(stage, diag2, conCyber, delSwim)
	linkConcernInput(stage, diag2, delAtn, conCert)
	linkConcernInput(stage, diag2, delSwim, conCert)
	linkConcernOutput(stage, diag2, conCert, delSafety)

	// =========================================================================
	// Diagram 3: NAF Viewpoints, SWIM Ontology & Requirements
	// =========================================================================
	addDeliverableShape(stage, diag3, delRbt, 40, 120, 290, 75)
	addDeliverableShape(stage, diag3, delAfua, 40, 270, 290, 75)
	addDeliverableShape(stage, diag3, delFixm, 40, 450, 290, 75)
	addDeliverableShape(stage, diag3, delAixm, 40, 600, 290, 75)
	addDeliverableShape(stage, diag3, delSafety, 40, 760, 290, 75)

	addViewShape(stage, diag3, viewNov, 430, 190, 290, 75)
	addViewShape(stage, diag3, viewNsv, 430, 510, 290, 75)
	addViewShape(stage, diag3, viewAssure, 430, 760, 290, 75)

	addConceptShape(stage, diag3, cptRbt, 830, 100, 290, 70)
	addConceptShape(stage, diag3, cptCta, 830, 210, 290, 70)
	addConceptShape(stage, diag3, cptStam, 830, 320, 290, 70)
	addConceptShape(stage, diag3, cptEpp, 830, 460, 290, 70)
	addConceptShape(stage, diag3, cptAres, 830, 580, 290, 70)
	addConceptShape(stage, diag3, cptPki, 830, 760, 290, 70)

	addRequirementShape(stage, diag3, reqIop, 1230, 180, 310, 75)
	addRequirementShape(stage, diag3, reqAres, 1230, 450, 310, 75)
	addRequirementShape(stage, diag3, reqPki, 1230, 680, 310, 75)
	addRequirementShape(stage, diag3, reqMix, 1230, 810, 310, 75)

	linkDeliverableView(stage, diag3, delRbt, viewNov)
	linkDeliverableView(stage, diag3, delAfua, viewNov)
	linkDeliverableView(stage, diag3, delFixm, viewNsv)
	linkDeliverableView(stage, diag3, delAixm, viewNsv)
	linkDeliverableView(stage, diag3, delSafety, viewAssure)

	linkViewConcept(stage, diag3, viewNov, cptRbt)
	linkViewConcept(stage, diag3, viewNov, cptCta)
	linkViewConcept(stage, diag3, viewNov, cptStam)
	linkViewConcept(stage, diag3, viewNsv, cptEpp)
	linkViewConcept(stage, diag3, viewNsv, cptAres)
	linkViewConcept(stage, diag3, viewAssure, cptPki)

	linkDeliverableConcept(stage, diag3, delFixm, cptEpp)
	linkDeliverableConcept(stage, diag3, delAixm, cptAres)

	linkRequirementView(stage, diag3, reqIop, viewNov)
	linkRequirementConcept(stage, diag3, reqIop, cptCta)
	linkRequirementConcept(stage, diag3, reqAres, cptAres)
	linkRequirementView(stage, diag3, reqPki, viewAssure)
	linkRequirementConcept(stage, diag3, reqPki, cptPki)
	linkRequirementView(stage, diag3, reqMix, viewAssure)

	return stage
}

func normalizeCaptureDiagramShapeNames(diag *models.Diagram) {
	for _, sh := range diag.Concept_Shapes {
		if sh.Concept != nil {
			sh.Name = sh.Concept.Name + "-" + diag.Name
		}
	}
	for _, sh := range diag.Concern_Shapes {
		if sh.Concern != nil {
			sh.Name = sh.Concern.Name + "-" + diag.Name
		}
	}
	for _, sh := range diag.Deliverable_Shapes {
		if sh.Deliverable != nil {
			sh.Name = sh.Deliverable.Name + "-" + diag.Name
		}
	}
	for _, sh := range diag.Stakeholder_Shapes {
		if sh.Stakeholder != nil {
			sh.Name = sh.Stakeholder.Name + "-" + diag.Name
		}
	}
	for _, sh := range diag.View_Shapes {
		if sh.View != nil {
			sh.Name = sh.View.Name + "-" + diag.Name
		}
	}
	for _, sh := range diag.Requirement_Shapes {
		if sh.Requirement != nil {
			sh.Name = sh.Requirement.Name + "-" + diag.Name
		}
	}
	for _, sh := range diag.Note_Shapes {
		if sh.Note != nil {
			sh.Name = sh.Note.Name + "-" + diag.Name
		}
	}
	for _, sh := range diag.Library_Shapes {
		if sh.Library != nil {
			sh.Name = sh.Library.Name + "-" + diag.Name
		}
	}
}

// sanitizeIso15288GapAnalysis cleans shape placeholder names and root library metadata in iso_15288_gap_analysis.go
// while preserving its domain content, coordinates, and active link control points.
func sanitizeIso15288GapAnalysis(t *testing.T, path string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed reading %s: %v", path, err)
	}
	stage := models.NewStage("iso_15288_gap_analysis")
	if err := models.ParseAstFromBytes(stage, raw); err != nil {
		t.Fatalf("failed parsing %s: %v", path, err)
	}

	for _, lib := range stage.GetInstancesSorted[*models.Library]() {
		if lib.IsRootLibrary && strings.TrimSpace(lib.Name) == "" {
			lib.Name = "ISO/IEC/IEEE 15288 Business & Mission Analysis"
		}
	}

	reachableCP := make(map[*models.ControlPointShape]bool)
	for _, diag := range stage.GetInstancesSorted[*models.Diagram]() {
		if diag.Name == "Default Diagram" {
			diag.Name = "Business & Mission Analysis"
		}
		diag.IsEditable_ = true
		normalizeCaptureDiagramShapeNames(diag)
		for _, l := range diag.ConcernOutputShapes {
			for _, cp := range l.ControlPointShapes {
				reachableCP[cp] = true
			}
		}
		for _, l := range diag.StakeholderConcernShapes {
			for _, cp := range l.ControlPointShapes {
				reachableCP[cp] = true
			}
		}
		for _, l := range diag.DeliverableConceptShapes {
			if l.StartOrientation == "" {
				l.StartOrientation = models.ORIENTATION_HORIZONTAL
				l.EndOrientation = models.ORIENTATION_HORIZONTAL
				l.StartRatio = 0.5
				l.EndRatio = 0.5
				l.CornerOffsetRatio = 1.2
			}
			for _, cp := range l.ControlPointShapes {
				reachableCP[cp] = true
			}
		}
	}
	for _, cp := range stage.GetInstancesSorted[*models.ControlPointShape]() {
		if !reachableCP[cp] {
			cp.Unstage(stage)
		}
	}

	settleAndWriteCaptureStage(t, stage, path)
}

// sanitizeIso15288Lifecycle normalizes shape names in iso_15288_lifecycle.go while keeping all libraries, diagrams, and 64 LibraryShapes intact.
func sanitizeIso15288Lifecycle(t *testing.T, path string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed reading %s: %v", path, err)
	}
	stage := models.NewStage("iso_15288_lifecycle")
	if err := models.ParseAstFromBytes(stage, raw); err != nil {
		t.Fatalf("failed parsing %s: %v", path, err)
	}
	for _, diag := range stage.GetInstancesSorted[*models.Diagram]() {
		normalizeCaptureDiagramShapeNames(diag)
	}
	settleAndWriteCaptureStage(t, stage, path)
}

func TestGenerateExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("set GENERATE_EXAMPLES=1 to regenerate capture examples")
	}

	dataDir := "data"

	settleAndWriteCaptureStage(t, buildSimpleDroneCapture(), filepath.Join(dataDir, "simple_drone_capture.go"))
	settleAndWriteCaptureStage(t, buildSimpleDroneCapture(), filepath.Join(dataDir, "stage.go"))
	settleAndWriteCaptureStage(t, buildSimpleDSMWorkbench(), filepath.Join(dataDir, "simple_dsm_workbench.go"))
	settleAndWriteCaptureStage(t, buildSesarTboConops(), filepath.Join(dataDir, "sesar_tbo_conops.go"))
	sanitizeIso15288GapAnalysis(t, filepath.Join(dataDir, "iso_15288_gap_analysis.go"))
	sanitizeIso15288Lifecycle(t, filepath.Join(dataDir, "iso_15288_lifecycle.go"))
}

func TestExamplesLoadAndMenu(t *testing.T) {
	expectedExamples := []string{
		"iso_15288_gap_analysis.go",
		"iso_15288_lifecycle.go",
		"sesar_tbo_conops.go",
		"simple_drone_capture.go",
		"simple_dsm_workbench.go",
	}

	entries, err := os.ReadDir("data")
	if err != nil {
		t.Fatalf("failed reading data dir: %v", err)
	}

	var gotExamples []string
	hasStageGo := false
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		if e.Name() == "stage.go" {
			hasStageGo = true
			continue
		}
		gotExamples = append(gotExamples, e.Name())
	}
	slices.Sort(gotExamples)

	if !hasStageGo {
		t.Errorf("expected data/stage.go to exist for dev/tests")
	}
	if !slices.Equal(gotExamples, expectedExamples) {
		t.Fatalf("unexpected examples in data/: got %v, want %v", gotExamples, expectedExamples)
	}

	allFiles := append(slices.Clone(expectedExamples), "stage.go")
	for _, name := range allFiles {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("data", name)
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed reading %s: %v", path, err)
			}
			content := string(raw)
			if strings.Contains(content, "-Default Diagram") || strings.Contains(content, "C1-Default Diagram") {
				t.Errorf("%s contains placeholder shape names", name)
			}

			stage := models.NewStage(name)
			if err := models.ParseAstFromBytes(stage, raw); err != nil {
				t.Fatalf("ParseAstFromBytes(%s) failed: %v", name, err)
			}
			stage.ComputeReverseMaps()
			stage.ComputeInstancesNb()
			stage.ComputeReferenceAndOrders()

			models.DataFS = &dataFS
			mux := http.NewServeMux()
			stager := models.NewStager(mux, stage, newNoopCaptureProbe())

			rootLib := stager.GetRootLibrary()
			if rootLib == nil || strings.TrimSpace(rootLib.Name) == "" {
				t.Errorf("%s: expected non-empty root library name", name)
			}

			checkedCount := 0
			for _, d := range stage.GetInstancesSorted[*models.Diagram]() {
				if d.IsChecked {
					checkedCount++
				}
			}
			if checkedCount == 0 {
				t.Errorf("%s: expected at least one checked diagram", name)
			}
			if stager.GetSvgObject() == nil {
				t.Errorf("%s: expected active SVG object to be rendered", name)
			}
		})
	}

	// Verify Examples menu buttons from embedded DataFS exclude stage.go and list all 5 examples.
	models.DataFS = &dataFS
	menuStage := models.NewStage("menuCheck")
	stager := models.NewStager(http.NewServeMux(), menuStage, newNoopCaptureProbe())
	treeStage := stager.GetTreeStage()

	var examplesNode *tree.Node
	for _, tr := range treeStage.GetInstances() {
		if treeObj, ok := tr.(*tree.Tree); ok {
			for _, rn := range treeObj.RootNodes {
				if rn.Name == "Examples" {
					examplesNode = rn
				}
			}
		}
	}
	if examplesNode == nil || examplesNode.Menu == nil {
		t.Fatalf("expected Examples node with Menu in Library Tree")
	}

	var buttonNames []string
	for _, btn := range examplesNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Errorf("stage.go must be hidden from Examples menu")
		}
		buttonNames = append(buttonNames, btn.Name)
	}
	slices.Sort(buttonNames)
	if !slices.Equal(buttonNames, expectedExamples) {
		t.Fatalf("Examples menu buttons mismatch: got %v, want %v", buttonNames, expectedExamples)
	}
}
