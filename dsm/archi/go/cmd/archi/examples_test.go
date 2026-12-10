//go:build !js

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/fullstack-lang/gong/dsm/archi/go/level1stack"
	archi "github.com/fullstack-lang/gong/dsm/archi/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type archiExampleSpec struct {
	fileName string
	populate func(stage *archi.Stage)
}

func archiExamplesCatalog() []archiExampleSpec {
	return []archiExampleSpec{
		{
			fileName: "simple_checkout_allocation.go",
			populate: populateSimpleCheckoutAllocation,
		},
		{
			fileName: "simple_iot_edge_pipeline.go",
			populate: populateSimpleIoTEdgePipeline,
		},
		{
			fileName: "atcc_enroute_control.go",
			populate: archi.PopulateSampleATCCStage,
		},
		{
			fileName: "lara_swim_airspace_mgmt.go",
			populate: populateLaraSwimAirspaceMgmt,
		},
		{
			fileName: "fly_by_wire_fcs_archi.go",
			populate: populateFlyByWireFCSArchi,
		},
	}
}

func TestGenerateExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("set GENERATE_EXAMPLES=1 to materialize coordinated archi examples in data/")
	}

	for idx, spec := range archiExamplesCatalog() {
		stackName := fmt.Sprintf("archi_example_gen_%d", idx)
		stack := level1stack.NewLevel1Stack(stackName, "", "", true, true, true)
		spec.populate(stack.Stage)

		_ = archi.NewStager(stack.R, stack.Stage, stack.Probe)
		stack.Stage.StructureStage.Commit()
		stack.Stage.ProcessStage.Commit()
		stack.Stage.Commit()
		stack.Stage.Squash()

		outPath := filepath.Join("data", spec.fileName)
		stack.Stage.MarshallFile(outPath, "main")
		t.Logf("materialized %s", outPath)
	}
}

func TestExamplesLoadAndMenu(t *testing.T) {
	// Ensure existing stage.go and data/atcc remain present
	if _, err := os.Stat(filepath.Join("data", "stage.go")); err != nil {
		t.Fatalf("expected data/stage.go to remain intact: %v", err)
	}
	if _, err := os.Stat(filepath.Join("data", "atcc", "stage_archi.go")); err != nil {
		t.Fatalf("expected data/atcc/ package to remain intact: %v", err)
	}

	catalog := archiExamplesCatalog()

	// 1. Verify Examples menu in ux_tree exposes all 5 coordinated examples and hides stage.go
	archi.DataFS = &dataFS
	menuStack := level1stack.NewLevel1Stack("archi_examples_menu", filepath.Join("data", "stage.go"), "", true, true, true)
	menuStager := archi.NewStager(menuStack.R, menuStack.Stage, menuStack.Probe)
	menuStack.Stage.Commit()

	var examplesNode *tree.Node
	for _, n := range menuStager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
		if n.Name == "Examples" {
			examplesNode = n
			break
		}
	}
	if examplesNode == nil || examplesNode.Menu == nil {
		t.Fatal("expected 'Examples' root node with menu in Archi tree")
	}

	buttonByName := make(map[string]*tree.Button)
	for _, btn := range examplesNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Fatal("stage.go must NOT appear in the Examples menu")
		}
		buttonByName[btn.Name] = btn
	}

	for _, spec := range catalog {
		if buttonByName[spec.fileName] == nil {
			t.Fatalf("expected %q in Examples menu buttons, got %v", spec.fileName, examplesNode.Menu.Buttons)
		}
	}

	// 2. Verify each example loads cleanly both via ParseAstFile and via 1-click Examples menu button
	for idx, spec := range catalog {
		path := filepath.Join("data", spec.fileName)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing example file %s: %v", path, err)
		}

		stack := level1stack.NewLevel1Stack(fmt.Sprintf("archi_verify_%d", idx), path, "", true, true, true)
		stager := archi.NewStager(stack.R, stack.Stage, stack.Probe)
		stack.Stage.Commit()

		verifyCoordinatedArchiStage(t, spec.fileName, stack.Stage, stager)

		// Also exercise 1-click UI Examples menu callback directly from embedded dataFS
		btn := buttonByName[spec.fileName]
		if btn.OnClick == nil {
			t.Fatalf("expected OnClick handler on Examples button %q", spec.fileName)
		}
		btn.OnClick()
		verifyCoordinatedArchiStage(t, spec.fileName+" (via Examples menu click)", menuStack.Stage, menuStager)
	}
}

func verifyCoordinatedArchiStage(t *testing.T, label string, stage *archi.Stage, stager *archi.Stager) {
	t.Helper()

	if len(stage.ProcessStage.GetInstances()) == 0 {
		t.Fatalf("[%s] expected populated ProcessStage", label)
	}
	if len(stage.StructureStage.GetInstances()) == 0 {
		t.Fatalf("[%s] expected populated StructureStage", label)
	}
	allocs := stage.GetInstancesByOrder[*archi.ResourceAllocation]()
	corrs := stage.GetInstancesByOrder[*archi.DataCorrespondence]()
	if len(allocs) == 0 || len(corrs) == 0 {
		t.Fatalf("[%s] expected non-empty ResourceAllocations (%d) and DataCorrespondences (%d)", label, len(allocs), len(corrs))
	}

	// Checked diagram in each of the 3 viewpoints
	hasCheckedProc := slices.ContainsFunc(stage.ProcessStage.GetInstancesByOrder[*process.DiagramProcess](), func(d *process.DiagramProcess) bool {
		return d != nil && d.IsChecked
	})
	if !hasCheckedProc {
		t.Fatalf("[%s] expected a checked DiagramProcess", label)
	}
	hasCheckedStruct := slices.ContainsFunc(stage.StructureStage.GetInstancesByOrder[*structure.DiagramStructure](), func(d *structure.DiagramStructure) bool {
		return d != nil && d.IsChecked
	})
	if !hasCheckedStruct {
		t.Fatalf("[%s] expected a checked DiagramStructure", label)
	}
	hasCheckedArchi := slices.ContainsFunc(stage.GetInstancesByOrder[*archi.DiagramArchi](), func(d *archi.DiagramArchi) bool {
		return d != nil && d.IsChecked
	})
	if !hasCheckedArchi {
		t.Fatalf("[%s] expected a checked DiagramArchi", label)
	}

	// Reverse interfaces wired on Process & Structure elements
	hasProcAlloc := slices.ContainsFunc(stage.ProcessStage.GetInstancesByOrder[*process.Participant](), func(p *process.Participant) bool {
		return p != nil && len(p.IF_to_allocations) > 0
	})
	hasStructAlloc := slices.ContainsFunc(stage.StructureStage.GetInstancesByOrder[*structure.Part](), func(p *structure.Part) bool {
		return p != nil && len(p.IF_to_allocations) > 0
	})
	hasDataCorr := slices.ContainsFunc(stage.StructureStage.GetInstancesByOrder[*structure.Data](), func(d *structure.Data) bool {
		return d != nil && len(d.IF_to_data_correspondences) > 0
	})
	if !hasProcAlloc || !hasStructAlloc || !hasDataCorr {
		t.Fatalf("[%s] expected reverse IF_to_ hooks wired (procAlloc=%v structAlloc=%v dataCorr=%v)", label, hasProcAlloc, hasStructAlloc, hasDataCorr)
	}

	if len(*stager.GetSvgStage().GetInstancesSet[*svg.Link]()) == 0 {
		t.Fatalf("[%s] expected rendered SVG correspondence links on active DiagramArchi", label)
	}
}

// =============================================================================
// Layout helpers for DiagramArchi, DiagramStructure, and DiagramProcess
// =============================================================================

func layoutArchiCorrespondenceDiagram(
	stage *archi.Stage,
	cLib *archi.Library,
	diagName string,
	diagDesc string,
	allocs []*archi.ResourceAllocation,
	corrs []*archi.DataCorrespondence,
) *archi.DiagramArchi {
	const (
		canvasW   = 1420.0
		leftX     = 48.0
		centerX   = 535.0
		rightX    = 1087.0
		centerW   = 350.0
		centerH   = 94.0
		endpointW = 285.0
		endpointH = 66.0
		rowStep   = 112.0
		epStep    = 84.0
	)

	var procParts []*process.Participant
	var procRes []*process.Resource
	var procDatas []*process.Data
	var structSystems []*structure.System
	var structParts []*structure.Part
	var structDatas []*structure.Data

	for _, a := range allocs {
		for _, p := range a.ProcessParticipants {
			if p != nil && !slices.Contains(procParts, p) {
				procParts = append(procParts, p)
			}
		}
		for _, r := range a.ProcessResources {
			if r != nil && !slices.Contains(procRes, r) {
				procRes = append(procRes, r)
			}
		}
		for _, s := range a.StructureSystems {
			if s != nil && !slices.Contains(structSystems, s) {
				structSystems = append(structSystems, s)
			}
		}
		for _, pt := range a.StructureParts {
			if pt != nil && !slices.Contains(structParts, pt) {
				structParts = append(structParts, pt)
			}
		}
	}
	for _, c := range corrs {
		for _, pd := range c.ProcessDatas {
			if pd != nil && !slices.Contains(procDatas, pd) {
				procDatas = append(procDatas, pd)
			}
		}
		for _, sd := range c.StructureDatas {
			if sd != nil && !slices.Contains(structDatas, sd) {
				structDatas = append(structDatas, sd)
			}
		}
	}

	leftCount := len(procParts) + len(procRes) + len(procDatas)
	centerCount := len(allocs) + len(corrs)
	rightCount := len(structSystems) + len(structParts) + len(structDatas)

	canvasH := 960.0
	if h := 140.0 + float64(centerCount)*rowStep + 60.0; h > canvasH {
		canvasH = h
	}
	if h := 140.0 + float64(leftCount)*epStep + 60.0; h > canvasH {
		canvasH = h
	}
	if h := 140.0 + float64(rightCount)*epStep + 60.0; h > canvasH {
		canvasH = h
	}

	cDiag := (&archi.DiagramArchi{
		Name:                              diagName,
		Description:                       diagDesc,
		IsChecked:                         true,
		IsEditable_:                       true,
		Width:                             canvasW,
		Height:                            canvasH,
		DefaultBoxWidth:                   centerW,
		DefaultBoxHeigth:                  centerH,
		ResourceAllocations:               allocs,
		DataCorrespondences:               corrs,
		IsProcessElementsNodeExpanded:     true,
		IsResourceAllocationsNodeExpanded: true,
		IsDataCorrespondencesNodeExpanded: true,
		IsStructureElementsNodeExpanded:   true,
	}).Stage(stage)
	cLib.Diagrams = []*archi.DiagramArchi{cDiag}
	cLib.DiagramsWhoseNodeIsExpanded = []*archi.DiagramArchi{cDiag}

	// Center column: ResourceAllocationShapes followed by DataCorrespondenceShapes
	for i, a := range allocs {
		sh := (&archi.ResourceAllocationShape{
			Name:               a.Name + "-" + cDiag.Name,
			ResourceAllocation: a,
		}).Stage(stage)
		sh.SetX(centerX)
		sh.SetY(90.0 + float64(i)*rowStep)
		sh.SetWidth(centerW)
		sh.SetHeight(centerH)
		cDiag.ResourceAllocation_Shapes = append(cDiag.ResourceAllocation_Shapes, sh)
	}
	corrStartY := 90.0 + float64(len(allocs))*rowStep + 24.0
	for i, c := range corrs {
		sh := (&archi.DataCorrespondenceShape{
			Name:               c.Name + "-" + cDiag.Name,
			DataCorrespondence: c,
		}).Stage(stage)
		sh.SetX(centerX)
		sh.SetY(corrStartY + float64(i)*rowStep)
		sh.SetWidth(centerW)
		sh.SetHeight(centerH)
		cDiag.DataCorrespondence_Shapes = append(cDiag.DataCorrespondence_Shapes, sh)
	}

	// Left column: Process endpoints (Participants, Resources, Datas)
	leftY := 90.0
	for _, p := range procParts {
		sh := (&archi.ProcessParticipantShape{
			Name:        p.Name + "-" + cDiag.Name,
			Participant: p,
		}).Stage(stage)
		sh.SetX(leftX)
		sh.SetY(leftY)
		sh.SetWidth(endpointW)
		sh.SetHeight(endpointH)
		cDiag.ProcessParticipant_Shapes = append(cDiag.ProcessParticipant_Shapes, sh)
		leftY += epStep
	}
	for _, r := range procRes {
		sh := (&archi.ProcessResourceShape{
			Name:     r.Name + "-" + cDiag.Name,
			Resource: r,
		}).Stage(stage)
		sh.SetX(leftX)
		sh.SetY(leftY)
		sh.SetWidth(endpointW)
		sh.SetHeight(endpointH)
		cDiag.ProcessResource_Shapes = append(cDiag.ProcessResource_Shapes, sh)
		leftY += epStep
	}
	if leftY < corrStartY {
		leftY = corrStartY
	}
	for _, pd := range procDatas {
		sh := (&archi.ProcessDataShape{
			Name: pd.Name + "-" + cDiag.Name,
			Data: pd,
		}).Stage(stage)
		sh.SetX(leftX)
		sh.SetY(leftY)
		sh.SetWidth(endpointW)
		sh.SetHeight(endpointH)
		cDiag.ProcessData_Shapes = append(cDiag.ProcessData_Shapes, sh)
		leftY += epStep
	}

	// Right column: Structure endpoints (Systems, Parts, Datas)
	rightY := 90.0
	for _, s := range structSystems {
		sh := (&archi.StructureSystemShape{
			Name:   s.Name + "-" + cDiag.Name,
			System: s,
		}).Stage(stage)
		sh.SetX(rightX)
		sh.SetY(rightY)
		sh.SetWidth(endpointW)
		sh.SetHeight(endpointH)
		cDiag.StructureSystem_Shapes = append(cDiag.StructureSystem_Shapes, sh)
		rightY += epStep
	}
	for _, pt := range structParts {
		sh := (&archi.StructurePartShape{
			Name: pt.Name + "-" + cDiag.Name,
			Part: pt,
		}).Stage(stage)
		sh.SetX(rightX)
		sh.SetY(rightY)
		sh.SetWidth(endpointW)
		sh.SetHeight(endpointH)
		cDiag.StructurePart_Shapes = append(cDiag.StructurePart_Shapes, sh)
		rightY += epStep
	}
	if rightY < corrStartY {
		rightY = corrStartY
	}
	for _, sd := range structDatas {
		sh := (&archi.StructureDataShape{
			Name: sd.Name + "-" + cDiag.Name,
			Data: sd,
		}).Stage(stage)
		sh.SetX(rightX)
		sh.SetY(rightY)
		sh.SetWidth(endpointW)
		sh.SetHeight(endpointH)
		cDiag.StructureData_Shapes = append(cDiag.StructureData_Shapes, sh)
		rightY += epStep
	}

	return cDiag
}

// =============================================================================
// Example 1 (Simple 1): E-Commerce Checkout Operational Process -> Cloud Microservices
// =============================================================================

func populateSimpleCheckoutAllocation(stage *archi.Stage) {
	sStage := stage.StructureStage
	pStage := stage.ProcessStage

	// 1. Structure Viewpoint: Cloud Microservice Cluster
	sLib := (&structure.Library{
		Name:                   "Cloud Checkout Microservice Library",
		Description:            "Kubernetes ingress, order orchestration microservice, and ACID payment ledger database.",
		IsRootLibrary:          true,
		NbPixPerCharacter:      8.0,
		IsSystemesNodeExpanded: true,
		IsDatasNodeExpanded:    true,
	}).Stage(sStage)
	sLib.SetIsExpanded(true)

	sysIngress := (&structure.System{
		Name:        "Ingress API Gateway Subsystem",
		Description: "TLS termination, OIDC token validation, and rate-limiting ingress tier.",
	}).Stage(sStage)
	sysOrder := (&structure.System{
		Name:        "Order Service Compute Subsystem",
		Description: "Stateless Go order orchestration microservice pods.",
	}).Stage(sStage)
	sysLedger := (&structure.System{
		Name:        "Payment Ledger Database Subsystem",
		Description: "PCI-DSS compliant ACID double-entry payment ledger storage.",
	}).Stage(sStage)

	protoHTTPS := (&structure.Protocol{
		Name:        "HTTPS / REST JSON",
		Acronym:     "HTTPS",
		Description: "TLS 1.3 external shopper REST JSON transport.",
	}).Stage(sStage)
	protoGRPC := (&structure.Protocol{
		Name:        "gRPC / Protobuf mTLS",
		Acronym:     "gRPC",
		Description: "Service-mesh mTLS HTTP/2 Protobuf RPC.",
	}).Stage(sStage)
	protoPGTLS := (&structure.Protocol{
		Name:        "PostgreSQL Wire TLS",
		Acronym:     "PG-TLS",
		Description: "Serializable SQL transaction wire protocol.",
	}).Stage(sStage)
	sLib.RootProtocols = []*structure.Protocol{protoHTTPS, protoGRPC, protoPGTLS}

	sDataCartJSON := (&structure.Data{
		Name:        "REST Checkout JSON Payload",
		Acronym:     "CART-JSON",
		Description: "HTTPS POST /v1/checkout JSON cart items and shipping address.",
	}).Stage(sStage)
	sDataOrderPB := (&structure.Data{
		Name:        "Protobuf OrderCommand Msg",
		Acronym:     "ORD-PB",
		Description: "Typed gRPC CreateOrder & AuthorizePayment command protobuf.",
	}).Stage(sStage)
	sDataLedgerRow := (&structure.Data{
		Name:        "ACID Ledger Settlement Record",
		Acronym:     "LEDGER-TX",
		Description: "Committed double-entry journal row and authorization token.",
	}).Stage(sStage)
	sLib.RootDatas = []*structure.Data{sDataCartJSON, sDataOrderPB, sDataLedgerRow}

	extShopperClient := (&structure.Part{
		Name:        "Shopper TLS Browser",
		Description: "External customer web/mobile HTTPS client.",
	}).Stage(sStage)

	pGwHttpsIn := (&structure.Port{Name: "HttpsIn", Protocol: protoHTTPS}).Stage(sStage)
	pGwGrpcOut := (&structure.Port{Name: "OrderRpcOut", Protocol: protoGRPC}).Stage(sStage)
	partGateway := (&structure.Part{
		Name:        "API Gateway",
		Description: "Envoy / OIDC ingress gateway instance.",
		Type:        sysIngress,
		Ports:       []*structure.Port{pGwHttpsIn, pGwGrpcOut},
	}).Stage(sStage)

	pOrdGrpcIn := (&structure.Port{Name: "OrderRpcIn", Protocol: protoGRPC}).Stage(sStage)
	pOrdSqlOut := (&structure.Port{Name: "LedgerTxOut", Protocol: protoPGTLS}).Stage(sStage)
	partOrderPod := (&structure.Part{
		Name:        "Order Service Pod",
		Description: "Order orchestration microservice pod.",
		Type:        sysOrder,
		Ports:       []*structure.Port{pOrdGrpcIn, pOrdSqlOut},
	}).Stage(sStage)

	pDbSqlIn := (&structure.Port{Name: "LedgerTxIn", Protocol: protoPGTLS}).Stage(sStage)
	partLedgerDB := (&structure.Part{
		Name:        "Payment Ledger DB",
		Description: "Primary synchronous-replica payment ledger database.",
		Type:        sysLedger,
		Ports:       []*structure.Port{pDbSqlIn},
	}).Stage(sStage)

	dfHttpsToGw := (&structure.DataFlow{
		Name:              "HTTPS Checkout Request",
		Type:              structure.DataFlow_ExternalPart2Port,
		Direction:         structure.Forward,
		StartExternalPart: extShopperClient,
		EndPort:           pGwHttpsIn,
		Protocol:          protoHTTPS,
		Datas:             []*structure.Data{sDataCartJSON},
	}).Stage(sStage)

	dfGwToOrd := (&structure.DataFlow{
		Name:      "gRPC CreateOrder Call",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pGwGrpcOut,
		EndPort:   pOrdGrpcIn,
		Protocol:  protoGRPC,
		Datas:     []*structure.Data{sDataOrderPB},
	}).Stage(sStage)

	dfOrdToDb := (&structure.DataFlow{
		Name:      "Ledger Settlement Commit",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.BothWays,
		StartPort: pOrdSqlOut,
		EndPort:   pDbSqlIn,
		Protocol:  protoPGTLS,
		Datas:     []*structure.Data{sDataLedgerRow},
	}).Stage(sStage)

	sLib.RootDataFlows = []*structure.DataFlow{dfHttpsToGw, dfGwToOrd, dfOrdToDb}

	sysCloudCluster := (&structure.System{
		Name:          "E-Commerce Checkout Cloud Cluster",
		Description:   "Production cloud cluster hosting the checkout microservice architecture.",
		SubSystemes:   []*structure.System{sysIngress, sysOrder, sysLedger},
		Parts:         []*structure.Part{partGateway, partOrderPod, partLedgerDB},
		ExternalParts: []*structure.Part{extShopperClient},
		DataFlows:     []*structure.DataFlow{dfHttpsToGw, dfGwToOrd, dfOrdToDb},
	}).Stage(sStage)
	sysCloudCluster.SetIsExpanded(true)
	sLib.RootSystemes = []*structure.System{sysCloudCluster}

	sDiag := (&structure.DiagramStructure{
		Name:             "Checkout Cloud Microservice Structure",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1180,
		Height:           580,
		DefaultBoxWidth:  230,
		DefaultBoxHeigth: 105,
	}).Stage(sStage)
	sysCloudCluster.DiagramStructures = []*structure.DiagramStructure{sDiag}

	sysShape := (&structure.SystemShape{
		Name:   sysCloudCluster.Name + "-" + sDiag.Name,
		System: sysCloudCluster,
	}).Stage(sStage)
	sysShape.SetX(265)
	sysShape.SetY(45)
	sysShape.SetWidth(860)
	sysShape.SetHeight(480)
	sDiag.System_Shapes = []*structure.SystemShape{sysShape}

	extShape := (&structure.ExternalPartShape{
		Name:       extShopperClient.Name + "-" + sDiag.Name,
		Part:       extShopperClient,
		TailHeigth: 160,
	}).Stage(sStage)
	extShape.SetX(35)
	extShape.SetY(125)
	extShape.SetWidth(180)
	extShape.SetHeight(72)
	sDiag.ExternalPart_Shapes = []*structure.ExternalPartShape{extShape}

	mkPart := func(pt *structure.Part, x, y, w, h float64) *structure.PartShape {
		ps := (&structure.PartShape{Name: pt.Name + "-" + sDiag.Name, Part: pt}).Stage(sStage)
		ps.SetX(x)
		ps.SetY(y)
		ps.SetWidth(w)
		ps.SetHeight(h)
		return ps
	}
	psGw := mkPart(partGateway, 320, 125, 240, 110)
	psOrd := mkPart(partOrderPod, 320, 340, 240, 110)
	psDb := mkPart(partLedgerDB, 800, 340, 250, 110)
	sDiag.Part_Shapes = []*structure.PartShape{psGw, psOrd, psDb}

	mkPort := func(port *structure.Port, parent *structure.PartShape, x, y float64) *structure.PortShape {
		pps := (&structure.PortShape{Name: port.Name + "-" + sDiag.Name, Port: port, ParentPartShape: parent}).Stage(sStage)
		pps.SetX(x)
		pps.SetY(y)
		pps.SetWidth(16)
		pps.SetHeight(16)
		return pps
	}
	sDiag.Port_Shapes = []*structure.PortShape{
		mkPort(pGwHttpsIn, psGw, 312, 172),
		mkPort(pGwGrpcOut, psGw, 432, 227),
		mkPort(pOrdGrpcIn, psOrd, 432, 332),
		mkPort(pOrdSqlOut, psOrd, 552, 388),
		mkPort(pDbSqlIn, psDb, 792, 388),
	}

	mkSDF := func(df *structure.DataFlow, startOri, endOri structure.OrientationType) *structure.DataFlowShape {
		dfs := (&structure.DataFlowShape{Name: df.Name, DataFlow: df, IsOrthogonal: true}).Stage(sStage)
		dfs.SetStartOrientation(startOri)
		dfs.SetEndOrientation(endOri)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(0.5)
		for _, d := range df.Datas {
			ds := (&structure.DataShape{Name: d.Name, Data: d, DataFlow: df, DataFlowShape: dfs}).Stage(sStage)
			ds.SetWidth(175)
			sDiag.Data_Shapes = append(sDiag.Data_Shapes, ds)
		}
		return dfs
	}
	sDiag.DataFlow_Shapes = []*structure.DataFlowShape{
		mkSDF(dfHttpsToGw, structure.ORIENTATION_HORIZONTAL, structure.ORIENTATION_HORIZONTAL),
		mkSDF(dfGwToOrd, structure.ORIENTATION_VERTICAL, structure.ORIENTATION_VERTICAL),
		mkSDF(dfOrdToDb, structure.ORIENTATION_HORIZONTAL, structure.ORIENTATION_HORIZONTAL),
	}

	// 2. Process Viewpoint: Operational Checkout Workflow
	pLib := (&process.Library{
		Name:                    "E-Commerce Checkout Operations Library",
		Description:             "End-to-end customer cart checkout, order reservation, and payment authorization process.",
		IsRootLibrary:           true,
		NbPixPerCharacter:       8.0,
		IsProcessesNodeExpanded: true,
		IsResourcesNodeExpanded: true,
		IsDatasNodeExpanded:     true,
	}).Stage(pStage)
	pLib.SetIsExpanded(true)

	resEdgeProxy := (&process.Resource{
		Name:        "OIDC Edge Reverse Proxy",
		Acronym:     "EDGE-GW",
		Description: "Customer session validation and TLS API gateway resource.",
	}).Stage(pStage)
	resOrderEngine := (&process.Resource{
		Name:        "Order Orchestration Runtime",
		Acronym:     "ORD-SVC",
		Description: "Order validation and inventory reservation service runtime.",
	}).Stage(pStage)
	resPaymentLedger := (&process.Resource{
		Name:        "PCI Payment Ledger Engine",
		Acronym:     "PAY-DB",
		Description: "Double-entry payment authorization and settlement ledger engine.",
	}).Stage(pStage)
	pLib.RootResources = []*process.Resource{resEdgeProxy, resOrderEngine, resPaymentLedger}

	pDataCart := (&process.Data{
		Name:        "Customer Cart Checkout",
		Acronym:     "CART",
		Description: "Submitted shopping cart items, customer token, and payment method.",
	}).Stage(pStage)
	pDataOrder := (&process.Data{
		Name:        "Validated Order Intent",
		Acronym:     "ORDER",
		Description: "Priced, stock-reserved order command ready for payment capture.",
	}).Stage(pStage)
	pDataReceipt := (&process.Data{
		Name:        "Payment Settlement Receipt",
		Acronym:     "RECEIPT",
		Description: "Confirmed ledger transaction reference and order confirmation.",
	}).Stage(pStage)
	pLib.RootDatas = []*process.Data{pDataCart, pDataOrder, pDataReceipt}

	extShopper := (&process.ExternalParticipant{
		Name: "Online Customer",
	}).Stage(pStage)

	laneCustomer := (&process.Participant{
		Name: "Customer Edge Session",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Customer API authentication and cart submission lane.",
			Resources:   []*process.Resource{resEdgeProxy},
		},
	}).Stage(pStage)
	laneOrder := (&process.Participant{
		Name: "Order Desk",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Order creation, pricing, and inventory reservation lane.",
			Resources:   []*process.Resource{resOrderEngine},
		},
	}).Stage(pStage)
	lanePayment := (&process.Participant{
		Name: "Payment Processor",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Card authorization and ACID settlement ledger lane.",
			Resources:   []*process.Resource{resPaymentLedger},
		},
	}).Stage(pStage)

	tValidate := (&process.Task{
		Name:        "Authenticate & Validate Cart",
		Description: "Verify OIDC customer session and validate cart schema.",
	}).Stage(pStage)
	laneCustomer.Tasks = []*process.Task{tValidate}

	tReserve := (&process.Task{
		Name:        "Reserve Stock & Price Order",
		Description: "Lock SKU inventory and build payable order command.",
	}).Stage(pStage)
	laneOrder.Tasks = []*process.Task{tReserve}

	tSettle := (&process.Task{
		Name:        "Authorize Card & Settle Ledger",
		Description: "Capture payment and persist immutable settlement entry.",
	}).Stage(pStage)
	lanePayment.Tasks = []*process.Task{tSettle}

	pDf1 := (&process.DataFlow{
		Name:             "Submit Checkout Cart",
		Type:             process.DataFlow_ExternalParticipant2Task,
		StartParticipant: extShopper,
		EndTask:          tValidate,
		Datas:            []*process.Data{pDataCart},
	}).Stage(pStage)
	pDf2 := (&process.DataFlow{
		Name:      "Forward Validated Order",
		Type:      process.DataFlow_Task2Task,
		StartTask: tValidate,
		EndTask:   tReserve,
		Datas:     []*process.Data{pDataOrder},
	}).Stage(pStage)
	pDf3 := (&process.DataFlow{
		Name:      "Request Payment Capture",
		Type:      process.DataFlow_Task2Task,
		StartTask: tReserve,
		EndTask:   tSettle,
		Datas:     []*process.Data{pDataReceipt},
	}).Stage(pStage)
	pLib.RootDataFlows = []*process.DataFlow{pDf1, pDf2, pDf3}

	procCheckout := (&process.Process{
		Name:                 "E-Commerce Order Checkout",
		Description:          "Operational checkout flow from customer cart submission to settled payment ledger.",
		Participants:         []*process.Participant{laneCustomer, laneOrder, lanePayment},
		ExternalParticipants: []*process.ExternalParticipant{extShopper},
		DataFlows:            []*process.DataFlow{pDf1, pDf2, pDf3},
	}).Stage(pStage)
	procCheckout.SetIsExpanded(true)
	pLib.RootProcesses = []*process.Process{procCheckout}

	pDiag := (&process.DiagramProcess{
		Name:             "Checkout Operational Workflow",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1180,
		Height:           600,
		DefaultBoxWidth:  195,
		DefaultBoxHeigth: 74,
	}).Stage(pStage)
	procCheckout.DiagramProcesss = []*process.DiagramProcess{pDiag}

	procShape := (&process.ProcessShape{Name: procCheckout.Name + "-" + pDiag.Name, Process: procCheckout}).Stage(pStage)
	procShape.SetX(230)
	procShape.SetY(45)
	procShape.SetWidth(900)
	procShape.SetHeight(500)
	pDiag.Process_Shapes = []*process.ProcessShape{procShape}

	extShopperShape := (&process.ExternalParticipantShape{
		Name:                extShopper.Name + "-" + pDiag.Name,
		ExternalParticipant: extShopper,
		TailHeigth:          210,
	}).Stage(pStage)
	extShopperShape.SetX(30)
	extShopperShape.SetY(150)
	extShopperShape.SetWidth(160)
	extShopperShape.SetHeight(64)
	pDiag.ExternalParticipant_Shapes = []*process.ExternalParticipantShape{extShopperShape}

	pDiag.Participant_Shapes = []*process.ParticipantShape{
		(&process.ParticipantShape{Name: laneCustomer.Name + "-" + pDiag.Name, Participant: laneCustomer, WidthWeight: 1.0}).Stage(pStage),
		(&process.ParticipantShape{Name: laneOrder.Name + "-" + pDiag.Name, Participant: laneOrder, WidthWeight: 1.0}).Stage(pStage),
		(&process.ParticipantShape{Name: lanePayment.Name + "-" + pDiag.Name, Participant: lanePayment, WidthWeight: 1.0}).Stage(pStage),
	}
	pDiag.AllocatedResourceShapes = []*process.AllocatedResourceShape{
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-" + laneCustomer.Name + "-" + resEdgeProxy.Name, Participant: laneCustomer, Resource: resEdgeProxy}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-" + laneOrder.Name + "-" + resOrderEngine.Name, Participant: laneOrder, Resource: resOrderEngine}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-" + lanePayment.Name + "-" + resPaymentLedger.Name, Participant: lanePayment, Resource: resPaymentLedger}).Stage(pStage),
	}

	mkTask := func(t *process.Task, x, y float64) *process.TaskShape {
		ts := (&process.TaskShape{Name: t.Name + "-" + pDiag.Name, Task: t, IsNameDisplayed: true}).Stage(pStage)
		ts.SetX(x)
		ts.SetY(y)
		ts.SetWidth(210)
		ts.SetHeight(76)
		return ts
	}
	pDiag.Task_Shapes = []*process.TaskShape{
		mkTask(tValidate, 280, 220),
		mkTask(tReserve, 575, 305),
		mkTask(tSettle, 870, 390),
	}

	mkPDF := func(df *process.DataFlow) *process.DataFlowShape {
		dfs := (&process.DataFlowShape{Name: df.Name, DataFlow: df}).Stage(pStage)
		dfs.SetStartOrientation(process.ORIENTATION_HORIZONTAL)
		dfs.SetEndOrientation(process.ORIENTATION_VERTICAL)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(1.35)
		for _, d := range df.Datas {
			ds := (&process.DataShape{Name: d.Name, Data: d, DataFlow: df}).Stage(pStage)
			ds.SetWidth(175)
			pDiag.Data_Shapes = append(pDiag.Data_Shapes, ds)
		}
		return dfs
	}
	pDiag.DataFlow_Shapes = []*process.DataFlowShape{mkPDF(pDf1), mkPDF(pDf2), mkPDF(pDf3)}

	// 3. Archi Correspondences
	cLib := (&archi.Library{
		Name:                              "Checkout Process-to-Cloud Allocation",
		Description:                       "Allocates operational E-Commerce Checkout lanes and resources to Cloud Microservice components.",
		IsRootLibrary:                     true,
		NbPixPerCharacter:                 8.0,
		IsDiagramsNodeExpanded:            true,
		IsResourceAllocationsNodeExpanded: true,
		IsDataCorrespondencesNodeExpanded: true,
	}).Stage(stage)
	cLib.SetIsExpanded(true)

	aEdge := (&archi.ResourceAllocation{
		Name:                "Alloc_CustomerEdge_APIGateway",
		Role:                archi.ALLOC_HOSTS,
		Rationale:           "API Gateway Ingress hosts OIDC Edge Reverse Proxy and terminates Customer Edge Session.",
		ProcessParticipants: []*process.Participant{laneCustomer},
		ProcessResources:    []*process.Resource{resEdgeProxy},
		StructureSystems:    []*structure.System{sysIngress},
		StructureParts:      []*structure.Part{partGateway},
	}).Stage(stage)
	aOrder := (&archi.ResourceAllocation{
		Name:                "Alloc_OrderDesk_OrderServicePod",
		Role:                archi.ALLOC_REALIZES,
		Rationale:           "Stateless Order Service Pod realizes Order Desk stock reservation and pricing logic.",
		ProcessParticipants: []*process.Participant{laneOrder},
		ProcessResources:    []*process.Resource{resOrderEngine},
		StructureSystems:    []*structure.System{sysOrder},
		StructureParts:      []*structure.Part{partOrderPod},
	}).Stage(stage)
	aPay := (&archi.ResourceAllocation{
		Name:                "Alloc_PaymentProcessor_LedgerDB",
		Role:                archi.ALLOC_REALIZES,
		Rationale:           "Payment Ledger DB realizes ACID double-entry card settlement for Payment Processor.",
		ProcessParticipants: []*process.Participant{lanePayment},
		ProcessResources:    []*process.Resource{resPaymentLedger},
		StructureSystems:    []*structure.System{sysLedger},
		StructureParts:      []*structure.Part{partLedgerDB},
	}).Stage(stage)
	allocs := []*archi.ResourceAllocation{aEdge, aOrder, aPay}
	cLib.ResourceAllocations = allocs

	cCart := (&archi.DataCorrespondence{
		Name:               "Map_Cart_To_RestJson",
		MappingKind:        archi.DATA_EQUIVALENT,
		TransformationRule: "Operational Customer Cart Checkout is serialized over HTTPS as REST Checkout JSON Payload.",
		ProcessDatas:       []*process.Data{pDataCart},
		StructureDatas:     []*structure.Data{sDataCartJSON},
	}).Stage(stage)
	cOrd := (&archi.DataCorrespondence{
		Name:               "Map_OrderIntent_To_GrpcProtobuf",
		MappingKind:        archi.DATA_REFINES,
		TransformationRule: "Validated Order Intent refines into strongly-typed Protobuf OrderCommand Msg.",
		ProcessDatas:       []*process.Data{pDataOrder},
		StructureDatas:     []*structure.Data{sDataOrderPB},
	}).Stage(stage)
	cRcpt := (&archi.DataCorrespondence{
		Name:               "Map_Receipt_To_LedgerRecord",
		MappingKind:        archi.DATA_ENCAPSULATES,
		TransformationRule: "Payment Settlement Receipt projects committed ACID Ledger Settlement Record.",
		ProcessDatas:       []*process.Data{pDataReceipt},
		StructureDatas:     []*structure.Data{sDataLedgerRow},
	}).Stage(stage)
	corrs := []*archi.DataCorrespondence{cCart, cOrd, cRcpt}
	cLib.DataCorrespondences = corrs

	layoutArchiCorrespondenceDiagram(
		stage,
		cLib,
		"Checkout Process-Cloud Correspondence",
		"Maps E-Commerce Checkout operational lanes and payloads onto Cloud Microservices.",
		allocs,
		corrs,
	)
}

// =============================================================================
// Example 2 (Simple 2): Industrial IoT Vibration Monitoring -> Factory Edge Hardware
// =============================================================================

func populateSimpleIoTEdgePipeline(stage *archi.Stage) {
	sStage := stage.StructureStage
	pStage := stage.ProcessStage

	// 1. Structure Viewpoint: Factory Edge Hardware Architecture
	sLib := (&structure.Library{
		Name:                   "Factory IIoT Edge Hardware Library",
		Description:            "Physical sensor node, industrial ARM DIN-rail gateway, and cloud CMMS server.",
		IsRootLibrary:          true,
		NbPixPerCharacter:      8.0,
		IsSystemesNodeExpanded: true,
		IsDatasNodeExpanded:    true,
	}).Stage(sStage)
	sLib.SetIsExpanded(true)

	sysMems := (&structure.System{
		Name:        "IEPE MEMS Sensor Subsystem",
		Description: "IP67 tri-axial piezoelectric/MEMS vibration acquisition node.",
	}).Stage(sStage)
	sysArmGw := (&structure.System{
		Name:        "Industrial ARM Edge Gateway Subsystem",
		Description: "DIN-rail dual-core Cortex-A72 gateway with NPU FFT acceleration.",
	}).Stage(sStage)
	sysCloudCmms := (&structure.System{
		Name:        "Cloud Maintenance Server Subsystem",
		Description: "Plant condition-monitoring & CMMS work-order server.",
	}).Stage(sStage)

	protoRS485 := (&structure.Protocol{
		Name:        "RS-485 High-Speed DMA Frame",
		Acronym:     "RS485",
		Description: "Deterministic industrial fieldbus waveform transport.",
	}).Stage(sStage)
	protoMQTT := (&structure.Protocol{
		Name:        "MQTT 5.0 / Sparkplug B TLS",
		Acronym:     "MQTT-SPB",
		Description: "IIoT edge-to-cloud telemetry pub/sub over TLS.",
	}).Stage(sStage)
	sLib.RootProtocols = []*structure.Protocol{protoRS485, protoMQTT}

	sDataPcm := (&structure.Data{
		Name:        "24-bit Vibration PCM Frame",
		Acronym:     "PCM24",
		Description: "25.6 kS/s 24-bit time-domain tri-axial acceleration frame.",
	}).Stage(sStage)
	sDataSpb := (&structure.Data{
		Name:        "Sparkplug B FFT Envelope Metric",
		Acronym:     "SPB-FFT",
		Description: "Protobuf-encoded kurtosis, RMS velocity, and bearing BPFO/BPFI harmonics.",
	}).Stage(sStage)
	sDataIso := (&structure.Data{
		Name:        "ISO 13374 Condition Work-Order JSON",
		Acronym:     "ISO13374",
		Description: "Standardized machinery health advisory and CMMS maintenance ticket.",
	}).Stage(sStage)
	sLib.RootDatas = []*structure.Data{sDataPcm, sDataSpb, sDataIso}

	extSpindle := (&structure.Part{
		Name:        "CNC Spindle Housing",
		Description: "High-speed 18,000 RPM machining center spindle bearing mount.",
	}).Stage(sStage)

	pMemsIn := (&structure.Port{Name: "PiezoIn"}).Stage(sStage)
	pMemsOut := (&structure.Port{Name: "FieldbusOut", Protocol: protoRS485}).Stage(sStage)
	partMemsNode := (&structure.Part{
		Name:        "MEMS Sensor Node",
		Description: "Stud-mounted tri-axial vibration sensor node.",
		Type:        sysMems,
		Ports:       []*structure.Port{pMemsIn, pMemsOut},
	}).Stage(sStage)

	pGwIn := (&structure.Port{Name: "FieldbusIn", Protocol: protoRS485}).Stage(sStage)
	pGwOut := (&structure.Port{Name: "MqttTlsOut", Protocol: protoMQTT}).Stage(sStage)
	partArmGw := (&structure.Part{
		Name:        "ARM Industrial Gateway",
		Description: "Shop-floor DIN-rail edge analytics gateway.",
		Type:        sysArmGw,
		Ports:       []*structure.Port{pGwIn, pGwOut},
	}).Stage(sStage)

	pCloudIn := (&structure.Port{Name: "MqttTlsIn", Protocol: protoMQTT}).Stage(sStage)
	partCloudSrv := (&structure.Part{
		Name:        "Cloud Maintenance Server",
		Description: "Enterprise predictive maintenance & CMMS dispatch server.",
		Type:        sysCloudCmms,
		Ports:       []*structure.Port{pCloudIn},
	}).Stage(sStage)

	dfSpindleToMems := (&structure.DataFlow{
		Name:              "Mechanical Vibration Coupling",
		Type:              structure.DataFlow_ExternalPart2Port,
		Direction:         structure.Forward,
		StartExternalPart: extSpindle,
		EndPort:           pMemsIn,
		Datas:             []*structure.Data{sDataPcm},
	}).Stage(sStage)
	dfMemsToGw := (&structure.DataFlow{
		Name:      "RS-485 Waveform Stream",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pMemsOut,
		EndPort:   pGwIn,
		Protocol:  protoRS485,
		Datas:     []*structure.Data{sDataPcm},
	}).Stage(sStage)
	dfGwToCloud := (&structure.DataFlow{
		Name:      "Sparkplug B Anomaly & Ticket Stream",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pGwOut,
		EndPort:   pCloudIn,
		Protocol:  protoMQTT,
		Datas:     []*structure.Data{sDataSpb, sDataIso},
	}).Stage(sStage)
	sLib.RootDataFlows = []*structure.DataFlow{dfSpindleToMems, dfMemsToGw, dfGwToCloud}

	sysFactoryIIoT := (&structure.System{
		Name:          "Factory Condition Monitoring System",
		Description:   "End-to-end shop-floor to cloud predictive maintenance hardware chain.",
		SubSystemes:   []*structure.System{sysMems, sysArmGw, sysCloudCmms},
		Parts:         []*structure.Part{partMemsNode, partArmGw, partCloudSrv},
		ExternalParts: []*structure.Part{extSpindle},
		DataFlows:     []*structure.DataFlow{dfSpindleToMems, dfMemsToGw, dfGwToCloud},
	}).Stage(sStage)
	sysFactoryIIoT.SetIsExpanded(true)
	sLib.RootSystemes = []*structure.System{sysFactoryIIoT}

	sDiag := (&structure.DiagramStructure{
		Name:             "Factory Edge Hardware Structure",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1220,
		Height:           580,
		DefaultBoxWidth:  235,
		DefaultBoxHeigth: 105,
	}).Stage(sStage)
	sysFactoryIIoT.DiagramStructures = []*structure.DiagramStructure{sDiag}

	sysShape := (&structure.SystemShape{Name: sysFactoryIIoT.Name + "-" + sDiag.Name, System: sysFactoryIIoT}).Stage(sStage)
	sysShape.SetX(260)
	sysShape.SetY(45)
	sysShape.SetWidth(900)
	sysShape.SetHeight(480)
	sDiag.System_Shapes = []*structure.SystemShape{sysShape}

	extShape := (&structure.ExternalPartShape{
		Name:       extSpindle.Name + "-" + sDiag.Name,
		Part:       extSpindle,
		TailHeigth: 170,
	}).Stage(sStage)
	extShape.SetX(35)
	extShape.SetY(135)
	extShape.SetWidth(180)
	extShape.SetHeight(72)
	sDiag.ExternalPart_Shapes = []*structure.ExternalPartShape{extShape}

	mkPart := func(pt *structure.Part, x, y, w, h float64) *structure.PartShape {
		ps := (&structure.PartShape{Name: pt.Name + "-" + sDiag.Name, Part: pt}).Stage(sStage)
		ps.SetX(x)
		ps.SetY(y)
		ps.SetWidth(w)
		ps.SetHeight(h)
		return ps
	}
	psMems := mkPart(partMemsNode, 310, 130, 235, 110)
	psGw := mkPart(partArmGw, 595, 290, 245, 115)
	psCloud := mkPart(partCloudSrv, 885, 145, 245, 115)
	sDiag.Part_Shapes = []*structure.PartShape{psMems, psGw, psCloud}

	mkPort := func(port *structure.Port, parent *structure.PartShape, x, y float64) *structure.PortShape {
		pps := (&structure.PortShape{Name: port.Name + "-" + sDiag.Name, Port: port, ParentPartShape: parent}).Stage(sStage)
		pps.SetX(x)
		pps.SetY(y)
		pps.SetWidth(16)
		pps.SetHeight(16)
		return pps
	}
	sDiag.Port_Shapes = []*structure.PortShape{
		mkPort(pMemsIn, psMems, 302, 178),
		mkPort(pMemsOut, psMems, 537, 178),
		mkPort(pGwIn, psGw, 587, 340),
		mkPort(pGwOut, psGw, 832, 340),
		mkPort(pCloudIn, psCloud, 877, 195),
	}

	mkSDF := func(df *structure.DataFlow) *structure.DataFlowShape {
		dfs := (&structure.DataFlowShape{Name: df.Name, DataFlow: df, IsOrthogonal: true}).Stage(sStage)
		dfs.SetStartOrientation(structure.ORIENTATION_HORIZONTAL)
		dfs.SetEndOrientation(structure.ORIENTATION_HORIZONTAL)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(0.5)
		for _, d := range df.Datas {
			ds := (&structure.DataShape{Name: d.Name, Data: d, DataFlow: df, DataFlowShape: dfs}).Stage(sStage)
			ds.SetWidth(180)
			sDiag.Data_Shapes = append(sDiag.Data_Shapes, ds)
		}
		return dfs
	}
	sDiag.DataFlow_Shapes = []*structure.DataFlowShape{
		mkSDF(dfSpindleToMems),
		mkSDF(dfMemsToGw),
		mkSDF(dfGwToCloud),
	}

	// 2. Process Viewpoint: Industrial IoT Vibration Monitoring Process
	pLib := (&process.Library{
		Name:                    "IIoT Vibration Monitoring Process Library",
		Description:             "Continuous bearing vibration sampling, edge FFT envelope filtering, and predictive alerting.",
		IsRootLibrary:           true,
		NbPixPerCharacter:       8.0,
		IsProcessesNodeExpanded: true,
		IsResourcesNodeExpanded: true,
		IsDatasNodeExpanded:     true,
	}).Stage(pStage)
	pLib.SetIsExpanded(true)

	resAdc := (&process.Resource{
		Name:        "25.6 kHz Delta-Sigma ADC Firmware",
		Acronym:     "ADC-DSP",
		Description: "Anti-aliased synchronous vibration acquisition firmware.",
	}).Stage(pStage)
	resEdgeMl := (&process.Resource{
		Name:        "Edge FFT & Anomaly Inference Engine",
		Acronym:     "EDGE-FFT",
		Description: "Real-time envelope spectrum & Mahalanobis anomaly detector.",
	}).Stage(pStage)
	resCmms := (&process.Resource{
		Name:        "CMMS Predictive Triage Service",
		Acronym:     "CMMS-OPS",
		Description: "Remaining-useful-life (RUL) scoring and maintenance scheduler.",
	}).Stage(pStage)
	pLib.RootResources = []*process.Resource{resAdc, resEdgeMl, resCmms}

	pDataWave := (&process.Data{
		Name:        "Raw Vibration Waveform",
		Acronym:     "VIB-RAW",
		Description: "High-rate tri-axial acceleration window.",
	}).Stage(pStage)
	pDataFeat := (&process.Data{
		Name:        "Bearing Fault Harmonic Features",
		Acronym:     "FFT-FEAT",
		Description: "Extracted envelope peaks and anomaly score.",
	}).Stage(pStage)
	pDataAlert := (&process.Data{
		Name:        "Maintenance Work-Order Alert",
		Acronym:     "PM-WO",
		Description: "Scheduled spindle bearing replacement advisory.",
	}).Stage(pStage)
	pLib.RootDatas = []*process.Data{pDataWave, pDataFeat, pDataAlert}

	extMachine := (&process.ExternalParticipant{Name: "CNC Machining Asset"}).Stage(pStage)

	laneAcq := (&process.Participant{
		Name: "Field Acquisition",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Synchronous high-frequency vibration acquisition lane.",
			Resources:   []*process.Resource{resAdc},
		},
	}).Stage(pStage)
	laneEdge := (&process.Participant{
		Name: "Edge Anomaly Filtering",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "On-premise FFT spectral demodulation and anomaly filtering lane.",
			Resources:   []*process.Resource{resEdgeMl},
		},
	}).Stage(pStage)
	laneAlert := (&process.Participant{
		Name: "Maintenance Alerting",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Plant predictive maintenance triage and work-order dispatch lane.",
			Resources:   []*process.Resource{resCmms},
		},
	}).Stage(pStage)

	tSample := (&process.Task{
		Name:        "Acquire Tri-Axial Acceleration",
		Description: "Sample 4096-point Hanning window from piezo accelerometer.",
	}).Stage(pStage)
	laneAcq.Tasks = []*process.Task{tSample}

	tFilter := (&process.Task{
		Name:        "Demodulate FFT & Score Anomaly",
		Description: "Suppress baseline noise and emit bearing fault harmonics.",
	}).Stage(pStage)
	laneEdge.Tasks = []*process.Task{tFilter}

	tDispatch := (&process.Task{
		Name:        "Estimate RUL & Issue Work Order",
		Description: "Trigger preventive bearing maintenance ticket before failure.",
	}).Stage(pStage)
	laneAlert.Tasks = []*process.Task{tDispatch}

	pDf1 := (&process.DataFlow{
		Name:             "Spindle Vibration Signal",
		Type:             process.DataFlow_ExternalParticipant2Task,
		StartParticipant: extMachine,
		EndTask:          tSample,
		Datas:            []*process.Data{pDataWave},
	}).Stage(pStage)
	pDf2 := (&process.DataFlow{
		Name:      "Waveform Window to Edge Filter",
		Type:      process.DataFlow_Task2Task,
		StartTask: tSample,
		EndTask:   tFilter,
		Datas:     []*process.Data{pDataFeat},
	}).Stage(pStage)
	pDf3 := (&process.DataFlow{
		Name:      "Anomaly Vector to CMMS Triage",
		Type:      process.DataFlow_Task2Task,
		StartTask: tFilter,
		EndTask:   tDispatch,
		Datas:     []*process.Data{pDataAlert},
	}).Stage(pStage)
	pLib.RootDataFlows = []*process.DataFlow{pDf1, pDf2, pDf3}

	procIIoT := (&process.Process{
		Name:                 "IIoT Spindle Vibration Monitoring",
		Description:          "Three-tier field-to-cloud predictive maintenance pipeline.",
		Participants:         []*process.Participant{laneAcq, laneEdge, laneAlert},
		ExternalParticipants: []*process.ExternalParticipant{extMachine},
		DataFlows:            []*process.DataFlow{pDf1, pDf2, pDf3},
	}).Stage(pStage)
	procIIoT.SetIsExpanded(true)
	pLib.RootProcesses = []*process.Process{procIIoT}

	pDiag := (&process.DiagramProcess{
		Name:             "IIoT Edge Vibration Pipeline",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1180,
		Height:           600,
		DefaultBoxWidth:  195,
		DefaultBoxHeigth: 74,
	}).Stage(pStage)
	procIIoT.DiagramProcesss = []*process.DiagramProcess{pDiag}

	procShape := (&process.ProcessShape{Name: procIIoT.Name + "-" + pDiag.Name, Process: procIIoT}).Stage(pStage)
	procShape.SetX(230)
	procShape.SetY(45)
	procShape.SetWidth(900)
	procShape.SetHeight(500)
	pDiag.Process_Shapes = []*process.ProcessShape{procShape}

	extMachineShape := (&process.ExternalParticipantShape{
		Name:                extMachine.Name + "-" + pDiag.Name,
		ExternalParticipant: extMachine,
		TailHeigth:          210,
	}).Stage(pStage)
	extMachineShape.SetX(30)
	extMachineShape.SetY(150)
	extMachineShape.SetWidth(160)
	extMachineShape.SetHeight(64)
	pDiag.ExternalParticipant_Shapes = []*process.ExternalParticipantShape{extMachineShape}

	pDiag.Participant_Shapes = []*process.ParticipantShape{
		(&process.ParticipantShape{Name: laneAcq.Name + "-" + pDiag.Name, Participant: laneAcq, WidthWeight: 1.0}).Stage(pStage),
		(&process.ParticipantShape{Name: laneEdge.Name + "-" + pDiag.Name, Participant: laneEdge, WidthWeight: 1.0}).Stage(pStage),
		(&process.ParticipantShape{Name: laneAlert.Name + "-" + pDiag.Name, Participant: laneAlert, WidthWeight: 1.0}).Stage(pStage),
	}
	pDiag.AllocatedResourceShapes = []*process.AllocatedResourceShape{
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-" + laneAcq.Name + "-" + resAdc.Name, Participant: laneAcq, Resource: resAdc}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-" + laneEdge.Name + "-" + resEdgeMl.Name, Participant: laneEdge, Resource: resEdgeMl}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-" + laneAlert.Name + "-" + resCmms.Name, Participant: laneAlert, Resource: resCmms}).Stage(pStage),
	}

	mkTask := func(t *process.Task, x, y float64) *process.TaskShape {
		ts := (&process.TaskShape{Name: t.Name + "-" + pDiag.Name, Task: t, IsNameDisplayed: true}).Stage(pStage)
		ts.SetX(x)
		ts.SetY(y)
		ts.SetWidth(210)
		ts.SetHeight(76)
		return ts
	}
	pDiag.Task_Shapes = []*process.TaskShape{
		mkTask(tSample, 280, 220),
		mkTask(tFilter, 575, 305),
		mkTask(tDispatch, 870, 390),
	}

	mkPDF := func(df *process.DataFlow) *process.DataFlowShape {
		dfs := (&process.DataFlowShape{Name: df.Name, DataFlow: df}).Stage(pStage)
		dfs.SetStartOrientation(process.ORIENTATION_HORIZONTAL)
		dfs.SetEndOrientation(process.ORIENTATION_VERTICAL)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(1.35)
		for _, d := range df.Datas {
			ds := (&process.DataShape{Name: d.Name, Data: d, DataFlow: df}).Stage(pStage)
			ds.SetWidth(175)
			pDiag.Data_Shapes = append(pDiag.Data_Shapes, ds)
		}
		return dfs
	}
	pDiag.DataFlow_Shapes = []*process.DataFlowShape{mkPDF(pDf1), mkPDF(pDf2), mkPDF(pDf3)}

	// 3. Archi Correspondences
	cLib := (&archi.Library{
		Name:                              "IIoT Edge Process-Hardware Correspondence",
		Description:                       "Maps industrial vibration monitoring lanes and telemetry payloads onto factory edge hardware.",
		IsRootLibrary:                     true,
		NbPixPerCharacter:                 8.0,
		IsDiagramsNodeExpanded:            true,
		IsResourceAllocationsNodeExpanded: true,
		IsDataCorrespondencesNodeExpanded: true,
	}).Stage(stage)
	cLib.SetIsExpanded(true)

	aMems := (&archi.ResourceAllocation{
		Name:                "Alloc_FieldAcquisition_MemsNode",
		Role:                archi.ALLOC_REALIZES,
		Rationale:           "Stud-mounted MEMS Sensor Node hosts 25.6 kHz ADC DSP firmware for Field Acquisition.",
		ProcessParticipants: []*process.Participant{laneAcq},
		ProcessResources:    []*process.Resource{resAdc},
		StructureSystems:    []*structure.System{sysMems},
		StructureParts:      []*structure.Part{partMemsNode},
	}).Stage(stage)
	aGw := (&archi.ResourceAllocation{
		Name:                "Alloc_EdgeFiltering_ArmGateway",
		Role:                archi.ALLOC_HOSTS,
		Rationale:           "ARM Industrial Gateway hosts Edge FFT & Anomaly Inference Engine to slash WAN bandwidth by 99%.",
		ProcessParticipants: []*process.Participant{laneEdge},
		ProcessResources:    []*process.Resource{resEdgeMl},
		StructureSystems:    []*structure.System{sysArmGw},
		StructureParts:      []*structure.Part{partArmGw},
	}).Stage(stage)
	aCloud := (&archi.ResourceAllocation{
		Name:                "Alloc_Alerting_CloudMaintenanceServer",
		Role:                archi.ALLOC_REALIZES,
		Rationale:           "Cloud Maintenance Server executes CMMS Predictive Triage Service for plant-wide work orders.",
		ProcessParticipants: []*process.Participant{laneAlert},
		ProcessResources:    []*process.Resource{resCmms},
		StructureSystems:    []*structure.System{sysCloudCmms},
		StructureParts:      []*structure.Part{partCloudSrv},
	}).Stage(stage)
	allocs := []*archi.ResourceAllocation{aMems, aGw, aCloud}
	cLib.ResourceAllocations = allocs

	cPcm := (&archi.DataCorrespondence{
		Name:               "Map_RawWaveform_To_PCM24",
		MappingKind:        archi.DATA_EQUIVALENT,
		TransformationRule: "Raw Vibration Waveform is framed over RS-485 DMA as 24-bit Vibration PCM Frame.",
		ProcessDatas:       []*process.Data{pDataWave},
		StructureDatas:     []*structure.Data{sDataPcm},
	}).Stage(stage)
	cFft := (&archi.DataCorrespondence{
		Name:               "Map_HarmonicFeatures_To_SparkplugB",
		MappingKind:        archi.DATA_ENCAPSULATES,
		TransformationRule: "Bearing Fault Harmonic Features are encapsulated in MQTT Sparkplug B Protobuf metrics.",
		ProcessDatas:       []*process.Data{pDataFeat},
		StructureDatas:     []*structure.Data{sDataSpb},
	}).Stage(stage)
	cWo := (&archi.DataCorrespondence{
		Name:               "Map_WorkOrder_To_ISO13374",
		MappingKind:        archi.DATA_REFINES,
		TransformationRule: "Maintenance Work-Order Alert conforms to ISO 13374 Condition Work-Order JSON schema.",
		ProcessDatas:       []*process.Data{pDataAlert},
		StructureDatas:     []*structure.Data{sDataIso},
	}).Stage(stage)
	corrs := []*archi.DataCorrespondence{cPcm, cFft, cWo}
	cLib.DataCorrespondences = corrs

	layoutArchiCorrespondenceDiagram(
		stage,
		cLib,
		"IIoT Edge Process-Structure Correspondence",
		"Traceability between shop-floor vibration analytics tasks and physical edge/cloud nodes.",
		allocs,
		corrs,
	)
}

// =============================================================================
// Example 4 (Complex 2): EUROCONTROL LARA Civil-Military Airspace Management (ASM L2 & L3)
// =============================================================================

func populateLaraSwimAirspaceMgmt(stage *archi.Stage) {
	sStage := stage.StructureStage
	pStage := stage.ProcessStage

	// 1. Structure Viewpoint: Civil-Military ATM & SWIM Infrastructure
	sLib := (&structure.Library{
		Name:                   "European Civil-Military ASM & SWIM Architecture",
		Description:            "Physical ATM/SWIM architecture linking LARA AMC servers, EUROCONTROL iNM, SWIM AMQP brokers, and CIMACT/ATC CWPs.",
		IsRootLibrary:          true,
		NbPixPerCharacter:      8.0,
		IsSystemesNodeExpanded: true,
		IsDatasNodeExpanded:    true,
	}).Stage(sStage)
	sLib.SetIsExpanded(true)

	sysLARA := (&structure.System{
		Name:        "LARA Airspace Management System",
		Description: "EUROCONTROL Local And sub-Regional Airspace Management Support System (Server + Working Positions).",
	}).Stage(sStage)
	sysSWIM := (&structure.System{
		Name:        "SWIM Yellow Profile Messaging Node",
		Description: "EUROCONTROL SWIM TI Yellow Profile AMQP 1.0 / mutual-TLS pub-sub broker.",
	}).Stage(sStage)
	sysINM := (&structure.System{
		Name:        "EUROCONTROL iNM ASM/ATFCM Engine",
		Description: "Integrated Network Manager B2B engine validating eAUP/eUUP and recalculating CDR availability.",
	}).Stage(sStage)
	sysCIMACT := (&structure.System{
		Name:        "CIMACT & ATC Tactical CWP Suite",
		Description: "Civil-Military ATM Coordination Tool and sector Controller Working Position display.",
	}).Stage(sStage)

	protoB2B := (&structure.Protocol{
		Name:        "NM B2B AIXM 5.1 TLS Service",
		Acronym:     "NM-B2B",
		Description: "EUROCONTROL NM B2B mutual-TLS web service carrying AIXM 5.1 eAUP/eUUP.",
	}).Stage(sStage)
	protoSWIM := (&structure.Protocol{
		Name:        "SWIM TI YP AMQP 1.0 / mTLS",
		Acronym:     "SWIM-AMQP",
		Description: "Real-time tactical ARES activation/release event distribution over AMQP 1.0.",
	}).Stage(sStage)
	protoHttpsWoc := (&structure.Protocol{
		Name:        "LARA WBC Rich-Client TLS",
		Acronym:     "LARA-TLS",
		Description: "Authenticated military Wing Ops Center & civil agency booking link.",
	}).Stage(sStage)
	sLib.RootProtocols = []*structure.Protocol{protoB2B, protoSWIM, protoHttpsWoc}

	sDataAresXml := (&structure.Data{
		Name:        "AIXM 5.1 AirspaceReservation Request XML",
		Acronym:     "AIXM-ARES",
		Description: "AIXM 5.1 AirspaceTimeSlice & AirspaceActivation booking request payload.",
	}).Stage(sStage)
	sDataEaupGml := (&structure.Data{
		Name:        "AIXM 5.1 eAUP / eUUP GML Dataset",
		Acronym:     "AIXM-UUP",
		Description: "Promulgated European Airspace Use Plan / Updated Airspace Use Plan GML dataset.",
	}).Stage(sStage)
	sDataFixmCdr := (&structure.Data{
		Name:        "FIXM / ATFCM CDR Rerouting Plan",
		Acronym:     "FIXM-CDR",
		Description: "Dynamic Conditional Route (CDR) availability and GAT flight plan rerouting advisories.",
	}).Stage(sStage)
	sDataSwimEvt := (&structure.Data{
		Name:        "SWIM AMQP Tactical ARES Status Event",
		Acronym:     "SWIM-ACT",
		Description: "Real-time ASM Level 3 ARES PRE-ACTIVE / ACTIVE / RELEASED event message.",
	}).Stage(sStage)
	sLib.RootDatas = []*structure.Data{sDataAresXml, sDataEaupGml, sDataFixmCdr, sDataSwimEvt}

	extMilWoc := (&structure.Part{
		Name:        "Military Wing Ops (WOC) Terminal",
		Description: "Approved Military / Civil Booking Agency LARA terminal.",
	}).Stage(sStage)
	extCrcWing := (&structure.Part{
		Name:        "CRC Air Defence Tactical Node",
		Description: "Military Control & Reporting Centre notifying OAT mission completion.",
	}).Stage(sStage)

	pLaraWocIn := (&structure.Port{Name: "WocIn", Protocol: protoHttpsWoc}).Stage(sStage)
	pLaraB2bOut := (&structure.Port{Name: "NmB2bOut", Protocol: protoB2B}).Stage(sStage)
	pLaraSwimOut := (&structure.Port{Name: "SwimPubOut", Protocol: protoSWIM}).Stage(sStage)
	partLaraSrv := (&structure.Part{
		Name:        "LARA Server & AMC Workstation",
		Description: "National AMC LARA server cluster and CIV/MIL CDM workstation.",
		Type:        sysLARA,
		Ports:       []*structure.Port{pLaraWocIn, pLaraB2bOut, pLaraSwimOut},
	}).Stage(sStage)

	pInmB2bIn := (&structure.Port{Name: "NmB2bIn", Protocol: protoB2B}).Stage(sStage)
	pInmSwimIO := (&structure.Port{Name: "InmSwimIO", Protocol: protoSWIM}).Stage(sStage)
	partInmEngine := (&structure.Part{
		Name:        "EUROCONTROL iNM Engine",
		Description: "Central European Network Manager ASM & flight plan processing engine.",
		Type:        sysINM,
		Ports:       []*structure.Port{pInmB2bIn, pInmSwimIO},
	}).Stage(sStage)

	pSwimLaraIn := (&structure.Port{Name: "LaraTopicIn", Protocol: protoSWIM}).Stage(sStage)
	pSwimInmIO := (&structure.Port{Name: "InmTopicIO", Protocol: protoSWIM}).Stage(sStage)
	pSwimAtcIO := (&structure.Port{Name: "AtcTopicIO", Protocol: protoSWIM}).Stage(sStage)
	partSwimBroker := (&structure.Part{
		Name:        "SWIM AMQP/TLS Broker",
		Description: "High-availability SWIM Yellow Profile ARES pub/sub broker.",
		Type:        sysSWIM,
		Ports:       []*structure.Port{pSwimLaraIn, pSwimInmIO, pSwimAtcIO},
	}).Stage(sStage)

	pAtcSwimIO := (&structure.Port{Name: "CwpSwimIO", Protocol: protoSWIM}).Stage(sStage)
	pAtcCrcIn := (&structure.Port{Name: "CrcTactIn", Protocol: protoHttpsWoc}).Stage(sStage)
	partCimactCwp := (&structure.Part{
		Name:        "CIMACT & ATC CWP Suite",
		Description: "Tactical FMP / ATC sector working position displaying live ARES boundaries.",
		Type:        sysCIMACT,
		Ports:       []*structure.Port{pAtcSwimIO, pAtcCrcIn},
	}).Stage(sStage)

	dfWocToLara := (&structure.DataFlow{
		Name:              "WOC ARES Booking Submission",
		Type:              structure.DataFlow_ExternalPart2Port,
		Direction:         structure.BothWays,
		StartExternalPart: extMilWoc,
		EndPort:           pLaraWocIn,
		Protocol:          protoHttpsWoc,
		Datas:             []*structure.Data{sDataAresXml},
	}).Stage(sStage)
	dfLaraToInm := (&structure.DataFlow{
		Name:      "NM B2B eAUP / eUUP Publication",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pLaraB2bOut,
		EndPort:   pInmB2bIn,
		Protocol:  protoB2B,
		Datas:     []*structure.Data{sDataEaupGml},
	}).Stage(sStage)
	dfLaraToSwim := (&structure.DataFlow{
		Name:      "LARA ARES Schedule Publish",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pLaraSwimOut,
		EndPort:   pSwimLaraIn,
		Protocol:  protoSWIM,
		Datas:     []*structure.Data{sDataSwimEvt},
	}).Stage(sStage)
	dfInmSwim := (&structure.DataFlow{
		Name:      "CDR Plan & Tactical Release Sync",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.BothWays,
		StartPort: pInmSwimIO,
		EndPort:   pSwimInmIO,
		Protocol:  protoSWIM,
		Datas:     []*structure.Data{sDataFixmCdr, sDataSwimEvt},
	}).Stage(sStage)
	dfSwimToCwp := (&structure.DataFlow{
		Name:      "Tactical ARES Activation & Early Release",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.BothWays,
		StartPort: pSwimAtcIO,
		EndPort:   pAtcSwimIO,
		Protocol:  protoSWIM,
		Datas:     []*structure.Data{sDataFixmCdr, sDataSwimEvt},
	}).Stage(sStage)
	dfCrcToCwp := (&structure.DataFlow{
		Name:              "OAT Mission Complete Handover",
		Type:              structure.DataFlow_ExternalPart2Port,
		Direction:         structure.Forward,
		StartExternalPart: extCrcWing,
		EndPort:           pAtcCrcIn,
		Protocol:          protoHttpsWoc,
		Datas:             []*structure.Data{sDataSwimEvt},
	}).Stage(sStage)
	sLib.RootDataFlows = []*structure.DataFlow{dfWocToLara, dfLaraToInm, dfLaraToSwim, dfInmSwim, dfSwimToCwp, dfCrcToCwp}

	sysAFUAInfra := (&structure.System{
		Name:          "Civil-Military AFUA / LARA ATM Infrastructure",
		Description:   "Integrated European civil-military Flexible Use of Airspace (AFUA) physical architecture.",
		SubSystemes:   []*structure.System{sysLARA, sysSWIM, sysINM, sysCIMACT},
		Parts:         []*structure.Part{partLaraSrv, partInmEngine, partSwimBroker, partCimactCwp},
		ExternalParts: []*structure.Part{extMilWoc, extCrcWing},
		DataFlows:     []*structure.DataFlow{dfWocToLara, dfLaraToInm, dfLaraToSwim, dfInmSwim, dfSwimToCwp, dfCrcToCwp},
	}).Stage(sStage)
	sysAFUAInfra.SetIsExpanded(true)
	sLib.RootSystemes = []*structure.System{sysAFUAInfra}

	sDiag := (&structure.DiagramStructure{
		Name:             "Civil-Military LARA & SWIM Physical Architecture",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1420,
		Height:           680,
		DefaultBoxWidth:  250,
		DefaultBoxHeigth: 115,
	}).Stage(sStage)
	sysAFUAInfra.DiagramStructures = []*structure.DiagramStructure{sDiag}

	sysShape := (&structure.SystemShape{Name: sysAFUAInfra.Name + "-" + sDiag.Name, System: sysAFUAInfra}).Stage(sStage)
	sysShape.SetX(255)
	sysShape.SetY(45)
	sysShape.SetWidth(910)
	sysShape.SetHeight(580)
	sDiag.System_Shapes = []*structure.SystemShape{sysShape}

	extWocShape := (&structure.ExternalPartShape{Name: extMilWoc.Name + "-" + sDiag.Name, Part: extMilWoc, TailHeigth: 180}).Stage(sStage)
	extWocShape.SetX(30)
	extWocShape.SetY(130)
	extWocShape.SetWidth(185)
	extWocShape.SetHeight(74)
	extCrcShape := (&structure.ExternalPartShape{Name: extCrcWing.Name + "-" + sDiag.Name, Part: extCrcWing, TailHeigth: 180}).Stage(sStage)
	extCrcShape.SetX(1205)
	extCrcShape.SetY(380)
	extCrcShape.SetWidth(185)
	extCrcShape.SetHeight(74)
	sDiag.ExternalPart_Shapes = []*structure.ExternalPartShape{extWocShape, extCrcShape}

	mkPart := func(pt *structure.Part, x, y, w, h float64) *structure.PartShape {
		ps := (&structure.PartShape{Name: pt.Name + "-" + sDiag.Name, Part: pt}).Stage(sStage)
		ps.SetX(x)
		ps.SetY(y)
		ps.SetWidth(w)
		ps.SetHeight(h)
		return ps
	}
	psLara := mkPart(partLaraSrv, 310, 120, 265, 125)
	psInm := mkPart(partInmEngine, 835, 120, 265, 125)
	psSwim := mkPart(partSwimBroker, 310, 395, 265, 125)
	psCwp := mkPart(partCimactCwp, 835, 395, 265, 125)
	sDiag.Part_Shapes = []*structure.PartShape{psLara, psInm, psSwim, psCwp}

	mkPort := func(port *structure.Port, parent *structure.PartShape, x, y float64) *structure.PortShape {
		pps := (&structure.PortShape{Name: port.Name + "-" + sDiag.Name, Port: port, ParentPartShape: parent}).Stage(sStage)
		pps.SetX(x)
		pps.SetY(y)
		pps.SetWidth(16)
		pps.SetHeight(16)
		return pps
	}
	sDiag.Port_Shapes = []*structure.PortShape{
		mkPort(pLaraWocIn, psLara, 302, 175),
		mkPort(pLaraB2bOut, psLara, 567, 175),
		mkPort(pLaraSwimOut, psLara, 435, 237),
		mkPort(pInmB2bIn, psInm, 827, 175),
		mkPort(pInmSwimIO, psInm, 960, 237),
		mkPort(pSwimLaraIn, psSwim, 435, 387),
		mkPort(pSwimInmIO, psSwim, 567, 425),
		mkPort(pSwimAtcIO, psSwim, 567, 475),
		mkPort(pAtcSwimIO, psCwp, 827, 455),
		mkPort(pAtcCrcIn, psCwp, 1092, 435),
	}

	mkSDF := func(df *structure.DataFlow, startOri, endOri structure.OrientationType) *structure.DataFlowShape {
		dfs := (&structure.DataFlowShape{Name: df.Name, DataFlow: df, IsOrthogonal: true}).Stage(sStage)
		dfs.SetStartOrientation(startOri)
		dfs.SetEndOrientation(endOri)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(0.5)
		for _, d := range df.Datas {
			ds := (&structure.DataShape{Name: d.Name, Data: d, DataFlow: df, DataFlowShape: dfs}).Stage(sStage)
			ds.SetWidth(180)
			sDiag.Data_Shapes = append(sDiag.Data_Shapes, ds)
		}
		return dfs
	}
	sDiag.DataFlow_Shapes = []*structure.DataFlowShape{
		mkSDF(dfWocToLara, structure.ORIENTATION_HORIZONTAL, structure.ORIENTATION_HORIZONTAL),
		mkSDF(dfLaraToInm, structure.ORIENTATION_HORIZONTAL, structure.ORIENTATION_HORIZONTAL),
		mkSDF(dfLaraToSwim, structure.ORIENTATION_VERTICAL, structure.ORIENTATION_VERTICAL),
		mkSDF(dfInmSwim, structure.ORIENTATION_VERTICAL, structure.ORIENTATION_HORIZONTAL),
		mkSDF(dfSwimToCwp, structure.ORIENTATION_HORIZONTAL, structure.ORIENTATION_HORIZONTAL),
		mkSDF(dfCrcToCwp, structure.ORIENTATION_HORIZONTAL, structure.ORIENTATION_HORIZONTAL),
	}

	// 2. Process Viewpoint: LARA ASM Level 2 & Level 3 Civil-Military Process
	pLib := (&process.Library{
		Name:                    "European Sky AFUA / LARA Operations Library",
		Description:             "Pre-tactical (ASM Level 2) and real-time tactical (ASM Level 3) civil-military airspace management.",
		IsRootLibrary:           true,
		NbPixPerCharacter:       8.0,
		IsProcessesNodeExpanded: true,
		IsResourcesNodeExpanded: true,
		IsDatasNodeExpanded:     true,
	}).Stage(pStage)
	pLib.SetIsExpanded(true)

	resLaraWbc := (&process.Resource{
		Name:        "LARA Server & WBC Client",
		Acronym:     "LARA-WBC",
		Description: "AMC conflict detection, CDM negotiation, and ARES allocation workbench.",
	}).Stage(pStage)
	resSwimAres := (&process.Resource{
		Name:        "SWIM ARES Publication Service",
		Acronym:     "SWIM-ARES",
		Description: "SWIM Yellow Profile AIXM 5.1 ARES notification service.",
	}).Stage(pStage)
	resInmB2b := (&process.Resource{
		Name:        "EUROCONTROL iNM B2B Service",
		Acronym:     "iNM-B2B",
		Description: "European eAUP/eUUP validation and dynamic CDR routing engine.",
	}).Stage(pStage)
	resCimact := (&process.Resource{
		Name:        "CIMACT / Sector CWP Display",
		Acronym:     "CIMACT",
		Description: "Real-time civil-military airspace activation & traffic display.",
	}).Stage(pStage)
	pLib.RootResources = []*process.Resource{resLaraWbc, resSwimAres, resInmB2b, resCimact}

	pDataBooking := (&process.Data{
		Name:        "ARES Booking & CDM Proposal",
		Acronym:     "ARES-REQ",
		Description: "Military/civil airspace reservation request and CDM de-confliction terms.",
	}).Stage(pStage)
	pDataEaup := (&process.Data{
		Name:        "AIXM 5.1 eAUP / eUUP",
		Acronym:     "eAUP-eUUP",
		Description: "Consolidated daily & rolling European Airspace Use Plan.",
	}).Stage(pStage)
	pDataCdr := (&process.Data{
		Name:        "CDR & GAT Rerouting Plan",
		Acronym:     "CDR-PLAN",
		Description: "Updated Conditional Route availability and civil flight plan reroutings.",
	}).Stage(pStage)
	pDataRelease := (&process.Data{
		Name:        "Real-Time Tactical ARES Release",
		Acronym:     "ARES-REL",
		Description: "Immediate D-0 tactical activation and early release to civil GAT.",
	}).Stage(pStage)
	pLib.RootDatas = []*process.Data{pDataBooking, pDataEaup, pDataCdr, pDataRelease}

	extAgency := (&process.ExternalParticipant{Name: "Approved Agency (MIL WOC / CIV)"}).Stage(pStage)
	extMilCrc := (&process.ExternalParticipant{Name: "Military Tactical Control (CRC)"}).Stage(pStage)

	laneAMC := (&process.Participant{
		Name: "Joint CIV/MIL AMC Cell",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "National Airspace Management Cell executing ASM Level 2 CDM and eAUP/eUUP publication.",
			Resources:   []*process.Resource{resLaraWbc, resSwimAres},
		},
	}).Stage(pStage)
	laneNM := (&process.Participant{
		Name: "EUROCONTROL Network Manager",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Pan-European eAUP/eUUP validation, CDR opening, and GAT flight plan optimization.",
			Resources:   []*process.Resource{resInmB2b},
		},
	}).Stage(pStage)
	laneATC := (&process.Participant{
		Name: "Civil ATC & FMP Tactical Ops",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "ASM Level 3 sector configuration, tactical ARES segregation, and early release.",
			Resources:   []*process.Resource{resCimact},
		},
	}).Stage(pStage)

	tAmcCollect := (&process.Task{
		Name:        "Collect ARES Bookings & Negotiate CDM",
		Description: "Ingest D-1 WOC requests, detect volume overlaps, and de-conflict civil/military priorities.",
	}).Stage(pStage)
	tAmcPublish := (&process.Task{
		Name:        "Allocate ARES & Publish eAUP / eUUP",
		Description: "Finalize ARES schedule and promulgate AIXM 5.1 eAUP (14:00 UTC) and rolling eUUPs.",
	}).Stage(pStage)
	laneAMC.Tasks = []*process.Task{tAmcCollect, tAmcPublish}

	tNmValidate := (&process.Task{
		Name:        "Validate eAUP/eUUP & Update CDRs",
		Description: "Verify AIXM 5.1 consistency and open/close Conditional Routes for GAT flight plans.",
	}).Stage(pStage)
	tNmRelease := (&process.Task{
		Name:        "Recalculate Network Trajectories on Release",
		Description: "Offer short-notice direct routings across newly released military airspace.",
	}).Stage(pStage)
	laneNM.Tasks = []*process.Task{tNmValidate, tNmRelease}

	tAtcActivate := (&process.Task{
		Name:        "Activate ARES & Segregate GAT / OAT",
		Description: "Configure sector plan, display active ARES on CWP, and clear military OAT entry.",
	}).Stage(pStage)
	tAtcEarlyRel := (&process.Task{
		Name:        "Early-Release Airspace via SWIM",
		Description: "Upon CRC mission complete, immediately release ARES back to civil GAT traffic.",
	}).Stage(pStage)
	laneATC.Tasks = []*process.Task{tAtcActivate, tAtcEarlyRel}

	cfAmc := (&process.ControlFlow{
		Name:  `"Collect ARES Bookings & Negotiate CDM" to "Allocate ARES & Publish eAUP / eUUP"`,
		Start: tAmcCollect,
		End:   tAmcPublish,
	}).Stage(pStage)
	cfAtc := (&process.ControlFlow{
		Name:  `"Activate ARES & Segregate GAT / OAT" to "Early-Release Airspace via SWIM"`,
		Start: tAtcActivate,
		End:   tAtcEarlyRel,
	}).Stage(pStage)

	pDfBooking := (&process.DataFlow{
		Name:             "WOC ARES Booking & CDM",
		Type:             process.DataFlow_ExternalParticipant2Task,
		StartParticipant: extAgency,
		EndTask:          tAmcCollect,
		Datas:            []*process.Data{pDataBooking},
	}).Stage(pStage)
	pDfEaup := (&process.DataFlow{
		Name:      "Promulgate AIXM 5.1 eAUP / eUUP",
		Type:      process.DataFlow_Task2Task,
		StartTask: tAmcPublish,
		EndTask:   tNmValidate,
		Datas:     []*process.Data{pDataEaup},
	}).Stage(pStage)
	pDfCdr := (&process.DataFlow{
		Name:      "CDR & Sector Plan to ATC/FMP",
		Type:      process.DataFlow_Task2Task,
		StartTask: tNmValidate,
		EndTask:   tAtcActivate,
		Datas:     []*process.Data{pDataCdr},
	}).Stage(pStage)
	pDfOatDone := (&process.DataFlow{
		Name:             "CRC OAT Mission Complete",
		Type:             process.DataFlow_ExternalParticipant2Task,
		StartParticipant: extMilCrc,
		EndTask:          tAtcEarlyRel,
		Datas:            []*process.Data{pDataRelease},
	}).Stage(pStage)
	pDfSwimRel := (&process.DataFlow{
		Name:      "SWIM Real-Time Tactical Release",
		Type:      process.DataFlow_Task2Task,
		StartTask: tAtcEarlyRel,
		EndTask:   tNmRelease,
		Datas:     []*process.Data{pDataRelease},
	}).Stage(pStage)
	pLib.RootDataFlows = []*process.DataFlow{pDfBooking, pDfEaup, pDfCdr, pDfOatDone, pDfSwimRel}

	procLara := (&process.Process{
		Name:                 "LARA Civil-Military Airspace Management (ASM L2 & L3)",
		Description:          "End-to-end Advanced Flexible Use of Airspace (AFUA) lifecycle across AMC, Network Manager, and Tactical ATC.",
		Participants:         []*process.Participant{laneAMC, laneNM, laneATC},
		ExternalParticipants: []*process.ExternalParticipant{extAgency, extMilCrc},
		DataFlows:            []*process.DataFlow{pDfBooking, pDfEaup, pDfCdr, pDfOatDone, pDfSwimRel},
	}).Stage(pStage)
	procLara.SetIsExpanded(true)
	pLib.RootProcesses = []*process.Process{procLara}

	pDiag := (&process.DiagramProcess{
		Name:             "LARA ASM Level 2 & 3 Operational Workflow",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1440,
		Height:           680,
		DefaultBoxWidth:  215,
		DefaultBoxHeigth: 76,
	}).Stage(pStage)
	procLara.DiagramProcesss = []*process.DiagramProcess{pDiag}

	procShape := (&process.ProcessShape{Name: procLara.Name + "-" + pDiag.Name, Process: procLara}).Stage(pStage)
	procShape.SetX(225)
	procShape.SetY(45)
	procShape.SetWidth(970)
	procShape.SetHeight(580)
	pDiag.Process_Shapes = []*process.ProcessShape{procShape}

	extAgShape := (&process.ExternalParticipantShape{Name: extAgency.Name + "-" + pDiag.Name, ExternalParticipant: extAgency, TailHeigth: 240}).Stage(pStage)
	extAgShape.SetX(25)
	extAgShape.SetY(150)
	extAgShape.SetWidth(165)
	extAgShape.SetHeight(68)
	extCrcPShape := (&process.ExternalParticipantShape{Name: extMilCrc.Name + "-" + pDiag.Name, ExternalParticipant: extMilCrc, TailHeigth: 240}).Stage(pStage)
	extCrcPShape.SetX(1235)
	extCrcPShape.SetY(360)
	extCrcPShape.SetWidth(165)
	extCrcPShape.SetHeight(68)
	pDiag.ExternalParticipant_Shapes = []*process.ExternalParticipantShape{extAgShape, extCrcPShape}

	pDiag.Participant_Shapes = []*process.ParticipantShape{
		(&process.ParticipantShape{Name: laneAMC.Name + "-" + pDiag.Name, Participant: laneAMC, WidthWeight: 1.0}).Stage(pStage),
		(&process.ParticipantShape{Name: laneNM.Name + "-" + pDiag.Name, Participant: laneNM, WidthWeight: 1.0}).Stage(pStage),
		(&process.ParticipantShape{Name: laneATC.Name + "-" + pDiag.Name, Participant: laneATC, WidthWeight: 1.0}).Stage(pStage),
	}
	pDiag.AllocatedResourceShapes = []*process.AllocatedResourceShape{
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-AMC-LARA", Participant: laneAMC, Resource: resLaraWbc}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-AMC-SWIM", Participant: laneAMC, Resource: resSwimAres}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-NM-iNM", Participant: laneNM, Resource: resInmB2b}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-ATC-CIMACT", Participant: laneATC, Resource: resCimact}).Stage(pStage),
	}

	mkTask := func(t *process.Task, x, y float64) *process.TaskShape {
		ts := (&process.TaskShape{Name: t.Name + "-" + pDiag.Name, Task: t, IsNameDisplayed: true}).Stage(pStage)
		ts.SetX(x)
		ts.SetY(y)
		ts.SetWidth(225)
		ts.SetHeight(78)
		return ts
	}
	pDiag.Task_Shapes = []*process.TaskShape{
		mkTask(tAmcCollect, 275, 210),
		mkTask(tAmcPublish, 275, 365),
		mkTask(tNmValidate, 595, 260),
		mkTask(tNmRelease, 595, 485),
		mkTask(tAtcActivate, 915, 295),
		mkTask(tAtcEarlyRel, 915, 465),
	}

	mkCF := func(cf *process.ControlFlow) *process.ControlFlowShape {
		cfs := (&process.ControlFlowShape{Name: cf.Name, ControlFlow: cf}).Stage(pStage)
		cfs.SetStartOrientation(process.ORIENTATION_VERTICAL)
		cfs.SetEndOrientation(process.ORIENTATION_VERTICAL)
		cfs.SetStartRatio(0.5)
		cfs.SetEndRatio(0.5)
		cfs.SetCornerOffsetRatio(1.2)
		cfs.Stroke = "#333333"
		cfs.StrokeWidth = 1.5
		cfs.StrokeOpacity = 1.0
		return cfs
	}
	pDiag.ControlFlow_Shapes = []*process.ControlFlowShape{mkCF(cfAmc), mkCF(cfAtc)}

	mkPDF := func(df *process.DataFlow) *process.DataFlowShape {
		dfs := (&process.DataFlowShape{Name: df.Name, DataFlow: df}).Stage(pStage)
		dfs.SetStartOrientation(process.ORIENTATION_HORIZONTAL)
		dfs.SetEndOrientation(process.ORIENTATION_VERTICAL)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(1.3)
		for _, d := range df.Datas {
			ds := (&process.DataShape{Name: d.Name + "-" + df.Name, Data: d, DataFlow: df}).Stage(pStage)
			ds.SetWidth(180)
			pDiag.Data_Shapes = append(pDiag.Data_Shapes, ds)
		}
		return dfs
	}
	pDiag.DataFlow_Shapes = []*process.DataFlowShape{
		mkPDF(pDfBooking),
		mkPDF(pDfEaup),
		mkPDF(pDfCdr),
		mkPDF(pDfOatDone),
		mkPDF(pDfSwimRel),
	}

	// 3. Archi Correspondences
	cLib := (&archi.Library{
		Name:                              "LARA Civil-Military ASM Correspondence",
		Description:                       "ISO/IEC/IEEE 42010 correspondence model allocating EUROCONTROL LARA ASM Level 2 & 3 operations to ATM/SWIM infrastructure.",
		IsRootLibrary:                     true,
		NbPixPerCharacter:                 8.0,
		IsDiagramsNodeExpanded:            true,
		IsResourceAllocationsNodeExpanded: true,
		IsDataCorrespondencesNodeExpanded: true,
	}).Stage(stage)
	cLib.SetIsExpanded(true)

	aLara := (&archi.ResourceAllocation{
		Name:                "Alloc_AMC_LARA_Workstation",
		Role:                archi.ALLOC_REALIZES,
		Rationale:           "LARA Server & AMC Workstation hosts LARA WBC software realizing Joint CIV/MIL AMC pre-tactical CDM.",
		ProcessParticipants: []*process.Participant{laneAMC},
		ProcessResources:    []*process.Resource{resLaraWbc},
		StructureSystems:    []*structure.System{sysLARA},
		StructureParts:      []*structure.Part{partLaraSrv},
	}).Stage(stage)
	aSwim := (&archi.ResourceAllocation{
		Name:                "Alloc_SWIM_YellowProfile_Broker",
		Role:                archi.ALLOC_INTERFACES,
		Rationale:           "SWIM AMQP/TLS Broker realizes SWIM ARES pub/sub event distribution across AMC, NM, and ATC CWPs.",
		ProcessParticipants: []*process.Participant{laneAMC, laneATC},
		ProcessResources:    []*process.Resource{resSwimAres},
		StructureSystems:    []*structure.System{sysSWIM},
		StructureParts:      []*structure.Part{partSwimBroker},
	}).Stage(stage)
	aInm := (&archi.ResourceAllocation{
		Name:                "Alloc_NetworkManager_iNM",
		Role:                archi.ALLOC_REALIZES,
		Rationale:           "EUROCONTROL iNM Engine realizes pan-European eAUP/eUUP validation and dynamic CDR availability.",
		ProcessParticipants: []*process.Participant{laneNM},
		ProcessResources:    []*process.Resource{resInmB2b},
		StructureSystems:    []*structure.System{sysINM},
		StructureParts:      []*structure.Part{partInmEngine},
	}).Stage(stage)
	aCwp := (&archi.ResourceAllocation{
		Name:                "Alloc_TacticalATC_CIMACT_CWP",
		Role:                archi.ALLOC_HOSTS,
		Rationale:           "CIMACT & ATC CWP Suite hosts real-time ARES boundaries and early-release triggers for Civil ATC & FMP.",
		ProcessParticipants: []*process.Participant{laneATC},
		ProcessResources:    []*process.Resource{resCimact},
		StructureSystems:    []*structure.System{sysCIMACT},
		StructureParts:      []*structure.Part{partCimactCwp},
	}).Stage(stage)
	aOverall := (&archi.ResourceAllocation{
		Name:                "Alloc_AFUA_EndToEnd_Enterprise",
		Role:                archi.ALLOC_OPERATES,
		Rationale:           "Civil-Military AFUA / LARA ATM Infrastructure operates all ASM Level 2 & Level 3 swimlanes.",
		ProcessParticipants: []*process.Participant{laneAMC, laneNM, laneATC},
		StructureSystems:    []*structure.System{sysAFUAInfra},
	}).Stage(stage)
	allocs := []*archi.ResourceAllocation{aLara, aSwim, aInm, aCwp, aOverall}
	cLib.ResourceAllocations = allocs

	cAres := (&archi.DataCorrespondence{
		Name:               "Map_ARESBooking_To_AIXM51Activation",
		MappingKind:        archi.DATA_REFINES,
		TransformationRule: "Operational ARES Booking & CDM Proposal refines into AIXM 5.1 AirspaceReservation Request XML.",
		ProcessDatas:       []*process.Data{pDataBooking},
		StructureDatas:     []*structure.Data{sDataAresXml},
	}).Stage(stage)
	cEaup := (&archi.DataCorrespondence{
		Name:               "Map_eAUP_eUUP_To_AIXM51GML",
		MappingKind:        archi.DATA_EQUIVALENT,
		TransformationRule: "Operational AIXM 5.1 eAUP / eUUP corresponds 1-to-1 to NM B2B AIXM 5.1 eAUP/eUUP GML Dataset.",
		ProcessDatas:       []*process.Data{pDataEaup},
		StructureDatas:     []*structure.Data{sDataEaupGml},
	}).Stage(stage)
	cCdr := (&archi.DataCorrespondence{
		Name:               "Map_CDRRouting_To_FIXMPayload",
		MappingKind:        archi.DATA_REFINES,
		TransformationRule: "CDR & GAT Rerouting Plan refines into FIXM / ATFCM CDR Rerouting Plan payloads.",
		ProcessDatas:       []*process.Data{pDataCdr},
		StructureDatas:     []*structure.Data{sDataFixmCdr},
	}).Stage(stage)
	cRel := (&archi.DataCorrespondence{
		Name:               "Map_TacticalRelease_To_SWIMAmqpEvent",
		MappingKind:        archi.DATA_ENCAPSULATES,
		TransformationRule: "Real-Time Tactical ARES Release is encapsulated in SWIM AMQP Tactical ARES Status Event messages.",
		ProcessDatas:       []*process.Data{pDataRelease},
		StructureDatas:     []*structure.Data{sDataSwimEvt},
	}).Stage(stage)
	corrs := []*archi.DataCorrespondence{cAres, cEaup, cCdr, cRel}
	cLib.DataCorrespondences = corrs

	layoutArchiCorrespondenceDiagram(
		stage,
		cLib,
		"LARA Civil-Military Process-Structure Correspondence",
		"Complete AFUA ASM Level 2 & Level 3 traceability across LARA, EUROCONTROL iNM, SWIM, and CIMACT.",
		allocs,
		corrs,
	)
}

// =============================================================================
// Example 5 (Complex 3): Commercial Aircraft Closed-Loop Fly-By-Wire Flight Control
// =============================================================================

func populateFlyByWireFCSArchi(stage *archi.Stage) {
	sStage := stage.StructureStage
	pStage := stage.ProcessStage

	// 1. Structure Viewpoint: FBW Avionics & Actuation Hardware Architecture
	sLib := (&structure.Library{
		Name:                   "Fly-By-Wire Avionics & Actuation Structure Library",
		Description:            "DAL-A dissimilar redundant avionics & electro-hydrostatic actuation architecture (ARP4754A).",
		IsRootLibrary:          true,
		NbPixPerCharacter:      8.0,
		IsSystemesNodeExpanded: true,
		IsDatasNodeExpanded:    true,
	}).Stage(sStage)
	sLib.SetIsExpanded(true)

	sysADIRU := (&structure.System{
		Name:        "Triplex ADIRU Sensor Subsystem",
		Description: "Three independent Air Data & Inertial Reference Units (ring-laser gyros + pitot-static).",
	}).Stage(sStage)
	sysAFDX := (&structure.System{
		Name:        "Dual-Redundant AFDX Switch Fabric",
		Description: "ARINC 664 Part 7 deterministic switched Ethernet avionics backbone (Networks A & B).",
	}).Stage(sStage)
	sysPRIM := (&structure.System{
		Name:        "Primary Flight Control Computer Subsystem",
		Description: "COM/MON dissimilar DAL-A flight control computer executing C*/Nz Normal Law.",
	}).Stage(sStage)
	sysSEC := (&structure.System{
		Name:        "Secondary Flight Control Computer Subsystem",
		Description: "Dissimilar hardware/software backup computer executing Direct/Alternate Law.",
	}).Stage(sStage)
	sysEHA := (&structure.System{
		Name:        "Electro-Hydrostatic Actuation Subsystem",
		Description: "Power-by-wire Actuator Control Electronics (ACE) and EHA ram with LVDT feedback.",
	}).Stage(sStage)

	protoA429 := (&structure.Protocol{
		Name:        "ARINC 429 High-Speed Bus",
		Acronym:     "A429",
		Description: "100 kbps point-to-point shielded twisted-pair avionics bus.",
	}).Stage(sStage)
	protoAFDX := (&structure.Protocol{
		Name:        "ARINC 664 Part 7 AFDX Virtual Link",
		Acronym:     "AFDX",
		Description: "Bandwidth-allocated deterministic Virtual Link (BAG = 2 ms, jitter < 500 us).",
	}).Stage(sStage)
	protoCAN := (&structure.Protocol{
		Name:        "CAN Aerospace Servo Bus",
		Acronym:     "CAN-AERO",
		Description: "Deterministic actuator command & LVDT position feedback fieldbus.",
	}).Stage(sStage)
	sLib.RootProtocols = []*structure.Protocol{protoA429, protoAFDX, protoCAN}

	sDataA429Stick := (&structure.Data{
		Name:        "ARINC 429 Pilot Inceptor Word",
		Acronym:     "A429-INCP",
		Description: "32-bit BNR ARINC 429 sidestick pitch/roll and rudder pedal RVDT words.",
	}).Stage(sStage)
	sDataAfdxIrs := (&structure.Data{
		Name:        "AFDX VL Air/Inertial State Frame",
		Acronym:     "AFDX-ADIRU",
		Description: "Redundant ADIRU 1/2/3 Mach, AoA, body rates (p,q,r), and load factors (Nx,Ny,Nz).",
	}).Stage(sStage)
	sDataAfdxSurf := (&structure.Data{
		Name:        "AFDX VL Surface Deflection Command",
		Acronym:     "AFDX-CMD",
		Description: "COM/MON validated elevator, aileron, and rudder hinge deflection command frame.",
	}).Stage(sStage)
	sDataCanLvdt := (&structure.Data{
		Name:        "CAN Demodulated LVDT Ram Position",
		Acronym:     "LVDT-POS",
		Description: "Closed-loop actuator ram stroke and hinge position feedback.",
	}).Stage(sStage)
	sLib.RootDatas = []*structure.Data{sDataA429Stick, sDataAfdxIrs, sDataAfdxSurf, sDataCanLvdt}

	extInceptors := (&structure.Part{
		Name:        "Cockpit Sidestick & Pedal RVDTs",
		Description: "Captain & First Officer passive inductive inceptor transducers.",
	}).Stage(sStage)
	extSurfaces := (&structure.Part{
		Name:        "Elevator, Aileron & Rudder Surfaces",
		Description: "Primary aerodynamic flight control surfaces.",
	}).Stage(sStage)

	pAdiruOut := (&structure.Port{Name: "AfdxSensorOut", Protocol: protoAFDX}).Stage(sStage)
	partADIRU := (&structure.Part{
		Name:        "Triple ADIRU Units",
		Description: "ADIRU 1, 2, and 3 air/inertial reference units.",
		Type:        sysADIRU,
		Ports:       []*structure.Port{pAdiruOut},
	}).Stage(sStage)

	pSwAdiruIn := (&structure.Port{Name: "VlSensorIn", Protocol: protoAFDX}).Stage(sStage)
	pSwPrimIO := (&structure.Port{Name: "VlPrimIO", Protocol: protoAFDX}).Stage(sStage)
	pSwSecIO := (&structure.Port{Name: "VlSecIO", Protocol: protoAFDX}).Stage(sStage)
	pSwEhaOut := (&structure.Port{Name: "VlAceOut", Protocol: protoAFDX}).Stage(sStage)
	partAFDX := (&structure.Part{
		Name:        "AFDX Avionics Switch Fabric",
		Description: "Dual-redundant A/B deterministic AFDX core switches.",
		Type:        sysAFDX,
		Ports:       []*structure.Port{pSwAdiruIn, pSwPrimIO, pSwSecIO, pSwEhaOut},
	}).Stage(sStage)

	pPrimStickIn := (&structure.Port{Name: "A429StickIn", Protocol: protoA429}).Stage(sStage)
	pPrimAfdxIO := (&structure.Port{Name: "PrimAfdxIO", Protocol: protoAFDX}).Stage(sStage)
	partPRIM := (&structure.Part{
		Name:        "Primary FCC (PRIM 1-3)",
		Description: "Triplex COM/MON Primary Flight Control Computers.",
		Type:        sysPRIM,
		Ports:       []*structure.Port{pPrimStickIn, pPrimAfdxIO},
	}).Stage(sStage)

	pSecAfdxIO := (&structure.Port{Name: "SecAfdxIO", Protocol: protoAFDX}).Stage(sStage)
	partSEC := (&structure.Part{
		Name:        "Secondary FCC (SEC 1-2)",
		Description: "Dissimilar Secondary Flight Control Computers (hot standby & reconfiguration).",
		Type:        sysSEC,
		Ports:       []*structure.Port{pSecAfdxIO},
	}).Stage(sStage)

	pEhaAfdxIn := (&structure.Port{Name: "AceAfdxIn", Protocol: protoAFDX}).Stage(sStage)
	pEhaSurfIO := (&structure.Port{Name: "RamHingeIO", Protocol: protoCAN}).Stage(sStage)
	partEHA := (&structure.Part{
		Name:        "ACE & Electro-Hydrostatic Actuators",
		Description: "Actuator Control Electronics and local hydraulic pump EHA units.",
		Type:        sysEHA,
		Ports:       []*structure.Port{pEhaAfdxIn, pEhaSurfIO},
	}).Stage(sStage)

	dfStickToPrim := (&structure.DataFlow{
		Name:              "ARINC 429 Pilot Demand",
		Type:              structure.DataFlow_ExternalPart2Port,
		Direction:         structure.Forward,
		StartExternalPart: extInceptors,
		EndPort:           pPrimStickIn,
		Protocol:          protoA429,
		Datas:             []*structure.Data{sDataA429Stick},
	}).Stage(sStage)
	dfAdiruToSw := (&structure.DataFlow{
		Name:      "Triplex ADIRU State VL",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pAdiruOut,
		EndPort:   pSwAdiruIn,
		Protocol:  protoAFDX,
		Datas:     []*structure.Data{sDataAfdxIrs},
	}).Stage(sStage)
	dfSwToPrim := (&structure.DataFlow{
		Name:      "PRIM Sensor & Surface Command VL",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.BothWays,
		StartPort: pSwPrimIO,
		EndPort:   pPrimAfdxIO,
		Protocol:  protoAFDX,
		Datas:     []*structure.Data{sDataAfdxIrs, sDataAfdxSurf},
	}).Stage(sStage)
	dfSwToSec := (&structure.DataFlow{
		Name:      "SEC Hot-Standby Cross-Monitor VL",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.BothWays,
		StartPort: pSwSecIO,
		EndPort:   pSecAfdxIO,
		Protocol:  protoAFDX,
		Datas:     []*structure.Data{sDataAfdxIrs, sDataAfdxSurf},
	}).Stage(sStage)
	dfSwToEha := (&structure.DataFlow{
		Name:      "Validated Deflection Order VL",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pSwEhaOut,
		EndPort:   pEhaAfdxIn,
		Protocol:  protoAFDX,
		Datas:     []*structure.Data{sDataAfdxSurf},
	}).Stage(sStage)
	dfEhaToSurf := (&structure.DataFlow{
		Name:            "Hinge Force & LVDT Feedback",
		Type:            structure.DataFlow_Port2ExternalPart,
		Direction:       structure.BothWays,
		StartPort:       pEhaSurfIO,
		EndExternalPart: extSurfaces,
		Protocol:        protoCAN,
		Datas:           []*structure.Data{sDataCanLvdt},
	}).Stage(sStage)
	sLib.RootDataFlows = []*structure.DataFlow{dfStickToPrim, dfAdiruToSw, dfSwToPrim, dfSwToSec, dfSwToEha, dfEhaToSurf}

	sysFBW := (&structure.System{
		Name:          "Fly-By-Wire Primary Flight Control System",
		Description:   "Commercial transport aircraft DAL-A closed-loop Fly-By-Wire flight control architecture.",
		SubSystemes:   []*structure.System{sysADIRU, sysAFDX, sysPRIM, sysSEC, sysEHA},
		Parts:         []*structure.Part{partADIRU, partAFDX, partPRIM, partSEC, partEHA},
		ExternalParts: []*structure.Part{extInceptors, extSurfaces},
		DataFlows:     []*structure.DataFlow{dfStickToPrim, dfAdiruToSw, dfSwToPrim, dfSwToSec, dfSwToEha, dfEhaToSurf},
	}).Stage(sStage)
	sysFBW.SetIsExpanded(true)
	sLib.RootSystemes = []*structure.System{sysFBW}

	sDiag := (&structure.DiagramStructure{
		Name:             "FBW Avionics & Actuation Hardware Architecture",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1480,
		Height:           720,
		DefaultBoxWidth:  240,
		DefaultBoxHeigth: 110,
	}).Stage(sStage)
	sysFBW.DiagramStructures = []*structure.DiagramStructure{sDiag}

	sysShape := (&structure.SystemShape{Name: sysFBW.Name + "-" + sDiag.Name, System: sysFBW}).Stage(sStage)
	sysShape.SetX(255)
	sysShape.SetY(45)
	sysShape.SetWidth(970)
	sysShape.SetHeight(620)
	sDiag.System_Shapes = []*structure.SystemShape{sysShape}

	extStickShape := (&structure.ExternalPartShape{Name: extInceptors.Name + "-" + sDiag.Name, Part: extInceptors, TailHeigth: 180}).Stage(sStage)
	extStickShape.SetX(30)
	extStickShape.SetY(140)
	extStickShape.SetWidth(185)
	extStickShape.SetHeight(74)
	extSurfShape := (&structure.ExternalPartShape{Name: extSurfaces.Name + "-" + sDiag.Name, Part: extSurfaces, TailHeigth: 180}).Stage(sStage)
	extSurfShape.SetX(1260)
	extSurfShape.SetY(310)
	extSurfShape.SetWidth(185)
	extSurfShape.SetHeight(74)
	sDiag.ExternalPart_Shapes = []*structure.ExternalPartShape{extStickShape, extSurfShape}

	mkPart := func(pt *structure.Part, x, y, w, h float64) *structure.PartShape {
		ps := (&structure.PartShape{Name: pt.Name + "-" + sDiag.Name, Part: pt}).Stage(sStage)
		ps.SetX(x)
		ps.SetY(y)
		ps.SetWidth(w)
		ps.SetHeight(h)
		return ps
	}
	psPrim := mkPart(partPRIM, 305, 115, 250, 115)
	psAdiru := mkPart(partADIRU, 305, 450, 250, 115)
	psAfdx := mkPart(partAFDX, 625, 280, 240, 130)
	psSec := mkPart(partSEC, 930, 115, 250, 115)
	psEha := mkPart(partEHA, 930, 315, 255, 125)
	sDiag.Part_Shapes = []*structure.PartShape{psPrim, psAdiru, psAfdx, psSec, psEha}

	mkPort := func(port *structure.Port, parent *structure.PartShape, x, y float64) *structure.PortShape {
		pps := (&structure.PortShape{Name: port.Name + "-" + sDiag.Name, Port: port, ParentPartShape: parent}).Stage(sStage)
		pps.SetX(x)
		pps.SetY(y)
		pps.SetWidth(16)
		pps.SetHeight(16)
		return pps
	}
	sDiag.Port_Shapes = []*structure.PortShape{
		mkPort(pPrimStickIn, psPrim, 297, 165),
		mkPort(pPrimAfdxIO, psPrim, 547, 185),
		mkPort(pAdiruOut, psAdiru, 547, 500),
		mkPort(pSwAdiruIn, psAfdx, 617, 375),
		mkPort(pSwPrimIO, psAfdx, 617, 315),
		mkPort(pSwSecIO, psAfdx, 740, 272),
		mkPort(pSwEhaOut, psAfdx, 857, 355),
		mkPort(pSecAfdxIO, psSec, 922, 175),
		mkPort(pEhaAfdxIn, psEha, 922, 365),
		mkPort(pEhaSurfIO, psEha, 1177, 365),
	}

	mkSDF := func(df *structure.DataFlow) *structure.DataFlowShape {
		dfs := (&structure.DataFlowShape{Name: df.Name, DataFlow: df, IsOrthogonal: true}).Stage(sStage)
		dfs.SetStartOrientation(structure.ORIENTATION_HORIZONTAL)
		dfs.SetEndOrientation(structure.ORIENTATION_HORIZONTAL)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(0.5)
		for _, d := range df.Datas {
			ds := (&structure.DataShape{Name: d.Name + "-" + df.Name, Data: d, DataFlow: df, DataFlowShape: dfs}).Stage(sStage)
			ds.SetWidth(180)
			sDiag.Data_Shapes = append(sDiag.Data_Shapes, ds)
		}
		return dfs
	}
	sDiag.DataFlow_Shapes = []*structure.DataFlowShape{
		mkSDF(dfStickToPrim),
		mkSDF(dfAdiruToSw),
		mkSDF(dfSwToPrim),
		mkSDF(dfSwToSec),
		mkSDF(dfSwToEha),
		mkSDF(dfEhaToSurf),
	}

	// 2. Process Viewpoint: Closed-Loop FBW Control Process
	pLib := (&process.Library{
		Name:                    "FBW Closed-Loop Flight Control Process Library",
		Description:             "200 Hz closed-loop sensing, sensor voting, normal/alternate flight control law computation, and surface servo actuation.",
		IsRootLibrary:           true,
		NbPixPerCharacter:       8.0,
		IsProcessesNodeExpanded: true,
		IsResourcesNodeExpanded: true,
		IsDatasNodeExpanded:     true,
	}).Stage(pStage)
	pLib.SetIsExpanded(true)

	resAdirsEst := (&process.Resource{
		Name:        "Triplex Air/Inertial State Estimator",
		Acronym:     "ADIRS-EST",
		Description: "Strapdown inertial navigation & air-data computation partition.",
	}).Stage(pStage)
	resVoter := (&process.Resource{
		Name:        "AFDX Cross-Channel Voter",
		Acronym:     "VL-VOTER",
		Description: "Deterministic mid-value selection and fault isolation monitor.",
	}).Stage(pStage)
	resNormalLaw := (&process.Resource{
		Name:        "C*/Nz Normal & Envelope Protection Law",
		Acronym:     "NORM-LAW",
		Description: "Pitch C* load-factor, roll-rate, α-prot, and bank-angle protection partition.",
	}).Stage(pStage)
	resBackupLaw := (&process.Resource{
		Name:        "Alternate / Direct Reconfiguration Law",
		Acronym:     "ALT-LAW",
		Description: "Dissimilar hot-standby backup law engaged on dual PRIM fault.",
	}).Stage(pStage)
	resServoLoop := (&process.Resource{
		Name:        "ACE Digital Ram Servo Loop",
		Acronym:     "EHA-LOOP",
		Description: "1 kHz EHA motor-pump & LVDT position closure loop.",
	}).Stage(pStage)
	pLib.RootResources = []*process.Resource{resAdirsEst, resVoter, resNormalLaw, resBackupLaw, resServoLoop}

	pDataPilot := (&process.Data{
		Name:        "Pilot Sidestick & Pedal Demand",
		Acronym:     "PILOT-DEM",
		Description: "Filtered pitch load-factor, roll-rate, and yaw sideslip demand.",
	}).Stage(pStage)
	pDataState := (&process.Data{
		Name:        "Voted Aircraft State Vector",
		Acronym:     "AC-STATE",
		Description: "Consolidated Mach, AoA, attitude, angular rates, and accelerations.",
	}).Stage(pStage)
	pDataSurfCmd := (&process.Data{
		Name:        "Protected Surface Deflection Order",
		Acronym:     "SURF-ORD",
		Description: "Envelope-protected hinge angle command sent to surface actuators.",
	}).Stage(pStage)
	pDataFbk := (&process.Data{
		Name:        "Surface Hinge Position Feedback",
		Acronym:     "SURF-FBK",
		Description: "Measured ram displacement and surface deflection angle.",
	}).Stage(pStage)
	pLib.RootDatas = []*process.Data{pDataPilot, pDataState, pDataSurfCmd, pDataFbk}

	extCrew := (&process.ExternalParticipant{Name: "Flight Crew Inceptors"}).Stage(pStage)
	extAero := (&process.ExternalParticipant{Name: "Airframe Control Surfaces"}).Stage(pStage)

	laneSense := (&process.Participant{
		Name: "Air & Inertial Sensing",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "200 Hz air-data and strapdown inertial state sensing lane.",
			Resources:   []*process.Resource{resAdirsEst},
		},
	}).Stage(pStage)
	laneTransport := (&process.Participant{
		Name: "Deterministic Sensor Consolidation",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Deterministic Virtual Link transport and triplex mid-value voting lane.",
			Resources:   []*process.Resource{resVoter},
		},
	}).Stage(pStage)
	laneLaw := (&process.Participant{
		Name: "Control Law Computation",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Normal-law C*/Nz control and dissimilar alternate/direct reconfiguration lane.",
			Resources:   []*process.Resource{resNormalLaw, resBackupLaw},
		},
	}).Stage(pStage)
	laneAct := (&process.Participant{
		Name: "Surface Servo Actuation",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "High-bandwidth electro-hydrostatic ram actuation and LVDT feedback lane.",
			Resources:   []*process.Resource{resServoLoop},
		},
	}).Stage(pStage)

	tSense := (&process.Task{
		Name:        "Measure Air Data & Inertial Rates",
		Description: "Sample triplex RLG/accelerometer & pitot-static AoA probes.",
	}).Stage(pStage)
	laneSense.Tasks = []*process.Task{tSense}

	tVote := (&process.Task{
		Name:        "Consolidate & Vote Triplex Channels",
		Description: "Perform mid-value voting and isolate out-of-tolerance sensor channels.",
	}).Stage(pStage)
	laneTransport.Tasks = []*process.Task{tVote}

	tCompute := (&process.Task{
		Name:        "Compute C*/Nz Law & Envelope Limits",
		Description: "Blend pilot demand with voted state and monitor COM/MON agreement.",
	}).Stage(pStage)
	laneLaw.Tasks = []*process.Task{tCompute}

	tActuate := (&process.Task{
		Name:        "Close EHA Servo Loop & Drive Surface",
		Description: "Modulate EHA pump speed against LVDT feedback to achieve target hinge angle.",
	}).Stage(pStage)
	laneAct.Tasks = []*process.Task{tActuate}

	pDfPilot := (&process.DataFlow{
		Name:             "Pilot Inceptor Input",
		Type:             process.DataFlow_ExternalParticipant2Task,
		StartParticipant: extCrew,
		EndTask:          tCompute,
		Datas:            []*process.Data{pDataPilot},
	}).Stage(pStage)
	pDfRawState := (&process.DataFlow{
		Name:      "Triplex Inertial/Air Samples",
		Type:      process.DataFlow_Task2Task,
		StartTask: tSense,
		EndTask:   tVote,
		Datas:     []*process.Data{pDataState},
	}).Stage(pStage)
	pDfVoted := (&process.DataFlow{
		Name:      "Voted State to Control Laws",
		Type:      process.DataFlow_Task2Task,
		StartTask: tVote,
		EndTask:   tCompute,
		Datas:     []*process.Data{pDataState},
	}).Stage(pStage)
	pDfCmd := (&process.DataFlow{
		Name:      "Deflection Order to Servo Loop",
		Type:      process.DataFlow_Task2Task,
		StartTask: tCompute,
		EndTask:   tActuate,
		Datas:     []*process.Data{pDataSurfCmd},
	}).Stage(pStage)
	pDfAero := (&process.DataFlow{
		Name:           "Actuator Force & LVDT Feedback",
		Type:           process.DataFlow_Task2ExternalParticipant,
		Direction:      process.BothWays,
		StartTask:      tActuate,
		EndParticipant: extAero,
		Datas:          []*process.Data{pDataFbk},
	}).Stage(pStage)
	pLib.RootDataFlows = []*process.DataFlow{pDfPilot, pDfRawState, pDfVoted, pDfCmd, pDfAero}

	procFBW := (&process.Process{
		Name:                 "Closed-Loop Fly-By-Wire Flight Control",
		Description:          "End-to-end DAL-A closed-loop sensing, voting, flight control law computation, and EHA actuation.",
		Participants:         []*process.Participant{laneSense, laneTransport, laneLaw, laneAct},
		ExternalParticipants: []*process.ExternalParticipant{extCrew, extAero},
		DataFlows:            []*process.DataFlow{pDfPilot, pDfRawState, pDfVoted, pDfCmd, pDfAero},
	}).Stage(pStage)
	procFBW.SetIsExpanded(true)
	pLib.RootProcesses = []*process.Process{procFBW}

	pDiag := (&process.DiagramProcess{
		Name:             "FBW Closed-Loop Control Law Process",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1520,
		Height:           660,
		DefaultBoxWidth:  205,
		DefaultBoxHeigth: 76,
	}).Stage(pStage)
	procFBW.DiagramProcesss = []*process.DiagramProcess{pDiag}

	procShape := (&process.ProcessShape{Name: procFBW.Name + "-" + pDiag.Name, Process: procFBW}).Stage(pStage)
	procShape.SetX(220)
	procShape.SetY(45)
	procShape.SetWidth(1070)
	procShape.SetHeight(560)
	pDiag.Process_Shapes = []*process.ProcessShape{procShape}

	extCrewShape := (&process.ExternalParticipantShape{Name: extCrew.Name + "-" + pDiag.Name, ExternalParticipant: extCrew, TailHeigth: 220}).Stage(pStage)
	extCrewShape.SetX(25)
	extCrewShape.SetY(155)
	extCrewShape.SetWidth(165)
	extCrewShape.SetHeight(68)
	extAeroShape := (&process.ExternalParticipantShape{Name: extAero.Name + "-" + pDiag.Name, ExternalParticipant: extAero, TailHeigth: 220}).Stage(pStage)
	extAeroShape.SetX(1320)
	extAeroShape.SetY(350)
	extAeroShape.SetWidth(165)
	extAeroShape.SetHeight(68)
	pDiag.ExternalParticipant_Shapes = []*process.ExternalParticipantShape{extCrewShape, extAeroShape}

	pDiag.Participant_Shapes = []*process.ParticipantShape{
		(&process.ParticipantShape{Name: laneSense.Name + "-" + pDiag.Name, Participant: laneSense, WidthWeight: 1.0}).Stage(pStage),
		(&process.ParticipantShape{Name: laneTransport.Name + "-" + pDiag.Name, Participant: laneTransport, WidthWeight: 1.0}).Stage(pStage),
		(&process.ParticipantShape{Name: laneLaw.Name + "-" + pDiag.Name, Participant: laneLaw, WidthWeight: 1.0}).Stage(pStage),
		(&process.ParticipantShape{Name: laneAct.Name + "-" + pDiag.Name, Participant: laneAct, WidthWeight: 1.0}).Stage(pStage),
	}
	pDiag.AllocatedResourceShapes = []*process.AllocatedResourceShape{
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-Sense-ADIRS", Participant: laneSense, Resource: resAdirsEst}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-Trans-Voter", Participant: laneTransport, Resource: resVoter}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-Law-Normal", Participant: laneLaw, Resource: resNormalLaw}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-Law-Backup", Participant: laneLaw, Resource: resBackupLaw}).Stage(pStage),
		(&process.AllocatedResourceShape{Name: pDiag.Name + "-Act-Servo", Participant: laneAct, Resource: resServoLoop}).Stage(pStage),
	}

	mkTask := func(t *process.Task, x, y float64) *process.TaskShape {
		ts := (&process.TaskShape{Name: t.Name + "-" + pDiag.Name, Task: t, IsNameDisplayed: true}).Stage(pStage)
		ts.SetX(x)
		ts.SetY(y)
		ts.SetWidth(215)
		ts.SetHeight(78)
		return ts
	}
	pDiag.Task_Shapes = []*process.TaskShape{
		mkTask(tSense, 255, 225),
		mkTask(tVote, 520, 305),
		mkTask(tCompute, 785, 385),
		mkTask(tActuate, 1050, 465),
	}

	mkPDF := func(df *process.DataFlow) *process.DataFlowShape {
		dfs := (&process.DataFlowShape{Name: df.Name, DataFlow: df}).Stage(pStage)
		dfs.SetStartOrientation(process.ORIENTATION_HORIZONTAL)
		dfs.SetEndOrientation(process.ORIENTATION_VERTICAL)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(1.3)
		for _, d := range df.Datas {
			ds := (&process.DataShape{Name: d.Name + "-" + df.Name, Data: d, DataFlow: df}).Stage(pStage)
			ds.SetWidth(180)
			pDiag.Data_Shapes = append(pDiag.Data_Shapes, ds)
		}
		return dfs
	}
	pDiag.DataFlow_Shapes = []*process.DataFlowShape{
		mkPDF(pDfPilot),
		mkPDF(pDfRawState),
		mkPDF(pDfVoted),
		mkPDF(pDfCmd),
		mkPDF(pDfAero),
	}

	// 3. Archi Correspondences
	cLib := (&archi.Library{
		Name:                              "FBW Control Process to Avionics Allocation",
		Description:                       "ARP4754A functional-to-physical allocation linking closed-loop FBW control lanes to triplex/dissimilar avionics.",
		IsRootLibrary:                     true,
		NbPixPerCharacter:                 8.0,
		IsDiagramsNodeExpanded:            true,
		IsResourceAllocationsNodeExpanded: true,
		IsDataCorrespondencesNodeExpanded: true,
	}).Stage(stage)
	cLib.SetIsExpanded(true)

	aAdiru := (&archi.ResourceAllocation{
		Name:                "Alloc_Sensing_TriplexADIRU",
		Role:                archi.ALLOC_REALIZES,
		Rationale:           "Triple ADIRU Units host the Triplex Air/Inertial State Estimator realizing 200 Hz aircraft state sensing.",
		ProcessParticipants: []*process.Participant{laneSense},
		ProcessResources:    []*process.Resource{resAdirsEst},
		StructureSystems:    []*structure.System{sysADIRU},
		StructureParts:      []*structure.Part{partADIRU},
	}).Stage(stage)
	aAfdx := (&archi.ResourceAllocation{
		Name:                "Alloc_Consolidation_AFDXFabric",
		Role:                archi.ALLOC_INTERFACES,
		Rationale:           "Dual-Redundant AFDX Switch Fabric transports deterministic Virtual Links for cross-channel sensor voting.",
		ProcessParticipants: []*process.Participant{laneTransport},
		ProcessResources:    []*process.Resource{resVoter},
		StructureSystems:    []*structure.System{sysAFDX},
		StructureParts:      []*structure.Part{partAFDX},
	}).Stage(stage)
	aPrim := (&archi.ResourceAllocation{
		Name:                "Alloc_NormalLaw_PrimaryFCC",
		Role:                archi.ALLOC_HOSTS,
		Rationale:           "Primary FCC (PRIM 1-3) COM/MON lanes host C*/Nz Normal & Envelope Protection Law (DAL-A).",
		ProcessParticipants: []*process.Participant{laneLaw},
		ProcessResources:    []*process.Resource{resNormalLaw},
		StructureSystems:    []*structure.System{sysPRIM},
		StructureParts:      []*structure.Part{partPRIM},
	}).Stage(stage)
	aSec := (&archi.ResourceAllocation{
		Name:                "Alloc_BackupLaw_SecondaryFCC",
		Role:                archi.ALLOC_HOSTS,
		Rationale:           "Dissimilar Secondary FCC (SEC 1-2) hosts Alternate/Direct Reconfiguration Law to prevent common-mode failure.",
		ProcessParticipants: []*process.Participant{laneLaw},
		ProcessResources:    []*process.Resource{resBackupLaw},
		StructureSystems:    []*structure.System{sysSEC},
		StructureParts:      []*structure.Part{partSEC},
	}).Stage(stage)
	aEha := (&archi.ResourceAllocation{
		Name:                "Alloc_Actuation_ACE_EHA",
		Role:                archi.ALLOC_REALIZES,
		Rationale:           "ACE & Electro-Hydrostatic Actuators realize 1 kHz closed-loop surface deflection without central hydraulics.",
		ProcessParticipants: []*process.Participant{laneAct},
		ProcessResources:    []*process.Resource{resServoLoop},
		StructureSystems:    []*structure.System{sysEHA},
		StructureParts:      []*structure.Part{partEHA},
	}).Stage(stage)
	allocs := []*archi.ResourceAllocation{aAdiru, aAfdx, aPrim, aSec, aEha}
	cLib.ResourceAllocations = allocs

	cStick := (&archi.DataCorrespondence{
		Name:               "Map_PilotDemand_To_ARINC429",
		MappingKind:        archi.DATA_EQUIVALENT,
		TransformationRule: "Pilot Sidestick & Pedal Demand is transmitted on dedicated ARINC 429 High-Speed BNR words.",
		ProcessDatas:       []*process.Data{pDataPilot},
		StructureDatas:     []*structure.Data{sDataA429Stick},
	}).Stage(stage)
	cState := (&archi.DataCorrespondence{
		Name:               "Map_VotedState_To_AFDXSensorVL",
		MappingKind:        archi.DATA_REFINES,
		TransformationRule: "Voted Aircraft State Vector refines into redundant AFDX VL Air/Inertial State Frames (BAG = 2 ms).",
		ProcessDatas:       []*process.Data{pDataState},
		StructureDatas:     []*structure.Data{sDataAfdxIrs},
	}).Stage(stage)
	cCmd := (&archi.DataCorrespondence{
		Name:               "Map_SurfaceOrder_To_AFDXCommandVL",
		MappingKind:        archi.DATA_ENCAPSULATES,
		TransformationRule: "Protected Surface Deflection Order is encapsulated with COM/MON CRC inside AFDX VL Surface Deflection Command.",
		ProcessDatas:       []*process.Data{pDataSurfCmd},
		StructureDatas:     []*structure.Data{sDataAfdxSurf},
	}).Stage(stage)
	cLvdt := (&archi.DataCorrespondence{
		Name:               "Map_HingeFeedback_To_CANLvdt",
		MappingKind:        archi.DATA_EQUIVALENT,
		TransformationRule: "Surface Hinge Position Feedback corresponds to CAN Demodulated LVDT Ram Position words.",
		ProcessDatas:       []*process.Data{pDataFbk},
		StructureDatas:     []*structure.Data{sDataCanLvdt},
	}).Stage(stage)
	corrs := []*archi.DataCorrespondence{cStick, cState, cCmd, cLvdt}
	cLib.DataCorrespondences = corrs

	layoutArchiCorrespondenceDiagram(
		stage,
		cLib,
		"FBW Flight Control Process-Structure Allocation",
		"DAL-A traceability from closed-loop flight control laws to ADIRU, AFDX, PRIM/SEC FCCs, and EHA actuators.",
		allocs,
		corrs,
	)
}
