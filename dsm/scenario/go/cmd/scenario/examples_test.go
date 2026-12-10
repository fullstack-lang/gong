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

	"github.com/fullstack-lang/gong/dsm/scenario/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type noopScenarioProbe struct {
	formStage *form.Stage
}

func newNoopScenarioProbe() *noopScenarioProbe {
	return &noopScenarioProbe{formStage: form.NewStage("scenarioExamplesProbe")}
}

func (p *noopScenarioProbe) Refresh()                                         {}
func (p *noopScenarioProbe) GetFormStage() *form.Stage                        { return p.formStage }
func (p *noopScenarioProbe) GetDataEditor() *split.AsSplit                    { return &split.AsSplit{} }
func (p *noopScenarioProbe) GetDiagramEditor() *split.AsSplitArea             { return &split.AsSplitArea{} }
func (p *noopScenarioProbe) FillUpFormFromGongstruct(any, string)             {}
func (p *noopScenarioProbe) AddNotification(time.Time, string)                {}
func (p *noopScenarioProbe) CommitNotificationTable()                         {}
func (p *noopScenarioProbe) ResetNotifications()                              {}
func (p *noopScenarioProbe) SetMaxElementsNbPerGongStructNode(int)            {}
func (p *noopScenarioProbe) GetMaxElementsNbPerGongStructNode() int           { return 100 }
func (p *noopScenarioProbe) AddCommitNavigationNode(func(models.GongNodeIF))  {}
func (p *noopScenarioProbe) SetCommitMode(bool)                               {}
func (p *noopScenarioProbe) RefreshNavigationTree()                           {}
func (p *noopScenarioProbe) GetProbeLoadStageName() string                    { return "probeLoad" }
func (p *noopScenarioProbe) UpdateSliceOfPointersCallback(any, string, any)   {}
func (p *noopScenarioProbe) SetUpdateSliceOfPointersCallback(func(any, string, any)) {
}

func utcDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func settleAndWriteScenarioStage(t *testing.T, stage *models.Stage, outPath string) {
	t.Helper()
	models.Sanitize(stage)
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	mux := http.NewServeMux()
	models.NewStager(mux, stage, newNoopScenarioProbe())
	stage.Commit()

	stage.SetGongMarshallingMode(models.GongMarshallingNormal)
	if err := os.Remove(outPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("failed removing %s: %v", outPath, err)
	}
	stage.MarshallFile(outPath)
}

func newScenarioDiagram(stage *models.Stage, sc *models.Scenario, name, desc string, checked bool, start, end time.Time, tickYears int) *models.Diagram {
	d := (&models.Diagram{
		Name:                                name,
		Description:                         desc,
		IsChecked:                           checked,
		IsShowPrefix:                        false,
		IsEvolutionDirectionsNodeExpanded:   true,
		IsActorStatesNodeExpanded:           true,
		IsParametersNodeExpanded:            true,
		IsParametersAggregatesNodeExpanded:  true,
		IsActorStateTransitionsNodeExpanded: true,
		AxisOrign_X:                         110,
		AxisOrign_Y:                         630,
		VerticalAxis_Top_Y:                  45,
		VerticalAxis_Bottom_Y:               690,
		VerticalAxis_StrokeWidth:            2.5,
		HorizontalAxis_Right_X:              1340,
		Start:                               start,
		End:                                 end,
		NumberOfYearsBetweenTicks:           tickYears,
	}).Stage(stage)
	d.IsExpanded = checked
	sc.Diagrams = append(sc.Diagrams, d)
	return d
}

func addEvoDir(stage *models.Stage, sc *models.Scenario, diag *models.Diagram, name, desc string, x, y, w, h float64) *models.EvolutionDirection {
	ed := (&models.EvolutionDirection{
		Name:        name,
		Description: desc,
	}).Stage(stage)
	sc.EvolutionDirections = append(sc.EvolutionDirections, ed)
	sh := (&models.EvolutionDirectionShape{
		Name:               name,
		EvolutionDirection: ed,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.EvolutionDirectionShapes = append(diag.EvolutionDirectionShapes, sh)
	return ed
}

func addActorStateWithShape(stage *models.Stage, sc *models.Scenario, diag *models.Diagram, name, desc string, prob models.ProbabilityEnum, x, y, w, h float64) (*models.ActorState, *models.ActorStateShape) {
	as := (&models.ActorState{
		Name:             name,
		Description:      desc,
		IsWithProbaility: true,
		Probability:      prob,
	}).Stage(stage)
	sc.ActorStates = append(sc.ActorStates, as)
	sh := (&models.ActorStateShape{
		Name:       name,
		ActorState: as,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.ActorStateShapes = append(diag.ActorStateShapes, sh)
	return as, sh
}

func addParamWithShape(stage *models.Stage, sc *models.Scenario, diag *models.Diagram, name, desc, tag string, isResp bool, dir models.DirectionType, start, end time.Time, force, x, y, w, h float64) *models.Parameter {
	p := (&models.Parameter{
		Name:        name,
		Description: desc,
		Tag:         tag,
		IsResponse:  isResp,
		Start:       start,
		End:         end,
		Force:       force,
	}).Stage(stage)
	sc.Parameters = append(sc.Parameters, p)
	sh := (&models.ParameterShape{
		Name:      name,
		Parameter: p,
		Direction: dir,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.ParameterShapes = append(diag.ParameterShapes, sh)
	return p
}

func addParamAggregateWithShape(stage *models.Stage, sc *models.Scenario, diag *models.Diagram, name, desc, tag string, dir models.DirectionType, params []*models.Parameter, x, y, w, h float64) *models.ParametersAggregate {
	agg := (&models.ParametersAggregate{
		Name:        name,
		Description: desc,
		Tag:         tag,
		Parameters:  params,
	}).Stage(stage)
	sc.ParametersAggretates = append(sc.ParametersAggretates, agg)
	sh := (&models.ParametersAggregateShape{
		Name:              name,
		ScenarioParameter: agg,
		Direction:         dir,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(stage)
	diag.ScenarioParameterShapes = append(diag.ScenarioParameterShapes, sh)
	return agg
}

func addTransitionWithArc(stage *models.Stage, sc *models.Scenario, diag *models.Diagram, name string, startSh, endSh *models.ActorStateShape, yRelMid float64, justifications ...*models.Parameter) *models.ActorStateTransition {
	tr := (&models.ActorStateTransition{
		Name:           name,
		StartState:     startSh.ActorState,
		EndState:       endSh.ActorState,
		Justifications: justifications,
	}).Stage(stage)
	sc.ActorStateTransitions = append(sc.ActorStateTransitions, tr)
	tsh := (&models.ActorStateTransitionShape{
		Name:                 name,
		ActorStateTransition: tr,
		Start:                startSh,
		End:                  endSh,
	}).Stage(stage)
	if yRelMid != 0 {
		cp := (&models.ControlPointShape{
			Name:                        "Control Point Shape in " + name + " 0",
			X_Relative:                  1.25,
			Y_Relative:                  yRelMid,
			IsStartShapeTheClosestShape: true,
		}).Stage(stage)
		tsh.ControlPointShapes = append(tsh.ControlPointShapes, cp)
	}
	diag.ActorStateTransitionShapes = append(diag.ActorStateTransitionShapes, tsh)
	return tr
}

// 1. Simple 1: Enterprise B2B SaaS European Market Entry Foresight (2026-2030)
func buildSimpleSaasMarketEntry() *models.Stage {
	stage := models.NewStage("simple_saas_market_entry")

	lib := (&models.Library{
		Name:                   "Enterprise B2B SaaS European Market Entry Foresight",
		Description:            "Strategic foresight model evaluating EU AI Act / DORA sovereign residency compliance, incumbent bundling counter-moves, and SI channel scaling.",
		IsRootLibrary:          true,
		IsAnalysesNodeExpanded: true,
		IsExpandedTmp:          true,
		NbPixPerCharacter:      8,
	}).Stage(stage)
	lib.IsExpanded = true

	userVp := (&models.User{Name: "VP EMEA Strategy & Regulatory Affairs"}).Stage(stage)
	grpGtm := (&models.Group{
		Name:    "EMEA Market Entry Steering Board",
		UserUse: []*models.UserUse{(&models.UserUse{Name: "Strategy Lead", User: userVp}).Stage(stage)},
	}).Stage(stage)
	geoEu := (&models.GeoObject{Name: "DACH, France & Benelux Regulated Enterprise Corridor"}).Stage(stage)
	mapEu := (&models.MapObject{Name: "EU Sovereign Cloud Regions & Financial Hubs"}).Stage(stage)
	docDora := (&models.Document{
		Name:         "EU DORA & AI Act Cloud Procurement Assessment",
		GeoObjectUse: []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "EU Scope", GeoObject: geoEu}).Stage(stage)},
	}).Stage(stage)

	analysis := (&models.Analysis{
		Name:                    "EU Sovereign Cloud & AI SaaS Market Entry (2026-2030)",
		Description:             "Four-year strategic trajectory from US-hosted design-partner pilots to regulated European category leadership.",
		IsScenariosNodeExpanded: true,
		GroupUse:                []*models.GroupUse{(&models.GroupUse{Name: "GTM Board", Group: grpGtm}).Stage(stage)},
		GeoObjectUse:            []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "Target Corridor", GeoObject: geoEu}).Stage(stage)},
		MapUse:                  []*models.MapObjectUse{(&models.MapObjectUse{Name: "EU Cloud Map", Map: mapEu}).Stage(stage)},
	}).Stage(stage)
	analysis.IsExpanded = true
	lib.Analyses = append(lib.Analyses, analysis)

	sc := (&models.Scenario{
		Name:                                "Regulated Enterprise SaaS Expansion Trajectory",
		Description:                         "Sovereign EU hosting and local Systems Integrator co-sell overcome initial DORA compliance lockouts and legacy bundling.",
		IsDiagramsNodeExpanded:              true,
		IsActorStatesNodeExpanded:           true,
		IsActorStateTransitionsNodeExpanded: true,
		IsEvolutionDirectionsNodeExpanded:   true,
		IsParametersNodeExpanded:            true,
		IsParametersAggretatesNodeExpanded:  true,
	}).Stage(stage)
	sc.IsExpanded = true
	analysis.Scenarios = append(analysis.Scenarios, sc)

	diag := newScenarioDiagram(stage, sc,
		"EMEA Regulated Market Penetration Trajectory (2026-2030)",
		"Timeline from 3% design-partner pilots in 2026 to 28% pan-European regulated enterprise market share by 2030.",
		true, utcDate(2026, 1, 1), utcDate(2030, 12, 31), 1,
	)
	(&models.Workspace{Name: "Default", SelectedDiagram: diag}).Stage(stage)

	addEvoDir(stage, sc, diag, "European Category Leadership (>25% Regulated Share)", "Dominant multi-country enterprise adoption with sovereign compliance moat.", 130, 45, 250, 50)
	addEvoDir(stage, sc, diag, "Compliant Regional Foothold", "Validated sovereign cloud deployment with initial Tier-1 logos.", 130, 340, 230, 48)
	addEvoDir(stage, sc, diag, "Regulatory Lockout & Pilot Churn", "Blocked by DORA/AI Act procurement audits and incumbent ERP bundling.", 130, 650, 250, 50)

	_, s1 := addActorStateWithShape(stage, sc, diag,
		"US-Hosted Seed Pilots Only (3% EU Share)",
		"Unregulated tech adopters only; blocked from banking and industrial RFPs.",
		models.PERCENT_100, 180, 510, 235, 78,
	)
	_, s2 := addActorStateWithShape(stage, sc, diag,
		"Frankfurt Sovereign Region & BSI C5 Live (9% Share)",
		"EU-resident control plane and DORA audit pack unlock German & French RFPs.",
		models.PERCENT_75, 470, 380, 235, 78,
	)
	_, s3 := addActorStateWithShape(stage, sc, diag,
		"DACH & France Tier-1 Banking Rollout (18% Share)",
		"Repeatable SI-assisted deployments across regulated financial & manufacturing accounts.",
		models.PERCENT_75, 770, 240, 235, 78,
	)
	_, s4 := addActorStateWithShape(stage, sc, diag,
		"Pan-European Category Leader (28% Share)",
		"Standard enterprise reference platform across EMEA with net dollar retention > 125%.",
		models.PERCENT_50, 1070, 120, 235, 78,
	)

	pDora := addParamWithShape(stage, sc, diag,
		"DORA & EU AI Act Data Residency Gate",
		"Mandatory EU data residency, BYOK encryption, and third-party ICT risk clauses in Tier-1 RFPs.",
		"REG-EU-01", false, models.DIRECTION_DOWN, utcDate(2026, 3, 1), utcDate(2027, 6, 1), -0.35,
		430, 530, 220, 72,
	)
	pDora.DocumentUse = []*models.DocumentUse{(&models.DocumentUse{Name: "DORA Assessment", Document: docDora}).Stage(stage)}

	pSov := addParamWithShape(stage, sc, diag,
		"Frankfurt Sovereign Cloud & BSI C5 / ISO 42001",
		"Dedicated EU-sovereign deployment with customer-managed HSM keys and automated compliance evidence.",
		"GTM-RESP-01", true, models.DIRECTION_UP, utcDate(2026, 7, 1), utcDate(2028, 1, 1), 0.55,
		430, 240, 220, 72,
	)
	pBundle := addParamWithShape(stage, sc, diag,
		"Legacy ERP Incumbent Discount Bundling",
		"Aggressive defensive discounting by legacy suite vendors during multi-year renewal cycles.",
		"COMP-02", false, models.DIRECTION_DOWN, utcDate(2027, 9, 1), utcDate(2029, 3, 1), -0.30,
		780, 410, 220, 72,
	)
	pSi := addParamWithShape(stage, sc, diag,
		"European SI Co-Sell & Zero-ETL Connectors",
		"Certified delivery practices at 4 European Systems Integrators plus turnkey SAP/Snowflake connectors.",
		"GTM-RESP-02", true, models.DIRECTION_UP, utcDate(2028, 1, 1), utcDate(2030, 6, 1), 0.60,
		780, 110, 220, 72,
	)

	addParamAggregateWithShape(stage, sc, diag,
		"Sovereign GTM Execution Lever",
		"Combined compliance moat and local SI ecosystem acceleration.",
		"AGG-GTM", models.DIRECTION_UP, []*models.Parameter{pSov, pSi},
		590, 60, 230, 68,
	)

	addTransitionWithArc(stage, sc, diag, "Sovereign Cloud Unlocks Regulated RFPs", s1, s2, 0.2, pDora, pSov)
	addTransitionWithArc(stage, sc, diag, "Tier-1 Banking & Industrial Reference Wins", s2, s3, 0.2, pSov, pBundle)
	addTransitionWithArc(stage, sc, diag, "Partner Ecosystem Scales Across EMEA", s3, s4, 0.2, pSi)

	return stage
}

// 2. Simple 2: Regional Power Grid Winter Peak & Interconnector Contingency Scenario
func buildSimpleGridWinterCrisis() *models.Stage {
	stage := models.NewStage("simple_grid_winter_crisis")

	lib := (&models.Library{
		Name:                   "Regional Power Grid Winter Peak Contingency Foresight",
		Description:            "Transmission System Operator (TSO) operational foresight for a compound winter Dunkelflaute cold snap and subsea HVDC interconnector trip.",
		IsRootLibrary:          true,
		IsAnalysesNodeExpanded: true,
		IsExpandedTmp:          true,
		NbPixPerCharacter:      8,
	}).Stage(stage)
	lib.IsExpanded = true

	geoGrid := (&models.GeoObject{Name: "North-West European Synchronous Zone & North Sea HVDC Corridor"}).Stage(stage)
	docEntsoe := (&models.Document{
		Name:         "ENTSO-E Winter Adequacy Outlook & System Defence Plan",
		GeoObjectUse: []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "Synchronous Zone", GeoObject: geoGrid}).Stage(stage)},
	}).Stage(stage)

	analysis := (&models.Analysis{
		Name:                    "TSO Winter Dunkelflaute & HVDC Bipole Outage Contingency",
		Description:             "Operational adequacy evolution across normal dispatch, blocking anticyclone stress, industrial demand response, and grid recovery.",
		IsScenariosNodeExpanded: true,
		GeoObjectUse:            []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "Grid Footprint", GeoObject: geoGrid}).Stage(stage)},
	}).Stage(stage)
	analysis.IsExpanded = true
	lib.Analyses = append(lib.Analyses, analysis)

	sc := (&models.Scenario{
		Name:                                "Winter Cold-Snap & Subsea Interconnector Trip",
		Description:                         "Fast industrial demand-response, BESS frequency containment, and cross-border balancing avert rotating load-shedding.",
		IsDiagramsNodeExpanded:              true,
		IsActorStatesNodeExpanded:           true,
		IsActorStateTransitionsNodeExpanded: true,
		IsEvolutionDirectionsNodeExpanded:   true,
		IsParametersNodeExpanded:            true,
		IsParametersAggretatesNodeExpanded:  true,
	}).Stage(stage)
	sc.IsExpanded = true
	analysis.Scenarios = append(analysis.Scenarios, sc)

	diag := newScenarioDiagram(stage, sc,
		"Grid Adequacy & Reserve Margin Trajectory (2026-2029 Winter Windows)",
		"TSO adequacy trajectory through compound cold-snap wind drought, HVDC trip, and automated flexibility response.",
		true, utcDate(2026, 1, 1), utcDate(2029, 12, 31), 1,
	)
	(&models.Workspace{Name: "Default", SelectedDiagram: diag}).Stage(stage)

	addEvoDir(stage, sc, diag, "Nominal 50.00 Hz Stability (>12% Reserve Margin)", "Full FCR/aFRR reserve adequacy and unconstrained cross-border exchanges.", 130, 45, 260, 50)
	addEvoDir(stage, sc, diag, "TSO Alert State — Flexibility & Strategic Reserves Active", "Market scarcity pricing and contracted industrial demand-side response dispatched.", 130, 345, 260, 52)
	addEvoDir(stage, sc, diag, "Emergency State — Rotating Brownout / Load-Shedding", "Reserve exhaustion below N-1 security criterion.", 130, 650, 260, 50)

	_, s1 := addActorStateWithShape(stage, sc, diag,
		"Normal Winter Dispatch (14% Reserve Margin)",
		"Balanced wind, nuclear/thermal baseload, and full HVDC interconnector import capacity.",
		models.PERCENT_100, 180, 140, 235, 78,
	)
	_, s2 := addActorStateWithShape(stage, sc, diag,
		"Tight Margin Alert under Blocking Cold Snap",
		"-8 C heating demand surge coincides with <6% wind output across North Sea basin.",
		models.PERCENT_75, 470, 330, 235, 78,
	)
	_, s3 := addActorStateWithShape(stage, sc, diag,
		"Contained Peak Stress via 2.2 GW Demand Response",
		"HVDC bipole trip absorbed by BESS synthetic inertia and industrial load curtailment without consumer blackouts.",
		models.PERCENT_75, 770, 465, 240, 82,
	)
	_, s4 := addActorStateWithShape(stage, sc, diag,
		"Restored N-1 Adequacy & Pumped-Hydro Refill",
		"Atlantic frontal wind recovery and PICASSO/MARI cross-border balancing restore full operating reserves.",
		models.PERCENT_100, 1075, 170, 235, 78,
	)

	pCold := addParamWithShape(stage, sc, diag,
		"Blocking Anticyclone (-8 C & Wind Drought)",
		"Multi-day electric heat-pump peak (+9.5 GW) coupled with pan-regional wind capacity factor below 6%.",
		"MET-01", false, models.DIRECTION_DOWN, utcDate(2026, 11, 1), utcDate(2027, 6, 1), -0.50,
		430, 185, 225, 72,
	)
	pCold.DocumentUse = []*models.DocumentUse{(&models.DocumentUse{Name: "Winter Outlook", Document: docEntsoe}).Stage(stage)}

	pHvdc := addParamWithShape(stage, sc, diag,
		"Unplanned 1.4 GW Subsea HVDC Anchor Trip",
		"Instantaneous loss of 1,400 MW imported capacity during evening ramp hour.",
		"N1-FAULT-02", false, models.DIRECTION_DOWN, utcDate(2027, 6, 1), utcDate(2028, 3, 1), -0.45,
		690, 225, 225, 72,
	)
	pDr := addParamWithShape(stage, sc, diag,
		"Automated 2.2 GW Industrial Demand Response & BESS",
		"Sub-second 800 MW grid-scale battery FCR injection followed by 1.4 GW aluminum/electrolysis flex curtailment.",
		"TSO-FLEX-01", true, models.DIRECTION_UP, utcDate(2027, 9, 1), utcDate(2028, 12, 1), 0.55,
		770, 565, 230, 72,
	)
	pMari := addParamWithShape(stage, sc, diag,
		"Alpine Pumped-Hydro & MARI Cross-Border aFRR",
		"Coordinated ENTSO-E MARI/PICASSO balancing activation and synoptic wind front arrival.",
		"TSO-FLEX-02", true, models.DIRECTION_UP, utcDate(2028, 6, 1), utcDate(2029, 9, 1), 0.60,
		1050, 420, 230, 72,
	)

	addParamAggregateWithShape(stage, sc, diag,
		"Compound Winter Adequacy Shock",
		"Simultaneous meteorological Dunkelflaute and N-1 HVDC interconnector loss.",
		"AGG-SHOCK", models.DIRECTION_DOWN, []*models.Parameter{pCold, pHvdc},
		555, 65, 230, 68,
	)

	addTransitionWithArc(stage, sc, diag, "Dunkelflaute Erodes Day-Ahead Margin", s1, s2, 0.25, pCold)
	addTransitionWithArc(stage, sc, diag, "HVDC Trip Contained by BESS & Industrial Flex", s2, s3, 0.25, pHvdc, pDr)
	addTransitionWithArc(stage, sc, diag, "Cross-Border Balancing & Wind Front Recovery", s3, s4, -0.25, pDr, pMari)

	return stage
}

// 3. Complex 1: Sanitize & preserve historical foresight model from former "sceanrio examples.go" as geopolitical_power_scenarios.go
func sanitizeGeopoliticalPowerScenarios(t *testing.T, path string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed reading %s: %v", path, err)
	}

	stage := models.NewStage("geopolitical_power_scenarios")
	if err := models.ParseAstFromBytes(stage, raw); err != nil {
		t.Fatalf("failed parsing %s: %v", path, err)
	}

	models.Sanitize(stage)

	// Ensure clean root library title and expanded UX flags
	var rootLib *models.Library
	for _, lib := range stage.GetInstancesSorted[*models.Library]() {
		if lib.IsRootLibrary {
			rootLib = lib
		}
	}
	if rootLib == nil {
		libs := stage.GetInstancesSorted[*models.Library]()
		if len(libs) > 0 {
			rootLib = libs[0]
			rootLib.IsRootLibrary = true
		}
	}
	if rootLib != nil {
		if strings.TrimSpace(rootLib.Name) == "" {
			rootLib.Name = "Historical & Geopolitical Power Scenarios"
		}
		if strings.TrimSpace(rootLib.Description) == "" {
			rootLib.Description = "Reference scenario foresight collection featuring George Kennan's 1946 Long Telegram analysis of Soviet power, narrative character trajectory analysis, and adoption horizon forecasting."
		}
		rootLib.IsExpanded = true
		rootLib.IsExpandedTmp = true
		rootLib.IsAnalysesNodeExpanded = true
	}

	// Collect all non-placeholder Analyses across the stage (in the original file, Analyses were staged as orphans before reattachment)
	keptAnalyses := make(map[*models.Analysis]bool)
	var orderedAnalyses []*models.Analysis
	for _, an := range stage.GetInstancesSorted[*models.Analysis]() {
		if an.Name == "US Elections" {
			an.Unstage(stage)
			continue
		}
		an.IsExpanded = true
		an.IsScenariosNodeExpanded = true
		keptAnalyses[an] = true
		orderedAnalyses = append(orderedAnalyses, an)
	}
	if rootLib != nil {
		rootLib.Analyses = orderedAnalyses
	}

	// Keep only scenarios attached to kept analyses
	keptScenarios := make(map[*models.Scenario]bool)
	for an := range keptAnalyses {
		for _, sc := range an.Scenarios {
			keptScenarios[sc] = true
			if sc.Name == "Penetration Forcast" {
				sc.Name = "Technology Penetration Forecast"
			}
		}
	}
	for _, sc := range stage.GetInstancesSorted[*models.Scenario]() {
		if !keptScenarios[sc] {
			sc.Unstage(stage)
		}
	}

	// Keep only diagrams, states, transitions, directions, parameters, and aggregates belonging to kept scenarios
	keptDiagrams := make(map[*models.Diagram]bool)
	keptStates := make(map[*models.ActorState]bool)
	keptTransitions := make(map[*models.ActorStateTransition]bool)
	keptEvoDirs := make(map[*models.EvolutionDirection]bool)
	keptParams := make(map[*models.Parameter]bool)
	keptAggs := make(map[*models.ParametersAggregate]bool)

	var kennanDiagram *models.Diagram
	for sc := range keptScenarios {
		for _, d := range sc.Diagrams {
			keptDiagrams[d] = true
			if sc.Name == "Kennan's analysis" && (d.Name == "New Diagram" || strings.HasPrefix(d.Name, "Kennan")) {
				d.Name = "Kennan's Long Telegram Trajectory (1900-1932)"
				kennanDiagram = d
			}
			if d.Name == "Reference penetration forcast" {
				d.Name = "Reference Penetration Forecast"
			}
		}
		for _, as := range sc.ActorStates {
			keptStates[as] = true
		}
		var validTr []*models.ActorStateTransition
		for _, tr := range sc.ActorStateTransitions {
			if tr.StartState == nil || tr.EndState == nil {
				tr.Unstage(stage)
				continue
			}
			if strings.TrimSpace(tr.Name) == "" {
				tr.Name = "Visionary Revolutionary Phase to Dictatorial Consolidation"
			}
			tr.Name = strings.ReplaceAll(tr.Name, "PoliticalPersonality ofSoviet Power", "Political Personality of Soviet Power")
			tr.Name = strings.ReplaceAll(tr.Name, "Rick is empathic", "Rick is empathetic")
			keptTransitions[tr] = true
			validTr = append(validTr, tr)
		}
		sc.ActorStateTransitions = validTr

		for _, ed := range sc.EvolutionDirections {
			if ed.Name == "Dictactorship" {
				ed.Name = "Dictatorship"
			}
			keptEvoDirs[ed] = true
		}
		for _, p := range sc.Parameters {
			if p.Name == "Conservatisme" {
				p.Name = "Conservatism"
			}
			p.Name = strings.TrimSpace(p.Name)
			keptParams[p] = true
		}
		var validAgg []*models.ParametersAggregate
		for _, agg := range sc.ParametersAggretates {
			if strings.TrimSpace(agg.Name) == "" {
				agg.Unstage(stage)
				continue
			}
			keptAggs[agg] = true
			validAgg = append(validAgg, agg)
		}
		sc.ParametersAggretates = validAgg
	}

	if kennanDiagram != nil {
		for d := range keptDiagrams {
			d.IsChecked = (d == kennanDiagram)
			d.IsExpanded = (d == kennanDiagram)
		}
		if ws := models.GetWorkspace(stage); ws != nil {
			ws.SelectedDiagram = kennanDiagram
		}
	}

	for _, d := range stage.GetInstancesSorted[*models.Diagram]() {
		if !keptDiagrams[d] {
			d.Unstage(stage)
		}
	}
	for _, as := range stage.GetInstancesSorted[*models.ActorState]() {
		if !keptStates[as] {
			as.Unstage(stage)
		}
	}
	for _, tr := range stage.GetInstancesSorted[*models.ActorStateTransition]() {
		if !keptTransitions[tr] {
			tr.Unstage(stage)
		}
	}
	for _, ed := range stage.GetInstancesSorted[*models.EvolutionDirection]() {
		if !keptEvoDirs[ed] {
			ed.Unstage(stage)
		}
	}
	for _, p := range stage.GetInstancesSorted[*models.Parameter]() {
		if !keptParams[p] {
			p.Unstage(stage)
		}
	}
	for _, agg := range stage.GetInstancesSorted[*models.ParametersAggregate]() {
		if !keptAggs[agg] {
			agg.Unstage(stage)
		}
	}

	// Clean shapes & typos across kept diagrams
	keptASShapes := make(map[*models.ActorStateShape]bool)
	keptASTShapes := make(map[*models.ActorStateTransitionShape]bool)
	keptEDShapes := make(map[*models.EvolutionDirectionShape]bool)
	keptPShapes := make(map[*models.ParameterShape]bool)
	keptPAShapes := make(map[*models.ParametersAggregateShape]bool)
	keptCPShapes := make(map[*models.ControlPointShape]bool)

	for d := range keptDiagrams {
		for _, sh := range d.ActorStateShapes {
			sh.Name = strings.ReplaceAll(sh.Name, "PoliticalPersonality ofSoviet Power", "Political Personality of Soviet Power")
			sh.Name = strings.ReplaceAll(sh.Name, "Rick is empathic", "Rick is empathetic")
			keptASShapes[sh] = true
		}
		for _, sh := range d.EvolutionDirectionShapes {
			if sh.Name == "Dictactorship" {
				sh.Name = "Dictatorship"
			}
			if sh.Name == "Emphatic" {
				sh.Name = "Empathetic"
			}
			keptEDShapes[sh] = true
		}
		for _, sh := range d.ParameterShapes {
			if sh.Name == "Ilsa is bak in his life" {
				sh.Name = "Ilsa is back in his life"
			}
			if sh.Name == "Conservatisme" {
				sh.Name = "Conservatism"
			}
			sh.Name = strings.TrimSpace(sh.Name)
			keptPShapes[sh] = true
		}
		var validPAS []*models.ParametersAggregateShape
		for _, sh := range d.ScenarioParameterShapes {
			if sh.ScenarioParameter == nil || !keptAggs[sh.ScenarioParameter] {
				sh.Unstage(stage)
				continue
			}
			keptPAShapes[sh] = true
			validPAS = append(validPAS, sh)
		}
		d.ScenarioParameterShapes = validPAS

		var validAST []*models.ActorStateTransitionShape
		for _, sh := range d.ActorStateTransitionShapes {
			if sh.ActorStateTransition == nil || !keptTransitions[sh.ActorStateTransition] {
				sh.Unstage(stage)
				continue
			}
			sh.Name = sh.ActorStateTransition.Name
			keptASTShapes[sh] = true
			validAST = append(validAST, sh)
			for i, cp := range sh.ControlPointShapes {
				cp.Name = "Control Point Shape in " + sh.Name + " " + string(rune('0'+i))
				keptCPShapes[cp] = true
			}
		}
		d.ActorStateTransitionShapes = validAST
	}

	for _, sh := range stage.GetInstancesSorted[*models.ActorStateShape]() {
		if !keptASShapes[sh] {
			sh.Unstage(stage)
		}
	}
	for _, sh := range stage.GetInstancesSorted[*models.ActorStateTransitionShape]() {
		if !keptASTShapes[sh] {
			sh.Unstage(stage)
		}
	}
	for _, sh := range stage.GetInstancesSorted[*models.EvolutionDirectionShape]() {
		if !keptEDShapes[sh] {
			sh.Unstage(stage)
		}
	}
	for _, sh := range stage.GetInstancesSorted[*models.ParameterShape]() {
		if !keptPShapes[sh] {
			sh.Unstage(stage)
		}
	}
	for _, sh := range stage.GetInstancesSorted[*models.ParametersAggregateShape]() {
		if !keptPAShapes[sh] {
			sh.Unstage(stage)
		}
	}
	for _, cp := range stage.GetInstancesSorted[*models.ControlPointShape]() {
		if !keptCPShapes[cp] {
			cp.Unstage(stage)
		}
	}

	settleAndWriteScenarioStage(t, stage, path)
}

// 4. Complex 2: European Air Traffic Network Multi-Hazard Disruption Foresight (EUROCONTROL EACCC)
func buildEuropeanAtmCrisisForesight() *models.Stage {
	stage := models.NewStage("european_atm_crisis_foresight")

	lib := (&models.Library{
		Name:                   "EUROCONTROL EACCC Pan-European ATM Multi-Hazard Foresight",
		Description:            "European Aviation Crisis Coordination Cell (EACCC) strategic & operational scenario analysis covering compound volcanic ash plumes, GNSS interference, and SWIM cyber containment.",
		IsRootLibrary:          true,
		IsAnalysesNodeExpanded: true,
		IsExpandedTmp:          true,
		NbPixPerCharacter:      8,
	}).Stage(stage)
	lib.IsExpanded = true

	// Users, Groups, GeoObjects, MapObjects & Documents
	uChair := (&models.User{Name: "EACCC Crisis Cell Chair"}).Stage(stage)
	uNmoc := (&models.User{Name: "EUROCONTROL NMOC Operations Director"}).Stage(stage)
	uEasa := (&models.User{Name: "EASA Safety & Part-IS Cyber Coordinator"}).Stage(stage)

	gEaccc := (&models.Group{
		Name: "EACCC Pan-European Crisis Cell",
		UserUse: []*models.UserUse{
			(&models.UserUse{Name: "Crisis Chair", User: uChair}).Stage(stage),
			(&models.UserUse{Name: "NMOC Director", User: uNmoc}).Stage(stage),
			(&models.UserUse{Name: "EASA Liaison", User: uEasa}).Stage(stage),
		},
	}).Stage(stage)

	geoAsh := (&models.GeoObject{Name: "North-West Atlantic & UK/Shanwick Volcanic Ash Plume Corridor"}).Stage(stage)
	geoGnss := (&models.GeoObject{Name: "Baltic, Eastern Flank & Black Sea FIR GNSS Jamming Zone"}).Stage(stage)
	geoCore := (&models.GeoObject{Name: "Core European Upper Airspace (MUAC / DFS / DSNA / NATS)"}).Stage(stage)
	mapEcac := (&models.MapObject{Name: "ECAC 41-State Airspace & IFPS Flow Footprint"}).Stage(stage)

	docVacp := (&models.Document{
		Name:         "ICAO EUR Doc 019 Volcanic Ash Contingency Plan (SVRA)",
		GeoObjectUse: []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "North Atlantic Plume", GeoObject: geoAsh}).Stage(stage)},
	}).Stage(stage)
	docGnss := (&models.Document{
		Name:         "EASA SIB 2022-02R3 GNSS Spoofing & DME/DME Fallback Bulletin",
		GeoObjectUse: []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "Eastern FIRs", GeoObject: geoGnss}).Stage(stage)},
	}).Stage(stage)
	docPartIS := (&models.Document{
		Name:         "EUROCONTROL EACP & EASA Part-IS SWIM Cyber Incident Playbook",
		GeoObjectUse: []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "ECAC Core", GeoObject: geoCore}).Stage(stage)},
	}).Stage(stage)

	analysis := (&models.Analysis{
		Name:                    "ECAC Multi-Hazard Airspace & Digital Thread Resilience (2026-2031)",
		Description:             "Evaluates network capacity, safety margins, and recovery trajectories under compound geophysical/RFI compression and SWIM cyber incidents.",
		IsScenariosNodeExpanded: true,
		GroupUse:                []*models.GroupUse{(&models.GroupUse{Name: "EACCC Cell", Group: gEaccc}).Stage(stage)},
		GeoObjectUse: []*models.GeoObjectUse{
			(&models.GeoObjectUse{Name: "Ash Corridor", GeoObject: geoAsh}).Stage(stage),
			(&models.GeoObjectUse{Name: "GNSS Zone", GeoObject: geoGnss}).Stage(stage),
			(&models.GeoObjectUse{Name: "Core ACCs", GeoObject: geoCore}).Stage(stage),
		},
		MapUse: []*models.MapObjectUse{(&models.MapObjectUse{Name: "ECAC Map", Map: mapEcac}).Stage(stage)},
	}).Stage(stage)
	analysis.IsExpanded = true
	lib.Analyses = append(lib.Analyses, analysis)

	// Scenario 1: Compound Volcanic Ash + GNSS Jamming Compression
	sc1 := (&models.Scenario{
		Name:                                "1. Volcanic Ash Plume & Eastern FIR GNSS Jamming Compression",
		Description:                         "Icelandic eruption ash cloud closes North-West oceanic entry while Eastern FIR GNSS spoofing squeezes traffic into Central European ACCs.",
		IsDiagramsNodeExpanded:              true,
		IsActorStatesNodeExpanded:           true,
		IsActorStateTransitionsNodeExpanded: true,
		IsEvolutionDirectionsNodeExpanded:   true,
		IsParametersNodeExpanded:            true,
		IsParametersAggretatesNodeExpanded:  true,
	}).Stage(stage)
	sc1.IsExpanded = true

	diag1 := newScenarioDiagram(stage, sc1,
		"1. Compound Ash Plume & GNSS Jamming Network Trajectory",
		"ECAC network evolution from 34,500 flights/day summer baseline through dual-axis airspace squeeze to SVRA/DME-DME stabilized recovery.",
		true, utcDate(2026, 1, 1), utcDate(2031, 1, 1), 1,
	)

	addEvoDir(stage, sc1, diag1, "Nominal Network Throughput (>98% Punctuality, <0.8 min ATFM Delay)", "Full ECAC sector capacity with unconstrained NAT & Eastern trunk routes.", 130, 45, 275, 52)
	addEvoDir(stage, sc1, diag1, "Managed Degraded Flow — SVRA & DME/DME Contingency Corridors", "Safety-case corridors preserve 78%-85% core traffic without safety net overload.", 130, 345, 275, 52)
	addEvoDir(stage, sc1, diag1, "Network Gridlock & Precautionary Ground-Stop (<45% Capacity)", "Uncontained sector overload, diversion saturation, and hub wave collapse.", 130, 648, 275, 52)

	_, a1 := addActorStateWithShape(stage, sc1, diag1,
		"Nominal Summer Peak Flow (34,500 Flights/Day)",
		"Balanced North Atlantic tracks and core MUAC/DFS/DSNA upper sectors.",
		models.PERCENT_100, 165, 135, 225, 78,
	)
	_, a2 := addActorStateWithShape(stage, sc1, diag1,
		"Dual-Flank Airspace Squeeze (NAT Ash + Baltic GNSS RFI)",
		"2.0 mg/m3 ash cloud shifts NAT tracks south while GNSS spoofing degrades RNP approaches in Eastern FIRs.",
		models.PERCENT_75, 425, 320, 230, 80,
	)
	_, a3 := addActorStateWithShape(stage, sc1, diag1,
		"Core ACC Overload & Hub Wave Dislocation (>7 min/flt Delay)",
		"Lateral traffic funneling saturates Reims, Karlsruhe, and Maastricht upper sectors.",
		models.PERCENT_50, 690, 490, 235, 82,
	)
	_, a4 := addActorStateWithShape(stage, sc1, diag1,
		"Stabilized SVRA Ash Corridors & Terrestrial DME/DME Ops",
		"Airline engine-manufacturer SVRA safety cases and terrestrial DME/DME nav fallback reopen 82% capacity.",
		models.PERCENT_75, 955, 325, 235, 80,
	)
	_, a5 := addActorStateWithShape(stage, sc1, diag1,
		"Coordinated NMOC Slot Re-Sync & Full Flow Restoration",
		"VAAC dispersion clearance and dynamic RAD/STAM relaxation restore pan-European schedule integrity.",
		models.PERCENT_75, 1135, 150, 225, 78,
	)

	pAsh := addParamWithShape(stage, sc1, diag1,
		"Icelandic Explosive Eruption (>2.0 mg/m3 Ash Plume FL250-FL410)",
		"London/Toulouse VAAC red/grey contamination zones across Shanwick, Scottish, and Brest FIRs.",
		"HAZ-ASH-01", false, models.DIRECTION_DOWN, utcDate(2026, 6, 1), utcDate(2027, 9, 1), -0.55,
		390, 175, 225, 72,
	)
	pAsh.DocumentUse = []*models.DocumentUse{(&models.DocumentUse{Name: "VACP Doc 019", Document: docVacp}).Stage(stage)}
	pAsh.GeoObjectUse = []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "NAT Plume", GeoObject: geoAsh}).Stage(stage)}

	pGnss := addParamWithShape(stage, sc1, diag1,
		"Persistent Multi-Constellation GNSS Spoofing on Eastern Flank",
		"FMS position jumps, ADS-B NIC=0 degradation, and false GPWS terrain alerts across 6 adjacent FIRs.",
		"HAZ-RFI-02", false, models.DIRECTION_DOWN, utcDate(2026, 9, 1), utcDate(2028, 6, 1), -0.45,
		660, 205, 225, 72,
	)
	pGnss.DocumentUse = []*models.DocumentUse{(&models.DocumentUse{Name: "EASA SIB", Document: docGnss}).Stage(stage)}

	pSvra := addParamWithShape(stage, sc1, diag1,
		"Airline SVRA Safety Case & LIDAR Plume Nowcasting",
		"Safety Risk Assessment (SVRA) ingestion of satellite/LIDAR ash concentration avoids blanket FIR closures.",
		"MIT-EACCC-01", true, models.DIRECTION_UP, utcDate(2027, 9, 1), utcDate(2029, 6, 1), 0.50,
		720, 585, 225, 72,
	)
	pDme := addParamWithShape(stage, sc1, diag1,
		"Minimum Operational Network DME/DME & IRS Reversion",
		"Protected terrestrial DME/DME RNAV backbone and ANSP ADS-B validation via Multilateration (WAM).",
		"MIT-EACCC-02", true, models.DIRECTION_UP, utcDate(2028, 3, 1), utcDate(2030, 6, 1), 0.55,
		985, 515, 225, 72,
	)

	addParamAggregateWithShape(stage, sc1, diag1,
		"Multi-Vector Airspace Compression Shock",
		"Simultaneous geophysical NAT closure and Eastern flank navigation interference.",
		"AGG-ATM-SHOCK", models.DIRECTION_DOWN, []*models.Parameter{pAsh, pGnss},
		520, 60, 235, 68,
	)
	addParamAggregateWithShape(stage, sc1, diag1,
		"EACCC Coordinated Technical & Flow Mitigation",
		"Combined SVRA ash-concentration routing, DME/WAM surveillance resilience, and NMOC STAM re-routing.",
		"AGG-ATM-MIT", models.DIRECTION_UP, []*models.Parameter{pSvra, pDme},
		1065, 625, 240, 68,
	)

	addTransitionWithArc(stage, sc1, diag1, "Ash Plume & GNSS RFI Compress Core Routes", a1, a2, 0.2, pAsh, pGnss)
	addTransitionWithArc(stage, sc1, diag1, "Funneled Traffic Saturates Central Upper ACCs", a2, a3, 0.2, pAsh, pGnss)
	addTransitionWithArc(stage, sc1, diag1, "EACCC Activates SVRA & DME/DME Backbone", a3, a4, -0.2, pSvra, pDme)
	addTransitionWithArc(stage, sc1, diag1, "Direct Pre-Tactical Mitigation Bypassing Gridlock", a2, a4, -0.35, pSvra, pDme)
	addTransitionWithArc(stage, sc1, diag1, "Plume Dispersion & NMOC Slot Re-Synchronization", a4, a5, -0.2, pDme)

	// Scenario 2: SWIM Yellow-Profile Cyber Incident & OLDI/AMHS Fallback
	sc2 := (&models.Scenario{
		Name:                                "2. SWIM Yellow-Profile Cyber Intrusion & Zero-Trust Containment",
		Description:                         "Compromised third-party edge certificate injects malformed FIXM messages; ANSPs isolate SWIM broker onto legacy OLDI/AMHS before EACP PKI re-keying.",
		IsDiagramsNodeExpanded:              true,
		IsActorStatesNodeExpanded:           false,
		IsActorStateTransitionsNodeExpanded: false,
		IsEvolutionDirectionsNodeExpanded:   false,
		IsParametersNodeExpanded:            false,
		IsParametersAggretatesNodeExpanded:  false,
	}).Stage(stage)
	sc2.IsExpanded = false

	diag2 := newScenarioDiagram(stage, sc2,
		"2. SWIM Cyber Quarantine, OLDI Fallback & EACP Re-Keying",
		"Part-IS cyber containment trajectory across SWIM pub/sub quarantine, point-to-point OLDI continuity, and clean PKI restoration.",
		false, utcDate(2026, 1, 1), utcDate(2030, 1, 1), 1,
	)

	addEvoDir(stage, sc2, diag2, "Trusted SWIM FF-ICE & Cross-Border IOP Operations", "Authenticated AMQP 1.0 trajectory pub/sub across ANSPs, FOCs, and NMOC.", 130, 45, 265, 50)
	addEvoDir(stage, sc2, diag2, "Isolated Legacy OLDI / AMHS Safe Continuity", "SWIM external feeds quarantined while core ATC separation continues on closed IP networks.", 130, 345, 265, 50)
	addEvoDir(stage, sc2, diag2, "Corrupted Flight Plan Database & ATC Capacity Freeze", "Uncontained flight-data poisoning across interconnected FDPS nodes.", 130, 648, 265, 50)

	_, c1 := addActorStateWithShape(stage, sc2, diag2,
		"Nominal SWIM Yellow-Profile Pub/Sub Operations",
		"Full FIXM/AIXM/IWXXM exchange across NMOC, ANSPs, and airline FOCs.",
		models.PERCENT_100, 180, 140, 235, 78,
	)
	_, c2 := addActorStateWithShape(stage, sc2, diag2,
		"Malformed FIXM Injection & Edge Broker Quarantine",
		"Part-IS SIEM detects anomalous schema payloads; EACP CRL revokes compromised edge certificate in <12 min.",
		models.PERCENT_75, 475, 340, 235, 78,
	)
	_, c3 := addActorStateWithShape(stage, sc2, diag2,
		"Ring-Fenced OLDI / ADEXP Tactical ATC Continuity",
		"Core ACC separation maintained at 80% sector capacity over isolated bilateral OLDI links.",
		models.PERCENT_75, 775, 375, 235, 78,
	)
	_, c4 := addActorStateWithShape(stage, sc2, diag2,
		"HSM Root Re-Keying & Staged SWIM Service Re-Onboarding",
		"Hardware-attested EACP mTLS certificates and strict XML/JSON schema firewalls restore full SWIM thread.",
		models.PERCENT_100, 1075, 155, 235, 78,
	)

	pExploit := addParamWithShape(stage, sc2, diag2,
		"Compromised Third-Party Meteo/FOC Edge Credentials",
		"Replay and schema-fuzzing attempt against SWIM Yellow-Profile AMQP message brokers.",
		"CYB-01", false, models.DIRECTION_DOWN, utcDate(2026, 6, 1), utcDate(2027, 6, 1), -0.50,
		450, 185, 225, 72,
	)
	pExploit.DocumentUse = []*models.DocumentUse{(&models.DocumentUse{Name: "Part-IS Playbook", Document: docPartIS}).Stage(stage)}

	pFirewall := addParamWithShape(stage, sc2, diag2,
		"Automated Schema Guard & EACP Instant CRL Revocation",
		"Deterministic DMZ message boundary drops non-conformant FIXM frames before FDPS ingestion.",
		"CYB-RESP-01", true, models.DIRECTION_UP, utcDate(2027, 1, 1), utcDate(2028, 6, 1), 0.55,
		620, 525, 225, 72,
	)
	pRekey := addParamWithShape(stage, sc2, diag2,
		"HSM Attested PKI Re-Keying & Bilateral Shadow Replay",
		"Staged 24-hour shadow verification of SWIM Flight Objects against OLDI baseline prior to cutover.",
		"CYB-RESP-02", true, models.DIRECTION_UP, utcDate(2028, 1, 1), utcDate(2029, 9, 1), 0.60,
		980, 480, 225, 72,
	)

	addParamAggregateWithShape(stage, sc2, diag2,
		"Part-IS Zero-Trust Cyber Containment Protocol",
		"Defense-in-depth schema isolation, EACP PKI revocation, and OLDI fallback.",
		"AGG-PART-IS", models.DIRECTION_UP, []*models.Parameter{pFirewall, pRekey},
		800, 610, 240, 68,
	)

	addTransitionWithArc(stage, sc2, diag2, "Edge Anomaly Triggers Automated Broker Quarantine", c1, c2, 0.2, pExploit, pFirewall)
	addTransitionWithArc(stage, sc2, diag2, "Graceful Reversion to Ring-Fenced OLDI/AMHS", c2, c3, 0.2, pFirewall)
	addTransitionWithArc(stage, sc2, diag2, "Attested EACP Re-Keying Restores Full SWIM", c3, c4, -0.25, pRekey)

	analysis.Scenarios = append(analysis.Scenarios, sc1, sc2)
	(&models.Workspace{Name: "Default", SelectedDiagram: diag1}).Stage(stage)

	return stage
}

// 5. Complex 3: Global Advanced Semiconductor Supply Chain Geopolitical & Fab-Disruption Scenarios
func buildSemiconductorSupplyForesight() *models.Stage {
	stage := models.NewStage("semiconductor_supply_foresight")

	lib := (&models.Library{
		Name:                   "Global Semiconductor Supply Chain Geopolitical & Fab Foresight",
		Description:            "Multi-horizon strategic foresight for sub-2nm AI/compute lithography bottlenecks, specialty material export controls, and automotive/avionics mature-node resilience (2026-2032).",
		IsRootLibrary:          true,
		IsAnalysesNodeExpanded: true,
		IsExpandedTmp:          true,
		NbPixPerCharacter:      8,
	}).Stage(stage)
	lib.IsExpanded = true

	uSupply := (&models.User{Name: "Chief Semiconductor Supply Resilience Officer"}).Stage(stage)
	gTaskforce := (&models.Group{
		Name:    "Aerospace, Automotive & Compute Silicon Taskforce",
		UserUse: []*models.UserUse{(&models.UserUse{Name: "Chair", User: uSupply}).Stage(stage)},
	}).Stage(stage)

	geoTaiwan := (&models.GeoObject{Name: "Hsinchu & Tainan Sub-3nm Foundry & CoWoS Cluster"}).Stage(stage)
	geoEuv := (&models.GeoObject{Name: "Veldhoven High-NA EUV Lithography & Optics Supply Chain"}).Stage(stage)
	geoSov := (&models.GeoObject{Name: "Dresden ESMC & Arizona Sovereign Fab Corridors"}).Stage(stage)
	mapChoke := (&models.MapObject{Name: "Global Wafer, EUV, Photoresist & OSAT Chokepoint Map"}).Stage(stage)

	docChips := (&models.Document{
		Name:         "EU Chips Act Pillar III Crisis Monitoring & Allocation Playbook",
		GeoObjectUse: []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "Dresden Hub", GeoObject: geoSov}).Stage(stage)},
	}).Stage(stage)
	docBom := (&models.Document{
		Name:         "Avionics & Automotive 28nm-65nm Dual-Foundry Qualification Dossier",
		GeoObjectUse: []*models.GeoObjectUse{(&models.GeoObjectUse{Name: "Foundry Cluster", GeoObject: geoTaiwan}).Stage(stage)},
	}).Stage(stage)

	analysis := (&models.Analysis{
		Name:                    "Leading-Edge & Mature-Node Silicon Supply Scenarios (2026-2032)",
		Description:             "Coupled geopolitical export-control, seismic fab-disruption, and sovereign capacity diversification scenarios.",
		IsScenariosNodeExpanded: true,
		GroupUse:                []*models.GroupUse{(&models.GroupUse{Name: "Silicon Taskforce", Group: gTaskforce}).Stage(stage)},
		GeoObjectUse: []*models.GeoObjectUse{
			(&models.GeoObjectUse{Name: "Taiwan Cluster", GeoObject: geoTaiwan}).Stage(stage),
			(&models.GeoObjectUse{Name: "EUV Hub", GeoObject: geoEuv}).Stage(stage),
			(&models.GeoObjectUse{Name: "Sovereign Fabs", GeoObject: geoSov}).Stage(stage),
		},
		MapUse: []*models.MapObjectUse{(&models.MapObjectUse{Name: "Chokepoint Map", Map: mapChoke}).Stage(stage)},
	}).Stage(stage)
	analysis.IsExpanded = true
	lib.Analyses = append(lib.Analyses, analysis)

	// Scenario 1: Sub-2nm Lithography & Advanced Packaging Geopolitical Bifurcation
	sc1 := (&models.Scenario{
		Name:                                "1. Sub-2nm Lithography Export Escalation & Sovereign Fab Ramp",
		Description:                         "Export controls on High-NA EUV servicing and critical minerals trigger a 38-week CoWoS/wafer crunch before US/EU sovereign fabs and UCIe chiplets rebalance supply.",
		IsDiagramsNodeExpanded:              true,
		IsActorStatesNodeExpanded:           true,
		IsActorStateTransitionsNodeExpanded: true,
		IsEvolutionDirectionsNodeExpanded:   true,
		IsParametersNodeExpanded:            true,
		IsParametersAggretatesNodeExpanded:  true,
	}).Stage(stage)
	sc1.IsExpanded = true

	diag1 := newScenarioDiagram(stage, sc1,
		"1. Leading-Edge Sub-2nm & CoWoS Supply Chain Trajectory (2026-2032)",
		"Six-year structural transition from single-region foundry concentration through export/material friction to multi-hub chiplet resilience.",
		true, utcDate(2026, 1, 1), utcDate(2032, 12, 31), 1,
	)

	addEvoDir(stage, sc1, diag1, "Multi-Region Foundry & Packaging Resilience (<14-Week Lead Time)", "Balanced East-Asia, US, and European wafer + advanced packaging capacity.", 130, 45, 275, 52)
	addEvoDir(stage, sc1, diag1, "Bifurcated Regional Allocation & Dual-Flow Compliance", "Parallel regional supply ecosystems with higher unit wafer cost but protected continuity.", 130, 345, 275, 52)
	addEvoDir(stage, sc1, diag1, "Acute Wafer & CoWoS Embargo / Allocation Freeze (>40-Week Delay)", "Severe AI, telecom, and defense hardware production halt.", 130, 648, 275, 52)

	_, f1 := addActorStateWithShape(stage, sc1, diag1,
		"Single-Region Sub-3nm Concentration (88% Global Share)",
		"High efficiency but extreme geographic concentration in advanced nodes and CoWoS interposers.",
		models.PERCENT_100, 165, 160, 225, 78,
	)
	_, f2 := addActorStateWithShape(stage, sc1, diag1,
		"Export Control & Specialty Gas / Gallium Quota Friction",
		"Reciprocal licensing on EUV spares, Fluorinated polyimides, and Germanium/Gallium substrates.",
		models.PERCENT_75, 425, 330, 230, 80,
	)
	_, f3 := addActorStateWithShape(stage, sc1, diag1,
		"38-Week Leading-Edge & Advanced Packaging Bottleneck",
		"CoWoS/HBM substrate shortage forces strict tier-allocation across hyperscalers and industrial OEMs.",
		models.PERCENT_50, 690, 485, 235, 82,
	)
	_, f4 := addActorStateWithShape(stage, sc1, diag1,
		"Sovereign US & EU Fab Volume Ramp (Arizona / Dresden)",
		"First wave of subsidized N2/N3 and specialty finFET lines reach >78% yield parity.",
		models.PERCENT_75, 955, 320, 235, 80,
	)
	_, f5 := addActorStateWithShape(stage, sc1, diag1,
		"Multi-Hub UCIe Chiplet Interoperability Equilibrium",
		"Modular die disaggregation lets OEMs mix mature I/O chiplets with dual-sourced compute dies.",
		models.PERCENT_50, 1135, 145, 225, 78,
	)

	pExport := addParamWithShape(stage, sc1, diag1,
		"Extraterritorial EUV Servicing & EDA Tool Controls",
		"Tightened export licensing on sub-2nm GAA EDA flows, DUV immersion, and High-NA EUV metrology.",
		"GEO-01", false, models.DIRECTION_DOWN, utcDate(2026, 6, 1), utcDate(2028, 6, 1), -0.45,
		395, 185, 225, 72,
	)
	pMat := addParamWithShape(stage, sc1, diag1,
		"Ultra-Pure Neon, Photoresist & Gallium Export Quotas",
		"Retaliatory raw-material and EUV ArF photoresist export licensing adds 12-week buffer latency.",
		"GEO-02", false, models.DIRECTION_DOWN, utcDate(2027, 1, 1), utcDate(2029, 1, 1), -0.45,
		660, 210, 225, 72,
	)
	pChips := addParamWithShape(stage, sc1, diag1,
		"EU & US CHIPS Act Fab & Advanced OSAT Co-Investment",
		"Public-private capital incentives bringing sovereign front-end and panel-level packaging online.",
		"POL-01", true, models.DIRECTION_UP, utcDate(2028, 1, 1), utcDate(2031, 6, 1), 0.55,
		720, 585, 225, 72,
	)
	pChips.DocumentUse = []*models.DocumentUse{(&models.DocumentUse{Name: "EU Chips Act", Document: docChips}).Stage(stage)}

	pUcie := addParamWithShape(stage, sc1, diag1,
		"UCIe Open Chiplet Standard & Multi-Foundry PDK Portability",
		"Decouples analog/RF/I-O dies on mature nodes from leading-edge compute chiplets.",
		"TECH-02", true, models.DIRECTION_UP, utcDate(2029, 1, 1), utcDate(2032, 6, 1), 0.55,
		985, 510, 225, 72,
	)

	addParamAggregateWithShape(stage, sc1, diag1,
		"Geopolitical & Material Chokepoint Pressure",
		"Coupled lithography export restrictions and upstream specialty chemical quotas.",
		"AGG-SEMI-SHOCK", models.DIRECTION_DOWN, []*models.Parameter{pExport, pMat},
		525, 60, 235, 68,
	)
	addParamAggregateWithShape(stage, sc1, diag1,
		"Sovereign Capacity & Chiplet Architecture Pivot",
		"Regional fab diversification reinforced by UCIe heterogeneous packaging.",
		"AGG-SEMI-MIT", models.DIRECTION_UP, []*models.Parameter{pChips, pUcie},
		1060, 625, 240, 68,
	)

	addTransitionWithArc(stage, sc1, diag1, "Export & Material Quotas Fragment Global Flow", f1, f2, 0.2, pExport, pMat)
	addTransitionWithArc(stage, sc1, diag1, "Packaging & Wafer Lead Times Spike to 38 Weeks", f2, f3, 0.2, pExport, pMat)
	addTransitionWithArc(stage, sc1, diag1, "Subsidized Sovereign Fabs & OSAT Lines Ramp", f3, f4, -0.2, pChips)
	addTransitionWithArc(stage, sc1, diag1, "UCIe Chiplets Enable Multi-Foundry Resilience", f4, f5, -0.2, pChips, pUcie)

	// Scenario 2: Automotive & Avionics Mature-Node (28nm-65nm) MCU & SiC Disruption
	sc2 := (&models.Scenario{
		Name:                                "2. Automotive & Avionics Mature-Node (28nm-65nm) MCU Allocation Crisis",
		Description:                         "Seismic outage at a major 40nm eFlash / SiC fab exposes lean Tier-1 inventories, driving DO-254/AEC-Q100 dual-foundry qualification and ring-fenced die banks.",
		IsDiagramsNodeExpanded:              true,
		IsActorStatesNodeExpanded:           false,
		IsActorStateTransitionsNodeExpanded: false,
		IsEvolutionDirectionsNodeExpanded:   false,
		IsParametersNodeExpanded:            false,
		IsParametersAggretatesNodeExpanded:  false,
	}).Stage(stage)
	sc2.IsExpanded = false

	diag2 := newScenarioDiagram(stage, sc2,
		"2. Mature-Node Automotive & Avionics MCU Continuity (2026-2031)",
		"OEM & Tier-1 trajectory from lean JIT vulnerability through seismic fab shock to qualified dual-foundry die banking.",
		false, utcDate(2026, 1, 1), utcDate(2031, 1, 1), 1,
	)

	addEvoDir(stage, sc2, diag2, "Dual-Qualified Die Bank & Zero Line-Stop Continuity", "Pin-compatible dual-foundry qualification with 26-week strategic wafer die bank.", 130, 45, 265, 50)
	addEvoDir(stage, sc2, diag2, "Managed Allocation & Spot Redesign Mode", "Protected safety-critical production via BOM substitution and expedited re-qualification.", 130, 345, 265, 50)
	addEvoDir(stage, sc2, diag2, "OEM Assembly Line Halts & Delivery Force-Majeure", "Unmitigated single-source 40nm eFlash MCU & SiC power module shortfall.", 130, 648, 265, 50)

	_, m1 := addActorStateWithShape(stage, sc2, diag2,
		"Lean Tier-1 JIT MCU Inventory (<4 Weeks Buffer)",
		"Single-fab qualification on 40nm embedded-Flash MCUs and 800V SiC power MOSFETs.",
		models.PERCENT_100, 180, 210, 235, 78,
	)
	_, m2 := addActorStateWithShape(stage, sc2, diag2,
		"Seismic Fab Outage & 90-Day Wafer Scrap Shock",
		"Magnitude 6.8 tremor forces furnace recalibration and scraps in-flight automotive/avionics wafer lots.",
		models.PERCENT_50, 475, 480, 235, 78,
	)
	_, m3 := addActorStateWithShape(stage, sc2, diag2,
		"HAL Abstraction & Fast-Track AEC-Q100 / DO-254 Re-Qual",
		"Hardware Abstraction Layer firmware port unlocks secondary European 28nm/40nm specialty foundry.",
		models.PERCENT_75, 775, 320, 235, 78,
	)
	_, m4 := addActorStateWithShape(stage, sc2, diag2,
		"Dual-Foundry Supply & 6-Month Nitrogen Die Bank",
		"Contractual OEM wafer-bank reserve eliminates single-point geographic fab exposure.",
		models.PERCENT_100, 1075, 130, 235, 78,
	)

	pQuake := addParamWithShape(stage, sc2, diag2,
		"Seismic Cleanroom Excursion & Quartz Tube Shortage",
		"Multi-month disruption to 200mm/300mm specialty eFlash and BCD analog lines.",
		"FAB-HAZ-01", false, models.DIRECTION_DOWN, utcDate(2026, 8, 1), utcDate(2027, 8, 1), -0.55,
		445, 250, 225, 72,
	)
	pHal := addParamWithShape(stage, sc2, diag2,
		"AUTOSAR / ARINC 653 MCU Abstraction & Pin-Out Families",
		"Pre-validated firmware portability across two independent MCU architectures.",
		"OEM-RESP-01", true, models.DIRECTION_UP, utcDate(2027, 6, 1), utcDate(2029, 3, 1), 0.55,
		660, 560, 225, 72,
	)
	pHal.DocumentUse = []*models.DocumentUse{(&models.DocumentUse{Name: "Dual-Foundry Dossier", Document: docBom}).Stage(stage)}

	pDieBank := addParamWithShape(stage, sc2, diag2,
		"OEM Co-Funded 26-Week Bare-Die Nitrogen Vault",
		"Low-cost un-packaged wafer storage ready for rapid OSAT bond-out during crises.",
		"OEM-RESP-02", true, models.DIRECTION_UP, utcDate(2028, 6, 1), utcDate(2030, 9, 1), 0.60,
		985, 450, 225, 72,
	)

	addParamAggregateWithShape(stage, sc2, diag2,
		"OEM Mature-Node Hardening Playbook",
		"Combined firmware abstraction, secondary foundry qualification, and bare-die banking.",
		"AGG-OEM-HARDEN", models.DIRECTION_UP, []*models.Parameter{pHal, pDieBank},
		840, 610, 235, 68,
	)

	addTransitionWithArc(stage, sc2, diag2, "Seismic Wafer Scrap Exhausts Lean Tier-1 Buffer", m1, m2, 0.2, pQuake)
	addTransitionWithArc(stage, sc2, diag2, "HAL Firmware Port Activates Secondary Foundry", m2, m3, -0.2, pHal)
	addTransitionWithArc(stage, sc2, diag2, "Dual-Foundry Contracts & Nitrogen Die Bank Live", m3, m4, -0.2, pHal, pDieBank)

	analysis.Scenarios = append(analysis.Scenarios, sc1, sc2)
	(&models.Workspace{Name: "Default", SelectedDiagram: diag1}).Stage(stage)

	return stage
}

func TestGenerateExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("set GENERATE_EXAMPLES=1 to regenerate scenario examples")
	}

	dataDir := "data"
	settleAndWriteScenarioStage(t, buildSimpleSaasMarketEntry(), filepath.Join(dataDir, "simple_saas_market_entry.go"))
	settleAndWriteScenarioStage(t, buildSimpleSaasMarketEntry(), filepath.Join(dataDir, "stage.go"))
	settleAndWriteScenarioStage(t, buildSimpleGridWinterCrisis(), filepath.Join(dataDir, "simple_grid_winter_crisis.go"))
	sanitizeGeopoliticalPowerScenarios(t, filepath.Join(dataDir, "geopolitical_power_scenarios.go"))
	settleAndWriteScenarioStage(t, buildEuropeanAtmCrisisForesight(), filepath.Join(dataDir, "european_atm_crisis_foresight.go"))
	settleAndWriteScenarioStage(t, buildSemiconductorSupplyForesight(), filepath.Join(dataDir, "semiconductor_supply_foresight.go"))
}

func TestExamplesLoadAndMenu(t *testing.T) {
	expectedExamples := []string{
		"european_atm_crisis_foresight.go",
		"geopolitical_power_scenarios.go",
		"semiconductor_supply_foresight.go",
		"simple_grid_winter_crisis.go",
		"simple_saas_market_entry.go",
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
		if strings.Contains(e.Name(), " ") || strings.Contains(e.Name(), "sceanrio") {
			t.Errorf("found misspelled or non-snake_case file in data/: %s", e.Name())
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
			for _, bad := range []string{"Dictactorship", "Ilsa is bak", "Penetration Forcast", "New Diagram"} {
				if strings.Contains(content, bad) {
					t.Errorf("%s contains typo or placeholder %q", name, bad)
				}
			}

			stage := models.NewStage(name)
			if err := models.ParseAstFromBytes(stage, raw); err != nil {
				t.Fatalf("ParseAstFromBytes(%s) failed: %v", name, err)
			}
			stage.ComputeReverseMaps()
			stage.ComputeInstancesNb()
			stage.ComputeReferenceAndOrders()

			models.DataFS = &dataFS
			stager := models.NewStager(http.NewServeMux(), stage, newNoopScenarioProbe())

			var rootLib *models.Library
			for _, lib := range stage.GetInstancesSorted[*models.Library]() {
				if lib.IsRootLibrary {
					rootLib = lib
				}
			}
			if rootLib == nil || strings.TrimSpace(rootLib.Name) == "" {
				t.Errorf("%s: expected non-empty root library", name)
			}
			if len(rootLib.Analyses) == 0 {
				t.Errorf("%s: expected at least one Analysis", name)
			}

			for _, tr := range stage.GetInstancesSorted[*models.ActorStateTransition]() {
				if tr.StartState == nil || tr.EndState == nil {
					t.Errorf("%s: transition %q has nil StartState or EndState", name, tr.Name)
				}
			}

			checked := 0
			for _, d := range stage.GetInstancesSorted[*models.Diagram]() {
				if d.IsChecked {
					checked++
				}
			}
			if checked == 0 {
				t.Errorf("%s: expected at least one checked Diagram", name)
			}
			if stager.GetSvgObject() == nil {
				t.Errorf("%s: expected active SVG object", name)
			}
		})
	}

	// Verify Examples menu lists all 5 examples and excludes stage.go.
	models.DataFS = &dataFS
	menuStage := models.NewStage("scenarioMenuCheck")
	stager := models.NewStager(http.NewServeMux(), menuStage, newNoopScenarioProbe())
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
