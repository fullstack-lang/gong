package main

import (
	"bytes"
	"encoding/xml"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/book/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/book/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type bookExampleSpec struct {
	filename    string
	minChapters int
	minParas    int
	minImages   int
	builder     func(stage *models.Stage)
}

func bookExampleSpecs() []bookExampleSpec {
	return []bookExampleSpec{
		{
			filename:    "simple_architecture_adr.go",
			minChapters: 2,
			minParas:    5,
			minImages:   1,
			builder:     buildSimpleArchitectureADR,
		},
		{
			filename:    "se_modelling_handbook.go",
			minChapters: 3,
			minParas:    4,
			minImages:   1,
			builder:     buildSEModellingHandbook,
		},
		{
			filename:    "atm_swim_conops_manual.go",
			minChapters: 7,
			minParas:    11,
			minImages:   3,
			builder:     buildATMSwimConopsManual,
		},
		{
			filename:    "do178c_avionics_psac.go",
			minChapters: 7,
			minParas:    11,
			minImages:   3,
			builder:     buildDO178CAvionicsPSAC,
		},
		{
			filename:    "consensus_storage_manual.go",
			minChapters: 7,
			minParas:    11,
			minImages:   3,
			builder:     buildConsensusStorageManual,
		},
	}
}

func attachAllToBookDiagram(stage *models.Stage, diag *models.DiagramBook, book *models.Book) {
	bShape := (&models.BookShape{
		Name:          book.Name + "-" + diag.Name,
		Book:          book,
		StrokeOpacity: 1.0,
	}).Stage(stage)
	bShape.SetWidth(diag.GetDefaultBoxWidth() + 60)
	bShape.SetHeight(diag.GetDefaultBoxHeigth())
	diag.Books = append(diag.Books, book)
	diag.Book_Shapes = append(diag.Book_Shapes, bShape)

	seenImages := make(map[*models.Image]bool)
	addImageShape := func(img *models.Image) {
		if img == nil || seenImages[img] {
			return
		}
		seenImages[img] = true
		iShape := (&models.ImageShape{
			Name:          img.Name + "-" + diag.Name,
			Image:         img,
			StrokeOpacity: 1.0,
		}).Stage(stage)
		iShape.SetWidth(diag.GetDefaultBoxWidth())
		iShape.SetHeight(diag.GetDefaultBoxHeigth())
		diag.Images = append(diag.Images, img)
		diag.Image_Shapes = append(diag.Image_Shapes, iShape)
	}

	var visitChapter func(ch *models.Chapter)
	visitChapter = func(ch *models.Chapter) {
		if ch == nil {
			return
		}
		ch.SetLayoutDirection(models.Horizontal)
		cShape := (&models.ChapterShape{
			Name:          ch.Name + "-" + diag.Name,
			Chapter:       ch,
			StrokeOpacity: 1.0,
		}).Stage(stage)
		cShape.SetWidth(diag.GetDefaultBoxWidth())
		cShape.SetHeight(diag.GetDefaultBoxHeigth())
		diag.Chapters = append(diag.Chapters, ch)
		diag.Chapter_Shapes = append(diag.Chapter_Shapes, cShape)

		for _, p := range ch.Paragraphs {
			p.SetLayoutDirection(models.Horizontal)
			pShape := (&models.ParagraphShape{
				Name:          p.Name + "-" + diag.Name,
				Paragraph:     p,
				StrokeOpacity: 1.0,
			}).Stage(stage)
			pShape.SetWidth(diag.GetDefaultBoxWidth())
			pShape.SetHeight(diag.GetDefaultBoxHeigth())
			diag.Paragraphs = append(diag.Paragraphs, p)
			diag.Paragraph_Shapes = append(diag.Paragraph_Shapes, pShape)

			for _, img := range p.Images {
				addImageShape(img)
			}
		}

		for _, img := range ch.Images {
			addImageShape(img)
		}

		for _, sub := range ch.SubChapters {
			visitChapter(sub)
		}
	}

	for _, ch := range book.Chapters {
		visitChapter(ch)
	}
}

func newBookLibraryAndDiagram(stage *models.Stage, libName, libDesc, diagName string) (*models.Library, *models.DiagramBook) {
	root := (&models.Library{
		Name:                   libName,
		Description:            libDesc,
		IsRootLibrary:          true,
		IsExpanded:             true,
		IsBooksNodeExpanded:    true,
		IsImagesNodeExpanded:   true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:      8.0,
	}).Stage(stage)

	diag := (&models.DiagramBook{
		Name:                     diagName,
		IsChecked:                true,
		IsEditable_:              true,
		IsShowPrefix:             true,
		IsInAutoLayoutMode:       true,
		Width:                    1400,
		Height:                   900,
		DefaultBoxWidth:          250,
		DefaultBoxHeigth:         76,
		IsBooksNodeExpanded:      true,
		IsChaptersNodeExpanded:   true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(stage)
	root.Diagrams = append(root.Diagrams, diag)
	root.DiagramsWhoseNodeIsExpanded = append(root.DiagramsWhoseNodeIsExpanded, diag)
	return root, diag
}

// ---------------------------------------------------------------------------
// 1. Simple 1: Architecture Decision Record — Event-Driven Order Ledger Brief
// ---------------------------------------------------------------------------
func buildSimpleArchitectureADR(stage *models.Stage) {
	root, diag := newBookLibraryAndDiagram(
		stage,
		"Architecture Decision Records Library",
		"Concise Architecture Decision Records (ADRs) with decision matrices and embedded topology diagrams.",
		"ADR-014 Document Structure",
	)

	book := (&models.Book{
		Name:        "ADR-014: Event-Driven Order Ledger Architecture",
		Subtitle:    "Transactional Outbox & Append-Only Double-Entry Settlement Pipeline",
		Authors:     "Payments Platform Architecture Guild",
		VersionInfo: "Status: Accepted · Rev 1.2",
		Introduction: "This **Architecture Decision Record (ADR-014)** captures the architectural transition from " +
			"synchronous two-phase distributed commits to an **append-only transactional outbox** feeding an " +
			"idempotent double-entry settlement ledger over partitioned event streams.",
		LogoSVG: `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">` +
			`<rect x="6" y="6" width="52" height="52" rx="10" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="2" stroke-opacity="1.0"/>` +
			`<path d="M18 24 H46 M18 32 H38 M18 40 H44" stroke="#1D4ED8" stroke-width="2.5" stroke-linecap="round" stroke-opacity="1.0"/>` +
			`</svg>`,
		IsChaptersNodeExpanded: true,
	}).Stage(stage)
	book.SetOwningLibrary(root)
	book.SetLayoutDirection(models.Vertical)
	root.Books = append(root.Books, book)
	root.BooksWhoseNodeIsExpanded = append(root.BooksWhoseNodeIsExpanded, book)

	ch1 := (&models.Chapter{
		Name:                     "Context and Architectural Drivers",
		Summary:                  "Operational bottlenecks in synchronous settlement and target non-functional guarantees.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	ch1.SetOwningLibrary(root)

	p11 := (&models.Paragraph{
		Name:  "Problem Statement",
		Style: models.PARA_NORMAL,
		MarkdownText: "During peak checkout bursts exceeding **4,500 orders/s**, synchronous cross-service XA/2PC locks " +
			"between `checkout-api`, `inventory-reservation`, and `general-ledger` caused tail-latency amplification (`p99 > 1.8 s`) " +
			"and cascading connection-pool exhaustion whenever downstream banking gateways experienced transient brownouts.",
	}).Stage(stage)
	p11.SetOwningLibrary(root)

	p12 := (&models.Paragraph{
		Name:  "Non-Negotiable Ledger Invariant",
		Style: models.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "Every financial state transition MUST preserve zero-sum double-entry balance (`sum(debits) == sum(credits)`) " +
			"with deterministic idempotency keys (`order_id + sequence_no`) and zero lost or duplicated postings across broker failovers.",
	}).Stage(stage)
	p12.SetOwningLibrary(root)
	ch1.Paragraphs = append(ch1.Paragraphs, p11, p12)

	ch2 := (&models.Chapter{
		Name:                     "Decision, Topology & Trade-Off Matrix",
		Summary:                  "Selected Transactional Outbox + CDC Relay architecture and option comparison table.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(stage)
	ch2.SetOwningLibrary(root)

	p21 := (&models.Paragraph{
		Name:  "Selected Pattern",
		Style: models.PARA_NORMAL,
		MarkdownText: "We adopt a **Transactional Outbox** table co-located in the `orders` PostgreSQL database. " +
			"Order creation and outbox event insertion commit atomically in a single local ACID transaction. " +
			"A low-latency WAL tailing relay publishes events partitioned by `account_id` to the `ledger.events.v1` stream, " +
			"consumed by deterministic single-writer ledger shard workers.",
	}).Stage(stage)
	p21.SetOwningLibrary(root)

	fig1 := (&models.Image{
		Name:    "Transactional Outbox Ledger Pipeline",
		Caption: "Figure 2.1 — Atomic local outbox commit, WAL relay, and partitioned idempotent ledger consumer.",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="680" height="170" viewBox="0 0 680 170">` +
			`<rect x="12" y="30" width="140" height="105" rx="8" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="82" y="64" text-anchor="middle" font-family="sans-serif" font-size="13" font-weight="bold" fill="#1E3A8A">Checkout API</text>` +
			`<text x="82" y="86" text-anchor="middle" font-family="sans-serif" font-size="11" fill="#334155">Single Local ACID Tx</text>` +
			`<text x="82" y="106" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#475569">orders + outbox_log</text>` +
			`<line x1="152" y1="82" x2="196" y2="82" stroke="#334155" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<polygon points="196,82 188,77 188,87" fill="#334155"/>` +
			`<rect x="198" y="30" width="136" height="105" rx="8" fill="#F8FAFC" stroke="#334155" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="266" y="64" text-anchor="middle" font-family="sans-serif" font-size="13" font-weight="bold" fill="#0F172A">WAL CDC Relay</text>` +
			`<text x="266" y="86" text-anchor="middle" font-family="sans-serif" font-size="11" fill="#334155">Logical Replication</text>` +
			`<text x="266" y="106" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#475569">At-Least-Once Push</text>` +
			`<line x1="334" y1="82" x2="378" y2="82" stroke="#047857" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<polygon points="378,82 370,77 370,87" fill="#047857"/>` +
			`<rect x="380" y="30" width="128" height="105" rx="8" fill="#ECFDF5" stroke="#047857" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="444" y="64" text-anchor="middle" font-family="sans-serif" font-size="13" font-weight="bold" fill="#065F46">Event Log</text>` +
			`<text x="444" y="86" text-anchor="middle" font-family="sans-serif" font-size="11" fill="#047857">Partitioned by</text>` +
			`<text x="444" y="106" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#065F46">account_id (32x)</text>` +
			`<line x1="508" y1="82" x2="548" y2="82" stroke="#B45309" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<polygon points="548,82 540,77 540,87" fill="#B45309"/>` +
			`<rect x="550" y="30" width="118" height="105" rx="8" fill="#FFFBEB" stroke="#B45309" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="609" y="64" text-anchor="middle" font-family="sans-serif" font-size="13" font-weight="bold" fill="#92400E">Ledger DB</text>` +
			`<text x="609" y="86" text-anchor="middle" font-family="sans-serif" font-size="11" fill="#78350F">Idempotent Key</text>` +
			`<text x="609" y="106" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#92400E">Double-Entry Post</text>` +
			`</svg>`,
	}).Stage(stage)
	fig1.SetOwningLibrary(root)
	root.Images = append(root.Images, fig1)
	ch2.Images = append(ch2.Images, fig1)

	p22 := (&models.Paragraph{
		Name:  "Architecture Decision Matrix",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| Candidate Option | Checkout p99 | Consistency Model | Failure Blast Radius | Verdict |",
			"| :--- | :---: | :--- | :--- | :---: |",
			"| Synchronous Distributed 2PC | 1,850 ms | Strict Immediate | Cascading Cross-Service Lock | Rejected |",
			"| Dual-Write from App Memory | 42 ms | Unbounded Drift | Silent Partial Loss on Crash | Rejected |",
			"| **Transactional Outbox + WAL CDC** | **38 ms** | **Eventual (< 120 ms) + Idempotent** | **Isolated Local Store** | **Accepted** |",
		}, "\n"),
	}).Stage(stage)
	p22.SetOwningLibrary(root)

	p23 := (&models.Paragraph{
		Name:  "Operational Guardrail",
		Style: models.PARA_CALLOUT_NOTE,
		MarkdownText: "Monitor `outbox_unrelayed_age_seconds` in Prometheus; alert SRE on-call if WAL relay lag exceeds **5 seconds** " +
			"or if dead-letter queue count `ledger_dlq_messages_total` becomes non-zero.",
	}).Stage(stage)
	p23.SetOwningLibrary(root)
	ch2.Paragraphs = append(ch2.Paragraphs, p21, p22, p23)

	book.Chapters = append(book.Chapters, ch1, ch2)
	attachAllToBookDiagram(stage, diag, book)
}

// ---------------------------------------------------------------------------
// 2. Simple 2: Systems Engineering Modelling Handbook (based on seed_sample.go)
// ---------------------------------------------------------------------------
func buildSEModellingHandbook(stage *models.Stage) {
	book := models.SeedSampleBook(stage)
	book.LogoSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">` +
		`<rect x="6" y="6" width="52" height="52" rx="10" fill="#ECFDF5" stroke="#047857" stroke-width="2" stroke-opacity="1.0"/>` +
		`<circle cx="32" cy="24" r="7" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.8" stroke-opacity="1.0"/>` +
		`<rect x="14" y="39" width="14" height="11" rx="2" fill="#FFFBEB" stroke="#B45309" stroke-width="1.5" stroke-opacity="1.0"/>` +
		`<rect x="36" y="39" width="14" height="11" rx="2" fill="#FFFBEB" stroke="#B45309" stroke-width="1.5" stroke-opacity="1.0"/>` +
		`<line x1="28" y1="30" x2="21" y2="39" stroke="#334155" stroke-width="1.5" stroke-opacity="1.0"/>` +
		`<line x1="36" y1="30" x2="43" y2="39" stroke="#334155" stroke-width="1.5" stroke-opacity="1.0"/>` +
		`</svg>`

	// Add a clean Viewpoint Deliverables markdown table under SubChapter 2.1 and place its shape on the diagram
	var root *models.Library
	for _, lib := range stage.GetInstancesSorted[*models.Library]() {
		if lib.IsRootLibrary {
			root = lib
			break
		}
	}
	var diag *models.DiagramBook
	for _, d := range stage.GetInstancesSorted[*models.DiagramBook]() {
		if d.IsChecked {
			diag = d
			break
		}
	}

	if len(book.Chapters) >= 2 && len(book.Chapters[1].SubChapters) >= 1 {
		sub21 := book.Chapters[1].SubChapters[0]
		pTable := (&models.Paragraph{
			Name:  "Viewpoint Deliverables Summary",
			Style: models.PARA_TABLE,
			MarkdownText: strings.Join([]string{
				"| Viewpoint | Source DSM | Primary Artifact | Export Target |",
				"| :--- | :--- | :--- | :--- |",
				"| Operational Capture | `dsm/capture` | Stakeholder & Mission Needs | Markdown / Word `.docx` |",
				"| Functional Process | `dsm/process` | Activity & Dataflow Chains | Static Website (`lib/ssg`) |",
				"| Logical Structure | `dsm/structure` | System Breakdown & Interfaces | Vector SVG + Traceability Matrix |",
			}, "\n"),
		}).Stage(stage)
		if root != nil {
			pTable.SetOwningLibrary(root)
		}
		sub21.Paragraphs = append(sub21.Paragraphs, pTable)

		for _, ch := range book.Chapters {
			ch.SetLayoutDirection(models.Horizontal)
			for _, sub := range ch.SubChapters {
				sub.SetLayoutDirection(models.Horizontal)
			}
		}

		if diag != nil {
			for _, p := range sub21.Paragraphs {
				hasShape := false
				for _, sh := range diag.Paragraph_Shapes {
					if sh != nil && sh.Paragraph == p {
						hasShape = true
						break
					}
				}
				if !hasShape {
					sh := (&models.ParagraphShape{
						Name:          p.Name + "-" + diag.Name,
						Paragraph:     p,
						StrokeOpacity: 1.0,
					}).Stage(stage)
					sh.SetWidth(diag.GetDefaultBoxWidth())
					sh.SetHeight(diag.GetDefaultBoxHeigth())
					diag.Paragraphs = append(diag.Paragraphs, p)
					diag.Paragraph_Shapes = append(diag.Paragraph_Shapes, sh)
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// 3. Complex 1: EUROCONTROL SWIM & 4D Trajectory Concept of Operations Manual
// ---------------------------------------------------------------------------
func buildATMSwimConopsManual(stage *models.Stage) {
	root, diag := newBookLibraryAndDiagram(
		stage,
		"European ATM Master Plan Publications",
		"Operational & technical Concept of Operations for System-Wide Information Management (SWIM) and Trajectory-Based Operations (TBO).",
		"SWIM & 4D TBO Publication Hierarchy",
	)

	book := (&models.Book{
		Name:        "EUROCONTROL SWIM & 4D Trajectory Concept of Operations",
		Subtitle:    "Trajectory-Based Operations (TBO), Yellow/Blue Profile Services, and iNM Air-Ground Synchronisation",
		Authors:     "European ATM Network Architecture & SESAR Deployment Directorate",
		VersionInfo: "Edition 3.1 · CP1 / ICAO GANP Block 2 Baseline",
		Introduction: "This Concept of Operations defines the operational transition of the European Air Traffic Management " +
			"Network (EATMN) from fragmented, bilateral legacy messaging (AFTN/OLDI) toward **System-Wide Information Management (SWIM)** " +
			"and **4D Trajectory-Based Operations (TBO)** across Air Navigation Service Providers (ANSPs), Airspace Users, Airport Operators, " +
			"and the integrated Network Manager (iNM).",
		LogoSVG: `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">` +
			`<circle cx="32" cy="32" r="27" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="2" stroke-opacity="1.0"/>` +
			`<path d="M12 36 C24 20, 40 20, 52 28" fill="none" stroke="#047857" stroke-width="2.2" stroke-opacity="1.0"/>` +
			`<circle cx="22" cy="27" r="3" fill="#1D4ED8"/>` +
			`<circle cx="36" cy="24" r="3" fill="#1D4ED8"/>` +
			`<circle cx="49" cy="27" r="3" fill="#B45309"/>` +
			`</svg>`,
		IsChaptersNodeExpanded: true,
	}).Stage(stage)
	book.SetOwningLibrary(root)
	book.SetLayoutDirection(models.Vertical)
	root.Books = append(root.Books, book)
	root.BooksWhoseNodeIsExpanded = append(root.BooksWhoseNodeIsExpanded, book)

	// Chapter 1
	ch1 := (&models.Chapter{
		Name:                      "Operational Context & ATM Network Vision",
		Summary:                   "Strategic drivers, Common Project One (CP1) mandate, and pan-European ATM actors.",
		IsExpanded:                true,
		IsParagraphsNodeExpanded:  true,
		IsSubChaptersNodeExpanded: true,
	}).Stage(stage)
	ch1.SetOwningLibrary(root)

	p11 := (&models.Paragraph{
		Name:  "European Airspace Capacity & Predictability Challenge",
		Style: models.PARA_NORMAL,
		MarkdownText: "With over **34,000 daily IFR flights** traversing more than 60 Area Control Centres (ACCs) across Europe, " +
			"voice-centric tactical clearances and point-to-point teleprinter protocols prevent shared situational awareness. " +
			"Trajectory-Based Operations (TBO) establishes a single, continuously updated **4D flight trajectory** `(latitude, longitude, flight_level, time)` " +
			"as the common reference contract from pre-tactical planning through execution and post-operations analysis.",
	}).Stage(stage)
	p11.SetOwningLibrary(root)

	p12 := (&models.Paragraph{
		Name:  "EU Implementing Regulation (CP1) Mandate",
		Style: models.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "Under **Commission Implementing Regulation (EU) 2021/116 (AF5 — SWIM & AF6 — Initial Trajectory Information Sharing)**, " +
			"certified ANSPs, Military Authorities, Airport Operators, and the Network Manager SHALL expose conformant SWIM Information Services " +
			"using standardized AIRM/FIXM/AIXM/IWXXM semantic payloads over mutual-TLS PKI channels.",
	}).Stage(stage)
	p12.SetOwningLibrary(root)
	ch1.Paragraphs = append(ch1.Paragraphs, p11, p12)

	sub11 := (&models.Chapter{
		Name:                     "ATM Stakeholder & Node Responsibilities",
		Summary:                  "Roles of Network Manager, ANSPs, FOC/WOC, and A-CDM Airports.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	sub11.SetOwningLibrary(root)

	p11a := (&models.Paragraph{
		Name:  "EATMN Stakeholder Matrix",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| Stakeholder Class | Primary System Node | Published SWIM Artefacts | Consumed SWIM Subscriptions |",
			"| :--- | :--- | :--- | :--- |",
			"| Integrated Network Manager (iNM) | NM B2B / FF-ICE Manager | ATFM Slots (CTOT), Airspace Availability (AUP/UUP), Network 4D Plan | eFPL, Flight Updates, Airport DPI, ANSP Sector Configurations |",
			"| Air Navigation Service Provider (ANSP) | Next-Gen FDPS / ATC CWP | Tactical Trajectory Revisions, OLDI-SWIM Coordination, Sector Counts | FF-ICE Flight Plans, EPP Downlinks, 4D Wx Hazards |",
			"| Airspace User (FOC / WOC) | Flight Operations Centre | Preliminary & Filed eFPL (FIXM 4.3), Trajectory Preferences | Airspace Restrictions, Route Charges, Slot Revisions |",
			"| A-CDM / AOP-NOP Airport | Airport Operations Plan | Target Off-Block (TOBT) & Take-Off Times (TTOT) via DPI | Inbound Trajectory Estimates (ELD/aman), Weather Nowcasts |",
		}, "\n"),
	}).Stage(stage)
	p11a.SetOwningLibrary(root)
	sub11.Paragraphs = append(sub11.Paragraphs, p11a)
	ch1.SubChapters = append(ch1.SubChapters, sub11)

	// Chapter 2
	ch2 := (&models.Chapter{
		Name:                      "SWIM Technical Profiles & Information Exchange Models",
		Summary:                   "EUROCONTROL Yellow & Blue Technical Infrastructure Profiles and semantic data models.",
		IsExpanded:                true,
		IsParagraphsNodeExpanded:  true,
		IsImagesNodeExpanded:      true,
		IsSubChaptersNodeExpanded: true,
	}).Stage(stage)
	ch2.SetOwningLibrary(root)

	p21 := (&models.Paragraph{
		Name:  "Layered Service-Oriented Architecture",
		Style: models.PARA_NORMAL,
		MarkdownText: "SWIM decouples information producers from consumers across three governance layers: " +
			"**AIRM** (ATM Information Reference Model) for canonical domain semantics, **ISRM** (Information Service Reference Model) " +
			"for service contracts and interaction patterns (Request/Reply and Publish/Subscribe), and **TI Profiles** (Yellow Profile for " +
			"AMQP 1.0 / REST-JSON / SOAP operational exchanges; Blue Profile for high-frequency flight-object federation).",
	}).Stage(stage)
	p21.SetOwningLibrary(root)

	fig21 := (&models.Image{
		Name:    "SWIM Layered Reference Stack",
		Caption: "Figure 2.1 — EUROCONTROL SWIM Governance, Exchange Models (AIXM/FIXM/IWXXM), and Yellow/Blue TI Profiles.",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="700" height="210" viewBox="0 0 700 210">` +
			`<rect x="20" y="14" width="660" height="44" rx="6" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="350" y="34" text-anchor="middle" font-family="sans-serif" font-size="13" font-weight="bold" fill="#1E3A8A">ATM Applications: iNM Flow &amp; ATFCM · ANSP FDPS · Airline FOC · Airport AOP-NOP</text>` +
			`<text x="350" y="50" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Operational Consumers &amp; Authoritative Data Providers</text>` +
			`<rect x="20" y="70" width="210" height="58" rx="6" fill="#ECFDF5" stroke="#047857" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="125" y="94" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#065F46">AIXM 5.1.1</text>` +
			`<text x="125" y="113" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">Aeronautical &amp; Digital NOTAM</text>` +
			`<rect x="245" y="70" width="210" height="58" rx="6" fill="#ECFDF5" stroke="#047857" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="350" y="94" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#065F46">FIXM 4.3</text>` +
			`<text x="350" y="113" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">FF-ICE Flight &amp; 4D Trajectory</text>` +
			`<rect x="470" y="70" width="210" height="58" rx="6" fill="#ECFDF5" stroke="#047857" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="575" y="94" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#065F46">IWXXM 3.0</text>` +
			`<text x="575" y="113" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">4D MET Hazard Volumes</text>` +
			`<rect x="20" y="142" width="430" height="52" rx="6" fill="#FFFBEB" stroke="#B45309" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="235" y="164" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#92400E">SWIM Yellow TI Profile (ED-254)</text>` +
			`<text x="235" y="182" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">AMQP 1.0 Pub/Sub · HTTPS REST/SOAP · NewPENS IPv6 + EACP PKI</text>` +
			`<rect x="466" y="142" width="214" height="52" rx="6" fill="#F8FAFC" stroke="#334155" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="573" y="164" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#0F172A">SWIM Blue TI Profile</text>` +
			`<text x="573" y="182" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">DDS Real-Time Flight Objects (IOP)</text>` +
			`</svg>`,
	}).Stage(stage)
	fig21.SetOwningLibrary(root)
	root.Images = append(root.Images, fig21)
	ch2.Images = append(ch2.Images, fig21)
	ch2.Paragraphs = append(ch2.Paragraphs, p21)

	sub21 := (&models.Chapter{
		Name:                     "Information Service QoS & Security Profiles",
		Summary:                  "Latency, availability, and EACP mutual-authentication requirements.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	sub21.SetOwningLibrary(root)

	p21a := (&models.Paragraph{
		Name:  "SWIM TI Profile QoS Classification",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| TI Profile | Transport Binding | End-to-End Latency (99%) | Service Availability | Primary Operational Exchange |",
			"| :--- | :--- | :---: | :---: | :--- |",
			"| SWIM Yellow — Messaging | AMQP 1.0 over TLS 1.3 (NewPENS) | <= 2.0 s | 99.95% | Digital NOTAM, MET IWXXM, AOP-NOP DPI, FF-ICE Pub/Sub |",
			"| SWIM Yellow — Synchronous | REST/OpenAPI & SOAP 1.2 over TLS 1.3 | <= 1.5 s | 99.95% | Flight Plan Filing, Airspace Reservation Query |",
			"| SWIM Blue — Flight Object IOP | OMG DDS over Multicast/Unicast NewPENS | <= 250 ms | 99.99% | Cross-Border FDPS-to-FDPS Tactical 4D Trajectory Sync |",
		}, "\n"),
	}).Stage(stage)
	p21a.SetOwningLibrary(root)

	p21b := (&models.Paragraph{
		Name:  "European Aviation Common PKI (EACP)",
		Style: models.PARA_CALLOUT_NOTE,
		MarkdownText: "All SWIM service endpoints validate X.509 certificates chained to the **EACP Root Trust Anchor** " +
			"with OCSP stapling and fine-grained Distinguished Name / Role claims mapped to theEUROCONTROL SWIM Registry.",
	}).Stage(stage)
	p21b.SetOwningLibrary(root)
	sub21.Paragraphs = append(sub21.Paragraphs, p21a, p21b)
	ch2.SubChapters = append(ch2.SubChapters, sub21)

	// Chapter 3
	ch3 := (&models.Chapter{
		Name:                      "4D Trajectory Lifecycle & Air-Ground Synchronisation",
		Summary:                   "FF-ICE pre-departure negotiation and ADS-C Extended Projected Profile (EPP) closed-loop execution.",
		IsExpanded:                true,
		IsParagraphsNodeExpanded:  true,
		IsImagesNodeExpanded:      true,
		IsSubChaptersNodeExpanded: true,
	}).Stage(stage)
	ch3.SetOwningLibrary(root)

	p31 := (&models.Paragraph{
		Name:  "FF-ICE Pre-Departure to Execution Continuum",
		Style: models.PARA_NORMAL,
		MarkdownText: "Flight and Flow Information for a Collaborative Environment (**FF-ICE/R1**) replaces legacy ICAO 2012 " +
			"character-limited flight strips with rich XML/JSON 4D trajectory distributions up to **24 hours prior to EOBT**. " +
			"The Airline FOC submits desired speed/altitude profiles and aircraft performance weights; iNM and downstream ANSPs " +
			"evaluate sector demand and return explicit `ACCEPTABLE`, `NOT_ACCEPTABLE`, or constraint-annotated feedback.",
	}).Stage(stage)
	p31.SetOwningLibrary(root)

	fig31 := (&models.Image{
		Name:    "4D Trajectory Lifecycle Timeline",
		Caption: "Figure 3.1 — End-to-end 4D Trajectory convergence from FF-ICE Planning Trajectory to ADS-C EPP Execution.",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="700" height="175" viewBox="0 0 700 175">` +
			`<line x1="30" y1="95" x2="670" y2="95" stroke="#334155" stroke-width="2.2" stroke-opacity="1.0"/>` +
			`<polygon points="670,95 660,89 660,101" fill="#334155"/>` +
			`<rect x="35" y="24" width="140" height="54" rx="6" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.5" stroke-opacity="1.0"/>` +
			`<text x="105" y="45" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#1E3A8A">1. Planning (EOBT-18h)</text>` +
			`<text x="105" y="63" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">FF-ICE Preliminary Plan</text>` +
			`<circle cx="105" cy="95" r="5" fill="#1D4ED8"/>` +
			`<rect x="195" y="24" width="145" height="54" rx="6" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.5" stroke-opacity="1.0"/>` +
			`<text x="267" y="45" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#1E3A8A">2. Filing (EOBT-3h)</text>` +
			`<text x="267" y="63" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Agreed 4D Reference (RBT)</text>` +
			`<circle cx="267" cy="95" r="5" fill="#1D4ED8"/>` +
			`<rect x="360" y="24" width="145" height="54" rx="6" fill="#ECFDF5" stroke="#047857" stroke-width="1.5" stroke-opacity="1.0"/>` +
			`<text x="432" y="45" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#065F46">3. Departure (A-CDM)</text>` +
			`<text x="432" y="63" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">AOP-NOP TTOT &amp; DPI Sync</text>` +
			`<circle cx="432" cy="95" r="5" fill="#047857"/>` +
			`<rect x="525" y="24" width="140" height="54" rx="6" fill="#FFFBEB" stroke="#B45309" stroke-width="1.5" stroke-opacity="1.0"/>` +
			`<text x="595" y="45" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#92400E">4. Airborne Execution</text>` +
			`<text x="595" y="63" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">CPDLC + ADS-C EPP Loop</text>` +
			`<circle cx="595" cy="95" r="5" fill="#B45309"/>` +
			`<text x="350" y="132" text-anchor="middle" font-family="sans-serif" font-size="11" fill="#334155">Trajectory Uncertainty Window narrows from +-12 min (Pre-Tactical) to +-15 sec (ADS-C RTA)</text>` +
			`<path d="M80 148 Q350 162 620 148" fill="none" stroke="#047857" stroke-width="1.6" stroke-dasharray="5 3" stroke-opacity="1.0"/>` +
			`</svg>`,
	}).Stage(stage)
	fig31.SetOwningLibrary(root)
	root.Images = append(root.Images, fig31)
	ch3.Images = append(ch3.Images, fig31)
	ch3.Paragraphs = append(ch3.Paragraphs, p31)

	sub31 := (&models.Chapter{
		Name:                     "Air-Ground ADS-C EPP Downlink & Ground FDPS Reconciliation",
		Summary:                  "ATN B2 avionics FMS trajectory downlink and discrepancy alerting thresholds.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	sub31.SetOwningLibrary(root)

	p31a := (&models.Paragraph{
		Name:  "Closed-Loop FMS Synchronisation",
		Style: models.PARA_NORMAL,
		MarkdownText: "During airborne execution, ATN Baseline 2 aircraft automatically downlink the Flight Management System's " +
			"**Extended Projected Profile (ADS-C EPP)** containing up to 128 future 4D trajectory intent points, gross mass, and speed schedule. " +
			"Ground FDPS Trajectory Predictors reconcile the downlinked EPP against cleared ATC constraints to eliminate hidden lateral " +
			"or vertical route discrepancies before sector boundary entry.",
	}).Stage(stage)
	p31a.SetOwningLibrary(root)

	p31b := (&models.Paragraph{
		Name:  "CPDLC Clearance vs Downlinked EPP Guardrail",
		Style: models.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "An ADS-C EPP report reflects current avionics FMS intent — it DOES NOT constitute an ATC clearance request. " +
			"If lateral deviation exceeds **1.0 NM** or level-off point differs by more than **2,000 ft** from the ground System Trajectory, " +
			"the CWP raises a yellow **EPP Route Discrepancy Alert** for controller resolution via CPDLC `UM79 / UM80`.",
	}).Stage(stage)
	p31b.SetOwningLibrary(root)
	sub31.Paragraphs = append(sub31.Paragraphs, p31a, p31b)
	ch3.SubChapters = append(ch3.SubChapters, sub31)

	// Chapter 4
	ch4 := (&models.Chapter{
		Name:                     "Degraded Modes, Cyber-Resilience & Migration Roadmap",
		Summary:                  "Fallback procedures during SWIM broker isolation and phased legacy AFTN decommissioning.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
		IsImagesNodeExpanded:     true,
	}).Stage(stage)
	ch4.SetOwningLibrary(root)

	p41 := (&models.Paragraph{
		Name:  "Dual-Stack Coexistence & Bilateral Fallback",
		Style: models.PARA_NORMAL,
		MarkdownText: "Throughout the CP1 transition period, iNM operates bidirectional **FF-ICE <-> ICAO FPL 2012** translation gateways " +
			"so mixed-equipage airspace users and neighboring non-SWIM FIRs interoperate seamlessly without manual re-keying.",
	}).Stage(stage)
	p41.SetOwningLibrary(root)

	fig41 := (&models.Image{
		Name:    "NewPENS Dual-Homed SWIM Edge Topology",
		Caption: "Figure 4.1 — Redundant dual-core NewPENS MPLS domains with EACP mTLS boundary gateways and FDPS failover.",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="680" height="170" viewBox="0 0 680 170">` +
			`<rect x="20" y="45" width="145" height="80" rx="8" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="92" y="78" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#1E3A8A">ANSP ACC Node</text>` +
			`<text x="92" y="98" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Active/StandbySWIM GW</text>` +
			`<rect x="245" y="18" width="190" height="52" rx="22" fill="#ECFDF5" stroke="#047857" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="340" y="48" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#065F46">NewPENS Core Fabric A</text>` +
			`<rect x="245" y="100" width="190" height="52" rx="22" fill="#ECFDF5" stroke="#047857" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="340" y="130" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#065F46">NewPENS Core Fabric B</text>` +
			`<rect x="515" y="45" width="145" height="80" rx="8" fill="#FFFBEB" stroke="#B45309" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="587" y="78" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#92400E">EUROCONTROL iNM</text>` +
			`<text x="587" y="98" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">Geo-Redundant Brokers</text>` +
			`<line x1="165" y1="68" x2="245" y2="44" stroke="#047857" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<line x1="165" y1="102" x2="245" y2="126" stroke="#047857" stroke-width="1.8" stroke-dasharray="5 3" stroke-opacity="1.0"/>` +
			`<line x1="435" y1="44" x2="515" y2="68" stroke="#047857" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<line x1="435" y1="126" x2="515" y2="102" stroke="#047857" stroke-width="1.8" stroke-dasharray="5 3" stroke-opacity="1.0"/>` +
			`</svg>`,
	}).Stage(stage)
	fig41.SetOwningLibrary(root)
	root.Images = append(root.Images, fig41)
	ch4.Images = append(ch4.Images, fig41)

	p42 := (&models.Paragraph{
		Name:  "Contingency & Degraded Mode Matrix",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| Failure Scenario | Detection Mechanism | Automated System Response | Procedural ATC / NM Action |",
			"| :--- | :--- | :--- | :--- |",
			"| Single NewPENS Carrier Outage | BFD < 50 ms + BGP Prefix Failover | Seamless switchover to Core Fabric B | Zero operational impact (transparent) |",
			"| Regional SWIM Broker Isolation | AMQP Heartbeat Timeout (> 10 s) | Local store-and-forward queue + OLDI fallback | Apply 10% buffer to affected sector entry rates |",
			"| Compromised Participant Certificate | EACP CRL / OCSP Revocation Push | Immediate mTLS session termination at Edge GW | Quarantine node; revert to voice/AFTN contingency |",
		}, "\n"),
	}).Stage(stage)
	p42.SetOwningLibrary(root)

	p43 := (&models.Paragraph{
		Name:  "Post-Migration Decommissioning Milestone",
		Style: models.PARA_CALLOUT_NOTE,
		MarkdownText: "Legacy point-to-point AFTN circuits for European IFR flight plan distribution are scheduled for retirement " +
			"24 months after achieving **98% FF-ICE/R1 filing adoption** across scheduled ECAC operators.",
	}).Stage(stage)
	p43.SetOwningLibrary(root)
	ch4.Paragraphs = append(ch4.Paragraphs, p41, p42, p43)

	book.Chapters = append(book.Chapters, ch1, ch2, ch3, ch4)
	attachAllToBookDiagram(stage, diag, book)
}

// ---------------------------------------------------------------------------
// 4. Complex 2: DO-178C Avionics PSAC — Fly-By-Wire Primary Flight Control
// ---------------------------------------------------------------------------
func buildDO178CAvionicsPSAC(stage *models.Stage) {
	root, diag := newBookLibraryAndDiagram(
		stage,
		"Airworthiness & DO-178C Certification Plans",
		"Plan for Software Aspects of Certification (PSAC) and compliance artefacts under RTCA DO-178C / EUROCAE ED-12C.",
		"FBW Primary Flight Control PSAC Structure",
	)

	book := (&models.Book{
		Name:        "Plan for Software Aspects of Certification (PSAC) — FBW Primary Flight Control",
		Subtitle:    "RTCA DO-178C / EUROCAE ED-12C DAL-A Compliance Plan for Triplex Primary Flight Control Computer (PFCC)",
		Authors:     "Flight Controls Software Assurance & CVE Airworthiness Office",
		VersionInfo: "Doc Ref: PFCC-CERT-PSAC-001 · Issue 4.0 (SOI-1 Baseline)",
		Introduction: "This **Plan for Software Aspects of Certification (PSAC)** defines the software item boundary, " +
			"Design Assurance Level (**DAL-A**), lifecycle processes, DO-331 model-based development supplements, " +
			"structural coverage verification criteria (MC/DC + Object-Code Analysis), and Configuration Management controls " +
			"submitted to the Certification Authority (EASA / FAA) for the **Triplex Primary Flight Control Computer (PFCC)**.",
		LogoSVG: `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">` +
			`<polygon points="32,6 58,20 58,46 32,58 6,46 6,20" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="2" stroke-opacity="1.0"/>` +
			`<path d="M18 34 L28 43 L47 22" fill="none" stroke="#047857" stroke-width="3" stroke-linecap="round" stroke-opacity="1.0"/>` +
			`</svg>`,
		IsChaptersNodeExpanded: true,
	}).Stage(stage)
	book.SetOwningLibrary(root)
	book.SetLayoutDirection(models.Vertical)
	root.Books = append(root.Books, book)
	root.BooksWhoseNodeIsExpanded = append(root.BooksWhoseNodeIsExpanded, book)

	// Chapter 1: System Overview
	ch1 := (&models.Chapter{
		Name:                      "System Overview & Safety Assessment Allocation",
		Summary:                   "Triplex dissimilar PFCC architecture, ARP4754A FHA/PSSA allocation, and DAL-A partition boundaries.",
		IsExpanded:                true,
		IsParagraphsNodeExpanded:  true,
		IsImagesNodeExpanded:      true,
		IsSubChaptersNodeExpanded: true,
	}).Stage(stage)
	ch1.SetOwningLibrary(root)

	p11 := (&models.Paragraph{
		Name:  "Primary Flight Control System Context",
		Style: models.PARA_NORMAL,
		MarkdownText: "The Fly-By-Wire Primary Flight Control System computes 3-axis closed-loop surface commands (elevator, aileron, " +
			"rudder, and multifunctional spoilers) at a deterministic **200 Hz minor-frame rate**. Each of the three redundant " +
			"Primary Flight Control Computers (`PFCC-1`, `PFCC-2`, `PFCC-3`) hosts a **Command Lane (COM)** and an independent " +
			"**Monitor Lane (MON)** executing on dissimilar multi-core lockstep processors interconnected via dual AFDX / ARINC 664 buses.",
	}).Stage(stage)
	p11.SetOwningLibrary(root)

	fig11 := (&models.Image{
		Name:    "Triplex Dissimilar COM-MON PFCC Architecture",
		Caption: "Figure 1.1 — Dissimilar Command/Monitor PFCC channel architecture driving Electro-Hydrostatic Actuators (EHA).",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="690" height="185" viewBox="0 0 690 185">` +
			`<rect x="16" y="32" width="135" height="120" rx="7" fill="#F8FAFC" stroke="#334155" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="83" y="62" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#0F172A">Sensors &amp; Inceptors</text>` +
			`<text x="83" y="84" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Triplex ADIRS / IMU</text>` +
			`<text x="83" y="102" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Sidestick &amp; Pedals</text>` +
			`<text x="83" y="120" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">RVDT Surface Pos</text>` +
			`<rect x="200" y="20" width="275" height="145" rx="8" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="337" y="42" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#1E3A8A">PFCC Channel (x3 Redundant Units)</text>` +
			`<rect x="218" y="54" width="238" height="44" rx="5" fill="#ECFDF5" stroke="#047857" stroke-width="1.5" stroke-opacity="1.0"/>` +
			`<text x="337" y="74" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#065F46">COM Lane (PowerPC · Ada/SCADE)</text>` +
			`<text x="337" y="90" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">Normal Law + Flight Envelope Prot</text>` +
			`<rect x="218" y="108" width="238" height="44" rx="5" fill="#FFFBEB" stroke="#B45309" stroke-width="1.5" stroke-opacity="1.0"/>` +
			`<text x="337" y="128" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#92400E">MON Lane (ARM Lockstep · MISRA-C)</text>` +
			`<text x="337" y="144" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">Cross-Compare &amp; Solenoid Cutout</text>` +
			`<rect x="528" y="32" width="144" height="120" rx="7" fill="#ECFDF5" stroke="#047857" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="600" y="66" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#065F46">Servo Actuators</text>` +
			`<text x="600" y="88" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">EBHA / EHA Loops</text>` +
			`<text x="600" y="108" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">Force-Fight Damping</text>` +
			`<line x1="151" y1="76" x2="218" y2="76" stroke="#334155" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<line x1="151" y1="128" x2="218" y2="128" stroke="#334155" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<line x1="456" y1="76" x2="528" y2="76" stroke="#047857" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<line x1="456" y1="128" x2="528" y2="112" stroke="#B45309" stroke-width="1.6" stroke-dasharray="4 3" stroke-opacity="1.0"/>` +
			`</svg>`,
	}).Stage(stage)
	fig11.SetOwningLibrary(root)
	root.Images = append(root.Images, fig11)
	ch1.Images = append(ch1.Images, fig11)
	ch1.Paragraphs = append(ch1.Paragraphs, p11)

	sub11 := (&models.Chapter{
		Name:                     "ARP4754A Failure Condition & ARINC 653 Partitioning",
		Summary:                  "Catastrophic hazard mapping and robust time/space partitioning.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	sub11.SetOwningLibrary(root)

	p11a := (&models.Paragraph{
		Name:  "Catastrophic Failure Condition Allocation (DAL-A)",
		Style: models.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "Uncommanded runaway or loss of all 3-axis primary pitch/roll flight control surfaces is classified as " +
			"**Catastrophic (`< 10^-9` per flight hour)** under CS-25.1309. Consequently, both `PFCC-COM-SW` and `PFCC-MON-SW` " +
			"are certified to **DO-178C Level A (71 Annex A Objectives, 30 with Independence)**.",
	}).Stage(stage)
	p11a.SetOwningLibrary(root)

	p11b := (&models.Paragraph{
		Name:  "ARINC 653 Partition Schedule & Software Items",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| Partition ID | Software Item | DAL | WCET Budget (per 5 ms) | Memory Protection | Language / Supplement |",
			"| :--- | :--- | :---: | :---: | :--- | :--- |",
			"| `P0_RTOS_KERNEL` | PikeOS / ARINC 653 Hypervisor | A | 0.35 ms | MMU Supervisor | C / ASM (RSC Credit) |",
			"| `P1_CLAW_NORMAL` | Primary Control Laws & Envelope Prot | A | 1.90 ms | Strict MMU Read/Write | SCADE Suite (DO-331) |",
			"| `P2_ACT_VOTER` | Sensor Triplex Voter & Actuator Loop | A | 1.15 ms | Strict MMU Read/Write | SPARK Ada 2014 (DO-333) |",
			"| `P3_BITE_MAINT` | Central Maintenance & NVM Fault Log | C | 0.60 ms | Isolated Non-Preemptive | MISRA-C:2012 |",
		}, "\n"),
	}).Stage(stage)
	p11b.SetOwningLibrary(root)
	sub11.Paragraphs = append(sub11.Paragraphs, p11a, p11b)
	ch1.SubChapters = append(ch1.SubChapters, sub11)

	// Chapter 2: DAL-A Software Lifecycle
	ch2 := (&models.Chapter{
		Name:                      "DAL-A Software Lifecycle & Applicable Supplements",
		Summary:                   "V-model lifecycle processes, bi-directional traceability, DO-330 TQL, and DO-331 MBSE workflow.",
		IsExpanded:                true,
		IsParagraphsNodeExpanded:  true,
		IsImagesNodeExpanded:      true,
		IsSubChaptersNodeExpanded: true,
	}).Stage(stage)
	ch2.SetOwningLibrary(root)

	p21 := (&models.Paragraph{
		Name:  "Integral & Development Lifecycle Processes",
		Style: models.PARA_NORMAL,
		MarkdownText: "The PFCC software lifecycle enforces strict transition criteria across **System Requirements Allocated to Software (SRATS)**, " +
			"**High-Level Requirements (HLR)**, **Low-Level Requirements / Design Models (LLR)**, and **Source / Executable Object Code (EOC)**. " +
			"No dynamic heap allocation, recursion, unbounded loops, or floating-point NaN/Inf propagation paths are permitted.",
	}).Stage(stage)
	p21.SetOwningLibrary(root)

	fig21 := (&models.Image{
		Name:    "DO-178C and DO-331 V-Cycle Traceability Flow",
		Caption: "Figure 2.1 — Bi-directional requirement traceability and SOI-1..SOI-4 audit gates across the DAL-A lifecycle.",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="700" height="190" viewBox="0 0 700 190">` +
			`<rect x="20" y="18" width="175" height="44" rx="6" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="107" y="44" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#1E3A8A">SRATS &amp; HLR (Textual)</text>` +
			`<rect x="115" y="76" width="185" height="44" rx="6" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="207" y="102" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#1E3A8A">LLR Design Model (DO-331)</text>` +
			`<rect x="255" y="134" width="190" height="44" rx="6" fill="#F8FAFC" stroke="#334155" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="350" y="160" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#0F172A">TQL-1 KCG Source &amp; EOC</text>` +
			`<rect x="400" y="76" width="185" height="44" rx="6" fill="#ECFDF5" stroke="#047857" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="492" y="102" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#065F46">LLR Sim &amp; MC/DC + ObjCode</text>` +
			`<rect x="505" y="18" width="175" height="44" rx="6" fill="#FFFBEB" stroke="#B45309" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<text x="592" y="44" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#92400E">Target HLR / Iron-Bird HIL</text>` +
			`<line x1="195" y1="40" x2="505" y2="40" stroke="#B45309" stroke-width="1.4" stroke-dasharray="5 3" stroke-opacity="1.0"/>` +
			`<line x1="300" y1="98" x2="400" y2="98" stroke="#047857" stroke-width="1.4" stroke-dasharray="5 3" stroke-opacity="1.0"/>` +
			`<line x1="120" y1="62" x2="170" y2="76" stroke="#1D4ED8" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<line x1="230" y1="120" x2="300" y2="134" stroke="#1D4ED8" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<line x1="400" y1="134" x2="465" y2="120" stroke="#047857" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<line x1="530" y1="76" x2="580" y2="62" stroke="#047857" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`</svg>`,
	}).Stage(stage)
	fig21.SetOwningLibrary(root)
	root.Images = append(root.Images, fig21)
	ch2.Images = append(ch2.Images, fig21)
	ch2.Paragraphs = append(ch2.Paragraphs, p21)

	sub21 := (&models.Chapter{
		Name:                     "DO-330 Tool Qualification Levels (TQL)",
		Summary:                  "Criteria 1 development tools and Criteria 3 verification tools qualification matrix.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	sub21.SetOwningLibrary(root)

	p21a := (&models.Paragraph{
		Name:  "Qualified Toolchain Inventory",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| Tool Name | Role in DAL-A Lifecycle | DO-178C Criterion | DO-330 TQL | Credit Claimed |",
			"| :--- | :--- | :---: | :---: | :--- |",
			"| Ansys SCADE Suite KCG 6.6 | Automatic C Code Generation from LLR | Criterion 1 | **TQL-1** | Eliminates manual Source->LLR conformity review |",
			"| VectorCAST / QA + Target Probe | Statement, Decision & MC/DC Coverage | Criterion 3 | **TQL-5** | Automates structural coverage measurement on target |",
			"| AbsInt aiT WCET Analyzer | Static Worst-Case Execution Time | Criterion 3 | **TQL-5** | Proves partition WCET bounds without exhaustive timing |",
			"| GNATprove (SPARK 2014) | Formal Proof of Absence of Run-Time Errors | Criterion 3 | **TQL-5** | DO-333 credit for zero overflow/division-by-zero |",
		}, "\n"),
	}).Stage(stage)
	p21a.SetOwningLibrary(root)
	p21b := (&models.Paragraph{
		Name:  "TQL-1 Code Generator Qualification Artefacts",
		Style: models.PARA_CALLOUT_NOTE,
		MarkdownText: "Under **RTCA DO-330**, claiming TQL-1 credit for SCADE KCG requires a formal **Tool Operational Requirements (TOR)** document, " +
			"Tool Qualification Plan (TQP), and target-compiler option lock-down validated inside the Applicant's operational build container.",
	}).Stage(stage)
	p21b.SetOwningLibrary(root)
	sub21.Paragraphs = append(sub21.Paragraphs, p21a, p21b)
	ch2.SubChapters = append(ch2.SubChapters, sub21)

	// Chapter 3: Verification Strategy
	ch3 := (&models.Chapter{
		Name:                      "Verification Process & Structural Coverage Analysis",
		Summary:                   "Independent requirements-based testing, MC/DC, and DAL-A object-code traceability.",
		IsExpanded:                true,
		IsParagraphsNodeExpanded:  true,
		IsImagesNodeExpanded:      true,
		IsSubChaptersNodeExpanded: true,
	}).Stage(stage)
	ch3.SetOwningLibrary(root)

	p31 := (&models.Paragraph{
		Name:  "Requirements-Based Hardware/Software Integration Testing",
		Style: models.PARA_NORMAL,
		MarkdownText: "All verification cases are authored **independently** from software design engineers and derived strictly from " +
			"HLR and LLR specifications (never reverse-engineered from implementation code), exercising normal-range equivalence classes, " +
			"boundary robustness, sensor-discrepancy transients, and multi-core bus contention.",
	}).Stage(stage)
	p31.SetOwningLibrary(root)

	fig31 := (&models.Image{
		Name:    "Target Processor & Iron-Bird Verification Rig",
		Caption: "Figure 3.1 — Closed-loop Target Processor Unit (TPU) and Iron-Bird Hydraulic HIL verification environment.",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="680" height="165" viewBox="0 0 680 165">` +
			`<rect x="18" y="32" width="185" height="100" rx="7" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="110" y="64" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#1E3A8A">6-DOF Aero Real-Time Sim</text>` +
			`<text x="110" y="86" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Fault Injection &amp; Gust Models</text>` +
			`<text x="110" y="106" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#475569">1 kHz Deterministic Step</text>` +
			`<rect x="250" y="32" width="180" height="100" rx="7" fill="#ECFDF5" stroke="#047857" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="340" y="64" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#065F46">Flight-Conformant PFCC</text>` +
			`<text x="340" y="86" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">Production EOC Binary</text>` +
			`<text x="340" y="106" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#065F46">Nexus Trace Port (Non-Intrusive)</text>` +
			`<rect x="478" y="32" width="184" height="100" rx="7" fill="#FFFBEB" stroke="#B45309" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="570" y="64" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#92400E">Iron-Bird Actuation Rig</text>` +
			`<text x="570" y="86" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">Real EHA / EBHA Servos</text>` +
			`<text x="570" y="106" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#92400E">MC/DC + Timing Collector</text>` +
			`<line x1="203" y1="82" x2="250" y2="82" stroke="#1D4ED8" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<line x1="430" y1="82" x2="478" y2="82" stroke="#047857" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`</svg>`,
	}).Stage(stage)
	fig31.SetOwningLibrary(root)
	root.Images = append(root.Images, fig31)
	ch3.Images = append(ch3.Images, fig31)
	ch3.Paragraphs = append(ch3.Paragraphs, p31)

	sub31 := (&models.Chapter{
		Name:                     "MC/DC & Source-to-Object Code Traceability (DO-178C 6.4.4.2)",
		Summary:                  "100% structural coverage and compiler-generated object branch justification.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	sub31.SetOwningLibrary(root)

	p31a := (&models.Paragraph{
		Name:  "DAL-A Object-Code Structural Verification",
		Style: models.PARA_CALLOUT_NOTE,
		MarkdownText: "For DAL-A, achieving 100% **Modified Condition / Decision Coverage (MC/DC)** at source level is necessary " +
			"but not sufficient: verification engineers audit disassembled PowerPC / ARM object instructions against compiler flags " +
			"(`-O1 -fno-jump-tables -fno-builtin`) to verify that every machine-level conditional branch traces directly to verified source logic.",
	}).Stage(stage)
	p31a.SetOwningLibrary(root)
	p31b := (&models.Paragraph{
		Name:  "Annex A Verification Objectives Summary",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| DO-178C Table | Objective Scope | DAL-A Objectives | Independence Required | Verification Evidence |",
			"| :--- | :--- | :---: | :---: | :--- |",
			"| Table A-5 | Verification of Outputs of Integration | 9 | 7 | Build Link Map, Partition Schedule Audit |",
			"| Table A-6 | Testing of Outputs of Integration Process | 5 | 5 | HLR/LLR Requirements-Based Target Results |",
			"| Table A-7 | Verification of Verification Process Results | 9 | 8 | 100% Statement, Decision, MC/DC + ObjCode |",
		}, "\n"),
	}).Stage(stage)
	p31b.SetOwningLibrary(root)
	sub31.Paragraphs = append(sub31.Paragraphs, p31a, p31b)
	ch3.SubChapters = append(ch3.SubChapters, sub31)

	// Chapter 4: Configuration Management, QA & SOI Milestones
	ch4 := (&models.Chapter{
		Name:                     "Configuration Management, QA & Stage of Involvement (SOI) Schedule",
		Summary:                  "Control Category CC1/CC2 baselines, Problem Reporting, and EASA/FAA SOI-1..SOI-4 audit deliverables.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	ch4.SetOwningLibrary(root)

	p41 := (&models.Paragraph{
		Name:  "Control Categories (CC1 / CC2) & Reproducible Software Load",
		Style: models.PARA_NORMAL,
		MarkdownText: "All lifecycle data items are managed under immutable Git + cryptographic SHA-256 baselines in the " +
			"Software Configuration Management System. **CC1** controls apply to all plans, requirements, models, source code, " +
			"build scripts, and ARINC 665 Loadable Software Part (LSP) images; **CC2** controls apply to audit logs and tool test evidence.",
	}).Stage(stage)
	p41.SetOwningLibrary(root)

	p42 := (&models.Paragraph{
		Name:  "Stage of Involvement (SOI) Audit Gate Schedule",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| Audit Gate | Certification Milestone | Primary Lifecycle Artefacts Reviewed | Exit Criterion |",
			"| :---: | :--- | :--- | :--- |",
			"| **SOI-1** | Planning Review | PSAC, SDP, SVP, SCMP, SQAP, Tool Qualification Plans (TQP) | Authority concurrence on DAL-A plans |",
			"| **SOI-2** | Development Review | SRATS -> HLR -> LLR/SCADE Model Traceability, Design Standards | >= 95% baseline frozen, zero open Class-1 PRs |",
			"| **SOI-3** | Verification Review | Requirements-Based Test Results, 100% MC/DC + Object-Code Analysis, WCET | Independent verification evidence complete |",
			"| **SOI-4** | Final Conformity Review | Software Accomplishment Summary (SAS), Software Configuration Index (SCI) | Type Certification / TSO Authorization |",
		}, "\n"),
	}).Stage(stage)
	p42.SetOwningLibrary(root)

	p43 := (&models.Paragraph{
		Name:  "Open Problem Report Closure Policy",
		Style: models.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "Zero safety-impacting (**Class 1**) Problem Reports may remain open at SOI-4; any deferred minor (**Class 2/3**) " +
			"PR requires formal System Safety concurrence and explicit operational limitation evaluation in the SAS.",
	}).Stage(stage)
	p43.SetOwningLibrary(root)
	ch4.Paragraphs = append(ch4.Paragraphs, p41, p42, p43)

	book.Chapters = append(book.Chapters, ch1, ch2, ch3, ch4)
	attachAllToBookDiagram(stage, diag, book)
}

// ---------------------------------------------------------------------------
// 5. Complex 3: Distributed Raft Storage Engine Design & SRE Operations Manual
// ---------------------------------------------------------------------------
func buildConsensusStorageManual(stage *models.Stage) {
	root, diag := newBookLibraryAndDiagram(
		stage,
		"Distributed Systems & SRE Operations Manuals",
		"Engineering design specifications and production SRE disaster-recovery runbooks for strongly consistent storage.",
		"ChronosKV Raft Storage Manual Structure",
	)

	book := (&models.Book{
		Name:        "ChronosKV: Distributed Raft Storage Engine Design & SRE Operations Manual",
		Subtitle:    "Multi-Raft Range Architecture, Linearizable Lease Reads, Jepsen Fault Matrix, and Quorum Recovery Runbooks",
		Authors:     "Core Storage Kernel & Production SRE Reliability Team",
		VersionInfo: "Release 5.4 LTS · Production Tier-0 Playbook",
		Introduction: "This manual specifies the internal storage architecture and production Site Reliability Engineering (SRE) " +
			"operating procedures for **ChronosKV**, a geo-distributed, linearizable key-value storage engine built on " +
			"**Multi-Raft 64 MiB key-range shards**, an NVMe-optimized LSM-tree persistence engine, and Hybrid Logical Clocks (HLC).",
		LogoSVG: `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">` +
			`<rect x="6" y="6" width="52" height="52" rx="10" fill="#ECFDF5" stroke="#047857" stroke-width="2" stroke-opacity="1.0"/>` +
			`<circle cx="32" cy="18" r="6" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<circle cx="18" cy="44" r="6" fill="#FFFBEB" stroke="#B45309" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<circle cx="46" cy="44" r="6" fill="#FFFBEB" stroke="#B45309" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<line x1="28" y1="23" x2="21" y2="38" stroke="#334155" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<line x1="36" y1="23" x2="43" y2="38" stroke="#334155" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<line x1="24" y1="44" x2="40" y2="44" stroke="#334155" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`</svg>`,
		IsChaptersNodeExpanded: true,
	}).Stage(stage)
	book.SetOwningLibrary(root)
	book.SetLayoutDirection(models.Vertical)
	root.Books = append(root.Books, book)
	root.BooksWhoseNodeIsExpanded = append(root.BooksWhoseNodeIsExpanded, book)

	// Chapter 1: Storage Engine & Multi-Raft Architecture
	ch1 := (&models.Chapter{
		Name:                      "Multi-Raft Sharding & NVMe LSM Storage Architecture",
		Summary:                   "Key-space range partitioning, MVCC timestamp layout, and write-path batching pipeline.",
		IsExpanded:                true,
		IsParagraphsNodeExpanded:  true,
		IsImagesNodeExpanded:      true,
		IsSubChaptersNodeExpanded: true,
	}).Stage(stage)
	ch1.SetOwningLibrary(root)

	p11 := (&models.Paragraph{
		Name:  "Key-Space Range Sharding & Placement Driver",
		Style: models.PARA_NORMAL,
		MarkdownText: "ChronosKV partitions the lexicographically sorted 64-bit key space `[0x00.., 0xFF..)` into contiguous " +
			"**64 MiB Ranges**. Each Range forms an independent **5-replica Raft consensus group** placed across distinct " +
			"failure domains (`region -> availability_zone -> rack`). Ranges split automatically when size exceeds 96 MiB " +
			"or write QPS exceeds **8,000 ops/s**, and merge automatically during off-peak compaction.",
	}).Stage(stage)
	p11.SetOwningLibrary(root)

	fig11 := (&models.Image{
		Name:    "ChronosKV Multi-Raft Write & LSM Engine Topology",
		Caption: "Figure 1.1 — gRPC KV Router, Multi-Raft 5-replica consensus group, WAL io_uring pipeline, and MVCC LSM SSTables.",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="690" height="180" viewBox="0 0 690 180">` +
			`<rect x="16" y="34" width="135" height="112" rx="7" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="83" y="66" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#1E3A8A">Stateless KV Proxy</text>` +
			`<text x="83" y="88" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Range Descriptor Cache</text>` +
			`<text x="83" y="108" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#475569">HLC Timestamp Mint</text>` +
			`<rect x="195" y="20" width="270" height="140" rx="8" fill="#ECFDF5" stroke="#047857" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<text x="330" y="42" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#065F46">Multi-Raft Consensus Group (RF=5)</text>` +
			`<rect x="212" y="54" width="112" height="88" rx="5" fill="#FFFFFF" stroke="#047857" stroke-width="1.5" stroke-opacity="1.0"/>` +
			`<text x="268" y="80" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#065F46">AZ-1 Leader</text>` +
			`<text x="268" y="98" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Leaseholder</text>` +
			`<text x="268" y="116" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">ReadIndex / Append</text>` +
			`<rect x="338" y="54" width="112" height="88" rx="5" fill="#FFFFFF" stroke="#334155" stroke-width="1.4" stroke-opacity="1.0"/>` +
			`<text x="394" y="80" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#0F172A">AZ-2..5 Voters</text>` +
			`<text x="394" y="98" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Quorum &gt;= 3/5</text>` +
			`<text x="394" y="116" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#475569">Pipelined ACK</text>` +
			`<rect x="510" y="34" width="164" height="112" rx="7" fill="#FFFBEB" stroke="#B45309" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="592" y="64" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#92400E">NVMe Pebble LSM</text>` +
			`<text x="592" y="86" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">Direct I/O Raft WAL</text>` +
			`<text x="592" y="104" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">MemTable + L0..L6 SST</text>` +
			`<text x="592" y="122" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#92400E">CRC32C Block Scrub</text>` +
			`<line x1="151" y1="90" x2="212" y2="90" stroke="#1D4ED8" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<line x1="324" y1="96" x2="338" y2="96" stroke="#047857" stroke-width="1.6" stroke-opacity="1.0"/>` +
			`<line x1="465" y1="90" x2="510" y2="90" stroke="#B45309" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`</svg>`,
	}).Stage(stage)
	fig11.SetOwningLibrary(root)
	root.Images = append(root.Images, fig11)
	ch1.Images = append(ch1.Images, fig11)
	ch1.Paragraphs = append(ch1.Paragraphs, p11)

	sub11 := (&models.Chapter{
		Name:                     "NVMe Commit Pipeline & fsync Latency Budget",
		Summary:                  "Parallel Raft log append and state-machine apply optimizations.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	sub11.SetOwningLibrary(root)

	p11a := (&models.Paragraph{
		Name:  "Pipelined Group-Commit Batching",
		Style: models.PARA_CALLOUT_NOTE,
		MarkdownText: "The Leader overlaps local `O_DIRECT` NVMe Raft WAL `fdatasync` (`~180 us`) with parallel `AppendEntries` RPC streaming " +
			"to followers, bounding single-AZ quorum write latency to **`1.4 ms p99`** and cross-AZ regional quorum latency to **`4.8 ms p99`**.",
	}).Stage(stage)
	p11a.SetOwningLibrary(root)
	sub11.Paragraphs = append(sub11.Paragraphs, p11a)
	ch1.SubChapters = append(ch1.SubChapters, sub11)

	// Chapter 2: Consensus, Linearizable Reads & Membership Changes
	ch2 := (&models.Chapter{
		Name:                      "Consensus Protocol, Lease Reads & Joint Consensus",
		Summary:                   "PreVote disruption prevention, ReadIndex / Leader Leases, and atomic C_old,new membership transitions.",
		IsExpanded:                true,
		IsParagraphsNodeExpanded:  true,
		IsImagesNodeExpanded:      true,
		IsSubChaptersNodeExpanded: true,
	}).Stage(stage)
	ch2.SetOwningLibrary(root)

	p21 := (&models.Paragraph{
		Name:  "PreVote & CheckQuorum Extensions",
		Style: models.PARA_NORMAL,
		MarkdownText: "To prevent asymmetrically partitioned nodes from incrementing their Raft `term` and forcing disruptive leader step-downs " +
			"upon healing, ChronosKV mandates **PreVote (`MsgPreVote`)** and **CheckQuorum** across all production Range groups.",
	}).Stage(stage)
	p21.SetOwningLibrary(root)

	fig21 := (&models.Image{
		Name:    "Raft Commit & Linearizable Leaseholder Window",
		Caption: "Figure 2.1 — Non-overlapping monotonic Leader Lease window guarded by PTP hardware clock uncertainty bound.",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="690" height="165" viewBox="0 0 690 165">` +
			`<line x1="30" y1="115" x2="660" y2="115" stroke="#334155" stroke-width="2" stroke-opacity="1.0"/>` +
			`<rect x="45" y="42" width="245" height="52" rx="6" fill="#ECFDF5" stroke="#047857" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="167" y="64" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#065F46">Term 42 Leader Lease Active</text>` +
			`<text x="167" y="82" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">Local Zero-RTT Linearizable Reads</text>` +
			`<rect x="290" y="42" width="110" height="52" rx="6" fill="#FFFBEB" stroke="#B45309" stroke-width="1.7" stroke-dasharray="4 3" stroke-opacity="1.0"/>` +
			`<text x="345" y="64" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#92400E">Clock Guard</text>` +
			`<text x="345" y="82" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">2 * max_offset</text>` +
			`<rect x="400" y="42" width="245" height="52" rx="6" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="522" y="64" text-anchor="middle" font-family="sans-serif" font-size="12" font-weight="bold" fill="#1E3A8A">Term 43 New Leader Lease</text>` +
			`<text x="522" y="82" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">No-Op Committed + Lease Acquired</text>` +
			`<text x="345" y="142" text-anchor="middle" font-family="sans-serif" font-size="11" fill="#334155">Monotonic Time Axis — Disjoint Lease Intervals Guarantee Strict Linearizability</text>` +
			`</svg>`,
	}).Stage(stage)
	fig21.SetOwningLibrary(root)
	root.Images = append(root.Images, fig21)
	ch2.Images = append(ch2.Images, fig21)
	ch2.Paragraphs = append(ch2.Paragraphs, p21)

	sub21 := (&models.Chapter{
		Name:                     "Clock Skew & Lease Safety Invariant",
		Summary:                  "Hardware PTP synchronization bounds and automatic fallback to quorum ReadIndex.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	sub21.SetOwningLibrary(root)

	p21a := (&models.Paragraph{
		Name:  "PTP Clock Uncertainty Kill-Switch",
		Style: models.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "Leaseholder zero-RTT local reads depend on bounded monotonic clock drift (`max_clock_offset = 250 us` via NIC PTP). " +
			"If `chronyd` / `ptp4l` reports local clock uncertainty exceeding **50% of `max_clock_offset`**, the node MUST immediately " +
			"renounce local lease reads and fall back to quorum-confirmed **`ReadIndex`** heartbeats—or self-fence (`SIGABRT`) before `max_clock_offset` is breached.",
	}).Stage(stage)
	p21a.SetOwningLibrary(root)
	p21b := (&models.Paragraph{
		Name:  "Joint Consensus Membership Reconfiguration",
		Style: models.PARA_NORMAL,
		MarkdownText: "Replica additions and removals always execute as two-phase **Learner -> Joint Consensus (`C_old,new`) -> `C_new`** " +
			"transitions so non-voting learners catch up via rate-limited SSTable chunk streaming without stalling foreground quorum commits.",
	}).Stage(stage)
	p21b.SetOwningLibrary(root)
	sub21.Paragraphs = append(sub21.Paragraphs, p21a, p21b)
	ch2.SubChapters = append(ch2.SubChapters, sub21)

	// Chapter 3: Failure Modes Matrix
	ch3 := (&models.Chapter{
		Name:                     "Failure Modes, Jepsen Fault Matrix & Observability SLOs",
		Summary:                  "Systematic fault-injection behaviors across asymmetric partitions, gray NVMe stalls, and bit-rot.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	ch3.SetOwningLibrary(root)

	p31 := (&models.Paragraph{
		Name:  "Continuous Deterministic Simulation & Jepsen Verification",
		Style: models.PARA_NORMAL,
		MarkdownText: "Every release candidate executes **100,000 deterministic simulation seeds** (virtualized network + disk fault injection) " +
			"followed by a 72-hour physical 9-node **Jepsen Elle** linearizability & serializable-snapshot isolation test suite.",
	}).Stage(stage)
	p31.SetOwningLibrary(root)

	p32 := (&models.Paragraph{
		Name:  "Production Failure Modes & Mitigation Matrix",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| Fault Class | Symptom / Telemetry Signal | Engine Mitigation | Client / SLO Impact |",
			"| :--- | :--- | :--- | :--- |",
			"| Minority AZ Loss (1-2 of 5 AZs) | `raft_unreachable_peers > 0` | Surviving 3/5 quorum elects new leader in `< 600 ms` | Brief p99 spike; zero availability loss |",
			"| Asymmetric Partition (Isolated Leader) | `raft_check_quorum_stepdown_total` | Leader steps down after 1 election timeout; PreVote blocks term inflation | Zero stale reads; clean re-route |",
			"| Gray NVMe Stall (`fsync > 150 ms`) | `wal_fsync_latency_p99_ms` | Health score transfers leaseholder & leadership to healthy peer | Sub-second tail-latencyshedding |",
			"| Silent SSTable Bit-Rot | `lsm_block_checksum_mismatch_total` | Replica marks store corrupt, self-evicts, streams verified snapshot | Automatic 5-way self-healing |",
			"| Majority Quorum Loss (>= 3 of 5) | `underreplicated_ranges_quorum_lost` | Range refuses reads & writes (`ERR_QUORUM_UNAVAILABLE`) | Fails closed; requires Ch. 4 Runbook |",
		}, "\n"),
	}).Stage(stage)
	p32.SetOwningLibrary(root)
	p33 := (&models.Paragraph{
		Name:  "Tier-0 SRE Paging Thresholds",
		Style: models.PARA_CALLOUT_NOTE,
		MarkdownText: "Page Tier-0 Storage Oncall immediately if `underreplicated_ranges_quorum_lost > 0` for **15 seconds**, " +
			"or if `hlc_max_clock_offset_us > 125` on any active leaseholder node.",
	}).Stage(stage)
	p33.SetOwningLibrary(root)
	ch3.Paragraphs = append(ch3.Paragraphs, p31, p32, p33)

	// Chapter 4: Disaster Recovery Runbook
	ch4 := (&models.Chapter{
		Name:                      "SRE Disaster Recovery & Quorum Restoration Runbook",
		Summary:                   "Step-by-step emergency runbook for multi-AZ permanent quorum loss and point-in-time snapshot restore.",
		IsExpanded:                true,
		IsParagraphsNodeExpanded:  true,
		IsImagesNodeExpanded:      true,
		IsSubChaptersNodeExpanded: true,
	}).Stage(stage)
	ch4.SetOwningLibrary(root)

	p41 := (&models.Paragraph{
		Name:  "When to Invoke Unsafe Quorum Recovery",
		Style: models.PARA_NORMAL,
		MarkdownText: "Standard single-node or single-AZ hardware failures require **no human intervention**: the Placement Driver " +
			"automatically up-replicates degraded 4/5 Ranges onto spare nodes after a 5-minute grace timer. " +
			"Invoke this runbook **ONLY** when simultaneous permanent loss of **>= 3 out of 5 replicas** leaves Ranges permanently unavailable.",
	}).Stage(stage)
	p41.SetOwningLibrary(root)

	fig41 := (&models.Image{
		Name:    "SRE Emergency Quorum Recovery Decision Workflow",
		Caption: "Figure 4.1 — Incident Commander decision workflow for majority-lost Raft ranges.",
		Format:  models.IMAGE_SVG,
		SvgContent: `<svg xmlns="http://www.w3.org/2000/svg" width="690" height="170" viewBox="0 0 690 170">` +
			`<rect x="14" y="42" width="145" height="84" rx="7" fill="#FFFBEB" stroke="#B45309" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="86" y="74" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#92400E">1. Freeze &amp; Fence</text>` +
			`<text x="86" y="94" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">CORDON dead AZs</text>` +
			`<text x="86" y="110" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#78350F">Revoke STONITH VIPs</text>` +
			`<rect x="192" y="42" width="150" height="84" rx="7" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="267" y="74" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#1E3A8A">2. Inspect WAL Tails</text>` +
			`<text x="267" y="94" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Pick highest (term, idx)</text>` +
			`<text x="267" y="110" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#475569">on surviving 2/5 peers</text>` +
			`<rect x="375" y="42" width="148" height="84" rx="7" fill="#EFF6FF" stroke="#1D4ED8" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="449" y="74" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#1E3A8A">3. Unsafe-Recover</text>` +
			`<text x="449" y="94" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#334155">Mint synthetic ConfState</text>` +
			`<text x="449" y="110" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#475569">Singleton epoch bump</text>` +
			`<rect x="554" y="42" width="122" height="84" rx="7" fill="#ECFDF5" stroke="#047857" stroke-width="1.7" stroke-opacity="1.0"/>` +
			`<text x="615" y="74" text-anchor="middle" font-family="sans-serif" font-size="11" font-weight="bold" fill="#065F46">4. Re-Expand RF=5</text>` +
			`<text x="615" y="94" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#047857">Add Learner -&gt; Voter</text>` +
			`<text x="615" y="110" text-anchor="middle" font-family="sans-serif" font-size="10" fill="#065F46">MVCC Checksum Audit</text>` +
			`<line x1="159" y1="84" x2="192" y2="84" stroke="#334155" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<line x1="342" y1="84" x2="375" y2="84" stroke="#1D4ED8" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`<line x1="523" y1="84" x2="554" y2="84" stroke="#047857" stroke-width="1.8" stroke-opacity="1.0"/>` +
			`</svg>`,
	}).Stage(stage)
	fig41.SetOwningLibrary(root)
	root.Images = append(root.Images, fig41)
	ch4.Images = append(ch4.Images, fig41)
	ch4.Paragraphs = append(ch4.Paragraphs, p41)

	sub41 := (&models.Chapter{
		Name:                     "Fencing & Split-Brain Prevention Checklist",
		Summary:                  "Mandatory pre-flight fencing and post-recovery MVCC verification.",
		IsExpanded:               true,
		IsParagraphsNodeExpanded: true,
	}).Stage(stage)
	sub41.SetOwningLibrary(root)

	p41a := (&models.Paragraph{
		Name:  "Mandatory STONITH Fencing Before `chronosctl raft unsafe-recover`",
		Style: models.PARA_CALLOUT_IMPORTANT,
		MarkdownText: "NEVER execute `chronosctl raft unsafe-recover --range-id=<id>` until all lost replicas are **permanently fenced** " +
			"(cloud volume detach + mTLS node certificate revocation). If old majority nodes reconnect without fencing, " +
			"divergent Raft histories will corrupt cross-range secondary index invariants.",
	}).Stage(stage)
	p41a.SetOwningLibrary(root)

	p41b := (&models.Paragraph{
		Name:  "Recovery Verification & RPO/RTO Targets",
		Style: models.PARA_TABLE,
		MarkdownText: strings.Join([]string{
			"| Recovery Procedure | Target RTO | Data Loss Window (RPO) | Post-Recovery Verification Command |",
			"| :--- | :---: | :---: | :--- |",
			"| Automated Learner Snapshot Up-Replication (RF 4->5) | < 90 s | **Zero (RPO = 0)** | `chronosctl range status --under-replicated` |",
			"| Forced Surviving-Minority Quorum Bootstrap (2/5 Alive) | < 15 min | 0 to last uncommitted tail (`<= 5 ms`) | `chronosctl debug check-index-consistency --all` |",
			"| Object-Store Incremental SSTable PITR Restore | < 35 min | `<= 30 s` WAL archive interval | `chronosctl backup verify-manifest --ts=<hlc>` |",
		}, "\n"),
	}).Stage(stage)
	p41b.SetOwningLibrary(root)
	sub41.Paragraphs = append(sub41.Paragraphs, p41a, p41b)
	ch4.SubChapters = append(ch4.SubChapters, sub41)

	book.Chapters = append(book.Chapters, ch1, ch2, ch3, ch4)
	attachAllToBookDiagram(stage, diag, book)
}

func validateStrictXML(t *testing.T, label, content string) {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader([]byte(content)))
	dec.Strict = true
	for {
		_, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("%s: strict XML parse error: %v\ncontent:\n%s", label, err, content)
		}
	}
}

func TestGenerateBookExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("skipping example generation; set GENERATE_EXAMPLES=1 to regenerate data/*.go")
	}

	for _, spec := range bookExampleSpecs() {
		stage := models.NewStage("book")
		stage.SetSkipGoMod(true)
		spec.builder(stage)

		mux := http.NewServeMux()
		_ = models.NewStager(mux, stage, nil)
		stage.Commit()

		outPath := filepath.Join("data", spec.filename)
		stage.MarshallFile(outPath, "main")
		t.Logf("generated %s", outPath)
	}
}

func TestBookExamplesLoadAndMenu(t *testing.T) {
	specs := bookExampleSpecs()

	for _, spec := range specs {
		path := filepath.Join("data", spec.filename)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing example file %s: %v", path, err)
		}

		stack := level1stack.NewLevel1Stack("book-test", path, "", false, true, true)
		stager := models.NewStager(stack.R, stack.Stage, nil)

		books := stack.Stage.GetInstancesSorted[*models.Book]()
		if len(books) != 1 {
			t.Fatalf("%s: expected 1 Book, got %d", spec.filename, len(books))
		}
		if books[0].LogoSVG != "" {
			validateStrictXML(t, spec.filename+" LogoSVG", books[0].LogoSVG)
		}

		chapters := stack.Stage.GetInstancesSorted[*models.Chapter]()
		if len(chapters) < spec.minChapters {
			t.Fatalf("%s: expected at least %d Chapters (including SubChapters), got %d", spec.filename, spec.minChapters, len(chapters))
		}

		paras := stack.Stage.GetInstancesSorted[*models.Paragraph]()
		if len(paras) < spec.minParas {
			t.Fatalf("%s: expected at least %d Paragraphs, got %d", spec.filename, spec.minParas, len(paras))
		}

		imgs := stack.Stage.GetInstancesSorted[*models.Image]()
		if len(imgs) < spec.minImages {
			t.Fatalf("%s: expected at least %d Images, got %d", spec.filename, spec.minImages, len(imgs))
		}
		for _, img := range imgs {
			if img.Format != models.IMAGE_SVG || !strings.Contains(img.SvgContent, "<svg") {
				t.Fatalf("%s: expected SVG image payload on %q", spec.filename, img.Name)
			}
			validateStrictXML(t, spec.filename+" "+img.Name, img.SvgContent)
		}

		diags := stack.Stage.GetInstancesSorted[*models.DiagramBook]()
		hasChecked := false
		for _, d := range diags {
			if d.IsChecked {
				hasChecked = true
				if len(d.Book_Shapes) == 0 || len(d.Chapter_Shapes) == 0 || len(d.Paragraph_Shapes) == 0 {
					t.Fatalf("%s: expected checked DiagramBook %q to have Book, Chapter, and Paragraph shapes", spec.filename, d.Name)
				}
			}
		}
		if !hasChecked {
			t.Fatalf("%s: expected a checked DiagramBook", spec.filename)
		}

		// Verify live markdown rendering & exports
		mdStage := stager.GetMarkdownStage()
		for _, svgImg := range mdStage.GetInstancesSorted[*markdown.SvgImage]() {
			validateStrictXML(t, spec.filename+" markdown SvgImage "+svgImg.Name, svgImg.Content)
		}
		if mdOut, err := stager.ExportMarkdown(); err != nil || mdOut == "" {
			t.Fatalf("%s: ExportMarkdown failed: %v", spec.filename, err)
		}
		if docxB64, err := stager.ExportDocx(); err != nil || docxB64 == "" {
			t.Fatalf("%s: ExportDocx failed: %v", spec.filename, err)
		}
	}

	// Verify Examples menu lists all 5 examples and hides stage.go
	models.DataFS = &dataFS
	menuStack := level1stack.NewLevel1Stack("book-menu", filepath.Join("data", "stage.go"), "", false, true, true)
	menuStager := models.NewStager(menuStack.R, menuStack.Stage, nil)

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
