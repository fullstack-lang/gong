package models_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/process/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/process/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

var orderToCashResourceIcons = map[string]string{
	"CRM System": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#1976D2" stroke-width="1.8">
  <rect x="2" y="4" width="20" height="16" rx="2.5" fill="#1976D2" fill-opacity="0.14"/>
  <circle cx="9" cy="10" r="2.5" fill="#1976D2" fill-opacity="0.25"/>
  <path d="M5 16.5 C5 14.3 6.8 13 9 13 C11.2 13 13 14.3 13 16.5" fill="none"/>
  <line x1="15" y1="9.5" x2="19.5" y2="9.5"/>
  <line x1="15" y1="13" x2="19.5" y2="13"/>
</svg>`,
	"ERP System": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6A1B9A" stroke-width="1.8">
  <ellipse cx="12" cy="5.5" rx="8" ry="3" fill="#6A1B9A" fill-opacity="0.2"/>
  <path d="M4 5.5 V18.5 C4 20.2 7.6 21.5 12 21.5 C16.4 21.5 20 20.2 20 18.5 V5.5" fill="#6A1B9A" fill-opacity="0.1"/>
  <path d="M4 12 C4 13.7 7.6 15 12 15 C16.4 15 20 13.7 20 12" fill="none"/>
</svg>`,
	"WMS (Warehouse Management)": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#EF6C00" stroke-width="1.8">
  <polygon points="3,9.5 12,3 21,9.5 21,20.5 3,20.5" fill="#EF6C00" fill-opacity="0.14"/>
  <rect x="6.5" y="14" width="4.5" height="6.5" fill="#EF6C00" fill-opacity="0.25"/>
  <rect x="13" y="14" width="4.5" height="6.5" fill="#EF6C00" fill-opacity="0.25"/>
  <rect x="9.75" y="9" width="4.5" height="5" fill="#EF6C00" fill-opacity="0.25"/>
</svg>`,
	"Payment Gateway": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#2E7D32" stroke-width="1.8">
  <rect x="2" y="5" width="20" height="14" rx="2.5" fill="#2E7D32" fill-opacity="0.14"/>
  <line x1="2" y1="9.5" x2="22" y2="9.5"/>
  <rect x="5.5" y="13" width="4" height="2.8" rx="0.6" fill="#2E7D32" fill-opacity="0.3"/>
  <line x1="13" y1="14.5" x2="18.5" y2="14.5"/>
</svg>`,
}

var orderToCashParticipantIcons = map[string]string{
	"Customer": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#3949AB" stroke-width="1.8">
  <circle cx="12" cy="8" r="4" fill="#3949AB" fill-opacity="0.18"/>
  <path d="M4.5 20 C4.5 15.8 7.8 13.5 12 13.5 C16.2 13.5 19.5 15.8 19.5 20 Z" fill="#3949AB" fill-opacity="0.14"/>
</svg>`,
	"Logistics Carrier": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#00897B" stroke-width="1.8">
  <rect x="1.5" y="5" width="13" height="11" rx="1" fill="#00897B" fill-opacity="0.16"/>
  <polygon points="14.5,8.5 19,8.5 22,12 22,16 14.5,16" fill="#00897B" fill-opacity="0.12"/>
  <circle cx="6.5" cy="17.5" r="2.3" fill="#FFFFFF"/>
  <circle cx="18" cy="17.5" r="2.3" fill="#FFFFFF"/>
</svg>`,
	"Sales & Order Desk": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#1565C0" stroke-width="1.8">
  <rect x="3" y="7" width="18" height="13" rx="2" fill="#1565C0" fill-opacity="0.14"/>
  <path d="M8.5 7 V5 C8.5 3.9 9.4 3 10.5 3 H13.5 C14.6 3 15.5 3.9 15.5 5 V7" fill="none"/>
  <line x1="3" y1="12.5" x2="21" y2="12.5"/>
  <rect x="10.2" y="10.8" width="3.6" height="3.4" rx="0.6" fill="#FFFFFF"/>
</svg>`,
	"Warehouse & Logistics": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#E65100" stroke-width="1.8">
  <polygon points="12,2.5 21,7.5 21,16.5 12,21.5 3,16.5 3,7.5" fill="#E65100" fill-opacity="0.15"/>
  <polyline points="3,7.5 12,12.5 21,7.5" fill="none"/>
  <line x1="12" y1="12.5" x2="12" y2="21.5"/>
  <line x1="7.5" y1="5" x2="16.5" y2="10"/>
</svg>`,
	"Finance & Billing": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#2E7D32" stroke-width="1.8">
  <polygon points="3,9 12,3 21,9" fill="#2E7D32" fill-opacity="0.18"/>
  <line x1="5.5" y1="9" x2="5.5" y2="17.5"/>
  <line x1="10" y1="9" x2="10" y2="17.5"/>
  <line x1="14" y1="9" x2="14" y2="17.5"/>
  <line x1="18.5" y1="9" x2="18.5" y2="17.5"/>
  <rect x="2.5" y="17.5" width="19" height="3" rx="0.6" fill="#2E7D32" fill-opacity="0.22"/>
</svg>`,
}

var orderToCashDataIcons = map[string]string{
	"Purchase Order": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#1565C0" stroke-width="1.8">
  <circle cx="9" cy="19.5" r="1.7" fill="#1565C0"/>
  <circle cx="17.5" cy="19.5" r="1.7" fill="#1565C0"/>
  <polygon points="5.5,6 21,6 19,15 7.5,15" fill="#1565C0" fill-opacity="0.15"/>
  <polyline points="2,3.5 4.8,3.5 7.5,15" fill="none"/>
</svg>`,
	"Order Confirmation": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#2E7D32" stroke-width="1.8">
  <rect x="4" y="2.5" width="16" height="19" rx="2" fill="#2E7D32" fill-opacity="0.14"/>
  <polyline points="8.5,12.5 11,15 16,9.5" fill="none" stroke-width="2.1"/>
</svg>`,
	"Picking List": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#EF6C00" stroke-width="1.8">
  <rect x="4" y="4" width="16" height="17.5" rx="2" fill="#EF6C00" fill-opacity="0.14"/>
  <rect x="8.5" y="2" width="7" height="3.5" rx="1" fill="#FFFFFF"/>
  <line x1="8" y1="10" x2="16.5" y2="10"/>
  <line x1="8" y1="14" x2="16.5" y2="14"/>
  <line x1="8" y1="18" x2="13.5" y2="18"/>
</svg>`,
	"Bill of Lading": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#00796B" stroke-width="1.8">
  <polygon points="5,2.5 14.5,2.5 19,7 19,21.5 5,21.5" fill="#00796B" fill-opacity="0.14"/>
  <polyline points="14.5,2.5 14.5,7 19,7" fill="none"/>
  <line x1="8" y1="11.5" x2="16" y2="11.5"/>
  <line x1="8" y1="15.5" x2="16" y2="15.5"/>
</svg>`,
	"Commercial Invoice": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6A1B9A" stroke-width="1.8">
  <polygon points="4.5,2.5 19.5,2.5 19.5,21 17,19.2 14.5,21 12,19.2 9.5,21 7,19.2 4.5,21" fill="#6A1B9A" fill-opacity="0.14"/>
  <line x1="8" y1="7.5" x2="16" y2="7.5"/>
  <line x1="8" y1="11.5" x2="16" y2="11.5"/>
  <line x1="8" y1="15" x2="13" y2="15"/>
</svg>`,
	"Payment Remittance": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#1B5E20" stroke-width="1.8">
  <rect x="2" y="5.5" width="20" height="13" rx="2" fill="#1B5E20" fill-opacity="0.15"/>
  <circle cx="12" cy="12" r="3" fill="#1B5E20" fill-opacity="0.24"/>
  <line x1="5.5" y1="9" x2="5.5" y2="15"/>
  <line x1="18.5" y1="9" x2="18.5" y2="15"/>
</svg>`,
}

func TestGenerateOrderToCashModel(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_gen_o2c", "", "", true, false, false)
	stage := stack.Stage

	// 1. Root Library
	rootLibrary := (&models.Library{
		Name:                    "Order to Cash",
		IsRootLibrary:           true,
		NbPixPerCharacter:       8.5,
		IsExpandedTmp:           true,
		IsProcessesNodeExpanded: true,
		IsDatasNodeExpanded:     true,
		IsResourcesNodeExpanded: false,
	}).Stage(stage)

	// 2. Resources
	crmResource := (&models.Resource{Name: "CRM System", Acronym: "CRM", Description: "Customer relationship and sales order capture platform", SVG: orderToCashResourceIcons["CRM System"]}).Stage(stage)
	erpResource := (&models.Resource{Name: "ERP System", Acronym: "ERP", Description: "Core enterprise resource planning, inventory, and general ledger system", SVG: orderToCashResourceIcons["ERP System"]}).Stage(stage)
	wmsResource := (&models.Resource{Name: "WMS (Warehouse Management)", Acronym: "WMS", Description: "Warehouse bin management, picking, packing, and shipping system", SVG: orderToCashResourceIcons["WMS (Warehouse Management)"]}).Stage(stage)
	paymentResource := (&models.Resource{Name: "Payment Gateway", Acronym: "PGW", Description: "Electronic funds transfer and banking settlement gateway", SVG: orderToCashResourceIcons["Payment Gateway"]}).Stage(stage)
	rootLibrary.RootResources = append(rootLibrary.RootResources, crmResource, erpResource, wmsResource, paymentResource)

	// 3. Data items (including hierarchical sub-data under Purchase Order)
	poLinesData := (&models.Data{Name: "Order Line Items", Description: "SKU quantities, unit prices, and requested delivery dates"}).Stage(stage)
	poTermsData := (&models.Data{Name: "Customer Credit & Billing Profile", Description: "Customer billing address, tax ID, and payment terms"}).Stage(stage)
	poData := (&models.Data{
		Name:        "Purchase Order",
		Description: "Customer Purchase Order with line items and pricing",
		SVG:         orderToCashDataIcons["Purchase Order"],
		SubDatas:    []*models.Data{poLinesData, poTermsData},
	}).Stage(stage)
	ackData := (&models.Data{Name: "Order Confirmation", Description: "Sales order confirmation with promised shipping schedule", SVG: orderToCashDataIcons["Order Confirmation"]}).Stage(stage)
	pickData := (&models.Data{Name: "Picking List", Description: "Itemized warehouse pick and pack instruction slip", SVG: orderToCashDataIcons["Picking List"]}).Stage(stage)
	bolData := (&models.Data{Name: "Bill of Lading", Description: "Freight waybill and carrier consignment tracking record", SVG: orderToCashDataIcons["Bill of Lading"]}).Stage(stage)
	invData := (&models.Data{Name: "Commercial Invoice", Description: "Tax and commercial invoice specifying payment terms", SVG: orderToCashDataIcons["Commercial Invoice"]}).Stage(stage)
	remitData := (&models.Data{Name: "Payment Remittance", Description: "Electronic funds transfer confirmation and remittance advice", SVG: orderToCashDataIcons["Payment Remittance"]}).Stage(stage)
	rootLibrary.RootDatas = append(rootLibrary.RootDatas, poData, ackData, pickData, bolData, invData, remitData)

	// 4. Main Process & Reusable Sub-Process (typed Task target)
	o2cProcess := (&models.Process{
		Name:                     "Order to Cash",
		Description:              "Standard Order-to-Cash (O2C) business process orchestrating customer order placement, credit verification, parallel warehouse fulfillment, carrier dispatch, invoicing, and payment reconciliation.",
		IsExpanded:               true,
		IsSubProcessNodeExpanded: true,
	}).Stage(stage)
	rootLibrary.RootProcesses = append(rootLibrary.RootProcesses, o2cProcess)

	creditCheckSubProcess := (&models.Process{
		Name:        "Order & Credit Check",
		Description: "Sub-process validating purchase order completeness, contract pricing, and customer credit exposure.",
	}).Stage(stage)
	o2cProcess.SubProcesses = append(o2cProcess.SubProcesses, creditCheckSubProcess)

	// Sub-process internal participants, tasks, and control flows
	subOrderDesk := (&models.Participant{
		Name:        "Order Desk Analyst",
		Description: "Reviews SKU availability, pricing agreements, and mandatory PO fields.",
		SVG:         orderToCashParticipantIcons["Sales & Order Desk"],
		Resources:   []*models.Resource{crmResource},
	}).Stage(stage)
	subCreditDesk := (&models.Participant{
		Name:        "Credit Risk Controller",
		Description: "Evaluates open receivables exposure against approved credit limit.",
		SVG:         orderToCashParticipantIcons["Finance & Billing"],
		Resources:   []*models.Resource{erpResource},
	}).Stage(stage)
	creditCheckSubProcess.Participants = append(creditCheckSubProcess.Participants, subOrderDesk, subCreditDesk)

	subStartOrder := (&models.Task{Name: "Start Check", IsStartTask: true}).Stage(stage)
	subVerifyPO := (&models.Task{Name: "Verify PO Line Items & Pricing", Description: "Validate SKU codes, quantities, and contract discounts"}).Stage(stage)
	subEndOrder := (&models.Task{Name: "End Check", IsEndTask: true}).Stage(stage)
	subOrderDesk.Tasks = append(subOrderDesk.Tasks, subStartOrder, subVerifyPO, subEndOrder)

	subStartCredit := (&models.Task{Name: "Start Scoring", IsStartTask: true}).Stage(stage)
	subScoreCredit := (&models.Task{Name: "Evaluate Credit Limit & Exposure", Description: "Compute open AR balance plus new order value against credit limit"}).Stage(stage)
	subEndCredit := (&models.Task{Name: "End Scoring", IsEndTask: true}).Stage(stage)
	subCreditDesk.Tasks = append(subCreditDesk.Tasks, subStartCredit, subScoreCredit, subEndCredit)

	createCFWithGuard := func(p *models.Participant, start, end *models.Task, guard string) *models.ControlFlow {
		cf := (&models.ControlFlow{
			Name:  fmt.Sprintf(`"%s" to "%s"`, start.Name, end.Name),
			Start: start,
			End:   end,
			Guard: guard,
		}).Stage(stage)
		p.ControlFlows = append(p.ControlFlows, cf)
		return cf
	}
	createCF := func(p *models.Participant, start, end *models.Task) *models.ControlFlow {
		return createCFWithGuard(p, start, end, "")
	}

	cfSub1 := createCF(subOrderDesk, subStartOrder, subVerifyPO)
	cfSub2 := createCF(subOrderDesk, subVerifyPO, subEndOrder)
	cfSub3 := createCF(subCreditDesk, subStartCredit, subScoreCredit)
	cfSub4 := createCF(subCreditDesk, subScoreCredit, subEndCredit)

	dfSub := (&models.DataFlow{
		Name:      `"Verify PO Line Items & Pricing" to "Evaluate Credit Limit & Exposure"`,
		Type:      models.DataFlow_Task2Task,
		StartTask: subVerifyPO,
		EndTask:   subScoreCredit,
		Datas:     []*models.Data{poData},
	}).Stage(stage)
	rootLibrary.RootDataFlows = append(rootLibrary.RootDataFlows, dfSub)
	creditCheckSubProcess.DataFlows = append(creditCheckSubProcess.DataFlows, dfSub)

	// 5. External Participants (Main Process)
	customer := (&models.ExternalParticipant{
		Name:        "Customer",
		Description: "External buying customer placing orders and settling commercial invoices.",
		SVG:         orderToCashParticipantIcons["Customer"],
	}).Stage(stage)

	carrier := (&models.ExternalParticipant{
		Name:        "Logistics Carrier",
		Description: "Third-party freight carrier handling parcel dispatch and physical delivery.",
		SVG:         orderToCashParticipantIcons["Logistics Carrier"],
	}).Stage(stage)

	o2cProcess.ExternalParticipants = append(o2cProcess.ExternalParticipants, customer, carrier)

	// 6. Internal Participants (Swimlanes)
	sales := (&models.Participant{
		Name:        "Sales & Order Desk",
		Description: "Internal sales operations validating customer orders, checking credit, and confirming sales agreements.",
		SVG:         orderToCashParticipantIcons["Sales & Order Desk"],
		Resources:   []*models.Resource{crmResource},
	}).Stage(stage)

	warehouse := (&models.Participant{
		Name:        "Warehouse & Logistics",
		Description: "Fulfillment center checking inventory, picking, packing, and dispatching products to carriers.",
		SVG:         orderToCashParticipantIcons["Warehouse & Logistics"],
		Resources:   []*models.Resource{wmsResource, erpResource},
	}).Stage(stage)

	finance := (&models.Participant{
		Name:        "Finance & Billing",
		Description: "Accounting department generating legal commercial invoices and reconciling customer payment remittances.",
		SVG:         orderToCashParticipantIcons["Finance & Billing"],
		Resources:   []*models.Resource{erpResource, paymentResource},
	}).Stage(stage)

	o2cProcess.Participants = append(o2cProcess.Participants, sales, warehouse, finance)

	// 7. Tasks (Main Process)
	// Sales tasks (with Receive & Validate Order typed by Order & Credit Check sub-process, plus Credit Approved? decision)
	startSales := (&models.Task{Name: "Start Order Desk", IsStartTask: true}).Stage(stage)
	validateOrder := (&models.Task{
		Name:                     "Receive & Validate Order",
		Description:              "Execute order completeness and credit check sub-process",
		Type:                     creditCheckSubProcess,
		IsTaskNameNotProcessName: true,
	}).Stage(stage)
	creditDecision := (&models.Task{Name: "Credit Approved?", IsDecisionNode: true}).Stage(stage)
	rejectOrder := (&models.Task{Name: "Reject Sales Order", Description: "Notify customer of credit hold or order rejection"}).Stage(stage)
	orderRejected := (&models.Task{Name: "Order Rejected", IsEndTask: true}).Stage(stage)
	confirmOrder := (&models.Task{Name: "Confirm Sales Order", Description: "Issue formal sales order acknowledgment to customer and release to logistics"}).Stage(stage)
	endSales := (&models.Task{Name: "End Order Desk", IsEndTask: true}).Stage(stage)
	sales.Tasks = append(sales.Tasks, startSales, validateOrder, creditDecision, rejectOrder, orderRejected, confirmOrder, endSales)

	// Warehouse tasks (with Fork/Join parallel picking and shipping docs preparation)
	startWh := (&models.Task{Name: "Start Logistics", IsStartTask: true}).Stage(stage)
	reserveStock := (&models.Task{Name: "Check & Reserve Inventory", Description: "Verify on-hand warehouse stock and allocate inventory"}).Stage(stage)
	forkWh := (&models.Task{Name: "Fork Fulfillment", IsForkJoin: true}).Stage(stage)
	pickPack := (&models.Task{Name: "Pick & Pack Products", Description: "Retrieve items from bins and package into shipping parcels"}).Stage(stage)
	prepareDocs := (&models.Task{Name: "Prepare Shipping Docs", Description: "Generate packing manifest, carrier waybill labels, and export documentation"}).Stage(stage)
	joinWh := (&models.Task{Name: "Join Fulfillment", IsForkJoin: true}).Stage(stage)
	dispatchGoods := (&models.Task{Name: "Dispatch & Ship Goods", Description: "Affix carrier waybill labels and transfer parcels to carrier"}).Stage(stage)
	endWh := (&models.Task{Name: "End Logistics", IsEndTask: true}).Stage(stage)
	warehouse.Tasks = append(warehouse.Tasks, startWh, reserveStock, forkWh, pickPack, prepareDocs, joinWh, dispatchGoods, endWh)

	// Finance tasks
	startFin := (&models.Task{Name: "Start Finance", IsStartTask: true}).Stage(stage)
	issueInvoice := (&models.Task{Name: "Generate Commercial Invoice", Description: "Issue electronic tax invoice based on shipped quantities"}).Stage(stage)
	processPayment := (&models.Task{Name: "Process Payment & Settle Account", Description: "Match incoming remittance with invoice and clear accounts receivable"}).Stage(stage)
	closeOrder := (&models.Task{Name: "Close Order & Archive Record", IsEndTask: true, Description: "Mark order as fully fulfilled and archive audit trail"}).Stage(stage)
	finance.Tasks = append(finance.Tasks, startFin, issueInvoice, processPayment, closeOrder)

	// 8. Control Flows (Main Process)
	cfSalesStart := createCF(sales, startSales, validateOrder)
	cfSalesToDec := createCF(sales, validateOrder, creditDecision)
	cfSalesYes := createCFWithGuard(sales, creditDecision, confirmOrder, "Yes")
	cfSalesNo := createCFWithGuard(sales, creditDecision, rejectOrder, "No")
	cfSalesRejEnd := createCF(sales, rejectOrder, orderRejected)
	cfSalesEnd := createCF(sales, confirmOrder, endSales)

	cfWhStart := createCF(warehouse, startWh, reserveStock)
	cfWhToFork := createCF(warehouse, reserveStock, forkWh)
	cfWhForkPick := createCF(warehouse, forkWh, pickPack)
	cfWhForkPick.Datas = []*models.Data{pickData}
	cfWhForkDocs := createCF(warehouse, forkWh, prepareDocs)
	cfWhPickJoin := createCF(warehouse, pickPack, joinWh)
	cfWhDocsJoin := createCF(warehouse, prepareDocs, joinWh)
	cfWhJoinDisp := createCF(warehouse, joinWh, dispatchGoods)
	cfWhEnd := createCF(warehouse, dispatchGoods, endWh)

	cfFin1 := createCF(finance, startFin, issueInvoice)
	cfFin2 := createCF(finance, issueInvoice, processPayment)
	cfFin3 := createCF(finance, processPayment, closeOrder)

	// 9. Data Flows
	df1 := (&models.DataFlow{
		Name:             "Customer to Receive & Validate Order",
		Type:             models.DataFlow_ExternalParticipant2Task,
		StartParticipant: customer,
		EndTask:          validateOrder,
		Datas:            []*models.Data{poData},
	}).Stage(stage)

	df2 := (&models.DataFlow{
		Name:           "Confirm Sales Order to Customer",
		Type:           models.DataFlow_Task2ExternalParticipant,
		StartTask:      confirmOrder,
		EndParticipant: customer,
		Datas:          []*models.Data{ackData},
	}).Stage(stage)

	df3 := (&models.DataFlow{
		Name:      `"Confirm Sales Order" to "Check & Reserve Inventory"`,
		Type:      models.DataFlow_Task2Task,
		StartTask: confirmOrder,
		EndTask:   reserveStock,
		Datas:     []*models.Data{ackData},
	}).Stage(stage)

	df4 := (&models.DataFlow{
		Name:           "Dispatch & Ship Goods to Logistics Carrier",
		Type:           models.DataFlow_Task2ExternalParticipant,
		StartTask:      dispatchGoods,
		EndParticipant: carrier,
		Datas:          []*models.Data{bolData},
	}).Stage(stage)

	df5 := (&models.DataFlow{
		Name:      `"Dispatch & Ship Goods" to "Generate Commercial Invoice"`,
		Type:      models.DataFlow_Task2Task,
		StartTask: dispatchGoods,
		EndTask:   issueInvoice,
		Datas:     []*models.Data{bolData},
	}).Stage(stage)

	df6 := (&models.DataFlow{
		Name:           "Generate Commercial Invoice to Customer",
		Type:           models.DataFlow_Task2ExternalParticipant,
		StartTask:      issueInvoice,
		EndParticipant: customer,
		Datas:          []*models.Data{invData},
	}).Stage(stage)

	df7 := (&models.DataFlow{
		Name:             "Customer to Process Payment & Settle Account",
		Type:             models.DataFlow_ExternalParticipant2Task,
		StartParticipant: customer,
		EndTask:          processPayment,
		Datas:            []*models.Data{remitData},
	}).Stage(stage)

	allDataFlows := []*models.DataFlow{df1, df2, df3, df4, df5, df6, df7}
	rootLibrary.RootDataFlows = append(rootLibrary.RootDataFlows, allDataFlows...)
	o2cProcess.DataFlows = append(o2cProcess.DataFlows, allDataFlows...)

	// Helpers for building shapes with exact, non-overlapping geometry
	addTaskShape := func(diag *models.DiagramProcess, t *models.Task, x, y, w, h float64, showName bool) *models.TaskShape {
		ts := (&models.TaskShape{
			Name:            fmt.Sprintf("%s-%s", t.Name, diag.Name),
			Task:            t,
			IsNameDisplayed: showName,
		}).Stage(stage)
		ts.SetX(x)
		ts.SetY(y)
		ts.SetWidth(w)
		ts.SetHeight(h)
		diag.Task_Shapes = append(diag.Task_Shapes, ts)
		return ts
	}

	addCFShape := func(diag *models.DiagramProcess, cf *models.ControlFlow, startOri, endOri models.OrientationType, startRatio, endRatio, corner float64) *models.ControlFlowShape {
		cfs := (&models.ControlFlowShape{
			Name:        cf.Name,
			ControlFlow: cf,
			LinkShape: models.LinkShape{
				StartOrientation:  startOri,
				EndOrientation:    endOri,
				StartRatio:        startRatio,
				EndRatio:          endRatio,
				CornerOffsetRatio: corner,
			},
		}).Stage(stage)
		diag.ControlFlow_Shapes = append(diag.ControlFlow_Shapes, cfs)
		return cfs
	}

	cornerForDataX := func(startX, startW, desiredDataX float64) float64 {
		return (desiredDataX - 4.0 - startX) / startW
	}

	addDFShapeWithData := func(diag *models.DiagramProcess, df *models.DataFlow, startOri, endOri models.OrientationType, startRatio, endRatio, corner, dw float64) *models.DataFlowShape {
		dfs := (&models.DataFlowShape{
			Name:     df.Name,
			DataFlow: df,
			LinkShape: models.LinkShape{
				StartOrientation:  startOri,
				EndOrientation:    endOri,
				StartRatio:        startRatio,
				EndRatio:          endRatio,
				CornerOffsetRatio: corner,
			},
		}).Stage(stage)
		diag.DataFlow_Shapes = append(diag.DataFlow_Shapes, dfs)

		for _, d := range df.Datas {
			ds := (&models.DataShape{
				Name:     fmt.Sprintf("%s-%s-%s", d.Name, df.Name, diag.Name),
				Data:     d,
				DataFlow: df,
			}).Stage(stage)
			ds.SetWidth(dw)
			diag.Data_Shapes = append(diag.Data_Shapes, ds)
		}
		return dfs
	}

	addParticipantShape := func(diag *models.DiagramProcess, p *models.Participant, weight float64) {
		ps := (&models.ParticipantShape{
			Name:        fmt.Sprintf("%s-%s", p.Name, diag.Name),
			Participant: p,
			WidthWeight: weight,
		}).Stage(stage)
		diag.Participant_Shapes = append(diag.Participant_Shapes, ps)
		for _, r := range p.Resources {
			ars := (&models.AllocatedResourceShape{
				Name:        fmt.Sprintf("%s-%s-%s", diag.Name, p.Name, r.Name),
				Participant: p,
				Resource:    r,
			}).Stage(stage)
			diag.AllocatedResourceShapes = append(diag.AllocatedResourceShapes, ars)
		}
	}

	addExtParticipantShape := func(diag *models.DiagramProcess, ep *models.ExternalParticipant, x, y, w, h, tail float64) {
		eps := (&models.ExternalParticipantShape{
			Name:                fmt.Sprintf("%s-%s", ep.Name, diag.Name),
			ExternalParticipant: ep,
			TailHeigth:          tail,
		}).Stage(stage)
		eps.SetX(x)
		eps.SetY(y)
		eps.SetWidth(w)
		eps.SetHeight(h)
		diag.ExternalParticipant_Shapes = append(diag.ExternalParticipant_Shapes, eps)
	}

	// 10. Diagram 1: Order to Cash - Full Process
	// ProcessShape: X=320, Y=30, Width=1380, Height=1075 (right=1700, bottom=1105)
	// Swimlanes (participantsWidth = 1360, totalWeight = 1.30 + 1.35 + 1.05 = 3.70):
	//   Sales:     X = 330 .. 807.8   (width 477.8)
	//   Warehouse: X = 807.8 .. 1304  (width 496.2)
	//   Finance:   X = 1304 .. 1690   (width 386.0)
	createDiagram1 := func() *models.DiagramProcess {
		diag := (&models.DiagramProcess{
			Name:             "Order to Cash - Full Process",
			Description:      "End-to-end view of the Order-to-Cash process across Sales, Logistics, and Finance with Customer and Carrier touchpoints.",
			IsChecked:        true,
			IsEditable_:      true,
			DefaultBoxWidth:  230,
			DefaultBoxHeigth: 65,
			Width:            2040,
			Height:           1160,
		}).Stage(stage)

		pShape := (&models.ProcessShape{Name: "ProcessShape", Process: o2cProcess}).Stage(stage)
		pShape.SetX(320)
		pShape.SetY(30)
		pShape.SetWidth(1380)
		pShape.SetHeight(1075)
		diag.Process_Shapes = append(diag.Process_Shapes, pShape)

		addParticipantShape(diag, sales, 1.30)
		addParticipantShape(diag, warehouse, 1.35)
		addParticipantShape(diag, finance, 1.05)

		// Customer tail X = 15 + (165-5)/2 = 95 (225px left corridor before ProcessShape X=320)
		addExtParticipantShape(diag, customer, 15, 140, 165, 65, 850)
		// Carrier tail X = 1825 + (175-5)/2 = 1910 (210px right corridor after ProcessShape right=1700)
		addExtParticipantShape(diag, carrier, 1825, 660, 175, 65, 260)

		// Sales lane tasks (main col center X = 470; reject col center X = 705)
		addTaskShape(diag, startSales, 335, 215, 135, 20, false)    // Start circle center = 335 + 135 = 470
		addTaskShape(diag, validateOrder, 355, 275, 230, 76, false) // center 470, Y=275..351
		addTaskShape(diag, creditDecision, 445, 395, 50, 50, true)  // center 470, Y=395..445
		addTaskShape(diag, rejectOrder, 620, 388, 170, 64, false)   // center 705, Y=388..452
		addTaskShape(diag, orderRejected, 583, 472, 140, 36, false) // End bullseye center = 583 + (140-18) = 705
		addTaskShape(diag, confirmOrder, 360, 510, 220, 65, false)  // center 470, Y=510..575
		addTaskShape(diag, endSales, 338, 625, 150, 36, false)      // End bullseye center = 338 + (150-18) = 470

		// Warehouse lane tasks (center X = 1056)
		addTaskShape(diag, startWh, 921, 215, 135, 20, false)       // Start circle center = 921 + 135 = 1056
		addTaskShape(diag, reserveStock, 941, 510, 230, 65, false)  // center 1056, Y=510..575
		addTaskShape(diag, forkWh, 886, 612, 340, 8, false)         // X=886..1226
		addTaskShape(diag, pickPack, 837, 662, 205, 65, false)      // center 939.5
		addTaskShape(diag, prepareDocs, 1070, 662, 205, 65, false)  // center 1172.5
		addTaskShape(diag, joinWh, 886, 765, 340, 8, false)         // X=886..1226
		addTaskShape(diag, dispatchGoods, 941, 805, 230, 65, false) // center 1056, Y=805..870
		addTaskShape(diag, endWh, 924, 912, 150, 36, false)         // End bullseye center = 924 + 132 = 1056

		// Finance lane tasks (center X = 1505)
		addTaskShape(diag, startFin, 1370, 215, 135, 20, false)       // Start circle center = 1370 + 135 = 1505
		addTaskShape(diag, issueInvoice, 1390, 835, 230, 65, false)   // center 1505, Y=835..900
		addTaskShape(diag, processPayment, 1390, 945, 230, 65, false) // center 1505, Y=945..1010
		addTaskShape(diag, closeOrder, 1310, 1045, 213, 36, false)    // End bullseye center = 1310 + (213-18) = 1505

		// ControlFlow shapes (StartRatio=1.0 aligns with Start circle center; EndRatio=(W-18)/W aligns with End bullseye center)
		addCFShape(diag, cfSalesStart, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 1.5)
		addCFShape(diag, cfSalesToDec, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfSalesYes, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfSalesNo, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfSalesRejEnd, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 122.0/140.0, 1.35)
		addCFShape(diag, cfSalesEnd, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 132.0/150.0, 1.35)

		addCFShape(diag, cfWhStart, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 4.5)
		addCFShape(diag, cfWhToFork, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfWhForkPick, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 53.5/340.0, 0.5, 2.5)
		addCFShape(diag, cfWhForkDocs, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 286.5/340.0, 0.5, 2.5)
		addCFShape(diag, cfWhPickJoin, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 53.5/340.0, 1.35)
		addCFShape(diag, cfWhDocsJoin, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 286.5/340.0, 1.35)
		addCFShape(diag, cfWhJoinDisp, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 2.5)
		addCFShape(diag, cfWhEnd, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 132.0/150.0, 1.35)

		addCFShape(diag, cfFin1, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 6.0)
		addCFShape(diag, cfFin2, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfFin3, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 195.0/213.0, 1.35)

		// DataFlow shapes: pure straight horizontal elevations + exact CornerOffsetRatio for unobstructed DataShape badges
		// Customer tailRect: X = 95, W = 5. Left corridor is X = 100 .. 320.
		// df1: Customer -> validateOrder at Y = 313
		addDFShapeWithData(diag, df1, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			(313.0-205.0)/850.0, 0.5, cornerForDataX(95, 5, 118), 165)

		// df2: confirmOrder (X=360, W=220) -> Customer at Y = 542.5
		addDFShapeWithData(diag, df2, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			0.5, (542.5-205.0)/850.0, cornerForDataX(360, 220, 112), 190)

		// df3: confirmOrder (X=360, W=220) -> reserveStock (left=941) at Y = 555.5 (361px corridor X=580..941)
		addDFShapeWithData(diag, df3, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			0.70, 0.70, cornerForDataX(360, 220, 665), 190)

		// df4: dispatchGoods (X=941, W=230, Y=805..870) -> Carrier (tail Y=725..985) at Y = 815 (right corridor X=1700..1910)
		addDFShapeWithData(diag, df4, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			(815.0-805.0)/65.0, (815.0-725.0)/260.0, cornerForDataX(941, 230, 1725), 155)

		// df5: dispatchGoods (X=941, W=230) -> issueInvoice (X=1390, Y=835..900) at Y = 863 (219px corridor X=1171..1390)
		addDFShapeWithData(diag, df5, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			(863.0-805.0)/65.0, (863.0-835.0)/65.0, cornerForDataX(941, 230, 1203), 155)

		// df6: issueInvoice (X=1390, W=230) -> Customer at Y = 890 (left corridor X=100..320)
		addDFShapeWithData(diag, df6, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			(890.0-835.0)/65.0, (890.0-205.0)/850.0, cornerForDataX(1390, 230, 112), 190)

		// df7: Customer (tail X=95, W=5) -> processPayment at Y = 977.5 (left corridor X=100..320)
		addDFShapeWithData(diag, df7, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			(977.5-205.0)/850.0, 0.5, cornerForDataX(95, 5, 110), 195)

		return diag
	}

	// Diagram 2: Order Fulfillment & Delivery Focus (Sales + Warehouse, Customer + Carrier)
	// ProcessShape: X=320, Y=30, Width=990, Height=940 (right=1310, bottom=970)
	// Swimlanes (participantsWidth = 970, weights 1.0 + 1.0):
	//   Sales:     X = 330 .. 815  (width 485)
	//   Warehouse: X = 815 .. 1300 (width 485)
	createDiagram2 := func() *models.DiagramProcess {
		diag := (&models.DiagramProcess{
			Name:             "Order Fulfillment & Delivery",
			Description:      "Operational focus on sales order validation, credit approval, parallel warehouse picking, and carrier dispatch.",
			IsChecked:        false,
			IsEditable_:      true,
			DefaultBoxWidth:  230,
			DefaultBoxHeigth: 65,
			Width:            1650,
			Height:           1030,
		}).Stage(stage)

		pShape := (&models.ProcessShape{Name: "ProcessShape", Process: o2cProcess}).Stage(stage)
		pShape.SetX(320)
		pShape.SetY(30)
		pShape.SetWidth(990)
		pShape.SetHeight(940)
		diag.Process_Shapes = append(diag.Process_Shapes, pShape)

		addParticipantShape(diag, sales, 1.0)
		addParticipantShape(diag, warehouse, 1.0)

		addExtParticipantShape(diag, customer, 15, 140, 165, 65, 720)
		addExtParticipantShape(diag, carrier, 1435, 680, 175, 65, 220)

		// Sales tasks (main col center 470; reject col center 705)
		addTaskShape(diag, startSales, 335, 215, 135, 20, false)
		addTaskShape(diag, validateOrder, 355, 275, 230, 76, false)
		addTaskShape(diag, creditDecision, 445, 395, 50, 50, true)
		addTaskShape(diag, rejectOrder, 620, 388, 170, 64, false)
		addTaskShape(diag, orderRejected, 583, 472, 140, 36, false)
		addTaskShape(diag, confirmOrder, 360, 510, 220, 65, false)
		addTaskShape(diag, endSales, 338, 625, 150, 36, false)

		// Warehouse tasks (center 1057)
		addTaskShape(diag, startWh, 922, 215, 135, 20, false)
		addTaskShape(diag, reserveStock, 942, 510, 230, 65, false)
		addTaskShape(diag, forkWh, 887, 612, 340, 8, false)
		addTaskShape(diag, pickPack, 838, 662, 205, 65, false)
		addTaskShape(diag, prepareDocs, 1071, 662, 205, 65, false)
		addTaskShape(diag, joinWh, 887, 765, 340, 8, false)
		addTaskShape(diag, dispatchGoods, 942, 805, 230, 65, false)
		addTaskShape(diag, endWh, 925, 905, 150, 36, false)

		addCFShape(diag, cfSalesStart, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 1.5)
		addCFShape(diag, cfSalesToDec, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfSalesYes, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfSalesNo, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfSalesRejEnd, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 122.0/140.0, 1.35)
		addCFShape(diag, cfSalesEnd, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 132.0/150.0, 1.35)

		addCFShape(diag, cfWhStart, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 4.5)
		addCFShape(diag, cfWhToFork, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfWhForkPick, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 53.5/340.0, 0.5, 2.5)
		addCFShape(diag, cfWhForkDocs, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 286.5/340.0, 0.5, 2.5)
		addCFShape(diag, cfWhPickJoin, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 53.5/340.0, 1.35)
		addCFShape(diag, cfWhDocsJoin, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 286.5/340.0, 1.35)
		addCFShape(diag, cfWhJoinDisp, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 2.5)
		addCFShape(diag, cfWhEnd, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 132.0/150.0, 1.35)

		addDFShapeWithData(diag, df1, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			(313.0-205.0)/720.0, 0.5, cornerForDataX(95, 5, 118), 165)
		addDFShapeWithData(diag, df2, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			0.5, (542.5-205.0)/720.0, cornerForDataX(360, 220, 112), 190)
		addDFShapeWithData(diag, df3, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			0.70, 0.70, cornerForDataX(360, 220, 665), 190)
		addDFShapeWithData(diag, df4, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			0.5, (837.5-745.0)/220.0, cornerForDataX(942, 230, 1335), 155)

		return diag
	}

	// Diagram 3: Invoicing & Payment Settlement (Sales + Finance, Customer)
	// ProcessShape: X=320, Y=30, Width=880, Height=890 (right=1200, bottom=920)
	// Swimlanes (participantsWidth = 860, weights 1.30 + 1.00 = 2.30):
	//   Sales:   X = 330 .. 816.1  (width 486.1)
	//   Finance: X = 816.1 .. 1190 (width 373.9)
	createDiagram3 := func() *models.DiagramProcess {
		diag := (&models.DiagramProcess{
			Name:             "Invoicing & Payment Settlement",
			Description:      "Financial flow between customer order confirmation, billing, and accounts receivable reconciliation.",
			IsChecked:        false,
			IsEditable_:      true,
			DefaultBoxWidth:  230,
			DefaultBoxHeigth: 65,
			Width:            1280,
			Height:           980,
		}).Stage(stage)

		pShape := (&models.ProcessShape{Name: "ProcessShape", Process: o2cProcess}).Stage(stage)
		pShape.SetX(320)
		pShape.SetY(30)
		pShape.SetWidth(880)
		pShape.SetHeight(890)
		diag.Process_Shapes = append(diag.Process_Shapes, pShape)

		addParticipantShape(diag, sales, 1.30)
		addParticipantShape(diag, finance, 1.00)

		addExtParticipantShape(diag, customer, 15, 140, 165, 65, 680)

		addTaskShape(diag, startSales, 335, 215, 135, 20, false)
		addTaskShape(diag, validateOrder, 355, 275, 230, 76, false)
		addTaskShape(diag, creditDecision, 445, 395, 50, 50, true)
		addTaskShape(diag, rejectOrder, 620, 388, 170, 64, false)
		addTaskShape(diag, orderRejected, 583, 472, 140, 36, false)
		addTaskShape(diag, confirmOrder, 360, 510, 220, 65, false)
		addTaskShape(diag, endSales, 338, 610, 150, 36, false)

		// Finance tasks (center X = 1005)
		addTaskShape(diag, startFin, 870, 215, 135, 20, false)
		addTaskShape(diag, issueInvoice, 890, 665, 230, 65, false)
		addTaskShape(diag, processPayment, 890, 765, 230, 65, false)
		addTaskShape(diag, closeOrder, 810, 860, 213, 36, false)

		addCFShape(diag, cfSalesStart, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 1.5)
		addCFShape(diag, cfSalesToDec, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfSalesYes, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfSalesNo, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfSalesRejEnd, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 122.0/140.0, 1.35)
		addCFShape(diag, cfSalesEnd, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 132.0/150.0, 1.35)

		addCFShape(diag, cfFin1, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 5.0)
		addCFShape(diag, cfFin2, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.35)
		addCFShape(diag, cfFin3, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 195.0/213.0, 1.35)

		addDFShapeWithData(diag, df1, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			(313.0-205.0)/680.0, 0.5, cornerForDataX(95, 5, 118), 165)
		addDFShapeWithData(diag, df2, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			0.5, (542.5-205.0)/680.0, cornerForDataX(360, 220, 112), 190)
		addDFShapeWithData(diag, df6, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			0.5, (697.5-205.0)/680.0, cornerForDataX(890, 230, 112), 190)
		addDFShapeWithData(diag, df7, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			(797.5-205.0)/680.0, 0.5, cornerForDataX(95, 5, 110), 195)

		return diag
	}

	// Diagram 4: Sub-Process Diagram for "Order & Credit Check"
	createSubProcessDiagram := func() *models.DiagramProcess {
		diag := (&models.DiagramProcess{
			Name:             "Order & Credit Check - Sub-Process",
			Description:      "Internal drill-down of the Order & Credit Check sub-process invoked by Receive & Validate Order.",
			IsChecked:        false,
			IsEditable_:      true,
			DefaultBoxWidth:  230,
			DefaultBoxHeigth: 65,
			Width:            980,
			Height:           620,
		}).Stage(stage)

		pShape := (&models.ProcessShape{Name: "ProcessShape", Process: creditCheckSubProcess}).Stage(stage)
		pShape.SetX(40)
		pShape.SetY(30)
		pShape.SetWidth(880)
		pShape.SetHeight(530)
		diag.Process_Shapes = append(diag.Process_Shapes, pShape)

		addParticipantShape(diag, subOrderDesk, 1.0)
		addParticipantShape(diag, subCreditDesk, 1.0)

		// Lane 1: X = 50 .. 480 (center 250); Lane 2: X = 480 .. 910 (center 705)
		addTaskShape(diag, subStartOrder, 135, 215, 115, 20, false) // Start circle center = 135 + 115 = 250
		addTaskShape(diag, subVerifyPO, 135, 290, 230, 65, false)   // center 250, Y=290..355
		addTaskShape(diag, subEndOrder, 138, 415, 130, 36, false)   // End bullseye center = 138 + 112 = 250

		addTaskShape(diag, subStartCredit, 580, 215, 125, 20, false) // Start circle center = 580 + 125 = 705
		addTaskShape(diag, subScoreCredit, 590, 315, 230, 65, false) // center 705, Y=315..380
		addTaskShape(diag, subEndCredit, 583, 440, 140, 36, false)   // End bullseye center = 583 + 122 = 705

		addCFShape(diag, cfSub1, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 1.5)
		addCFShape(diag, cfSub2, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 112.0/130.0, 1.5)
		addCFShape(diag, cfSub3, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 2.0)
		addCFShape(diag, cfSub4, models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 122.0/140.0, 1.5)

		// Straight horizontal DataFlow at Y = 335 (225px corridor between X=365 and X=590)
		addDFShapeWithData(diag, dfSub, models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL,
			(335.0-290.0)/65.0, (335.0-315.0)/65.0, cornerForDataX(135, 230, 395), 165)

		return diag
	}

	diag1 := createDiagram1()
	diag2 := createDiagram2()
	diag3 := createDiagram3()
	o2cProcess.DiagramProcesss = append(o2cProcess.DiagramProcesss, diag1, diag2, diag3)

	subDiag := createSubProcessDiagram()
	creditCheckSubProcess.DiagramProcesss = append(creditCheckSubProcess.DiagramProcesss, subDiag)

	// Run semantic enforcement & SVG sync across each diagram so all computed fields and shape defaults are clean
	stager := models.NewStager(stack.R, stage, stack.Probe)
	allDiags := []*models.DiagramProcess{diag1, diag2, diag3, subDiag}
	for _, d := range allDiags {
		for _, other := range allDiags {
			other.IsChecked = (other == d)
		}
		stage.Commit()
		_ = stager.GetSvgObject()
	}
	// Restore Diagram 1 as active checked diagram
	for _, d := range allDiags {
		d.IsChecked = (d == diag1)
	}
	stage.Commit()

	// Marshall to order_to_cash.go and stage.go only when explicitly requested
	// (e.g. GENERATE_ORDER_TO_CASH=true) so normal 'go test' runs do not clobber
	// manual diagram edits in data/stage.go.
	if os.Getenv("GENERATE_ORDER_TO_CASH") == "true" {
		stage.MarshallFile("../cmd/process/data/order_to_cash.go", "github.com/fullstack-lang/gong/dsm/process/go/models", "main")
		stage.MarshallFile("../cmd/process/data/stage.go", "github.com/fullstack-lang/gong/dsm/process/go/models", "main")
	}
	if os.Getenv("GENERATE_ORDER_TO_CASH_ONLY") == "true" {
		stage.MarshallFile("../cmd/process/data/order_to_cash.go", "github.com/fullstack-lang/gong/dsm/process/go/models", "main")
	}
	if os.Getenv("UPDATE_STAGE_ICONS") == "true" {
		stageData := models.NewStage("update_stage")
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "../cmd/process/data/stage.go", nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("failed to parse stage.go: %v", err)
		}
		stageData.ParseAstFileFromAst(file, fset, true)
		stageData.ComputeReverseMaps()
		stageData.ComputeInstancesNb()
		stageData.ComputeReferenceAndOrders()

		for _, r := range stageData.GetInstancesSorted[*models.Resource]() {
			if icon, ok := orderToCashResourceIcons[r.Name]; ok {
				r.SVG = icon
			}
		}
		for _, p := range stageData.GetInstancesSorted[*models.Participant]() {
			if icon, ok := orderToCashParticipantIcons[p.Name]; ok {
				p.SVG = icon
			}
		}
		for _, ep := range stageData.GetInstancesSorted[*models.ExternalParticipant]() {
			if icon, ok := orderToCashParticipantIcons[ep.Name]; ok {
				ep.SVG = icon
			}
		}
		for _, d := range stageData.GetInstancesSorted[*models.Data]() {
			if icon, ok := orderToCashDataIcons[d.Name]; ok {
				d.SVG = icon
			}
		}
		for _, ds := range stageData.GetInstancesSorted[*models.DataShape]() {
			if ds.Data != nil && ds.Data.SVG != "" && ds.GetWidth() == 180.0 {
				ds.SetWidth(195.0)
			}
		}
		stageData.MarshallFile("../cmd/process/data/stage.go", "github.com/fullstack-lang/gong/dsm/process/go/models", "main")
	}
}

func TestLoadAndVerifyStage(t *testing.T) {
	stage := models.NewStage("test_load")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "../cmd/process/data/stage.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}

	stage.ParseAstFileFromAst(file, fset, true)
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	// Verify instances
	var foundCheckedDiagram *models.DiagramProcess
	hasFullProcessDiagram := false
	diagramCount := 0
	for diag := range *stage.GetInstancesSet[*models.DiagramProcess]() {
		diagramCount++
		if diag.IsChecked {
			foundCheckedDiagram = diag
		}
		if diag.Name == "Order to Cash - Full Process" {
			hasFullProcessDiagram = true
		}
	}

	if diagramCount != 3 {
		t.Errorf("expected 3 diagrams, got %d", diagramCount)
	}
	if foundCheckedDiagram == nil {
		t.Fatalf("expected a checked diagram, got nil")
	}
	if !hasFullProcessDiagram {
		t.Errorf("expected diagram 'Order to Cash - Full Process' to exist in stage.go")
	}

	// Verify process
	processes := stage.GetInstancesSorted[*models.Process]()
	if len(processes) != 1 {
		t.Fatalf("expected 1 process, got %d", len(processes))
	}
	if processes[0].Name != "Order to Cash" {
		t.Errorf("expected process 'Order to Cash', got '%s'", processes[0].Name)
	}

	// Verify participants
	participants := stage.GetInstancesSorted[*models.Participant]()
	if len(participants) != 3 {
		t.Errorf("expected 3 internal participants, got %d", len(participants))
	}
	externalParticipants := stage.GetInstancesSorted[*models.ExternalParticipant]()
	if len(externalParticipants) != 2 {
		t.Errorf("expected 2 external participants, got %d", len(externalParticipants))
	}

	// Verify tasks (including 2 Fork/Join bars, 1 Decision Node, parallel Prepare Shipping Docs, and Reject Sales Order + Order Rejected)
	tasks := stage.GetInstancesSorted[*models.Task]()
	if len(tasks) != 19 {
		t.Errorf("expected 19 tasks, got %d", len(tasks))
	}
	forkJoinCount := 0
	decisionNodeCount := 0
	for _, task := range tasks {
		if task.IsForkJoin {
			forkJoinCount++
		}
		if task.IsDecisionNode {
			decisionNodeCount++
		}
	}
	if forkJoinCount != 2 {
		t.Errorf("expected 2 IsForkJoin tasks in stage.go, got %d", forkJoinCount)
	}
	if decisionNodeCount != 1 {
		t.Errorf("expected 1 IsDecisionNode task in stage.go, got %d", decisionNodeCount)
	}

	// Verify data items
	datas := stage.GetInstancesSorted[*models.Data]()
	if len(datas) != 6 {
		t.Errorf("expected 6 data items, got %d", len(datas))
	}

	// Verify data flows
	dataFlows := stage.GetInstancesSorted[*models.DataFlow]()
	if len(dataFlows) != 8 {
		t.Errorf("expected 8 data flows, got %d", len(dataFlows))
	}
}

func TestIssue1500_EditSimpleGoAndEnforceSemantic(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("process", "../cmd/process/data/simple.go", "", true, true, true)
	stage := stack.Stage

	// Verify that enum values on DataFlow and DataFlowShape were properly unmarshalled via StageSet
	dataFlows := stage.GetInstancesSorted[*models.DataFlow]()
	if len(dataFlows) != 2 {
		t.Fatalf("expected 2 DataFlows in simple.go, got %d", len(dataFlows))
	}
	for _, df := range dataFlows {
		if df.Type != models.DataFlow_Task2Task && df.Type != models.DataFlow_ExternalParticipant2Task {
			t.Errorf("expected DataFlow %q Type to be unmarshalled, got %q", df.Name, df.Type)
		}
	}

	dataFlowShapes := stage.GetInstancesSorted[*models.DataFlowShape]()
	if len(dataFlowShapes) != 2 {
		t.Fatalf("expected 2 DataFlowShapes in simple.go, got %d", len(dataFlowShapes))
	}
	for _, dfs := range dataFlowShapes {
		if dfs.StartOrientation == "" || dfs.EndOrientation == "" {
			t.Errorf("expected DataFlowShape %q orientations to be unmarshalled, got start=%q end=%q",
				dfs.Name, dfs.StartOrientation, dfs.EndOrientation)
		}
	}

	// Run NewStager (which runs enforceSemantic) exactly as 'go run . edit data/simple.go' does
	models.NewStager(stack.R, stack.Stage, stack.Probe)

	// Verify DataFlows and DataFlowShapes remain staged after enforceSemantic
	if got := len(stage.GetInstancesSorted[*models.DataFlow]()); got != 2 {
		t.Errorf("expected 2 DataFlows after enforceSemantic, got %d", got)
	}
	if got := len(stage.GetInstancesSorted[*models.DataFlowShape]()); got != 2 {
		t.Errorf("expected 2 DataFlowShapes after enforceSemantic, got %d", got)
	}

	// Also verify that if a DataFlow is unstaged (leaving a dangling DataFlowShape),
	// Commit (which runs beforeCommit -> enforceSemantic) cleans and unstages the shape without nil pointer dereference
	dataFlows = stage.GetInstancesSorted[*models.DataFlow]()
	dataFlows[0].UnstageVoid(stage)
	stage.Commit()

	if got := len(stage.GetInstancesSorted[*models.DataFlow]()); got != 1 {
		t.Errorf("expected 1 DataFlow after unstaging one, got %d", got)
	}
	if got := len(stage.GetInstancesSorted[*models.DataFlowShape]()); got != 1 {
		t.Errorf("expected 1 DataFlowShape after unstaging its DataFlow, got %d", got)
	}
}

func TestIssue1503_DataShapeSelectAndResize(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("process", "../cmd/process/data/stage.go", "", true, true, true)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)

	svgObj := stager.GetSvgObject()
	if svgObj == nil || len(svgObj.Layers) == 0 {
		t.Fatalf("expected SVG object with at least 1 layer")
	}
	layer := svgObj.Layers[0]

	// Find the svg.Rect for "Order Confirmation"
	var orderConfirmationRect *svg.Rect
	for _, r := range layer.Rects {
		if r.Name == "Order Confirmation" {
			orderConfirmationRect = r
			break
		}
	}
	if orderConfirmationRect == nil {
		t.Fatalf("expected to find an svg.Rect for Data 'Order Confirmation'")
	}
	if !orderConfirmationRect.CanHaveLeftHandle || !orderConfirmationRect.CanHaveRightHandle {
		t.Errorf("expected Data svg.Rect to have left and right resize handles enabled")
	}
	if orderConfirmationRect.OnSelect == nil || orderConfirmationRect.OnResize == nil {
		t.Fatalf("expected Data svg.Rect to have OnSelect and OnResize callbacks")
	}

	// 1. Selecting the Data rect should update the Probe Form with the Data ("Order Confirmation"), not the Participant
	orderConfirmationRect.OnSelect()
	formStage := stack.Probe.GetFormStage()
	formGroups := formStage.GetInstancesSorted[*form.FormGroup]()
	if len(formGroups) == 0 {
		t.Fatalf("expected Probe FormGroup to be populated after selecting Data rect")
	}
	if formGroups[0].Label != "Order Confirmation" {
		t.Errorf("expected Probe FormGroup Label to be 'Order Confirmation', got %q", formGroups[0].Label)
	}

	// 2. Resizing the Data rect narrower should wrap the text into multiple lines and increase rect height
	initialHeight := orderConfirmationRect.Height
	orderConfirmationRect.OnResize(orderConfirmationRect.X, orderConfirmationRect.Y, 90.0, orderConfirmationRect.Height)

	svgObjAfter := stager.GetSvgObject()
	var resizedRect *svg.Rect
	for _, r := range svgObjAfter.Layers[0].Rects {
		if r.Name == "Order Confirmation" && r.Width == 90.0 {
			resizedRect = r
			break
		}
	}
	if resizedRect == nil {
		t.Fatalf("expected to find resized svg.Rect with Width=90.0 for 'Order Confirmation'")
	}
	if len(resizedRect.RectAnchoredTexts) == 0 {
		t.Fatalf("expected RectAnchoredText inside Data svg.Rect")
	}
	wrappedContent := resizedRect.RectAnchoredTexts[0].Content
	if !strings.Contains(wrappedContent, "\n") {
		t.Errorf("expected 'Order Confirmation' to wrap across multiple lines at Width=90.0, got %q", wrappedContent)
	}
	if resizedRect.Height <= initialHeight {
		t.Errorf("expected wrapped Data rect height (%v) to be greater than single-line height (%v)", resizedRect.Height, initialHeight)
	}
}

func ensureFullProcessDiagramChecked(stage *models.Stage) {
	needSwitch := false
	for _, d := range stage.GetInstancesSorted[*models.DiagramProcess]() {
		if d.Name == "Order to Cash - Full Process" && !d.IsChecked {
			needSwitch = true
		}
	}
	if needSwitch {
		for _, d := range stage.GetInstancesSorted[*models.DiagramProcess]() {
			d.IsChecked = (d.Name == "Order to Cash - Full Process")
		}
		stage.Commit()
	}
}

func TestIssue1528_ParticipantResourceAndDataSVGIcons(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("process", "../cmd/process/data/stage.go", "", true, true, true)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)
	ensureFullProcessDiagramChecked(stack.Stage)

	svgObj := stager.GetSvgObject()
	if svgObj == nil || len(svgObj.Layers) == 0 {
		t.Fatalf("expected SVG object with at least 1 layer")
	}
	layer := svgObj.Layers[0]

	rectByName := make(map[string]*svg.Rect)
	for _, r := range layer.Rects {
		rectByName[r.Name] = r
	}

	// 1. Internal swimlane participants: header icon (negative Y_Offset) + allocated resource icons (positive Y_Offset)
	for _, laneName := range []string{
		"Sales & Order Desk-Order to Cash - Full Process",
		"Warehouse & Logistics-Order to Cash - Full Process",
		"Finance & Billing-Order to Cash - Full Process",
	} {
		r := rectByName[laneName]
		if r == nil {
			t.Fatalf("missing swimlane rect %q", laneName)
		}
		hasHeaderIcon := false
		hasResourceIcon := false
		for _, p := range r.RectAnchoredPaths {
			if p.Y_Offset < 0 {
				hasHeaderIcon = true
			}
			if p.Y_Offset > 0 {
				hasResourceIcon = true
			}
		}
		if !hasHeaderIcon {
			t.Errorf("swimlane %q missing participant header icon RectAnchoredPath", laneName)
		}
		if !hasResourceIcon {
			t.Errorf("swimlane %q missing allocated resource icon RectAnchoredPath", laneName)
		}
		if len(r.RectAnchoredTexts) == 0 || r.RectAnchoredTexts[0].X_Offset <= 0 {
			t.Errorf("swimlane %q title was not shifted right for left icon", laneName)
		}
	}

	// 2. External participants: left-aligned icon + shifted title
	for _, extName := range []string{
		"Customer-Order to Cash - Full Process",
		"Logistics Carrier-Order to Cash - Full Process",
	} {
		r := rectByName[extName]
		if r == nil {
			t.Fatalf("missing external participant rect %q", extName)
		}
		if len(r.RectAnchoredPaths) == 0 {
			t.Errorf("external participant %q missing icon RectAnchoredPaths", extName)
		}
		if len(r.RectAnchoredTexts) == 0 || r.RectAnchoredTexts[0].X_Offset <= 0 {
			t.Errorf("external participant %q title was not shifted right for left icon", extName)
		}
	}

	// 3. Data items on data flows: left-aligned 16x16 icon + leftMargin=24
	for _, dataName := range []string{
		"Purchase Order",
		"Order Confirmation",
		"Bill of Lading",
		"Commercial Invoice",
		"Payment Remittance",
	} {
		r := rectByName[dataName]
		if r == nil {
			t.Fatalf("missing data rect %q", dataName)
		}
		if len(r.RectAnchoredPaths) == 0 {
			t.Errorf("data rect %q missing icon RectAnchoredPaths", dataName)
		}
		if len(r.RectAnchoredTexts) == 0 || r.RectAnchoredTexts[0].X_Offset != 24.0 {
			t.Errorf("data rect %q expected title X_Offset=24.0, got %v", dataName, r.RectAnchoredTexts[0].X_Offset)
		}
	}

	// 4. Static website SVG string export includes rendered icon paths
	svgOut, _, _ := svgObj.GenerateString()
	if !strings.Contains(svgOut, "<svg") || !strings.Contains(svgOut, "scale(") {
		t.Errorf("expected svgObj.GenerateString() to output valid SVG with scaled icon paths")
	}
}

func TestIssue1545_ProcessNameInTopHeader(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("process", "../cmd/process/data/stage.go", "", true, true, true)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)
	ensureFullProcessDiagramChecked(stack.Stage)

	svgObj := stager.GetSvgObject()
	if svgObj == nil || len(svgObj.Layers) == 0 {
		t.Fatalf("expected SVG object with at least 1 layer")
	}
	layer := svgObj.Layers[0]

	var processRect *svg.Rect
	var salesLaneRect *svg.Rect
	for _, r := range layer.Rects {
		if r.Name == "Order to Cash" {
			processRect = r
		}
		if r.Name == "Sales & Order Desk-Order to Cash - Full Process" {
			salesLaneRect = r
		}
	}
	if processRect == nil {
		t.Fatalf("expected to find process svg.Rect named 'Order to Cash'")
	}
	if salesLaneRect == nil {
		t.Fatalf("expected to find swimlane svg.Rect for 'Sales & Order Desk'")
	}
	if len(processRect.RectAnchoredTexts) == 0 {
		t.Fatalf("expected process svg.Rect to have a title RectAnchoredText")
	}

	title := processRect.RectAnchoredTexts[0]
	if title.Content != "Order to Cash" {
		t.Errorf("expected process title Content 'Order to Cash', got %q", title.Content)
	}
	if title.RectAnchorType != svg.RECT_TOP {
		t.Errorf("expected process title RectAnchorType %q, got %q", svg.RECT_TOP, title.RectAnchorType)
	}
	if title.Y_Offset != 30 {
		t.Errorf("expected process title Y_Offset 30, got %v", title.Y_Offset)
	}

	// Ensure the title anchor Y sits strictly inside the top header band above the swimlane title boxes
	titleAnchorY := processRect.Y + title.Y_Offset
	laneTitleTopY := salesLaneRect.Y // swimlane titleBox has Y_Offset = -60
	if len(salesLaneRect.RectAnchoredRects) > 0 {
		laneTitleTopY = salesLaneRect.Y + salesLaneRect.RectAnchoredRects[0].Y_Offset
	}
	if titleAnchorY <= processRect.Y || titleAnchorY >= laneTitleTopY {
		t.Errorf("expected process title anchor Y (%v) to be inside top header band (%v, %v)",
			titleAnchorY, processRect.Y, laneTitleTopY)
	}
}
