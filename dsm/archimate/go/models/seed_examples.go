package models

import "fmt"

type stageBuilder struct {
	stage *Stage
	root  *Library
}

func newStageBuilder(stage *Stage, name, id, purpose string) *stageBuilder {
	stage.Reset()
	root := (&Library{
		Name:                   name,
		ArchimateID:            id,
		Version:                "5.0.0",
		Purpose:                purpose,
		IsRootLibrary:          true,
		IsExpanded:             true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:      7.6,
	}).Stage(stage)
	return &stageBuilder{stage: stage, root: root}
}

func (b *stageBuilder) elem(id, name string, et ElementType, doc string) *ArchimateElement {
	el := (&ArchimateElement{
		Name:          name,
		ArchimateID:   id,
		Layer:         LayerForElementType(et),
		ElementType:   et,
		Documentation: doc,
	}).Stage(b.stage)
	el.SetOwningLibrary(b.root)
	b.root.Elements = append(b.root.Elements, el)
	return el
}

func (b *stageBuilder) prop(owner *[]*Property, key, val string) {
	p := (&Property{Name: key, Value: val}).Stage(b.stage)
	p.SetOwningLibrary(b.root)
	*owner = append(*owner, p)
}

func (b *stageBuilder) rel(id, name string, rt RelationshipType, src, dst *ArchimateElement) *Relationship {
	r := (&Relationship{
		Name:             name,
		ArchimateID:      id,
		RelationshipType: rt,
		Source:           src,
		Target:           dst,
	}).Stage(b.stage)
	if rt == RelAccess {
		r.AccessType = AccessWrite
	}
	r.SetOwningLibrary(b.root)
	b.root.Relationships = append(b.root.Relationships, r)
	return r
}

func (b *stageBuilder) view(id, name string, kind DiagramKind, vp ArchimateViewpoint, checked bool) *Diagram {
	d := (&Diagram{
		Name:             name,
		ArchimateID:      id,
		DiagramKind:      kind,
		Viewpoint:        vp,
		IsChecked:        checked,
		IsEditable_:      true,
		Width:            1400,
		Height:           900,
		DefaultBoxWidth:  150,
		DefaultBoxHeigth: 60,
	}).Stage(b.stage)
	d.SetOwningLibrary(b.root)
	b.root.Diagrams = append(b.root.Diagrams, d)
	if checked {
		b.root.DiagramsWhoseNodeIsExpanded = append(b.root.DiagramsWhoseNodeIsExpanded, d)
	}
	return d
}

func (b *stageBuilder) placeGroup(d *Diagram, id, label string, x, y, w, h float64) *DiagramGroupShape {
	gs := (&DiagramGroupShape{
		Name:        label + "-" + d.Name,
		ArchimateID: id,
		Label:       label,
	}).Stage(b.stage)
	gs.SetReceiver(gs)
	gs.SetX(x)
	gs.SetY(y)
	gs.SetWidth(w)
	gs.SetHeight(h)
	d.Group_Shapes = append(d.Group_Shapes, gs)
	return gs
}

func (b *stageBuilder) placeElem(d *Diagram, id string, el *ArchimateElement, x, y, w, h float64, parent any) *ElementShape {
	es := (&ElementShape{
		Name:        el.Name + "-" + d.Name,
		ArchimateID: id,
		Element:     el,
	}).Stage(b.stage)
	es.SetReceiver(es)
	es.SetX(x)
	es.SetY(y)
	es.SetWidth(w)
	es.SetHeight(h)
	switch p := parent.(type) {
	case *ElementShape:
		es.ParentElementShape = p
	case *DiagramGroupShape:
		es.ParentGroupShape = p
	}
	d.Element_Shapes = append(d.Element_Shapes, es)
	return es
}

func (b *stageBuilder) placeNote(d *Diagram, id string, vk VisualNoteKind, content string, x, y, w, h float64, ref *Diagram, parent any) *DiagramNoteShape {
	ns := (&DiagramNoteShape{
		Name:              fmt.Sprintf("%s-%s-%d", vk, d.Name, len(d.Note_Shapes)+1),
		ArchimateID:       id,
		VisualKind:        vk,
		Content:           content,
		ReferencedDiagram: ref,
	}).Stage(b.stage)
	ns.SetReceiver(ns)
	ns.SetX(x)
	ns.SetY(y)
	ns.SetWidth(w)
	ns.SetHeight(h)
	switch p := parent.(type) {
	case *DiagramGroupShape:
		ns.ParentGroupShape = p
	case *ElementShape:
		ns.ParentElementShape = p
	}
	d.Note_Shapes = append(d.Note_Shapes, ns)
	return ns
}

func (b *stageBuilder) connect(d *Diagram, id string, rel *Relationship, src, dst any, bends ...[2]float64) *ConnectionShape {
	lbl := ""
	if rel != nil {
		lbl = rel.Name
	}
	cs := (&ConnectionShape{
		Name:         fmt.Sprintf("conn-%s-%d", d.ArchimateID, len(d.Connection_Shapes)+1),
		ArchimateID:  id,
		Label:        lbl,
		Relationship: rel,
	}).Stage(b.stage)
	bindConnectionEndpoint(cs, src, true)
	bindConnectionEndpoint(cs, dst, false)
	sRect := cs.SourceRectShape()
	tRect := cs.TargetRectShape()
	for idx, pt := range bends {
		cp := (&ControlPointShape{
			Name:         fmt.Sprintf("bp-%s-%d", id, idx+1),
			AbsX:         pt[0],
			AbsY:         pt[1],
			HasAbsCoords: true,
		}).Stage(b.stage)
		cp.SyncRelativeFromAbs(sRect, tRect)
		cs.ControlPointShapes = append(cs.ControlPointShapes, cp)
	}
	d.Connection_Shapes = append(d.Connection_Shapes, cs)
	return cs
}

// 1. Simple 3-Layer E-Commerce Checkout (Simple Example #1)
func PopulateSimpleLayeredWebAppStage(stage *Stage) {
	b := newStageBuilder(stage,
		"E-Commerce Checkout Architecture",
		"id-model-simple-checkout",
		"Three-layer ArchiMate 3.2 reference model illustrating Business, Application, and Technology alignment for an online checkout workflow.")

	customer := b.elem("id-el-customer", "Online Customer", ElementBusinessActor, "Retail shopper placing an online order.")
	orderSvc := b.elem("id-el-ordersvc", "Order Checkout Service", ElementBusinessService, "Externally visible checkout capability.")
	checkoutProc := b.elem("id-el-checkoutproc", "Checkout & Payment Process", ElementBusinessProcess, "Validates cart, authorizes payment, and confirms order.")
	invoiceObj := b.elem("id-el-invoice", "Order Invoice", ElementBusinessObject, "Commercial order confirmation record.")

	storefront := b.elem("id-el-storefront", "Web Storefront SPA", ElementApplicationComponent, "Customer-facing web application.")
	orderAPI := b.elem("id-el-orderapi", "Order API Service", ElementApplicationService, "REST/gRPC checkout API.")
	orderComp := b.elem("id-el-ordercomp", "Order Management Service", ElementApplicationComponent, "Core order orchestrator microservice.")
	payComp := b.elem("id-el-paycomp", "Payment Gateway Adapter", ElementApplicationComponent, "PCI-compliant payment authorization adapter.")
	orderData := b.elem("id-el-orderdata", "Order Record", ElementDataObject, "Persisted relational order payload.")

	k8sNode := b.elem("id-el-k8s", "Cloud Kubernetes Cluster", ElementNode, "Managed production container runtime.")
	pgSoft := b.elem("id-el-pg", "PostgreSQL 16 Engine", ElementSystemSoftware, "Transactional RDBMS engine.")
	dbSvc := b.elem("id-el-dbsvc", "Managed SQL Storage Service", ElementTechnologyService, "ACID relational persistence service.")
	orderJar := b.elem("id-el-jar", "order-service:v2.4.oci", ElementArtifact, "Signed OCI container image.")

	r1 := b.rel("id-rel-1", "uses", RelServing, orderSvc, customer)
	r2 := b.rel("id-rel-2", "", RelRealization, checkoutProc, orderSvc)
	r3 := b.rel("id-rel-3", "creates", RelAccess, checkoutProc, invoiceObj)
	r4 := b.rel("id-rel-4", "supports", RelServing, orderAPI, checkoutProc)
	r5 := b.rel("id-rel-5", "", RelRealization, orderComp, orderAPI)
	r6 := b.rel("id-rel-6", "calls", RelServing, payComp, orderComp)
	r7 := b.rel("id-rel-7", "UI calls", RelFlow, storefront, orderComp)
	r8 := b.rel("id-rel-8", "persists", RelAccess, orderComp, orderData)
	r9 := b.rel("id-rel-9", "", RelRealization, orderData, invoiceObj)
	r10 := b.rel("id-rel-10", "", RelServing, dbSvc, orderComp)
	r11 := b.rel("id-rel-11", "", RelRealization, pgSoft, dbSvc)
	r12 := b.rel("id-rel-12", "", RelComposition, k8sNode, pgSoft)
	r13 := b.rel("id-rel-13", "deployed as", RelAssignment, k8sNode, orderJar)
	r14 := b.rel("id-rel-14", "", RelRealization, orderJar, orderComp)

	vLayered := b.view("id-view-layered", "01 - Layered Checkout Architecture", DiagramKindArchimate, ViewpointLayered, true)
	vAppCoop := b.view("id-view-appcoop", "02 - Application Cooperation", DiagramKindArchimate, ViewpointApplicationCooperation, false)

	gBiz := b.placeGroup(vLayered, "id-grp-biz", "Business Layer", 40, 60, 860, 210)
	sCust := b.placeElem(vLayered, "id-sh-cust", customer, 70, 105, 160, 60, gBiz)
	sOrdSvc := b.placeElem(vLayered, "id-sh-osvc", orderSvc, 290, 105, 180, 60, gBiz)
	sProc := b.placeElem(vLayered, "id-sh-proc", checkoutProc, 290, 190, 200, 60, gBiz)
	sInv := b.placeElem(vLayered, "id-sh-inv", invoiceObj, 650, 190, 170, 60, gBiz)

	gApp := b.placeGroup(vLayered, "id-grp-app", "Application Layer", 40, 300, 860, 220)
	sStore := b.placeElem(vLayered, "id-sh-store", storefront, 70, 425, 170, 60, gApp)
	sAPI := b.placeElem(vLayered, "id-sh-api", orderAPI, 290, 340, 180, 55, gApp)
	sOComp := b.placeElem(vLayered, "id-sh-ocomp", orderComp, 290, 425, 200, 60, gApp)
	sPComp := b.placeElem(vLayered, "id-sh-pcomp", payComp, 535, 340, 180, 55, gApp)
	sData := b.placeElem(vLayered, "id-sh-data", orderData, 650, 425, 170, 60, gApp)

	gTech := b.placeGroup(vLayered, "id-grp-tech", "Technology Layer", 40, 555, 860, 220)
	sNode := b.placeElem(vLayered, "id-sh-node", k8sNode, 70, 595, 560, 160, gTech)
	sPG := b.placeElem(vLayered, "id-sh-pg", pgSoft, 100, 650, 210, 70, sNode)
	sJar := b.placeElem(vLayered, "id-sh-jar", orderJar, 370, 650, 220, 70, sNode)
	sDBSvc := b.placeElem(vLayered, "id-sh-dbsvc", dbSvc, 670, 640, 190, 65, gTech)

	b.placeNote(vLayered, "id-ref-appcoop", VisualKindDiagramRef, "↗ 02 - Application Cooperation", 940, 300, 220, 65, vAppCoop, nil)

	b.connect(vLayered, "id-c-1", r1, sOrdSvc, sCust)
	b.connect(vLayered, "id-c-2", r2, sProc, sOrdSvc)
	b.connect(vLayered, "id-c-3", r3, sProc, sInv)
	b.connect(vLayered, "id-c-4", r4, sAPI, sProc)
	b.connect(vLayered, "id-c-5", r5, sOComp, sAPI)
	b.connect(vLayered, "id-c-6", r6, sPComp, sOComp)
	b.connect(vLayered, "id-c-7", r7, sStore, sOComp)
	b.connect(vLayered, "id-c-8", r8, sOComp, sData)
	b.connect(vLayered, "id-c-9", r9, sData, sInv)
	b.connect(vLayered, "id-c-10", r10, sDBSvc, sOComp)
	b.connect(vLayered, "id-c-11", r11, sPG, sDBSvc)
	b.connect(vLayered, "id-c-14", r14, sJar, sOComp)
	_ = r12
	_ = r13

	// Second view: Application Cooperation Viewpoint
	a1 := b.placeElem(vAppCoop, "id-ac-store", storefront, 80, 140, 190, 65, nil)
	a2 := b.placeElem(vAppCoop, "id-ac-ocomp", orderComp, 360, 140, 210, 65, nil)
	a3 := b.placeElem(vAppCoop, "id-ac-pcomp", payComp, 660, 140, 200, 65, nil)
	a4 := b.placeElem(vAppCoop, "id-ac-data", orderData, 360, 280, 210, 60, nil)
	b.connect(vAppCoop, "id-ac-c1", r7, a1, a2)
	b.connect(vAppCoop, "id-ac-c2", r6, a3, a2)
	b.connect(vAppCoop, "id-ac-c3", r8, a2, a4)
}

// 2. Cloud Migration Roadmap, Sketch & Architecture Canvas (Simple Example #2 — All 3 Archi Diagram Kinds)
func PopulateCloudMigrationSketchCanvasStage(stage *Stage) {
	b := newStageBuilder(stage,
		"Cloud Migration Roadmap, Sketch & Canvas",
		"id-model-migration-canvas",
		"Demonstrates all three Archi diagram types: ArchiMate Implementation & Migration Viewpoint, Archi Sketch View, and Archi Canvas View.")

	cto := b.elem("id-mig-cto", "Chief Technology Officer", ElementStakeholder, "Executive sponsor for cloud modernization.")
	costDrv := b.elem("id-mig-drv", "Datacenter Lease Expiration", ElementDriver, "On-prem colocation contract ends Q4.")
	goalCloud := b.elem("id-mig-goal", "Zero-Downtime Cloud Native Platform", ElementGoal, "99.95% availability in multi-AZ cloud.")
	reqZero := b.elem("id-mig-req", "Strangler-Fig Dual-Write Cutover", ElementRequirement, "Incremental cutover with < 5 min rollback.")

	platBase := b.elem("id-mig-p1", "Baseline: On-Prem Monolith", ElementPlateau, "VMware cluster + monolithic ERP.")
	gapCloud := b.elem("id-mig-gap", "Containerized Event Backbone & IAM Gap", ElementGap, "Missing OIDC federation & Kafka event bus.")
	platTarget := b.elem("id-mig-p2", "Target: Cloud-Native Microservices", ElementPlateau, "Multi-AZ Kubernetes + managed Aurora.")

	wp1 := b.elem("id-mig-wp1", "WP1: Landing Zone & OIDC Federation", ElementWorkPackage, "Terraform landing zone + SSO.")
	wp2 := b.elem("id-mig-wp2", "WP2: Strangler API & CDC Replication", ElementWorkPackage, "Debezium CDC + Envoy API gateway.")
	deliv := b.elem("id-mig-deliv", "Production Cloud Cutover Dossier", ElementDeliverable, "Validated runbook & compliance sign-off.")

	r1 := b.rel("id-mig-r1", "", RelAssociation, cto, costDrv)
	r2 := b.rel("id-mig-r2", "+", RelInfluence, costDrv, goalCloud)
	r2.InfluenceStrength = "++"
	r3 := b.rel("id-mig-r3", "", RelRealization, reqZero, goalCloud)
	r4 := b.rel("id-mig-r4", "identifies", RelAssociation, platBase, gapCloud)
	r5 := b.rel("id-mig-r5", "closed in", RelAssociation, gapCloud, platTarget)
	r6 := b.rel("id-mig-r6", "precedes", RelTriggering, wp1, wp2)
	r7 := b.rel("id-mig-r7", "", RelRealization, wp2, deliv)
	r8 := b.rel("id-mig-r8", "", RelRealization, wp2, platTarget)
	r9 := b.rel("id-mig-r9", "", RelRealization, deliv, reqZero)

	// View 1: ArchiMate Migration Viewpoint
	vMig := b.view("id-view-mig", "01 - Migration & Motivation Roadmap", DiagramKindArchimate, ViewpointImplementationMigration, true)
	sCTO := b.placeElem(vMig, "id-ms-1", cto, 60, 70, 175, 60, nil)
	sDrv := b.placeElem(vMig, "id-ms-2", costDrv, 295, 70, 190, 60, nil)
	sGoal := b.placeElem(vMig, "id-ms-3", goalCloud, 545, 70, 210, 60, nil)
	sReq := b.placeElem(vMig, "id-ms-4", reqZero, 815, 70, 210, 60, nil)

	sWP1 := b.placeElem(vMig, "id-ms-5", wp1, 180, 210, 230, 65, nil)
	sWP2 := b.placeElem(vMig, "id-ms-6", wp2, 490, 210, 240, 65, nil)
	sDel := b.placeElem(vMig, "id-ms-7", deliv, 815, 210, 210, 65, nil)

	sP1 := b.placeElem(vMig, "id-ms-8", platBase, 80, 360, 240, 75, nil)
	sGap := b.placeElem(vMig, "id-ms-9", gapCloud, 410, 360, 240, 75, nil)
	sP2 := b.placeElem(vMig, "id-ms-10", platTarget, 745, 360, 260, 75, nil)

	b.connect(vMig, "id-mc-1", r1, sCTO, sDrv)
	b.connect(vMig, "id-mc-2", r2, sDrv, sGoal)
	b.connect(vMig, "id-mc-3", r3, sReq, sGoal)
	b.connect(vMig, "id-mc-4", r4, sP1, sGap)
	b.connect(vMig, "id-mc-5", r5, sGap, sP2)
	b.connect(vMig, "id-mc-6", r6, sWP1, sWP2)
	b.connect(vMig, "id-mc-7", r7, sWP2, sDel)
	b.connect(vMig, "id-mc-8", r8, sWP2, sP2)
	b.connect(vMig, "id-mc-9", r9, sDel, sReq)

	// View 2: Archi Sketch View
	vSketch := b.view("id-view-sketch", "02 - Workshop Discovery Sketch", DiagramKindSketch, ViewpointNone, false)
	actOps := b.placeNote(vSketch, "id-sk-a1", VisualKindSketchActor, "SRE Lead", 70, 120, 120, 85, nil, nil)
	st1 := b.placeNote(vSketch, "id-sk-s1", VisualKindSketchSticky, "Freeze legacy schema changes 2 weeks prior to cutover", 260, 90, 220, 95, nil, nil)
	st2 := b.placeNote(vSketch, "id-sk-s2", VisualKindSketchSticky, "Run shadow traffic replay against Aurora PostgreSQL", 260, 225, 220, 95, nil, nil)
	st3 := b.placeNote(vSketch, "id-sk-s3", VisualKindSketchSticky, "Automated canary rollback if p99 > 250ms", 560, 155, 220, 95, nil, nil)
	cSk1 := b.connect(vSketch, "id-sk-c1", nil, actOps, st1)
	cSk1.LineStyle = 4
	cSk2 := b.connect(vSketch, "id-sk-c2", nil, actOps, st2)
	cSk2.LineStyle = 4
	cSk3 := b.connect(vSketch, "id-sk-c3", nil, st2, st3)
	cSk3.LineStyle = 4

	// View 3: Archi Canvas View (Architecture Decision Canvas)
	vCanvas := b.view("id-view-canvas", "03 - Architecture Decision Canvas", DiagramKindCanvas, ViewpointNone, false)
	blkDrivers := b.placeGroup(vCanvas, "id-cv-b1", "Key Drivers & Constraints", 50, 70, 320, 320)
	blkArch := b.placeGroup(vCanvas, "id-cv-b2", "Target Architecture Pillars", 390, 70, 320, 320)
	blkRisks := b.placeGroup(vCanvas, "id-cv-b3", "Risks & Mitigations", 730, 70, 320, 320)

	b.placeNote(vCanvas, "id-cv-s1", VisualKindCanvasSticky, "Colocation exit deadline Dec 31", 75, 125, 265, 75, nil, blkDrivers)
	b.placeNote(vCanvas, "id-cv-s2", VisualKindCanvasSticky, "GDPR EU-West data residency", 75, 225, 265, 75, nil, blkDrivers)
	b.placeNote(vCanvas, "id-cv-s3", VisualKindCanvasSticky, "EKS Multi-AZ + GitOps ArgoCD", 415, 125, 265, 75, nil, blkArch)
	b.placeNote(vCanvas, "id-cv-s4", VisualKindCanvasSticky, "Debezium Change-Data-Capture", 415, 225, 265, 75, nil, blkArch)
	b.placeNote(vCanvas, "id-cv-s5", VisualKindCanvasSticky, "Dual-write drift -> automated reconciliation job", 755, 125, 265, 85, nil, blkRisks)
}

// 3. ArchiSurance Enterprise Architecture (Complex Reference #1)
func PopulateArchiSuranceEnterpriseStage(stage *Stage) {
	b := newStageBuilder(stage,
		"ArchiSurance Digital Transformation",
		"id-model-archisurance",
		"Comprehensive multi-layer ArchiMate 3.2 enterprise architecture covering Strategy, Motivation, Business, Application, and Technology viewpoints after the ArchiSurance post-merger integration.")
	b.prop(&b.root.Properties, "Standard", "The Open Group ArchiMate 3.2")
	b.prop(&b.root.Properties, "Domain", "Insurance Enterprise Architecture")

	// Motivation & Strategy
	board := b.elem("id-as-board", "ArchiSurance Board", ElementStakeholder, "Executive board overseeing post-merger synergy.")
	drvChurn := b.elem("id-as-drv-churn", "Fragmented Back-Office Silos", ElementDriver, "Three legacy policy admin stacks after merger.")
	assessDup := b.elem("id-as-assess", "Duplicate Policy Data & Slow Claims", ElementAssessment, "Manual re-keying causes 6-day claim cycle.")
	goalCost := b.elem("id-as-goal-cost", "Reduce Operational IT Cost by 25%", ElementGoal, "Consolidate redundant policy platforms.")
	goalCX := b.elem("id-as-goal-cx", "Same-Day Automated Claims Triage", ElementGoal, "Straight-through processing for standard claims.")
	prinSingle := b.elem("id-as-prin", "Single Source of Customer Truth", ElementPrinciple, "Golden customer and policy master record.")
	reqMaster := b.elem("id-as-req-crm", "Unified Policy & Claims Platform", ElementRequirement, "Shared CRM and automated claims rules engine.")

	capClaims := b.elem("id-as-cap-claims", "Automated Claims Management", ElementCapability, "End-to-end digital claim intake and settlement.")
	capRisk := b.elem("id-as-cap-risk", " Telematics Actuarial Pricing", ElementCapability, "Real-time risk scoring from IoT/telematics.")
	vsClaim := b.elem("id-as-vs-claim", "Acquire-to-Settle Insurance Value Stream", ElementValueStream, "Customer journey from quote to claim payout.")
	coaConsolid := b.elem("id-as-coa", "Back-Office Platform Consolidation", ElementCourseOfAction, "Retire legacy Home/Auto silos onto shared core.")
	resDataSci := b.elem("id-as-res", "Actuarial Data Science Team", ElementResource, " Quantitative risk modeling specialists.")

	// Business
	policyHolder := b.elem("id-as-holder", "Policyholder", ElementBusinessActor, "Insured retail or commercial customer.")
	frontOffice := b.elem("id-as-front", "Customer Service & Portal Desk", ElementBusinessRole, "Omnichannel customer engagement.")
	underwriter := b.elem("id-as-uw", "Claims & Underwriting Specialist", ElementBusinessRole, "Reviews high-value or flagged claims.")
	claimSvc := b.elem("id-as-bsvc-claim", "Online Claim Submission Service", ElementBusinessService, "24/7 digital claim filing service.")
	procIntake := b.elem("id-as-bp-intake", "1. Register & Validate Claim", ElementBusinessProcess, "Verifies policy coverage and loss details.")
	procAssess := b.elem("id-as-bp-assess", "2. Automated Fraud & Risk Scoring", ElementBusinessProcess, "Evaluates claim rules and fraud indicators.")
	procSettle := b.elem("id-as-bp-settle", "3. Approve & Disburse Settlement", ElementBusinessProcess, "Executes SEPA payout to policyholder.")
	claimFile := b.elem("id-as-bo-claim", "Claim Dossier", ElementBusinessObject, "Structured claim evidence and adjudication record.")
	policyContract := b.elem("id-as-contract", "Insurance Policy Contract", ElementContract, "Legally binding coverage policy.")

	// Application
	portalApp := b.elem("id-as-app-portal", "MyArchiSurance Web & Mobile Portal", ElementApplicationComponent, "Omnichannel self-service portal.")
	crmApp := b.elem("id-as-app-crm", "Enterprise CRM System", ElementApplicationComponent, "Master customer profile & interaction history.")
	policyApp := b.elem("id-as-app-policy", "Shared Policy Administration Core", ElementApplicationComponent, "Consolidated policy lifecycle engine.")
	claimsApp := b.elem("id-as-app-claims", "Claims Adjudication Engine", ElementApplicationComponent, "BPMN + DMN automated claims workflow.")
	riskSvc := b.elem("id-as-asvc-risk", "Fraud & Risk Scoring API", ElementApplicationService, "Real-time claim risk evaluation API.")
	payApp := b.elem("id-as-app-pay", "SEPA Financial Disbursement", ElementApplicationComponent, "Core treasury & payment gateway.")
	doCustomer := b.elem("id-as-do-cust", "Golden Customer Master", ElementDataObject, "Canonical MDM customer record.")
	doClaim := b.elem("id-as-do-claim", "Adjudicated Claim Record", ElementDataObject, "JSON/relational claim state.")

	// Technology
	prodCluster := b.elem("id-as-node-aks", "EU-Central Production Cloud Cluster", ElementNode, "High-availability Kubernetes cluster.")
	appRuntime := b.elem("id-as-sw-jvm", "Java 21 / Quarkus Service Mesh", ElementSystemSoftware, "Istio mTLS + JVM microservice runtime.")
	dbCluster := b.elem("id-as-node-db", "HA PostgreSQL & Kafka Data Platform", ElementNode, "Primary/standby RDBMS + event streaming.")
	pgCluster := b.elem("id-as-sw-pg", "PostgreSQL 16 HA Cluster", ElementSystemSoftware, "Synchronous replication across AZs.")
	kafkaSw := b.elem("id-as-sw-kafka", "Apache Kafka Event Broker", ElementSystemSoftware, "Domain event backbone.")
	netDMZ := b.elem("id-as-net", "Zero-Trust Corporate & Cloud WAN", ElementCommunicationNetwork, "Encrypted TLS 1.3 mesh network.")
	claimsArt := b.elem("id-as-art-claims", "claims-engine-3.8.jar", ElementArtifact, "Deployable claims adjudication archive.")

	b.prop(&claimsApp.Properties, "Owner", "Claims Architecture Tribe")
	b.prop(&claimsApp.Properties, "SLA", "99.95% Gold")
	b.prop(&prodCluster.Properties, "Region", "eu-central-1")

	// Relationships
	mr1 := b.rel("id-as-mr1", "", RelAssociation, board, drvChurn)
	mr2 := b.rel("id-as-mr2", "", RelAssociation, drvChurn, assessDup)
	mr3 := b.rel("id-as-mr3", "+", RelInfluence, assessDup, goalCost)
	mr3.InfluenceStrength = "+"
	mr4 := b.rel("id-as-mr4", "+", RelInfluence, assessDup, goalCX)
	mr4.InfluenceStrength = "++"
	mr5 := b.rel("id-as-mr5", "", RelRealization, prinSingle, goalCost)
	mr6 := b.rel("id-as-mr6", "", RelRealization, reqMaster, prinSingle)
	mr7 := b.rel("id-as-mr7", "", RelRealization, coaConsolid, goalCost)
	mr8 := b.rel("id-as-mr8", "", RelRealization, capClaims, coaConsolid)
	mr9 := b.rel("id-as-mr9", "", RelServing, capClaims, vsClaim)
	mr10 := b.rel("id-as-mr10", "", RelAssignment, resDataSci, capRisk)
	mr11 := b.rel("id-as-mr11", "", RelServing, capRisk, vsClaim)
	mr12 := b.rel("id-as-mr12", "", RelRealization, claimsApp, reqMaster)

	br1 := b.rel("id-as-br1", "submits claim", RelServing, claimSvc, policyHolder)
	br2 := b.rel("id-as-br2", "", RelAssignment, frontOffice, procIntake)
	br3 := b.rel("id-as-br3", "", RelAssignment, underwriter, procAssess)
	br4 := b.rel("id-as-br4", "", RelRealization, procIntake, claimSvc)
	br5 := b.rel("id-as-br5", "", RelTriggering, procIntake, procAssess)
	br6 := b.rel("id-as-br6", "approved", RelTriggering, procAssess, procSettle)
	br7 := b.rel("id-as-br7", "updates", RelAccess, procAssess, claimFile)
	br8 := b.rel("id-as-br8", "governed by", RelAssociation, claimFile, policyContract)
	br9 := b.rel("id-as-br9", "", RelRealization, procIntake, capClaims)

	ar1 := b.rel("id-as-ar1", "supports", RelServing, portalApp, procIntake)
	ar2 := b.rel("id-as-ar2", "customer lookup", RelFlow, portalApp, crmApp)
	ar3 := b.rel("id-as-ar3", "claim intake", RelFlow, portalApp, claimsApp)
	ar4 := b.rel("id-as-ar4", "coverage check", RelFlow, claimsApp, policyApp)
	ar5 := b.rel("id-as-ar5", "", RelRealization, claimsApp, riskSvc)
	ar6 := b.rel("id-as-ar6", "scores", RelServing, riskSvc, procAssess)
	ar7 := b.rel("id-as-ar7", "payout instruction", RelFlow, claimsApp, payApp)
	ar8 := b.rel("id-as-ar8", "disburses", RelServing, payApp, procSettle)
	ar9 := b.rel("id-as-ar9", "reads/writes", RelAccess, crmApp, doCustomer)
	ar9.AccessType = AccessReadWrite
	ar10 := b.rel("id-as-ar10", "writes", RelAccess, claimsApp, doClaim)
	ar11 := b.rel("id-as-ar11", "", RelRealization, doClaim, claimFile)

	tr1 := b.rel("id-as-tr1", "", RelComposition, prodCluster, appRuntime)
	tr2 := b.rel("id-as-tr2", "", RelAssignment, appRuntime, claimsArt)
	tr3 := b.rel("id-as-tr3", "", RelRealization, claimsArt, claimsApp)
	tr4 := b.rel("id-as-tr4", "", RelServing, prodCluster, portalApp)
	tr5 := b.rel("id-as-tr5", "", RelComposition, dbCluster, pgCluster)
	tr6 := b.rel("id-as-tr6", "", RelComposition, dbCluster, kafkaSw)
	tr7 := b.rel("id-as-tr7", "", RelServing, pgCluster, policyApp)
	tr8 := b.rel("id-as-tr8", "", RelServing, kafkaSw, claimsApp)
	tr9 := b.rel("id-as-tr9", "", RelAssociation, prodCluster, netDMZ)
	tr10 := b.rel("id-as-tr10", "", RelAssociation, dbCluster, netDMZ)

	// View 1: Enterprise Layered Viewpoint (Default active view)
	vLayered := b.view("id-as-v-layered", "01 - Enterprise Layered View", DiagramKindArchimate, ViewpointLayered, true)
	vStrat := b.view("id-as-v-strat", "02 - Strategy & Motivation View", DiagramKindArchimate, ViewpointMotivation, false)
	vApp := b.view("id-as-v-app", "03 - Application Cooperation View", DiagramKindArchimate, ViewpointApplicationCooperation, false)
	vTech := b.view("id-as-v-tech", "04 - Technology Deployment View", DiagramKindArchimate, ViewpointTechnology, false)

	// Populate View 1 (Layered)
	gL1 := b.placeGroup(vLayered, "id-as-gl1", "Business & Customer Channels", 40, 55, 980, 200)
	lPH := b.placeElem(vLayered, "id-as-l1", policyHolder, 70, 95, 165, 55, gL1)
	lCSvc := b.placeElem(vLayered, "id-as-l2", claimSvc, 290, 95, 190, 55, gL1)
	lP1 := b.placeElem(vLayered, "id-as-l3", procIntake, 290, 178, 190, 58, gL1)
	lP2 := b.placeElem(vLayered, "id-as-l4", procAssess, 535, 178, 200, 58, gL1)
	lP3 := b.placeElem(vLayered, "id-as-l5", procSettle, 785, 178, 200, 58, gL1)
	lBO := b.placeElem(vLayered, "id-as-l6", claimFile, 545, 95, 180, 55, gL1)

	gL2 := b.placeGroup(vLayered, "id-as-gl2", "Consolidated Application Landscape", 40, 285, 980, 210)
	lPort := b.placeElem(vLayered, "id-as-l7", portalApp, 70, 335, 190, 65, gL2)
	lCRM := b.placeElem(vLayered, "id-as-l8", crmApp, 70, 420, 190, 58, gL2)
	lClm := b.placeElem(vLayered, "id-as-l9", claimsApp, 330, 385, 210, 68, gL2)
	lRSk := b.placeElem(vLayered, "id-as-l10", riskSvc, 535, 315, 195, 55, gL2)
	lPol := b.placeElem(vLayered, "id-as-l11", policyApp, 585, 415, 185, 62, gL2)
	lPay := b.placeElem(vLayered, "id-as-l12", payApp, 800, 385, 190, 65, gL2)

	gL3 := b.placeGroup(vLayered, "id-as-gl3", "Cloud Infrastructure & Event Platform", 40, 525, 980, 185)
	lAKS := b.placeElem(vLayered, "id-as-l13", prodCluster, 70, 570, 360, 115, gL3)
	lArt := b.placeElem(vLayered, "id-as-l14", claimsArt, 100, 615, 220, 52, lAKS)
	lDB := b.placeElem(vLayered, "id-as-l15", dbCluster, 510, 570, 470, 115, gL3)
	lPG := b.placeElem(vLayered, "id-as-l16", pgCluster, 535, 615, 200, 52, lDB)
	lKfk := b.placeElem(vLayered, "id-as-l17", kafkaSw, 760, 615, 195, 52, lDB)

	b.placeNote(vLayered, "id-as-ref1", VisualKindDiagramRef, "↗ 02 - Strategy & Motivation", 1050, 90, 230, 58, vStrat, nil)
	b.placeNote(vLayered, "id-as-ref2", VisualKindDiagramRef, "↗ 03 - Application Cooperation", 1050, 170, 230, 58, vApp, nil)
	b.placeNote(vLayered, "id-as-ref3", VisualKindDiagramRef, "↗ 04 - Technology Deployment", 1050, 250, 230, 58, vTech, nil)

	b.connect(vLayered, "id-as-lc1", br1, lCSvc, lPH)
	b.connect(vLayered, "id-as-lc2", br4, lP1, lCSvc)
	b.connect(vLayered, "id-as-lc3", br5, lP1, lP2)
	b.connect(vLayered, "id-as-lc4", br6, lP2, lP3)
	b.connect(vLayered, "id-as-lc5", br7, lP2, lBO)
	b.connect(vLayered, "id-as-lc6", ar1, lPort, lP1)
	b.connect(vLayered, "id-as-lc7", ar2, lPort, lCRM)
	b.connect(vLayered, "id-as-lc8", ar3, lPort, lClm)
	b.connect(vLayered, "id-as-lc9", ar5, lClm, lRSk)
	b.connect(vLayered, "id-as-lc10", ar6, lRSk, lP2)
	b.connect(vLayered, "id-as-lc11", ar4, lClm, lPol)
	b.connect(vLayered, "id-as-lc12", ar7, lClm, lPay)
	b.connect(vLayered, "id-as-lc13", ar8, lPay, lP3)
	b.connect(vLayered, "id-as-lc14", tr3, lArt, lClm)
	b.connect(vLayered, "id-as-lc15", tr7, lPG, lPol)
	b.connect(vLayered, "id-as-lc16", tr8, lKfk, lClm, [2]float64{455, 515})

	// Populate View 2 (Strategy & Motivation)
	s1 := b.placeElem(vStrat, "id-as-s1", board, 60, 70, 170, 60, nil)
	s2 := b.placeElem(vStrat, "id-as-s2", drvChurn, 290, 70, 195, 60, nil)
	s3 := b.placeElem(vStrat, "id-as-s3", assessDup, 550, 70, 215, 60, nil)
	s4 := b.placeElem(vStrat, "id-as-s4", goalCost, 360, 190, 215, 60, nil)
	s5 := b.placeElem(vStrat, "id-as-s5", goalCX, 640, 190, 220, 60, nil)
	s6 := b.placeElem(vStrat, "id-as-s6", prinSingle, 360, 305, 215, 60, nil)
	s7 := b.placeElem(vStrat, "id-as-s7", reqMaster, 360, 420, 215, 60, nil)
	s8 := b.placeElem(vStrat, "id-as-s8", coaConsolid, 80, 305, 220, 60, nil)
	s9 := b.placeElem(vStrat, "id-as-s9", capClaims, 80, 420, 220, 60, nil)
	s10 := b.placeElem(vStrat, "id-as-s10", capRisk, 640, 420, 220, 60, nil)
	s11 := b.placeElem(vStrat, "id-as-s11", vsClaim, 350, 545, 260, 65, nil)
	s12 := b.placeElem(vStrat, "id-as-s12", resDataSci, 920, 420, 200, 60, nil)

	b.connect(vStrat, "id-as-sc1", mr1, s1, s2)
	b.connect(vStrat, "id-as-sc2", mr2, s2, s3)
	b.connect(vStrat, "id-as-sc3", mr3, s3, s4)
	b.connect(vStrat, "id-as-sc4", mr4, s3, s5)
	b.connect(vStrat, "id-as-sc5", mr5, s6, s4)
	b.connect(vStrat, "id-as-sc6", mr6, s7, s6)
	b.connect(vStrat, "id-as-sc7", mr7, s8, s4)
	b.connect(vStrat, "id-as-sc8", mr8, s9, s8)
	b.connect(vStrat, "id-as-sc9", mr9, s9, s11)
	b.connect(vStrat, "id-as-sc10", mr10, s12, s10)
	b.connect(vStrat, "id-as-sc11", mr11, s10, s11)

	// Populate View 3 (Application Cooperation)
	ac1 := b.placeElem(vApp, "id-as-ac1", portalApp, 70, 170, 210, 65, nil)
	ac2 := b.placeElem(vApp, "id-as-ac2", crmApp, 70, 330, 210, 65, nil)
	ac3 := b.placeElem(vApp, "id-as-ac3", claimsApp, 370, 170, 220, 65, nil)
	ac4 := b.placeElem(vApp, "id-as-ac4", policyApp, 370, 330, 220, 65, nil)
	ac5 := b.placeElem(vApp, "id-as-ac5", payApp, 690, 170, 210, 65, nil)
	ac6 := b.placeElem(vApp, "id-as-ac6", doCustomer, 70, 470, 210, 58, nil)
	ac7 := b.placeElem(vApp, "id-as-ac7", doClaim, 370, 470, 220, 58, nil)
	b.connect(vApp, "id-as-acc1", ar2, ac1, ac2)
	b.connect(vApp, "id-as-acc2", ar3, ac1, ac3)
	b.connect(vApp, "id-as-acc3", ar4, ac3, ac4)
	b.connect(vApp, "id-as-acc4", ar7, ac3, ac5)
	b.connect(vApp, "id-as-acc5", ar9, ac2, ac6)
	b.connect(vApp, "id-as-acc6", ar10, ac3, ac7)

	// Populate View 4 (Technology Deployment with Nested Containers)
	td1 := b.placeElem(vTech, "id-as-td1", prodCluster, 70, 90, 430, 250, nil)
	td2 := b.placeElem(vTech, "id-as-td2", appRuntime, 105, 145, 360, 170, td1)
	b.placeElem(vTech, "id-as-td3", claimsArt, 140, 215, 280, 70, td2)
	td4 := b.placeElem(vTech, "id-as-td4", dbCluster, 600, 90, 430, 250, nil)
	b.placeElem(vTech, "id-as-td5", pgCluster, 635, 145, 360, 75, td4)
	b.placeElem(vTech, "id-as-td6", kafkaSw, 635, 240, 360, 75, td4)
	td7 := b.placeElem(vTech, "id-as-td7", netDMZ, 360, 430, 380, 65, nil)
	b.connect(vTech, "id-as-tdc1", tr9, td1, td7)
	b.connect(vTech, "id-as-tdc2", tr10, td4, td7)

	_ = mr12
	_ = br2
	_ = br3
	_ = br8
	_ = br9
	_ = ar11
	_ = tr1
	_ = tr2
	_ = tr4
	_ = tr5
	_ = tr6
}

// 4. EUROCONTROL LARA / SWIM Airspace Management Architecture (Complex Reference #2)
func PopulateLaraSwimATMStage(stage *Stage) {
	b := newStageBuilder(stage,
		"LARA / SWIM Airspace Management (ATM)",
		"id-model-lara-swim",
		"European Flexible Use of Airspace (FUA) architecture modeling civil-military airspace reservation (LARA), AIXM 5.1.1 Digital NOTAM publication over SWIM Yellow Profile, and ATCC radar/flight data integration.")

	milWing := b.elem("id-atm-mil", "Military Wing Operations Cell", ElementBusinessActor, "Requests Temporary Segregated Areas (TSA/TRA).")
	asmCell := b.elem("id-atm-amc", "Airspace Management Cell (AMC)", ElementBusinessActor, "Joint civil-military FUA Level 2 allocation authority.")
	atco := b.elem("id-atm-atco", "En-Route Sector Controller (ATCO)", ElementBusinessRole, "Tactical ATC sector team at ATCC.")
	nmActor := b.elem("id-atm-nm", "EUROCONTROL Network Manager", ElementBusinessActor, "European Airspace Use Plan (AUP/UUP) coordinator.")

	bpReq := b.elem("id-atm-bp1", "Submit Airspace Request (AR)", ElementBusinessProcess, "Defines lateral/vertical volume and activation window.")
	bpDeconf := b.elem("id-atm-bp2", "Deconflict & Publish AUP/UUP", ElementBusinessProcess, "Resolves civil/military conflicts and publishes daily plan.")
	bpTact := b.elem("id-atm-bp3", "Tactical Real-Time Activation & Reroute", ElementBusinessProcess, "Real-time TSA activation/deactivation with ATC.")
	aupObj := b.elem("id-atm-bo-aup", "Airspace Use Plan (AUP / UUP)", ElementBusinessObject, "Authoritative FUA airspace allocation schedule.")

	laraClient := b.elem("id-atm-app-client", "LARA Working Position HMI", ElementApplicationComponent, "Graphical 2D/4D airspace booking client.")
	laraCore := b.elem("id-atm-app-core", "LARA Airspace Server", ElementApplicationComponent, "FUA conflict detection & AIXM 5.1.1 reservation core.")
	swimSvc := b.elem("id-atm-asvc-swim", "SWIM Airspace Reservation Service (AIXM 5.1.1)", ElementApplicationService, "Pub/Sub Digital NOTAM & airspace activation feed.")
	fdpsApp := b.elem("id-atm-app-fdps", "ATCC Flight Data Processing (FDPS)", ElementApplicationComponent, "4D trajectory computation & sector safety nets.")
	cwpApp := b.elem("id-atm-app-cwp", "Controller Working Position (CWP)", ElementApplicationComponent, "Radar situation display with active TSA overlays.")
	aixmData := b.elem("id-atm-do-aixm", "AIXM 5.1.1 AirspaceTimeSlice XML", ElementDataObject, "GML/AIXM geospatial airspace reservation payload.")

	atccFac := b.elem("id-atm-fac", "En-Route Air Traffic Control Center (ATCC)", ElementFacility, " hardened civil ATC operations facility.")
	swimNode := b.elem("id-atm-node-swim", "SWIM Yellow Profile AMQP 1.0 Broker", ElementNode, "Pan-European NewPENS messaging appliance.")
	pensNet := b.elem("id-atm-net-pens", "NewPENS Dual-Homed IP Backbone", ElementCommunicationNetwork, "Pan-European Network Services IP/MPLS.")

	r1 := b.rel("id-atm-r1", "", RelAssignment, milWing, bpReq)
	r2 := b.rel("id-atm-r2", "", RelAssignment, asmCell, bpDeconf)
	r3 := b.rel("id-atm-r3", "", RelAssignment, atco, bpTact)
	r4 := b.rel("id-atm-r4", "", RelTriggering, bpReq, bpDeconf)
	r5 := b.rel("id-atm-r5", "", RelTriggering, bpDeconf, bpTact)
	r6 := b.rel("id-atm-r6", "publishes", RelAccess, bpDeconf, aupObj)
	r7 := b.rel("id-atm-r7", "synchronizes", RelFlow, bpDeconf, nmActor)

	r8 := b.rel("id-atm-r8", "", RelServing, laraClient, bpReq)
	r9 := b.rel("id-atm-r9", "booking RPC", RelFlow, laraClient, laraCore)
	r10 := b.rel("id-atm-r10", "", RelServing, laraCore, bpDeconf)
	r11 := b.rel("id-atm-r11", "", RelRealization, laraCore, swimSvc)
	r12 := b.rel("id-atm-r12", "AIXM pub/sub", RelServing, swimSvc, fdpsApp)
	r13 := b.rel("id-atm-r13", "active volumes", RelFlow, fdpsApp, cwpApp)
	r14 := b.rel("id-atm-r14", "", RelServing, cwpApp, bpTact)
	r15 := b.rel("id-atm-r15", "emits", RelAccess, laraCore, aixmData)
	r16 := b.rel("id-atm-r16", "", RelRealization, aixmData, aupObj)
	r17 := b.rel("id-atm-r17", "", RelComposition, atccFac, swimNode)
	r18 := b.rel("id-atm-r18", "", RelServing, swimNode, laraCore)
	r19 := b.rel("id-atm-r19", "", RelServing, swimNode, fdpsApp)
	r20 := b.rel("id-atm-r20", "", RelAssociation, swimNode, pensNet)

	vSvc := b.view("id-atm-v-svc", "01 - FUA Service Realization View", DiagramKindArchimate, ViewpointServiceRealization, true)
	sMil := b.placeElem(vSvc, "id-atm-s1", milWing, 60, 70, 195, 60, nil)
	sAMC := b.placeElem(vSvc, "id-atm-s2", asmCell, 340, 70, 210, 60, nil)
	sATCO := b.placeElem(vSvc, "id-atm-s3", atco, 640, 70, 210, 60, nil)
	sNM := b.placeElem(vSvc, "id-atm-s4", nmActor, 935, 70, 210, 60, nil)

	sBP1 := b.placeElem(vSvc, "id-atm-s5", bpReq, 60, 185, 195, 65, nil)
	sBP2 := b.placeElem(vSvc, "id-atm-s6", bpDeconf, 340, 185, 210, 65, nil)
	sBP3 := b.placeElem(vSvc, "id-atm-s7", bpTact, 640, 185, 210, 65, nil)
	sAUP := b.placeElem(vSvc, "id-atm-s8", aupObj, 935, 185, 210, 65, nil)

	sLC := b.placeElem(vSvc, "id-atm-s9", laraClient, 60, 340, 195, 65, nil)
	sLS := b.placeElem(vSvc, "id-atm-s10", laraCore, 340, 340, 210, 65, nil)
	sSW := b.placeElem(vSvc, "id-atm-s11", swimSvc, 340, 455, 230, 60, nil)
	sFD := b.placeElem(vSvc, "id-atm-s12", fdpsApp, 640, 455, 210, 65, nil)
	sCW := b.placeElem(vSvc, "id-atm-s13", cwpApp, 640, 340, 210, 65, nil)
	sAX := b.placeElem(vSvc, "id-atm-s14", aixmData, 935, 340, 210, 65, nil)

	sFac := b.placeElem(vSvc, "id-atm-s15", atccFac, 180, 565, 520, 145, nil)
	sBrk := b.placeElem(vSvc, "id-atm-s16", swimNode, 220, 615, 440, 70, sFac)
	sNet := b.placeElem(vSvc, "id-atm-s17", pensNet, 770, 615, 340, 70, nil)

	b.connect(vSvc, "id-atm-c1", r1, sMil, sBP1)
	b.connect(vSvc, "id-atm-c2", r2, sAMC, sBP2)
	b.connect(vSvc, "id-atm-c3", r3, sATCO, sBP3)
	b.connect(vSvc, "id-atm-c4", r4, sBP1, sBP2)
	b.connect(vSvc, "id-atm-c5", r5, sBP2, sBP3)
	b.connect(vSvc, "id-atm-c6", r6, sBP2, sAUP)
	b.connect(vSvc, "id-atm-c7", r7, sBP2, sNM)
	b.connect(vSvc, "id-atm-c8", r8, sLC, sBP1)
	b.connect(vSvc, "id-atm-c9", r9, sLC, sLS)
	b.connect(vSvc, "id-atm-c10", r10, sLS, sBP2)
	b.connect(vSvc, "id-atm-c11", r11, sLS, sSW)
	b.connect(vSvc, "id-atm-c12", r12, sSW, sFD)
	b.connect(vSvc, "id-atm-c13", r13, sFD, sCW)
	b.connect(vSvc, "id-atm-c14", r14, sCW, sBP3)
	b.connect(vSvc, "id-atm-c15", r15, sLS, sAX)
	b.connect(vSvc, "id-atm-c16", r16, sAX, sAUP)
	b.connect(vSvc, "id-atm-c18", r18, sBrk, sLS)
	b.connect(vSvc, "id-atm-c19", r19, sBrk, sFD)
	b.connect(vSvc, "id-atm-c20", r20, sBrk, sNet)
	_ = r17
}

// 5. Industrial IIoT & Factory Digital Twin (Complex Reference #3 — Physical, Technology & Application Layers)
func PopulateIndustrialIIoTDigitalTwinStage(stage *Stage) {
	b := newStageBuilder(stage,
		"Industrial IIoT & Smart Factory Digital Twin",
		"id-model-iiot-twin",
		"ArchiMate 3.2 Physical-to-Cloud architecture modeling 5-axis CNC milling equipment, shopfloor OPC-UA edge gateways, time-series telemetry ingestion, and predictive spindle maintenance.")

	plantFac := b.elem("id-iiot-fac", "Precision Machining Plant #4", ElementFacility, "ISO-9001 aerospace & furniture CNC manufacturing hall.")
	cncEquip := b.elem("id-iiot-cnc", "5-Axis CNC Spindle Cell", ElementEquipment, "High-speed milling center with vibration & thermal sensors.")
	alloyMat := b.elem("id-iiot-mat", "Birch Plywood & Aerospace Aluminum Stock", ElementMaterial, "Raw sheet stock tracked per batch QR.")
	pneumaticNet := b.elem("id-iiot-dnet", "Shopfloor Compressed Air & Coolant Loop", ElementDistributionNetwork, "Closed-loop coolant & pneumatic distribution.")

	edgePLC := b.elem("id-iiot-plc", "Industrial Edge IPC & OPC-UA Gateway", ElementDevice, "DIN-rail ruggedized edge gateway.")
	tsNode := b.elem("id-iiot-tsnode", "TimescaleDB & MQTT Telemetry Cluster", ElementNode, "High-frequency vibration & spindle load historian.")
	opcNet := b.elem("id-iiot-net", "Deterministic TSN Industrial Ethernet", ElementCommunicationNetwork, "IEEE 802.1AS time-sensitive shopfloor network.")

	twinComp := b.elem("id-iiot-twin", "Spindle Digital Twin & Anomaly Detector", ElementApplicationComponent, "FFT vibration wear estimator.")
	mesComp := b.elem("id-iiot-mes", "Manufacturing Execution System (MES)", ElementApplicationComponent, "Work-order dispatch & toolpath scheduling.")
	alertEvt := b.elem("id-iiot-evt", "Bearing Wear Threshold Exceeded", ElementApplicationEvent, "Triggered when RMS vibration > 4.5 mm/s.")
	maintProc := b.elem("id-iiot-bp", "Preventive Spindle Bearing Replacement", ElementBusinessProcess, "Scheduled maintenance window avoiding unplanned downtime.")

	r1 := b.rel("id-iiot-r1", "", RelComposition, plantFac, cncEquip)
	r2 := b.rel("id-iiot-r2", "machines", RelAccess, cncEquip, alloyMat)
	r3 := b.rel("id-iiot-r3", "supplied by", RelAssociation, cncEquip, pneumaticNet)
	r4 := b.rel("id-iiot-r4", "monitors I/O", RelServing, edgePLC, cncEquip)
	r5 := b.rel("id-iiot-r5", "", RelAssociation, edgePLC, opcNet)
	r6 := b.rel("id-iiot-r6", "", RelAssociation, tsNode, opcNet)
	r7 := b.rel("id-iiot-r7", "MQTT stream", RelFlow, edgePLC, tsNode)
	r8 := b.rel("id-iiot-r8", "telemetry query", RelServing, tsNode, twinComp)
	r9 := b.rel("id-iiot-r9", "emits", RelTriggering, twinComp, alertEvt)
	r10 := b.rel("id-iiot-r10", "schedules", RelTriggering, alertEvt, mesComp)
	r11 := b.rel("id-iiot-r11", "dispatches", RelServing, mesComp, maintProc)

	vPhys := b.view("id-iiot-v-phys", "01 - Shopfloor Physical-to-Digital Twin View", DiagramKindArchimate, ViewpointPhysical, true)
	sMaint := b.placeElem(vPhys, "id-iiot-s1", maintProc, 420, 65, 250, 62, nil)
	sTwin := b.placeElem(vPhys, "id-iiot-s2", twinComp, 90, 195, 240, 65, nil)
	sEvt := b.placeElem(vPhys, "id-iiot-s3", alertEvt, 420, 195, 250, 65, nil)
	sMES := b.placeElem(vPhys, "id-iiot-s4", mesComp, 760, 195, 240, 65, nil)

	sPLC := b.placeElem(vPhys, "id-iiot-s5", edgePLC, 90, 345, 240, 65, nil)
	sNet := b.placeElem(vPhys, "id-iiot-s6", opcNet, 420, 345, 250, 65, nil)
	sTS := b.placeElem(vPhys, "id-iiot-s7", tsNode, 760, 345, 240, 65, nil)

	sFac := b.placeElem(vPhys, "id-iiot-s8", plantFac, 70, 480, 950, 185, nil)
	sCNC := b.placeElem(vPhys, "id-iiot-s9", cncEquip, 110, 540, 250, 85, sFac)
	sMat := b.placeElem(vPhys, "id-iiot-s10", alloyMat, 435, 540, 250, 85, sFac)
	sLoop := b.placeElem(vPhys, "id-iiot-s11", pneumaticNet, 740, 540, 245, 85, sFac)

	b.connect(vPhys, "id-iiot-c2", r2, sCNC, sMat)
	b.connect(vPhys, "id-iiot-c3", r3, sCNC, sLoop)
	b.connect(vPhys, "id-iiot-c4", r4, sPLC, sCNC)
	b.connect(vPhys, "id-iiot-c5", r5, sPLC, sNet)
	b.connect(vPhys, "id-iiot-c6", r6, sTS, sNet)
	b.connect(vPhys, "id-iiot-c7", r7, sPLC, sTS, [2]float64{545, 305})
	b.connect(vPhys, "id-iiot-c8", r8, sTS, sTwin, [2]float64{210, 295})
	b.connect(vPhys, "id-iiot-c9", r9, sTwin, sEvt)
	b.connect(vPhys, "id-iiot-c10", r10, sEvt, sMES)
	b.connect(vPhys, "id-iiot-c11", r11, sMES, sMaint)
	_ = r1
}
