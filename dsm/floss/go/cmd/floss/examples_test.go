package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/fullstack-lang/gong/dsm/floss/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/floss/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type flossExampleSpec struct {
	filename    string
	minSystems  int
	minCompares int
	builder     func(stage *models.Stage)
}

func flossExampleSpecs() []flossExampleSpec {
	return []flossExampleSpec{
		{
			filename:    "simple_monolith_vs_modular.go",
			minSystems:  2,
			minCompares: 1,
			builder:     buildSimpleMonolithVsModular,
		},
		{
			filename:    "sysml_to_gong_buydown.go",
			minSystems:  3,
			minCompares: 2,
			builder:     buildSysMLToGongBuydown,
		},
		{
			filename:    "apollo_lunar_mode_trade.go",
			minSystems:  12,
			minCompares: 2,
			builder:     buildApolloLunarModeTrade,
		},
		{
			filename:    "atm_aftn_to_swim_buydown.go",
			minSystems:  10,
			minCompares: 1,
			builder:     buildATMAftnToSwimBuydown,
		},
		{
			filename:    "ev_distributed_vs_zonal.go",
			minSystems:  10,
			minCompares: 1,
			builder:     buildEVDistributedVsZonal,
		},
	}
}

func newFlossRootLibrary(stage *models.Stage, name, desc string) *models.Library {
	return (&models.Library{
		Name:                          name,
		Description:                   desc,
		IsRootLibrary:                 true,
		IsExpandedTmp:                 true,
		NbPixPerCharacter:             8.0,
		IsSystemsNodeExpanded:         true,
		IsCompareAnalysisNodeExpanded: true,
		IsNotesNodeExpanded:           true,
	}).Stage(stage)
}

func addCPEsToSystem(
	stage *models.Stage,
	lib *models.Library,
	sys *models.System,
	complexities []struct {
		name string
		val  float64
		desc string
	},
	performances []struct {
		name string
		val  float64
		desc string
	},
	efforts []struct {
		name string
		val  float64
		desc string
	},
) {
	for _, c := range complexities {
		item := (&models.Complexity{
			Name:        c.name,
			Strength:    c.val,
			Description: c.desc,
		}).Stage(stage)
		item.SetOwningLibrary(lib)
		lib.RootComplexitys = append(lib.RootComplexitys, item)
		sys.Complexities = append(sys.Complexities, item)
	}
	for _, p := range performances {
		item := (&models.Performance{
			Name:        p.name,
			Strength:    p.val,
			Description: p.desc,
		}).Stage(stage)
		item.SetOwningLibrary(lib)
		lib.RootPerformances = append(lib.RootPerformances, item)
		sys.Performances = append(sys.Performances, item)
	}
	for _, e := range efforts {
		item := (&models.Effort{
			Name:        e.name,
			Strength:    e.val,
			Description: e.desc,
		}).Stage(stage)
		item.SetOwningLibrary(lib)
		lib.RootEfforts = append(lib.RootEfforts, item)
		sys.Efforts = append(sys.Efforts, item)
	}
}

func newSystemDiagram(stage *models.Stage, sys *models.System, scale float64, subsystemsVisible bool) *models.DiagramFlossEquation {
	d := (&models.DiagramFlossEquation{
		Name:                           sys.Name + " Equation Diagram",
		Scale:                          scale,
		FontSize:                       models.FONT_SIZE_NORMAL,
		IsEditable_:                    true,
		IsChecked:                      false,
		AreQuantitativeElementsVisible: true,
		AreSubsystemsVisible:           subsystemsVisible,
		AreColumnTitlesVisible:         true,
		Width:                          1200,
		Height:                         780,
		DefaultBoxWidth:                250,
		DefaultBoxHeigth:               70,
	}).Stage(stage)
	d.SetOwningSystem(sys)
	sys.DiagramFlossEquations = append(sys.DiagramFlossEquations, d)
	return d
}

func newCompareDiagram(
	stage *models.Stage,
	ca *models.CompareAnalysis,
	name string,
	scale float64,
	isChecked bool,
	subsystemsVisible bool,
) *models.DiagramFlossEquation {
	d := (&models.DiagramFlossEquation{
		Name:                           name,
		Scale:                          scale,
		FontSize:                       models.FONT_SIZE_NORMAL,
		IsEditable_:                    true,
		IsChecked:                      isChecked,
		AreQuantitativeElementsVisible: true,
		AreSubsystemsVisible:           subsystemsVisible,
		AreColumnTitlesVisible:         true,
		AreCPEArrowsVisible:            true,
		Width:                          1380,
		Height:                         840,
		DefaultBoxWidth:                250,
		DefaultBoxHeigth:               70,
		IsNotesNodeExpanded:            true,
	}).Stage(stage)
	d.SetOwningCompareAnalysis(ca)
	ca.DiagramFlossEquations = append(ca.DiagramFlossEquations, d)
	ca.DiagramFlossEquationsWhoseNodeIsExpanded = append(ca.DiagramFlossEquationsWhoseNodeIsExpanded, d)
	return d
}

func attachNoteToDiagram(
	stage *models.Stage,
	lib *models.Library,
	diag *models.DiagramFlossEquation,
	name, desc string,
	x, y, w, h float64,
	targetC *models.Complexity,
	targetP *models.Performance,
	targetE *models.Effort,
) *models.Note {
	n := (&models.Note{
		Name:        name,
		Description: desc,
	}).Stage(stage)
	n.SetOwningLibrary(lib)
	lib.RootNotes = append(lib.RootNotes, n)

	ns := (&models.NoteShape{
		Name: name + " shape",
		Note: n,
		RectShape: models.RectShape{
			X:             x,
			Y:             y,
			Width:         w,
			Height:        h,
			FillOpacity:   1.0,
			StrokeOpacity: 1.0,
			StrokeWidth:   1.5,
		},
	}).Stage(stage)
	diag.Note_Shapes = append(diag.Note_Shapes, ns)

	if targetC != nil {
		n.Complexities = append(n.Complexities, targetC)
		ncs := (&models.NoteComplexityShape{
			Name:       name + " to " + targetC.Name,
			Note:       n,
			Complexity: targetC,
		}).Stage(stage)
		ncs.StrokeOpacity = 1.0
		ncs.StrokeWidth = 1.5
		diag.NoteComplexityShapes = append(diag.NoteComplexityShapes, ncs)
	}
	if targetP != nil {
		n.Performances = append(n.Performances, targetP)
		nps := (&models.NotePerformanceShape{
			Name:        name + " to " + targetP.Name,
			Note:        n,
			Performance: targetP,
		}).Stage(stage)
		nps.StrokeOpacity = 1.0
		nps.StrokeWidth = 1.5
		diag.NotePerformanceShapes = append(diag.NotePerformanceShapes, nps)
	}
	if targetE != nil {
		n.Efforts = append(n.Efforts, targetE)
		nes := (&models.NoteEffortShape{
			Name:   name + " to " + targetE.Name,
			Note:   n,
			Effort: targetE,
		}).Stage(stage)
		nes.StrokeOpacity = 1.0
		nes.StrokeWidth = 1.5
		diag.NoteEffortShapes = append(diag.NoteEffortShapes, nes)
	}
	return n
}

// ---------------------------------------------------------------------------
// 1. Simple 1: Monolithic Service vs Modular Go Architecture
//    FLOSS Law: C = 1.4*P - 1.0*E
//    Monolith: C1=55, P1=50, E1=15  |  Modular Go: C2=30, P2=75, E2=75
// ---------------------------------------------------------------------------
func buildSimpleMonolithVsModular(stage *models.Stage) {
	root := newFlossRootLibrary(
		stage,
		"Software Architecture Complexity Buydown",
		"Olivier de Weck FLOSS comparison between a tightly coupled Monolithic Service and a Modular Hexagonal Go Architecture.",
	)

	monolith := (&models.System{
		Name:                       "Monolithic Service",
		Description:                "Single-deployment service with shared mutable SQL tables and cross-package coupling.",
		SVG_Path:                   "M 8 8 H 56 V 56 H 8 Z",
		InverseAppliedScaling:      960,
		IsComplexitysNodeExpanded:  true,
		IsPerformancesNodeExpanded: true,
		IsEffortsNodeExpanded:      true,
	}).Stage(stage)
	monolith.SetOwningLibrary(root)
	root.RootSystems = append(root.RootSystems, monolith)
	root.SystemsWhoseNodeIsExpanded = append(root.SystemsWhoseNodeIsExpanded, monolith)

	addCPEsToSystem(stage, root, monolith,
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Cyclic Package & Shared-Table Coupling", 24.0, "Direct SQL joins across billing, catalog, and checkout tables."},
			{"Global Schema & Lock Blast Radius", 18.0, "Any DDL lock or hot query degrades the entire checkout binary."},
			{"Implicit Cross-Domain Side Effects", 13.0, "Untyped in-memory callbacks trigger hidden state mutations."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Core Order & Checkout Throughput", 28.0, "Baseline transactional order processing capacity."},
			{"In-Process Zero-Hop Call Latency", 22.0, "Direct function invocation inside a single OS process."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Initial Monolith Bootstrap & Schema", 15.0, "Rapid CRUD scaffolding with minimal upfront boundary design."},
		},
	)
	newSystemDiagram(stage, monolith, 4.5, false)

	modular := (&models.System{
		Name:                       "Modular Go Architecture",
		Description:                "Hexagonal Go modules with explicit domain ports, contract tests, and isolated persistence boundaries.",
		SVG_Path:                   "M 8 8 H 28 V 28 H 8 Z M 36 8 H 56 V 28 H 36 Z M 8 36 H 28 V 56 H 8 Z M 36 36 H 56 V 56 H 36 Z",
		InverseAppliedScaling:      960,
		IsComplexitysNodeExpanded:  true,
		IsPerformancesNodeExpanded: true,
		IsEffortsNodeExpanded:      true,
	}).Stage(stage)
	modular.SetOwningLibrary(root)
	root.RootSystems = append(root.RootSystems, modular)
	root.SystemsWhoseNodeIsExpanded = append(root.SystemsWhoseNodeIsExpanded, modular)

	addCPEsToSystem(stage, root, modular,
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Explicit Port & Adapter Boilerplate", 16.0, "Typed Go interfaces and DTO mappers across module boundaries."},
			{"Outbox & Idempotency Coordination", 14.0, "Deterministic replay keys across asynchronous domain events."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Core Order & Checkout Throughput", 28.0, "Preserved baseline order processing throughput."},
			{"Independent Module Scalability & Deploy", 26.0, "Zero-downtime isolated team releases and horizontal scaling."},
			{"Fault-Isolated Bounded Contexts", 21.0, "Downstream brownouts cannot exhaust upstream checkout pools."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Domain Interface & Port Boundary Design", 30.0, "Upfront DDD context mapping and Go interface contracts."},
			{"Contract Test Suite & CI Arch Linters", 25.0, "Automated dependency-graph enforcement and consumer tests."},
			{"Transactional Outbox & Event Adapters", 20.0, "Reliable local-ACID event relay infrastructure."},
		},
	)
	newSystemDiagram(stage, modular, 4.5, false)

	ca := (&models.CompareAnalysis{
		Name:       "Monolith to Modular Go Complexity Buydown",
		FromSystem: monolith,
		ToSystem:   modular,
		Mu:         1.4,
		Epsilon:    1.0,
	}).Stage(stage)
	ca.SetOwningLibrary(root)
	root.RootCompareAnalysis = append(root.RootCompareAnalysis, ca)
	root.CompareAnalysisWhoseNodeIsExpanded = append(root.CompareAnalysisWhoseNodeIsExpanded, ca)

	diag := newCompareDiagram(stage, ca, "Monolith vs Modular Go FLOSS Equation", 4.5, true, false)
	attachNoteToDiagram(
		stage, root, diag,
		"Architectural Effort Buys Down Accidental Coupling",
		"Investing ΔE = +60 in clean Go port boundaries and CI contract tests cuts accidental coupling complexity by 45% (55 -> 30) while unlocking +50% architectural performance.",
		1120, 175, 290, 125,
		monolith.Complexities[0], nil, modular.Efforts[0],
	)
}

// ---------------------------------------------------------------------------
// 2. Simple 2: Modelling Toolchain Complexity Buydown (SysML v1 -> SysML v2 -> Gong DSM)
//    FLOSS Law: C = 1.2*P - 1.0*E
//    SysML v1: C=48, P=50, E=12 | SysML v2: C=56, P=75, E=34 | Gong DSM: C=24, P=95, E=90
// ---------------------------------------------------------------------------
func buildSysMLToGongBuydown(stage *models.Stage) {
	root := newFlossRootLibrary(
		stage,
		"MBSE Toolchain Complexity Buydown (SysML v1 -> SysML v2 -> Gong)",
		"Polished FLOSS trade study quantifying specification & tool-lock-in complexity buydown across SysML v1.6, SysML v2/KerML, and Go-native Gong DSMs.",
	)

	sysmlV1 := (&models.System{
		Name:                       "SysML v1.6 Toolchain",
		Description:                "UML-profile graphical MBSE toolchain relying on vendor-specific XMI serialization and scripting.",
		SVG_Path:                   "M 10 14 H 54 V 50 H 10 Z M 22 14 V 50",
		InverseAppliedScaling:      960,
		IsComplexitysNodeExpanded:  true,
		IsPerformancesNodeExpanded: true,
		IsEffortsNodeExpanded:      true,
	}).Stage(stage)
	sysmlV1.SetOwningLibrary(root)
	root.RootSystems = append(root.RootSystems, sysmlV1)
	root.SystemsWhoseNodeIsExpanded = append(root.SystemsWhoseNodeIsExpanded, sysmlV1)

	addCPEsToSystem(stage, root, sysmlV1,
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"XMI Cross-Tool Interoperability Failures", 18.0, "Lossy diagram and profile exchange across commercial MBSE tools."},
			{"Shallow Informal UML Profile Semantics", 16.0, "Ambiguous execution and verification semantics on stereotypes."},
			{"Vendor-Specific Graphical Extension Lock-In", 14.0, "Proprietary plugin APIs required for custom viewpoints."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Standardized BDD / IBD / Activity Diagrams", 22.0, "Widely taught visual systems engineering notation."},
			{"Stakeholder Viewpoint Communication", 16.0, "Familiar block and sequence representations for reviews."},
			{"Basic Parametric Equation Blocks", 12.0, "Static constraint block bindings."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"UML 2.5 Stereotype Profile Definition", 7.0, "Lightweight profile atop existing UML metamodel."},
			{"Vendor XMI Schema Packaging", 5.0, "Baseline XML interchange schema."},
		},
	)
	newSystemDiagram(stage, sysmlV1, 4.2, false)

	sysmlV2 := (&models.System{
		Name:                       "SysML v2 & KerML",
		Description:                "Next-generation OMG Systems Modeling Language built on formal KerML ontology, textual/graphical syntax, and REST API.",
		SVG_Path:                   "M 10 10 H 54 V 30 H 10 Z M 10 36 H 54 V 54 H 10 Z",
		InverseAppliedScaling:      960,
		IsComplexitysNodeExpanded:  true,
		IsPerformancesNodeExpanded: true,
		IsEffortsNodeExpanded:      true,
	}).Stage(stage)
	sysmlV2.SetOwningLibrary(root)
	root.RootSystems = append(root.RootSystems, sysmlV2)
	root.SystemsWhoseNodeIsExpanded = append(root.SystemsWhoseNodeIsExpanded, sysmlV2)

	addCPEsToSystem(stage, root, sysmlV2,
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"KerML 4-Layer Metamodel Learning Curve", 22.0, "High cognitive load for practicing systems engineers."},
			{"Specification Footprint (KerML + SysML + API)", 19.0, "Over 1,000 pages of abstract language & API specifications."},
			{"Tool-Dependent Custom Graphical Rendering", 15.0, "Custom interactive domain UX still depends on vendor workbenches."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Dual Textual & Graphical Model Syntax", 26.0, "Version-controllable textual notation paired with standard views."},
			{"Formal KerML Ontology Foundation", 25.0, "Grounded first-order classification and specialization semantics."},
			{"Standardized Systems Modeling REST API", 24.0, "HTTP/JSON query and commit interface across repositories."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"KerML Core Metamodel Standardization", 18.0, "Multi-year OMG SST formal metamodel re-architecture."},
			{"Standard Domain Libraries & REST Spec", 16.0, "Normative quantities, units, and API endpoints."},
		},
	)
	newSystemDiagram(stage, sysmlV2, 4.2, false)

	gongDSM := (&models.System{
		Name:                       "Go-Native Gong DSM",
		Description:                "Focused Domain-Specific Modeling applications compiled directly from pure Go structs into interactive web/SVG/Markdown workbenches.",
		SVG_Path:                   "M 32 8 L 56 22 V 46 L 32 58 L 8 46 V 22 Z",
		InverseAppliedScaling:      960,
		IsComplexitysNodeExpanded:  true,
		IsPerformancesNodeExpanded: true,
		IsEffortsNodeExpanded:      true,
	}).Stage(stage)
	gongDSM.SetOwningLibrary(root)
	root.RootSystems = append(root.RootSystems, gongDSM)
	root.SystemsWhoseNodeIsExpanded = append(root.SystemsWhoseNodeIsExpanded, gongDSM)

	addCPEsToSystem(stage, root, gongDSM,
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Go + Gong Stager Pattern Onboarding", 14.0, "Learning strongly typed Go models and single-commit Stager callbacks."},
			{"Local Go & Web Toolchain Setup", 10.0, "Standard open-source Go compiler setup."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Compile-Time Type-Safe Models-as-Go-Code", 28.0, "Models persist as valid Go AST files refactorable via gopls."},
			{"Programmable Semantic Loops & Auto-Layout", 26.0, "Deterministic Go enforcement of domain invariants and SVG layout."},
			{"Git-Native Diff/Merge & Multi-DSM Weaving", 23.0, "Clean StageSet composition across independent DSMs without bloat."},
			{"Single-Binary Web, SVG, DOCX & SSG Delivery", 18.0, "Zero-license standalone executable and WASM distribution."},
		},
		[]struct {
			name string
			val  float64
			desc string
		}{
			{"Gong AST Code Generator & Staged ORM", 34.0, "Reflection-free Go AST parser, marshaller, and delta undo/redo."},
			{"Reusable Split, Tree, SVG & Markdown Stacks", 32.0, "Pre-built reactive UI libraries shared by every DSM."},
			{"Reference Engineering DSM Templates", 24.0, "Curated reference DSMs (structure, process, book, floss, mmp)."},
		},
	)
	newSystemDiagram(stage, gongDSM, 4.2, false)

	caV1V2 := (&models.CompareAnalysis{
		Name:       "1. SysML v1.6 to SysML v2 Evolution",
		FromSystem: sysmlV1,
		ToSystem:   sysmlV2,
		Mu:         1.2,
		Epsilon:    1.0,
	}).Stage(stage)
	caV1V2.SetOwningLibrary(root)
	root.RootCompareAnalysis = append(root.RootCompareAnalysis, caV1V2)
	newCompareDiagram(stage, caV1V2, "SysML v1.6 vs SysML v2 FLOSS Equation", 4.2, false, false)

	caV2Gong := (&models.CompareAnalysis{
		Name:       "2. SysML v2 to Go-Native Gong DSM Buydown",
		FromSystem: sysmlV2,
		ToSystem:   gongDSM,
		Mu:         1.2,
		Epsilon:    1.0,
	}).Stage(stage)
	caV2Gong.SetOwningLibrary(root)
	root.RootCompareAnalysis = append(root.RootCompareAnalysis, caV2Gong)
	root.CompareAnalysisWhoseNodeIsExpanded = append(root.CompareAnalysisWhoseNodeIsExpanded, caV2Gong)

	diagMain := newCompareDiagram(stage, caV2Gong, "SysML v2 vs Go-Native Gong DSM Buydown", 4.2, true, false)
	attachNoteToDiagram(
		stage, root, diagMain,
		"Framework Effort Absorbs Practitioner Complexity",
		"Gong shifts complexity out of the practitioner's modeling language (C drops 56 -> 24) into reusable open-source Go code generation and UI stacks (E rises 34 -> 90).",
		1120, 175, 300, 130,
		sysmlV2.Complexities[0], gongDSM.Performances[0], gongDSM.Efforts[0],
	)
}

// ---------------------------------------------------------------------------
// 3. Complex 1: NASA Apollo Lunar Mission Mode Trade Study (1961-1962)
//    Direct Ascent (Nova) vs Earth Orbit Rendezvous (EOR) vs Lunar Orbit Rendezvous (LOR)
//    FLOSS Law: C = 1.5*P - 1.0*E with hierarchical SubSystems & compounding
// ---------------------------------------------------------------------------
func makeCompoundedParentSystem(
	stage *models.Stage,
	lib *models.Library,
	name, desc, svgPath string,
	sumC, sumP, sumE float64,
) *models.System {
	sys := (&models.System{
		Name:                            name,
		Description:                     desc,
		AreCPEsCompoundedFromSubSystems: true,
		SVG_Path:                        svgPath,
		InverseAppliedScaling:           960,
		IsSubSystemNodeExpanded:         true,
	}).Stage(stage)
	sys.SetOwningLibrary(lib)
	lib.RootSystems = append(lib.RootSystems, sys)
	lib.SystemsWhoseNodeIsExpanded = append(lib.SystemsWhoseNodeIsExpanded, sys)

	addCPEsToSystem(stage, lib, sys,
		[]struct {
			name string
			val  float64
			desc string
		}{{name + " Compounded Complexity", sumC, "Automatically compounded from child subsystems."}},
		[]struct {
			name string
			val  float64
			desc string
		}{{name + " Compounded Performance", sumP, "Automatically compounded from child subsystems."}},
		[]struct {
			name string
			val  float64
			desc string
		}{{name + " Compounded Effort", sumE, "Automatically compounded from child subsystems."}},
	)
	return sys
}

func addSubSystem(
	stage *models.Stage,
	lib *models.Library,
	parent *models.System,
	name, desc string,
	cName string, cVal float64,
	pName string, pVal float64,
	eName string, eVal float64,
) *models.System {
	sub := (&models.System{
		Name:                       name,
		Description:                desc,
		IsComplexitysNodeExpanded:  true,
		IsPerformancesNodeExpanded: true,
		IsEffortsNodeExpanded:      true,
	}).Stage(stage)
	sub.SetOwningLibrary(lib)
	parent.SubSystems = append(parent.SubSystems, sub)

	addCPEsToSystem(stage, lib, sub,
		[]struct {
			name string
			val  float64
			desc string
		}{{cName, cVal, desc}},
		[]struct {
			name string
			val  float64
			desc string
		}{{pName, pVal, desc}},
		[]struct {
			name string
			val  float64
			desc string
		}{{eName, eVal, desc}},
	)
	newSystemDiagram(stage, sub, 3.8, false)
	return sub
}

func buildApolloLunarModeTrade(stage *models.Stage) {
	root := newFlossRootLibrary(
		stage,
		"NASA Apollo Lunar Mission Mode Trade Study (1962)",
		"Hierarchical FLOSS trade study of Direct Ascent (Nova C-8), Earth Orbit Rendezvous (EOR), and John Houbolt's Lunar Orbit Rendezvous (LOR: Saturn V + CSM + LM).",
	)

	// Mode 1: Direct Ascent (C1=115, P1=90, E1=20)
	directAscent := makeCompoundedParentSystem(
		stage, root,
		"Direct Ascent (Nova C-8)",
		"Single colossal Nova C-8 launch landing the entire Earth-return spacecraft upright on the lunar surface.",
		"M 32 4 L 44 24 V 52 H 20 V 24 Z",
		115.0, 90.0, 20.0,
	)
	daSub1 := addSubSystem(stage, root, directAscent,
		"Nova C-8 Eight-F1 Mega-Booster",
		"54-MN thrust booster requiring new offshore launch complex and acoustic suppression.",
		"8x F-1 Cluster Combustion & Structural Coupling", 45.0,
		"Single-Launch Direct Translunar Injection", 30.0,
		"Baseline Ballistic Trajectory Concept", 7.0,
	)
	addSubSystem(stage, root, directAscent,
		"Monolithic Earth-Return Cabin",
		"Heavy heat-shielded crew module carried all the way down to lunar regolith and back.",
		" Deep-Space Reentry Shield Landed on Moon", 34.0,
		"Zero Orbital Docking Required", 30.0,
		"Conventional Capsule Staging", 6.0,
	)
	addSubSystem(stage, root, directAscent,
		"150-Ton Lunar Retro & Ascent Stage",
		"Towering 25-meter lunar tail-sitter with extreme center-of-gravity tip-over hazard.",
		"High-CG Blind Tail-Sitter Landing Risk", 36.0,
		"Direct Surface-to-Earth Abort Simplicity", 30.0,
		"Single Cryogenic Braking Stage Design", 7.0,
	)
	newSystemDiagram(stage, directAscent, 3.2, true)

	// Mode 2: Earth Orbit Rendezvous (C2=90, P2=96, E2=54)
	eor := makeCompoundedParentSystem(
		stage, root,
		"Earth Orbit Rendezvous (EOR)",
		"Dual Saturn C-5 launches assembling a fueled lunar landing stack in Low Earth Orbit.",
		"M 14 26 H 30 V 38 H 14 Z M 34 26 H 50 V 38 H 34 Z",
		90.0, 96.0, 54.0,
	)
	addSubSystem(stage, root, eor,
		"Dual Saturn C-5 Launch Campaign",
		"Back-to-back LC-39 launches within strict orbital phasing window.",
		"Simultaneous Dual-Pad Launch Schedule Coupling", 32.0,
		"Feasible 5x F-1 Booster Sizing", 32.0,
		"Dual-Pad Ground Turnaround Engineering", 18.0,
	)
	addSubSystem(stage, root, eor,
		"LEO Cryogenic Depot & Orbital Assembly",
		"Zero-boiloff liquid hydrogen transfer or heavy tank docking in LEO.",
		"Zero-G Cryogenic LH2 Transfer & Boiloff Risk", 34.0,
		"Near-Earth Crew Rescue Before TLI", 30.0,
		"LEO Automated Rendezvous & Fluid Coupling Dev", 22.0,
	)
	addSubSystem(stage, root, eor,
		"Full-Stack Lunar Surface Tail-Sitter",
		"Still lands the heavy Earth-return heatshield and SPS propellants on the Moon.",
		"High Landed Mass & Plume Regolith Ejecta", 24.0,
		"Full Crew Landed Capacity", 34.0,
		"Throttleable High-Thrust Braking Engine Dev", 14.0,
	)
	newSystemDiagram(stage, eor, 3.2, true)

	// Mode 3: Lunar Orbit Rendezvous (C3=55, P3=114, E3=116)
	lor := makeCompoundedParentSystem(
		stage, root,
		"Lunar Orbit Rendezvous (Saturn V + CSM + LM)",
		"Single Saturn V launch; CSM remains in lunar orbit while a specialized 2-stage Lunar Module lands on the Moon.",
		"M 12 20 H 28 V 44 H 12 Z M 36 16 L 52 28 L 46 48 H 34 Z",
		55.0, 114.0, 116.0,
	)
	addSubSystem(stage, root, lor,
		"Saturn V Three-Stage Launch Vehicle",
		"Single S-IC / S-II / S-IVB vehicle injecting 45 metric tons to TLI within pre-1970 schedule.",
		"S-II Common Bulkhead & F-1 Pogo Mitigation", 22.0,
		"Single-Launch 45t TLI Within 1969 Schedule", 38.0,
		"All-Up Saturn V Qualification & IU Guidance", 38.0,
	)
	addSubSystem(stage, root, lor,
		"Command and Service Module (CSM)",
		"Dedicated deep-space cruiser and 11 km/s reentry vehicle remaining safely in 110 km lunar orbit.",
		"Transposition, Docking & Lunar Orbit Navigation", 16.0,
		"Optimal Deep-Space Cruise & Reentry Margins", 36.0,
		" Lunar-Orbit Rendezvous Radar & AGC Software", 36.0,
	)
	lmSub := addSubSystem(stage, root, lor,
		"Dedicated Lightweight Lunar Module (LM)",
		"True spacecraft optimized solely for vacuum lunar landing with forward crew visibility and low CG.",
		"Lunar-Orbit Rendezvous Single-Engine Ascent", 17.0,
		"Low-CG Hover Visibility & 50% Mass Reduction", 40.0,
		"Bespoke Grumman 2-Stage Vacuum Lander Program", 42.0,
	)
	newSystemDiagram(stage, lor, 3.2, true)

	caDAtoLOR := (&models.CompareAnalysis{
		Name:       "1. Direct Ascent (Nova) vs Lunar Orbit Rendezvous (LOR)",
		FromSystem: directAscent,
		ToSystem:   lor,
		Mu:         1.5,
		Epsilon:    1.0,
	}).Stage(stage)
	caDAtoLOR.SetOwningLibrary(root)
	root.RootCompareAnalysis = append(root.RootCompareAnalysis, caDAtoLOR)
	root.CompareAnalysisWhoseNodeIsExpanded = append(root.CompareAnalysisWhoseNodeIsExpanded, caDAtoLOR)

	diagMain := newCompareDiagram(stage, caDAtoLOR, "Apollo Direct Ascent vs LOR FLOSS Equation", 3.0, true, true)
	attachNoteToDiagram(
		stage, root, diagMain,
		"Houbolt's LOR Architectural Decoupling",
		"Leaving the heavy Earth-return heatshield and TEI propellant in lunar orbit cuts vehicle & landing complexity by 52% (115 -> 55), bought down via dedicated LM + rendezvous radar engineering (ΔE = +96).",
		1130, 175, 310, 135,
		daSub1.Complexities[0], lmSub.Performances[0], lmSub.Efforts[0],
	)

	caEORtoLOR := (&models.CompareAnalysis{
		Name:       "2. Earth Orbit Rendezvous (EOR) vs Lunar Orbit Rendezvous (LOR)",
		FromSystem: eor,
		ToSystem:   lor,
		Mu:         1.5,
		Epsilon:    1.0,
	}).Stage(stage)
	caEORtoLOR.SetOwningLibrary(root)
	root.RootCompareAnalysis = append(root.RootCompareAnalysis, caEORtoLOR)
	newCompareDiagram(stage, caEORtoLOR, "Apollo EOR vs LOR FLOSS Equation", 3.0, false, true)
}

// ---------------------------------------------------------------------------
// 4. Complex 2: European ATM Legacy Point-to-Point AFTN/OLDI Mesh vs SWIM & iNM
//    FLOSS Law: C = 1.4*P - 1.0*E  |  O(N^2) -> O(N) Interface Buydown
//    Legacy Mesh: C1=96, P1=85, E1=23  |  SWIM & iNM: C2=48, P2=125, E2=127
// ---------------------------------------------------------------------------
func buildATMAftnToSwimBuydown(stage *models.Stage) {
	root := newFlossRootLibrary(
		stage,
		"European ATM Architecture: AFTN/OLDI Mesh vs SWIM & iNM",
		"Quantifying O(N^2) -> O(N) pan-European ATM interface complexity buydown across FDPS, Surveillance, ASM, and ATFCM domains.",
	)

	legacyATM := makeCompoundedParentSystem(
		stage, root,
		"Legacy Bilateral AFTN / OLDI Mesh",
		"O(N^2) point-to-point bilateral teleprinter, radar, and custom national FDPS interfaces across 60+ European ACCs.",
		"M 12 12 L 52 52 M 52 12 L 12 52 M 12 12 H 52 V 52 H 12 Z",
		96.0, 85.0, 23.0,
	)
	legFDPS := addSubSystem(stage, root, legacyATM,
		"Legacy FDPS (Bilateral OLDI / ICAO 2012)",
		"Pairwise ACC boundary coordination with character-limited teleprinter strips.",
		"O(N^2) Bilateral OLDI Dialect & Strip Drift", 32.0,
		"Tactical Sector Boundary Handover", 24.0,
		"Point-to-Point Serial Circuit Configuration", 7.0,
	)
	addSubSystem(stage, root, legacyATM,
		"Legacy Surveillance (Point-to-Point ASTERIX)",
		"Dedicated leased lines per radar head with custom national tracker tuning.",
		"Bespoke Cross-Border Radar Line Multiplexing", 22.0,
		"Local Radar Track Display", 22.0,
		"Bilateral Radar Feed Cabling", 6.0,
	)
	addSubSystem(stage, root, legacyATM,
		"Legacy ASM (Manual NOTAM & Voice Booking)",
		"Static free-text NOTAM teletype bulletins and manual civil-military phone coordination.",
		"Free-Text NOTAM Parsing & Airspace Buffer Waste", 20.0,
		"Procedural Segregated Airspace Reservation", 18.0,
		"Teletype Bulletin Distribution", 5.0,
	)
	addSubSystem(stage, root, legacyATM,
		"Legacy ATFCM (Batch CASA Teleprinter Slots)",
		"Pre-tactical CTOT slot messages without shared 4D trajectory intent.",
		"Tactical Trajectory Desynchronisation Across FIRs", 22.0,
		"Basic Airport Departure Slot Regulation", 21.0,
		"Central Batch Slot Calculator Maintenance", 5.0,
	)
	newSystemDiagram(stage, legacyATM, 3.0, true)

	swimATM := makeCompoundedParentSystem(
		stage, root,
		"Service-Oriented SWIM & iNM Architecture",
		"O(N) publish/subscribe pan-European SWIM Yellow/Blue TI Profiles over NewPENS with AIXM/FIXM/IWXXM semantic models.",
		"M 10 32 H 54 M 20 14 V 50 M 32 14 V 50 M 44 14 V 50",
		48.0, 125.0, 127.0,
	)
	swimFDPS := addSubSystem(stage, root, swimATM,
		"SWIM FDPS (FF-ICE / FIXM 4.3 & Blue IOP)",
		"Shared 4D Reference Business Trajectory synchronized across ANSPs and ADS-C EPP downlinks.",
		"Canonical FIXM Schema Version Governance", 15.0,
		"Continuous Cross-Border 4D Trajectory Sync", 36.0,
		"FF-ICE Service Onboarding & Blue DDS Federation", 38.0,
	)
	addSubSystem(stage, root, swimATM,
		"SWIM Surveillance (Wide-Area ADS-B / WAM Services)",
		"IP-multicast surveillance services over NewPENS with EACP authentication.",
		"NewPENS Multicast QoS & Track Integrity Checks", 11.0,
		"Seamless Multi-Sensor Pan-European Track Fusion", 30.0,
		"NewPENS IPv6 Migration & Sensor Service Wrapping", 27.0,
	)
	addSubSystem(stage, root, swimATM,
		"SWIM ASM (AIXM 5.1 Digital NOTAM & Dynamic AUP)",
		"Machine-readable 4D airspace volumes enabling Flexible Use of Airspace (AFUA).",
		"AIXM 5.1 Temporal Slice Validation Rules", 10.0,
		"Real-Time Dynamic Civil-Military Airspace Release", 27.0,
		"AIRM/AIXM Semantic Harmonization & EACP PKI", 28.0,
	)
	addSubSystem(stage, root, swimATM,
		"SWIM ATFCM (iNM Collaborative AOP-NOP & STAM)",
		"Cloud-native integrated Network Manager consuming Airport DPI and publishing target times.",
		"High-Availability AMQP 1.0 Broker Operations", 12.0,
		"Network-Wide Predictability & Delay Reduction", 32.0,
		"iNM Digital Twin & AOP-NOP B2B Integration", 34.0,
	)
	newSystemDiagram(stage, swimATM, 3.0, true)

	ca := (&models.CompareAnalysis{
		Name:       "European ATM O(N^2) AFTN/OLDI to O(N) SWIM Buydown",
		FromSystem: legacyATM,
		ToSystem:   swimATM,
		Mu:         1.4,
		Epsilon:    1.0,
	}).Stage(stage)
	ca.SetOwningLibrary(root)
	root.RootCompareAnalysis = append(root.RootCompareAnalysis, ca)
	root.CompareAnalysisWhoseNodeIsExpanded = append(root.CompareAnalysisWhoseNodeIsExpanded, ca)

	diag := newCompareDiagram(stage, ca, "ATM Legacy Mesh vs SWIM & iNM FLOSS Equation", 2.8, true, true)
	attachNoteToDiagram(
		stage, root, diag,
		"O(N^2) -> O(N) Topological Interface Buydown",
		"Standardizing AIRM/FIXM/AIXM contracts and EACP PKI over NewPENS (ΔE = +104) halves pan-European interface complexity (96 -> 48) while lifting TBO network capacity & predictability by +47%.",
		1130, 175, 310, 135,
		legFDPS.Complexities[0], swimFDPS.Performances[0], swimFDPS.Efforts[0],
	)
}

// ---------------------------------------------------------------------------
// 5. Complex 3: Automotive 120-ECU Distributed vs 4-Zone Central HPC E/E
//    FLOSS Law: C = 1.3*P - 1.0*E
//    120-ECU Distributed: C1=76, P1=80, E1=28  |  4-Zone HPC: C2=38, P2=130, E2=131
// ---------------------------------------------------------------------------
func buildEVDistributedVsZonal(stage *models.Stage) {
	root := newFlossRootLibrary(
		stage,
		"Software-Defined Vehicle E/E: 120-ECU Distributed vs 4-Zone HPC",
		"Automotive FLOSS trade study comparing legacy 120-ECU domain-distributed wiring harnesses against a 4-Zone Ethernet + Central HPC Software-Defined Vehicle architecture.",
	)

	distributed := makeCompoundedParentSystem(
		stage, root,
		"120-ECU Distributed E/E Architecture",
		"Traditional multi-supplier vehicle architecture with 120 discrete ECUs, 4.8 km copper harness, and gatewayed CAN/LIN islands.",
		"M 10 10 H 24 V 24 H 10 Z M 40 10 H 54 V 24 H 40 Z M 10 40 H 24 V 54 H 10 Z M 40 40 H 54 V 54 H 40 Z M 24 17 H 40 M 17 24 V 40 M 47 24 V 40 M 24 47 H 40",
		76.0, 80.0, 28.0,
	)
	distHarness := addSubSystem(stage, root, distributed,
		"4.8 km Point-to-Point Copper Wiring Harness",
		"42 kg manual-assembly loom with >3,200 crimp pins and variant-specific splices.",
		"4.8 km Harness Mass, Pin Faults & Manual Assembly", 28.0,
		"Dedicated Hardwired Signal Determinism", 16.0,
		"Incremental Model-Year Splice Carryover", 6.0,
	)
	addSubSystem(stage, root, distributed,
		"85+ Body, Cabin & Chassis Supplier Black-Box ECUs",
		"Tier-1 locked firmware images with separate flashing protocols and supply-chain SKUs.",
		"Multi-Vendor Firmware Skew & Chip SKU Proliferation", 18.0,
		"Proven Off-the-Shelf Actuator Control", 22.0,
		"Catalog ECU Procurement & Pinout Integration", 8.0,
	)
	addSubSystem(stage, root, distributed,
		"Isolated Powertrain, BMS & Thermal CAN Islands",
		"Separate thermal valve, inverter, and battery controllers communicating over 500 kbps CAN.",
		"Cross-Domain CAN Gateway Latency & Signal Duplication", 15.0,
		"Basic EV Traction & Thermal Regulation", 22.0,
		"DBC Signal Matrix Maintenance", 7.0,
	)
	addSubSystem(stage, root, distributed,
		"Discrete ADAS & Infotainment Modules",
		"Standalone smart camera, radar ECUs, and head-unit without unified sensor fusion memory.",
		"Fragmented Diagnostic & Partial Reflash Failures", 15.0,
		"L2 Highway Assist & Cockpit Display", 20.0,
		"Turnkey Tier-1 ADAS Box Calibration", 7.0,
	)
	newSystemDiagram(stage, distributed, 2.8, true)

	zonal := makeCompoundedParentSystem(
		stage, root,
		"4-Zone Aggregator + Central HPC Architecture",
		"Software-Defined Vehicle E/E topology with 4 physical corner Zone Controllers, 10G TSN Ethernet ring, 48V eFuses, and liquid-cooled Central HPC.",
		"M 22 22 H 42 V 42 H 22 Z M 8 8 H 18 V 18 H 8 Z M 46 8 H 56 V 18 H 46 Z M 8 46 H 18 V 56 H 8 Z M 46 46 H 56 V 56 H 46 Z",
		38.0, 130.0, 131.0,
	)
	addSubSystem(stage, root, zonal,
		"10G TSN Ethernet Ring & 48V Solid-State eFuses",
		"1.6 km automated-layup regional harness eliminating relay boxes and saving 26 kg of copper.",
		"IEEE 802.1Qbv TSN Time-Sync & Schedule Verification", 9.0,
		"65% Harness Length Reduction & Robotic Assembly", 28.0,
		"48V Zonal Power Distribution & TSN Switch Design", 26.0,
	)
	addSubSystem(stage, root, zonal,
		"Four Physical Zone Gateways (FL / FR / RL / RR)",
		"I/O concentrators bridging local raw sensors/actuators directly onto redundant Ethernet.",
		"Mixed-Criticality ASIL-D I/O Virtualization", 9.0,
		"Hardware-Agnostic Sensor/Actuator Abstraction", 30.0,
		"In-House Zonal MCU Platform & Hardware Abstraction", 31.0,
	)
	addSubSystem(stage, root, zonal,
		"Unified Vehicle Motion, BMS & Heat-Pump Control",
		"Centralized 1 kHz torque-vectoring and predictive battery-cabin thermal co-optimization.",
		"Real-Time Partition WCET & Fail-Operational Cutover", 10.0,
		"Co-Optimized Range (+8%) & 1 kHz Torque Vectoring", 34.0,
		"Model-Based Integrated Vehicle Dynamics Stack", 34.0,
	)
	zonalHPC := addSubSystem(stage, root, zonal,
		"Central Dual-SoC HPC & Atomic Whole-Car OTA",
		"Unified POSIX/RTOS hypervisor supporting A/B atomic fleet OTA updates and raw-sensor fusion.",
		"Hypervisor Freedom-From-Interference (ISO 26262)", 10.0,
		"Zero-Visit Atomic Whole-Car OTA & L3 Fusion Compute", 38.0,
		"In-House SDV OS, Hypervisor & HIL CI/CD Factory", 40.0,
	)
	newSystemDiagram(stage, zonal, 2.8, true)

	ca := (&models.CompareAnalysis{
		Name:       "120-ECU Distributed vs 4-Zone Central HPC Buydown",
		FromSystem: distributed,
		ToSystem:   zonal,
		Mu:         1.3,
		Epsilon:    1.0,
	}).Stage(stage)
	ca.SetOwningLibrary(root)
	root.RootCompareAnalysis = append(root.RootCompareAnalysis, ca)
	root.CompareAnalysisWhoseNodeIsExpanded = append(root.CompareAnalysisWhoseNodeIsExpanded, ca)

	diag := newCompareDiagram(stage, ca, "120-ECU Distributed vs 4-Zone HPC FLOSS Equation", 2.8, true, true)
	attachNoteToDiagram(
		stage, root, diag,
		"Physical Harness Complexity Bought Down by SDV Software Effort",
		"Consolidating 120 supplier ECUs into 4 Zone Gateways + 1 Central HPC halves physical & manufacturing complexity (76 -> 38, -26 kg copper) via upfront platform software & TSN engineering (ΔE = +103).",
		1130, 175, 310, 140,
		distHarness.Complexities[0], zonalHPC.Performances[0], zonalHPC.Efforts[0],
	)
}

func TestGenerateFlossExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("skipping example generation; set GENERATE_EXAMPLES=1 to regenerate data/*.go")
	}

	for _, spec := range flossExampleSpecs() {
		stack := level1stack.NewLevel1StackDelta("floss-gen", "", "", true, true, false, true)
		spec.builder(stack.Stage)

		_ = models.NewStager(stack.R, stack.Stage, stack.Probe)
		stack.Stage.Commit()

		outPath := filepath.Join("data", spec.filename)
		stack.Stage.MarshallFile(outPath, "main")
		t.Logf("generated %s", outPath)
	}
}

func TestFlossExamplesLoadAndMenu(t *testing.T) {
	specs := flossExampleSpecs()

	for _, spec := range specs {
		path := filepath.Join("data", spec.filename)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing example file %s: %v", path, err)
		}

		stack := level1stack.NewLevel1StackDelta("floss-test", path, "", true, true, true, true)
		stager := models.NewStager(stack.R, stack.Stage, stack.Probe)

		systems := stack.Stage.GetInstancesSorted[*models.System]()
		if len(systems) < spec.minSystems {
			t.Fatalf("%s: expected at least %d Systems, got %d", spec.filename, spec.minSystems, len(systems))
		}

		compares := stack.Stage.GetInstancesSorted[*models.CompareAnalysis]()
		if len(compares) < spec.minCompares {
			t.Fatalf("%s: expected at least %d CompareAnalyses, got %d", spec.filename, spec.minCompares, len(compares))
		}
		for _, ca := range compares {
			if ca.FromSystem == nil || ca.ToSystem == nil {
				t.Fatalf("%s: CompareAnalysis %q missing FromSystem/ToSystem", spec.filename, ca.Name)
			}
			if ca.Mu <= 0 || ca.Epsilon <= 0 {
				t.Fatalf("%s: expected positive Mu & Epsilon on %q, got Mu=%.2f Epsilon=%.2f", spec.filename, ca.Name, ca.Mu, ca.Epsilon)
			}
		}

		diags := stack.Stage.GetInstancesSorted[*models.DiagramFlossEquation]()
		hasChecked := false
		for _, d := range diags {
			if d.IsChecked {
				hasChecked = true
			}
		}
		if !hasChecked {
			t.Fatalf("%s: expected at least 1 checked DiagramFlossEquation", spec.filename)
		}

		svgObj := stager.GetSvgObject()
		if svgObj == nil || len(svgObj.Layers) == 0 || len(svgObj.Layers[0].Rects) < 3 {
			t.Fatalf("%s: expected rendered FLOSS Equation SVG with stacked CPE rectangles", spec.filename)
		}
	}

	// Verify Examples menu lists all 5 examples and hides stage.go
	models.DataFS = &dataFS
	menuStack := level1stack.NewLevel1StackDelta("floss-menu", filepath.Join("data", "stage.go"), "", true, true, true, true)
	menuStager := models.NewStager(menuStack.R, menuStack.Stage, menuStack.Probe)

	var examplesNode *tree.Node
	for _, n := range menuStager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
		if n.Name == "Examples" {
			examplesNode = n
			break
		}
	}
	if examplesNode == nil || examplesNode.Menu == nil {
		t.Fatalf("expected 'Examples' tree node with Menu")
	}

	var gotButtons []string
	for _, btn := range examplesNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Fatalf("stage.go must be hidden from Examples menu")
		}
		gotButtons = append(gotButtons, btn.Name)
	}
	for _, spec := range specs {
		if !slices.Contains(gotButtons, spec.filename) {
			t.Fatalf("expected %q in Examples menu buttons, got %v", spec.filename, gotButtons)
		}
	}
}
