package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/fullstack-lang/gong/dsm/project/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/project/go/models"
	tree_models "github.com/fullstack-lang/gong/lib/tree/go/models"
)

var expectedProjectExamples = []string{
	"cloud_platform_migration.go",
	"complex_schedule.go",
	"eurocontrol_nmd.go",
	"resource_allocation_schedule.go",
	"simple_product_launch.go",
	"simple_sprint_release.go",
	"starline_program.go",
}

func utcDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func addWBSRecursiveShapes(stage *models.Stage, diag *models.Diagram, root *models.Task, boxW, boxH float64) {
	var walk func(t *models.Task, isRoot bool)
	walk = func(t *models.Task, isRoot bool) {
		ts := (&models.TaskShape{
			Name:       diag.Name + "-" + t.Name,
			Task:       t,
			IsShowDate: !isRoot && len(t.SubTasks) == 0 && !t.Start.IsZero(),
			RectShape: models.RectShape{
				Width:  boxW,
				Height: boxH,
			},
		}).Stage(stage)
		diag.Task_Shapes = append(diag.Task_Shapes, ts)

		if !isRoot {
			cs := (&models.TaskCompositionShape{
				Name: diag.Name + "-comp-" + t.Name,
				Task: t,
			}).Stage(stage)
			diag.TaskComposition_Shapes = append(diag.TaskComposition_Shapes, cs)
		}
		for _, sub := range t.SubTasks {
			walk(sub, false)
		}
	}
	walk(root, true)
}

func addPBSRecursiveShapes(stage *models.Stage, diag *models.Diagram, root *models.Product, boxW, boxH float64) {
	var walk func(p *models.Product, isRoot bool)
	walk = func(p *models.Product, isRoot bool) {
		ps := (&models.ProductShape{
			Name:    diag.Name + "-" + p.Name,
			Product: p,
			RectShape: models.RectShape{
				Width:  boxW,
				Height: boxH,
			},
		}).Stage(stage)
		diag.Product_Shapes = append(diag.Product_Shapes, ps)

		if !isRoot {
			cs := (&models.ProductCompositionShape{
				Name:    diag.Name + "-comp-" + p.Name,
				Product: p,
			}).Stage(stage)
			diag.ProductComposition_Shapes = append(diag.ProductComposition_Shapes, cs)
		}
		for _, sub := range p.SubProducts {
			walk(sub, false)
		}
	}
	walk(root, true)
}

func addRBSRecursiveShapes(stage *models.Stage, diag *models.Diagram, root *models.Resource, boxW, boxH float64) {
	var walk func(r *models.Resource, isRoot bool)
	walk = func(r *models.Resource, isRoot bool) {
		rs := (&models.ResourceShape{
			Name:     diag.Name + "-" + r.Name,
			Resource: r,
			RectShape: models.RectShape{
				Width:  boxW,
				Height: boxH,
			},
		}).Stage(stage)
		diag.Resource_Shapes = append(diag.Resource_Shapes, rs)

		if !isRoot {
			cs := (&models.ResourceCompositionShape{
				Name:     diag.Name + "-comp-" + r.Name,
				Resource: r,
			}).Stage(stage)
			diag.ResourceComposition_Shapes = append(diag.ResourceComposition_Shapes, cs)
		}
		for _, sub := range r.SubResources {
			walk(sub, false)
		}
	}
	walk(root, true)
}

func addGanttPredecessorLink(stage *models.Stage, diag *models.Diagram, pred, succ *models.Task, sameLane bool) {
	link := (&models.TaskPredecessorShape{
		Name:        diag.Name + "-" + pred.Name + "-" + succ.Name,
		Predecessor: pred,
		Task:        succ,
	}).Stage(stage)
	if sameLane {
		link.StartOrientation = models.ORIENTATION_VERTICAL
		link.EndOrientation = models.ORIENTATION_VERTICAL
		link.StartRatio = 0.85
		link.EndRatio = 0.15
		link.CornerOffsetRatio = -0.35
	} else {
		link.StartOrientation = models.ORIENTATION_VERTICAL
		link.EndOrientation = models.ORIENTATION_HORIZONTAL
		link.StartRatio = 0.88
		link.EndRatio = 0.50
		link.CornerOffsetRatio = 0.50
	}
	diag.TaskPredecessorShapes = append(diag.TaskPredecessorShapes, link)
}

func settleAndMarshallProjectExample(t *testing.T, stack *level1stack.Level1Stack, primaryChecked *models.Diagram, outPath string) {
	t.Helper()
	for _, task := range stack.Stage.GetInstancesSorted[*models.Task]() {
		if task.IsEndDateComputedFromDuration && task.End.IsZero() && !task.Start.IsZero() && task.IsAllDay && !task.IsMilestone && task.DurationDays > 0 {
			task.End = task.Start.AddDate(0, 0, int(task.DurationDays)-1)
		}
	}
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe, "")
	stage := stack.Stage

	allDiagrams := stage.GetInstancesSorted[*models.Diagram]()
	for _, d := range allDiagrams {
		for _, other := range allDiagrams {
			other.IsChecked = (other == d)
		}
		stage.Commit()
		if !d.IsTimeDiagram {
			d.Layout(stager)
			d.LayoutLinks(stager)
			stage.Commit()
		}
	}

	for _, d := range allDiagrams {
		d.IsChecked = (d == primaryChecked)
	}
	stage.Commit()
	stage.Commit()

	stage.Squash()
	stage.MarshallFile(outPath, "github.com/fullstack-lang/gong/dsm/project/go/models", "main")
}

func generateSimpleProductLaunch(t *testing.T) {
	t.Helper()
	stack := level1stack.NewLevel1StackDelta("gen_simple_product_launch", "", "", true, false, false)
	stage := stack.Stage

	lib := (&models.Library{
		Name:              "Edge IoT Gateway Product Launch",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8,
	}).Stage(stage)

	// Deliverables (PBS)
	pRoot := (&models.Product{
		Name:            "Edge Gateway v1.0 Launch Package",
		Description:     "Complete hardware, embedded firmware, and cloud provisioning release bundle",
		LayoutDirection: models.Vertical,
		IsExpanded:      true,
	}).Stage(stage)
	pHW := (&models.Product{
		Name:        "Certified Gateway Hardware Batch",
		Description: "CE/FCC certified industrial IoT gateway units",
	}).Stage(stage)
	pPortal := (&models.Product{
		Name:        "Fleet Provisioning Web Portal",
		Description: "Zero-touch onboarding and telemetry web dashboard",
	}).Stage(stage)
	pDocs := (&models.Product{
		Name:        "Distributor Onboarding & API Kit",
		Description: "Quick-start guides, OpenAPI specs, and channel launch assets",
	}).Stage(stage)
	pRoot.SubProducts = []*models.Product{pHW, pPortal, pDocs}
	lib.RootProducts = []*models.Product{pRoot}

	// Assigned Resources (RBS)
	rEmbedded := (&models.Resource{
		Name:        "Embedded Systems Engineer",
		Description: "Responsible for PCB bring-up, OTA bootloader, and EMC testing",
	}).Stage(stage)
	rWeb := (&models.Resource{
		Name:        "Full-Stack Web Engineer",
		Description: "Responsible for cloud fleet dashboard and device provisioning APIs",
	}).Stage(stage)
	rPM := (&models.Resource{
		Name:        "Product Launch Manager",
		Description: "Accountable for certification sign-off, field trials, and channel readiness",
	}).Stage(stage)
	lib.RootResources = []*models.Resource{rEmbedded, rWeb, rPM}

	// Two Phases / TaskGroups
	tgHardware := (&models.TaskGroup{Name: "Hardware & Firmware Readiness"}).Stage(stage)
	tgLaunch := (&models.TaskGroup{Name: "Web Portal & Go-To-Market"}).Stage(stage)
	lib.RootTaskGroups = []*models.TaskGroup{tgHardware, tgLaunch}

	// 6 Tasks + 2 Milestones across a 6-week launch schedule (May 4 - June 12, 2026)
	t1 := (&models.Task{
		Name:                          "Enclosure & PCB Final Verification",
		Description:                   "Thermal chamber validation and DVT board electrical verification",
		Start:                         utcDate(2026, time.May, 4),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgHardware},
	}).Stage(stage)

	t2 := (&models.Task{
		Name:                          "OTA Bootloader & Telemetry Firmware",
		Description:                   "Signed firmware update pipeline and MQTT/TLS sensor streaming",
		Start:                         utcDate(2026, time.May, 11),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  10,
		Predecessors:                  []*models.Task{t1},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_075,
		TaskGroups:                    []*models.TaskGroup{tgHardware},
	}).Stage(stage)

	t3 := (&models.Task{
		Name:                          "CE & FCC Pre-Compliance Testing",
		Description:                   "Radiated emissions testing and regulatory technical file assembly",
		Start:                         utcDate(2026, time.May, 21),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  9,
		Predecessors:                  []*models.Task{t2},
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_050,
		Outputs:                       []*models.Product{pHW},
		TaskGroups:                    []*models.TaskGroup{tgHardware},
	}).Stage(stage)

	m1 := (&models.Task{
		Name:           "Hardware Sign-Off Milestone",
		Description:    "Manufacturing release approval following EMC certification pass",
		Start:          utcDate(2026, time.May, 30),
		End:            utcDate(2026, time.May, 30),
		IsMilestone:    true,
		Predecessors:   []*models.Task{t3},
		DependencyType: models.FINISH_TO_START,
		TaskGroups:     []*models.TaskGroup{tgHardware},
	}).Stage(stage)

	t4 := (&models.Task{
		Name:                          "Cloud Provisioning & Fleet Dashboard",
		Description:                   "Device twin registry, alert rules, and tenant RBAC portal",
		Start:                         utcDate(2026, time.May, 11),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  12,
		Predecessors:                  []*models.Task{t1},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_075,
		Outputs:                       []*models.Product{pPortal},
		TaskGroups:                    []*models.TaskGroup{tgLaunch},
	}).Stage(stage)

	t5 := (&models.Task{
		Name:                          "End-to-End Field Trial & Docs",
		Description:                   "Customer pilot site validation with live gateways and web portal",
		Start:                         utcDate(2026, time.June, 1),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  8,
		Predecessors:                  []*models.Task{t3, t4},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Inputs:                        []*models.Product{pHW, pPortal},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_025,
		TaskGroups:                    []*models.TaskGroup{tgLaunch},
	}).Stage(stage)

	t6 := (&models.Task{
		Name:                          "Distributor Onboarding & Launch Readiness",
		Description:                   "Partner portal activation, pricing SKU sync, and press kit",
		Start:                         utcDate(2026, time.June, 9),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  4,
		Predecessors:                  []*models.Task{t5},
		DependencyType:                models.FINISH_TO_START,
		Outputs:                       []*models.Product{pDocs},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_000,
		TaskGroups:                    []*models.TaskGroup{tgLaunch},
	}).Stage(stage)

	m2 := (&models.Task{
		Name:           "Public Product Launch Milestone",
		Description:    "General availability of Edge IoT Gateway v1.0 and web portal",
		Start:          utcDate(2026, time.June, 13),
		End:            utcDate(2026, time.June, 13),
		IsMilestone:    true,
		Predecessors:   []*models.Task{t6},
		DependencyType: models.FINISH_TO_START,
		TaskGroups:     []*models.TaskGroup{tgLaunch},
	}).Stage(stage)

	tgHardware.Tasks = []*models.Task{t1, t2, t3, m1}
	tgLaunch.Tasks = []*models.Task{t4, t5, t6, m2}

	// WBS Hierarchy
	wbsPhase1 := (&models.Task{
		Name:            "Hardware & Firmware Phase",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{t1, t2, t3, m1},
	}).Stage(stage)
	wbsPhase2 := (&models.Task{
		Name:            "Web Portal & Go-To-Market Phase",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{t4, t5, t6, m2},
	}).Stage(stage)
	wbsRoot := (&models.Task{
		Name:            "Edge IoT Gateway Launch Program",
		LayoutDirection: models.Vertical,
		IsExpanded:      true,
		SubTasks:        []*models.Task{wbsPhase1, wbsPhase2},
	}).Stage(stage)
	lib.RootTasks = []*models.Task{wbsRoot}

	// Resource Assignments
	lib.ResourceTasks = []*models.ResourceTask{
		(&models.ResourceTask{Resource: rEmbedded, Task: t1, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rEmbedded, Task: t2, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rEmbedded, Task: t3, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 80}).Stage(stage),
		(&models.ResourceTask{Resource: rWeb, Task: t4, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rWeb, Task: t5, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rPM, Task: t3, RACI: models.RACI_ACCOUNTABLE, ContributionPercentage: 30}).Stage(stage),
		(&models.ResourceTask{Resource: rPM, Task: t5, RACI: models.RACI_ACCOUNTABLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rPM, Task: t6, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
	}

	// Diagram 1: Gantt Schedule (checked)
	ganttDiag := (&models.Diagram{
		Name:                     "Product Launch Gantt",
		IsTimeDiagram:            true,
		IsChecked:                true,
		IsEditable_:              true,
		IsExpanded:               true,
		DrawVerticalTimeLines:    true,
		HideWeekendsPeriod:       true,
		TimeStep:                 1,
		TimeStepScale:            models.WEEKS,
		LaneHeight:               92.0,
		RatioBarToLaneHeight:     0.64,
		YTopMargin:               45.0,
		XLeftText:                15.0,
		TextHeight:               15.0,
		XLeftLanes:               245.0,
		XRightMargin:             1340.0,
		DateYOffset:              16.0,
		IsTaskGroupsNodeExpanded: true,
		IsWBSNodeExpanded:        true,
	}).Stage(stage)

	ganttDiag.TaskGroupShapes = []*models.TaskGroupShape{
		(&models.TaskGroupShape{Name: "Product Launch Gantt-Hardware & Firmware Readiness", TaskGroup: tgHardware}).Stage(stage),
		(&models.TaskGroupShape{Name: "Product Launch Gantt-Web Portal & Go-To-Market", TaskGroup: tgLaunch}).Stage(stage),
	}
	for _, task := range []*models.Task{t1, t2, t3, m1, t4, t5, t6, m2} {
		ts := (&models.TaskShape{
			Name:               ganttDiag.Name + "-" + task.Name,
			Task:               task,
			DisplayVerticalBar: task.IsMilestone,
		}).Stage(stage)
		ganttDiag.Task_Shapes = append(ganttDiag.Task_Shapes, ts)
	}
	addGanttPredecessorLink(stage, ganttDiag, t1, t2, true)
	addGanttPredecessorLink(stage, ganttDiag, t2, t3, true)
	addGanttPredecessorLink(stage, ganttDiag, t1, t4, false)
	addGanttPredecessorLink(stage, ganttDiag, t3, t5, false)
	addGanttPredecessorLink(stage, ganttDiag, t4, t5, true)
	addGanttPredecessorLink(stage, ganttDiag, t5, t6, true)

	// Diagram 2: WBS Tree
	wbsDiag := (&models.Diagram{
		Name:               "Work Breakdown Structure (WBS)",
		IsTimeDiagram:      false,
		IsChecked:          false,
		IsEditable_:        true,
		IsShowPrefix:       true,
		IsInAutoLayoutMode: true,
		DefaultBoxWidth:    260.0,
		DefaultBoxHeigth:   74.0,
		IsWBSNodeExpanded:  true,
	}).Stage(stage)
	addWBSRecursiveShapes(stage, wbsDiag, wbsRoot, 260.0, 74.0)

	lib.Diagrams = []*models.Diagram{ganttDiag, wbsDiag}

	settleAndMarshallProjectExample(t, stack, ganttDiag, filepath.Join("data", "simple_product_launch.go"))
}

func generateSimpleSprintRelease(t *testing.T) {
	t.Helper()
	stack := level1stack.NewLevel1StackDelta("gen_simple_sprint_release", "", "", true, false, false)
	stage := stack.Stage

	lib := (&models.Library{
		Name:              "Two-Sprint Software Release (v2.4)",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8,
	}).Stage(stage)

	// PBS: Release Deliverables
	pRelease := (&models.Product{
		Name:            "Platform Release v2.4",
		Description:     "Production release bundle with OIDC authentication and streaming analytics",
		LayoutDirection: models.Vertical,
		IsExpanded:      true,
	}).Stage(stage)
	pRFC := (&models.Product{
		Name:        "Approved Security & API RFC",
		Description: "Signed architecture specification and OAuth2/OIDC threat model",
	}).Stage(stage)
	pAuth := (&models.Product{
		Name:        "OIDC Auth & RBAC Microservice",
		Description: "Token issuer, JWKS rotation, and tenant authorization middleware",
	}).Stage(stage)
	pAnalytics := (&models.Product{
		Name:        "Streaming Analytics Engine",
		Description: "Windowed aggregation gRPC/REST endpoints",
	}).Stage(stage)
	pHelm := (&models.Product{
		Name:        "Signed Container & Helm Chart v2.4",
		Description: "Cosign-verified OCI images, Helm chart, and migration release notes",
	}).Stage(stage)
	pRelease.SubProducts = []*models.Product{pRFC, pAuth, pAnalytics, pHelm}
	lib.RootProducts = []*models.Product{pRelease}

	// RBS: Sprint Squad
	rSquad := (&models.Resource{
		Name:            "Core Platform Squad",
		Description:     "Cross-functional product engineering squad delivering v2.4",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	rLead := (&models.Resource{
		Name:        "Staff Backend Lead",
		Description: "Architecture design, streaming engine, and canary oversight",
	}).Stage(stage)
	rSec := (&models.Resource{
		Name:        "Security & Identity Engineer",
		Description: "OIDC token service, RBAC enforcement, and penetration remediation",
	}).Stage(stage)
	rQA := (&models.Resource{
		Name:        "QA & Release Automation Engineer",
		Description: "Contract/load test harness and GitOps Helm release pipeline",
	}).Stage(stage)
	rSquad.SubResources = []*models.Resource{rLead, rSec, rQA}
	lib.RootResources = []*models.Resource{rSquad}

	// Two Sprint TaskGroups
	tgSprint1 := (&models.TaskGroup{Name: "Sprint 1: Architecture & Implementation"}).Stage(stage)
	tgSprint2 := (&models.TaskGroup{Name: "Sprint 2: Verification & Release"}).Stage(stage)
	lib.RootTaskGroups = []*models.TaskGroup{tgSprint1, tgSprint2}

	// Sprint 1 Tasks (Sept 7 - Sept 18, 2026)
	s1T1 := (&models.Task{
		Name:                          "Architecture RFC & Threat Model",
		Description:                   "Finalize OpenAPI contracts, token claims schema, and STRIDE review",
		Start:                         utcDate(2026, time.September, 7),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  3,
		DependencyType:                models.FINISH_TO_START,
		Outputs:                       []*models.Product{pRFC},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgSprint1},
	}).Stage(stage)

	s1T2 := (&models.Task{
		Name:                          "OIDC Token Service & RBAC Middleware",
		Description:                   "Implement PKCE login flow, refresh rotation, and policy middleware",
		Start:                         utcDate(2026, time.September, 10),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  7,
		Predecessors:                  []*models.Task{s1T1},
		DependencyType:                models.FINISH_TO_START,
		Inputs:                        []*models.Product{pRFC},
		Outputs:                       []*models.Product{pAuth},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgSprint1},
	}).Stage(stage)

	s1T3 := (&models.Task{
		Name:                          "Streaming Aggregation Endpoints",
		Description:                   "Build real-time rollup queries, cursor pagination, and Prometheus metrics",
		Start:                         utcDate(2026, time.September, 10),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  9,
		Predecessors:                  []*models.Task{s1T1},
		DependencyType:                models.FINISH_TO_START,
		Inputs:                        []*models.Product{pRFC},
		Outputs:                       []*models.Product{pAnalytics},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_075,
		TaskGroups:                    []*models.TaskGroup{tgSprint1},
	}).Stage(stage)

	s1M1 := (&models.Task{
		Name:           "Sprint 1 Feature Freeze Milestone",
		Description:    "All v2.4 feature branches merged to release staging",
		Start:          utcDate(2026, time.September, 19),
		End:            utcDate(2026, time.September, 19),
		IsMilestone:    true,
		Predecessors:   []*models.Task{s1T2, s1T3},
		DependencyType: models.FINISH_TO_START,
		TaskGroups:     []*models.TaskGroup{tgSprint1},
	}).Stage(stage)

	// Sprint 2 Tasks (Sept 21 - Oct 2, 2026)
	s2T1 := (&models.Task{
		Name:                          "Contract & k6 Load Testing Suite",
		Description:                   "Verify p99 latency under 5k RPS sustained load and API backward compatibility",
		Start:                         utcDate(2026, time.September, 21),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{s1T3},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Inputs:                        []*models.Product{pAuth, pAnalytics},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_050,
		TaskGroups:                    []*models.TaskGroup{tgSprint2},
	}).Stage(stage)

	s2T2 := (&models.Task{
		Name:                          "Security Audit & Bug Triage",
		Description:                   "Resolve OWASP ZAP findings, dependency CVEs, and edge-case race conditions",
		Start:                         utcDate(2026, time.September, 28),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  3,
		Predecessors:                  []*models.Task{s2T1},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_025,
		TaskGroups:                    []*models.TaskGroup{tgSprint2},
	}).Stage(stage)

	s2T3 := (&models.Task{
		Name:                          "Helm Chart Packaging & Canary Rollout",
		Description:                   "Sign OCI artifacts, publish Helm chart, and promote progressive canary",
		Start:                         utcDate(2026, time.October, 1),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  2,
		Predecessors:                  []*models.Task{s2T2},
		DependencyType:                models.FINISH_TO_START,
		Outputs:                       []*models.Product{pHelm},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_000,
		TaskGroups:                    []*models.TaskGroup{tgSprint2},
	}).Stage(stage)

	s2M1 := (&models.Task{
		Name:           "Release v2.4 GA Milestone",
		Description:    "100% production traffic served on v2.4 with release notes published",
		Start:          utcDate(2026, time.October, 3),
		End:            utcDate(2026, time.October, 3),
		IsMilestone:    true,
		Predecessors:   []*models.Task{s2T3},
		DependencyType: models.FINISH_TO_START,
		TaskGroups:     []*models.TaskGroup{tgSprint2},
	}).Stage(stage)

	tgSprint1.Tasks = []*models.Task{s1T1, s1T2, s1T3, s1M1}
	tgSprint2.Tasks = []*models.Task{s2T1, s2T2, s2T3, s2M1}

	wbsSprint1 := (&models.Task{
		Name:            "Sprint 1: Architecture & Implementation",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{s1T1, s1T2, s1T3, s1M1},
	}).Stage(stage)
	wbsSprint2 := (&models.Task{
		Name:            "Sprint 2: Verification & Release",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{s2T1, s2T2, s2T3, s2M1},
	}).Stage(stage)
	wbsRoot := (&models.Task{
		Name:            "Release v2.4 Two-Sprint Schedule",
		LayoutDirection: models.Vertical,
		IsExpanded:      true,
		SubTasks:        []*models.Task{wbsSprint1, wbsSprint2},
	}).Stage(stage)
	lib.RootTasks = []*models.Task{wbsRoot}

	// Resource Assignments
	rtLead1 := (&models.ResourceTask{Resource: rLead, Task: s1T1, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 60}).Stage(stage)
	rtLead2 := (&models.ResourceTask{Resource: rLead, Task: s1T3, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage)
	rtLead3 := (&models.ResourceTask{Resource: rLead, Task: s2T3, RACI: models.RACI_ACCOUNTABLE, ContributionPercentage: 40}).Stage(stage)
	rtSec1 := (&models.ResourceTask{Resource: rSec, Task: s1T1, RACI: models.RACI_CONSULTED, ContributionPercentage: 40}).Stage(stage)
	rtSec2 := (&models.ResourceTask{Resource: rSec, Task: s1T2, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage)
	rtSec3 := (&models.ResourceTask{Resource: rSec, Task: s2T2, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage)
	rtQA1 := (&models.ResourceTask{Resource: rQA, Task: s2T1, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage)
	rtQA2 := (&models.ResourceTask{Resource: rQA, Task: s2T3, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 80}).Stage(stage)
	lib.ResourceTasks = []*models.ResourceTask{rtLead1, rtLead2, rtLead3, rtSec1, rtSec2, rtSec3, rtQA1, rtQA2}

	// Diagram 1: Sprint Gantt (checked)
	ganttDiag := (&models.Diagram{
		Name:                     "Sprint Release Gantt",
		IsTimeDiagram:            true,
		IsChecked:                true,
		IsEditable_:              true,
		IsExpanded:               true,
		DrawVerticalTimeLines:    true,
		HideWeekendsPeriod:       true,
		TimeStep:                 1,
		TimeStepScale:            models.WEEKS,
		LaneHeight:               95.0,
		RatioBarToLaneHeight:     0.64,
		YTopMargin:               45.0,
		XLeftText:                15.0,
		TextHeight:               15.0,
		XLeftLanes:               265.0,
		XRightMargin:             1350.0,
		DateYOffset:              16.0,
		IsTaskGroupsNodeExpanded: true,
		IsWBSNodeExpanded:        true,
	}).Stage(stage)

	ganttDiag.TaskGroupShapes = []*models.TaskGroupShape{
		(&models.TaskGroupShape{Name: "Sprint Release Gantt-Sprint 1", TaskGroup: tgSprint1}).Stage(stage),
		(&models.TaskGroupShape{Name: "Sprint Release Gantt-Sprint 2", TaskGroup: tgSprint2}).Stage(stage),
	}
	for _, task := range []*models.Task{s1T1, s1T2, s1T3, s1M1, s2T1, s2T2, s2T3, s2M1} {
		ts := (&models.TaskShape{
			Name:               ganttDiag.Name + "-" + task.Name,
			Task:               task,
			DisplayVerticalBar: task.IsMilestone,
		}).Stage(stage)
		ganttDiag.Task_Shapes = append(ganttDiag.Task_Shapes, ts)
	}
	// Offset s1T2 vs s1T3 visual overlap clarity via predecessor links
	addGanttPredecessorLink(stage, ganttDiag, s1T1, s1T3, true)
	addGanttPredecessorLink(stage, ganttDiag, s1T3, s2T1, false)
	addGanttPredecessorLink(stage, ganttDiag, s2T1, s2T2, true)
	addGanttPredecessorLink(stage, ganttDiag, s2T2, s2T3, true)

	// Diagram 2: WBS & PBS Deliverables
	wbsPbsDiag := (&models.Diagram{
		Name:               "Sprint WBS & Deliverables (PBS)",
		IsTimeDiagram:      false,
		IsChecked:          false,
		IsEditable_:        true,
		IsShowPrefix:       true,
		IsInAutoLayoutMode: true,
		DefaultBoxWidth:    255.0,
		DefaultBoxHeigth:   72.0,
		IsPBSNodeExpanded:  true,
		IsWBSNodeExpanded:  true,
	}).Stage(stage)
	addPBSRecursiveShapes(stage, wbsPbsDiag, pRelease, 255.0, 72.0)
	addWBSRecursiveShapes(stage, wbsPbsDiag, wbsRoot, 255.0, 72.0)
	wbsPbsDiag.TaskOutputShapes = []*models.TaskOutputShape{
		(&models.TaskOutputShape{Name: "out-rfc", Task: s1T1, Product: pRFC}).Stage(stage),
		(&models.TaskOutputShape{Name: "out-auth", Task: s1T2, Product: pAuth}).Stage(stage),
		(&models.TaskOutputShape{Name: "out-analytics", Task: s1T3, Product: pAnalytics}).Stage(stage),
		(&models.TaskOutputShape{Name: "out-helm", Task: s2T3, Product: pHelm}).Stage(stage),
	}

	// Diagram 3: Squad RBS
	rbsDiag := (&models.Diagram{
		Name:                    "Squad Resources (RBS)",
		IsTimeDiagram:           false,
		IsChecked:               false,
		IsEditable_:             true,
		IsShowPrefix:            true,
		IsInAutoLayoutMode:      true,
		DefaultBoxWidth:         260.0,
		DefaultBoxHeigth:        72.0,
		IsResourcesNodeExpanded: true,
	}).Stage(stage)
	addRBSRecursiveShapes(stage, rbsDiag, rSquad, 260.0, 72.0)

	lib.Diagrams = []*models.Diagram{ganttDiag, wbsPbsDiag, rbsDiag}

	settleAndMarshallProjectExample(t, stack, ganttDiag, filepath.Join("data", "simple_sprint_release.go"))
}

func generateCloudPlatformMigration(t *testing.T) {
	t.Helper()
	stack := level1stack.NewLevel1StackDelta("gen_cloud_platform_migration", "", "", true, false, false)
	stage := stack.Stage

	lib := (&models.Library{
		Name:              "Enterprise Multi-Region Cloud Platform Migration",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8,
	}).Stage(stage)

	// 1. PBS Deliverables Hierarchy (3 tiers: Root -> 4 Domain Subsystems -> 8 Deliverables)
	pbsRoot := (&models.Product{
		Name:            "Multi-Region Cloud Platform Deliverables",
		Description:     "Target active-active cloud architecture, zero-trust foundation, replicated data fabric, and cutover artifacts",
		LayoutDirection: models.Vertical,
		IsExpanded:      true,
	}).Stage(stage)

	pbsArch := (&models.Product{
		Name:            "Architecture & Compliance Package",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	pInventory := (&models.Product{Name: "Dependency Graph & Wave Plan", Description: "CMDB service dependency map and migration wave runbook"}).Stage(stage)
	pRefArch := (&models.Product{Name: "Active-Active Blueprint & DORA Sign-Off", Description: "ARB-approved multi-region architecture and regulatory compliance dossier"}).Stage(stage)
	pbsArch.SubProducts = []*models.Product{pInventory, pRefArch}

	pbsLZ := (&models.Product{
		Name:            "Zero-Trust Landing Zone",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	pIaC := (&models.Product{Name: "Terraform Landing Zone & Transit Mesh", Description: "Signed Terraform modules, BGP Direct Connect, and hub-spoke VPCs"}).Stage(stage)
	pIdentity := (&models.Product{Name: "SPIFFE Identity & Multi-Region K8s", Description: "SPIRE workload attestation, KMS HSM keys, and GitOps Kubernetes clusters"}).Stage(stage)
	pbsLZ.SubProducts = []*models.Product{pIaC, pIdentity}

	pbsData := (&models.Product{
		Name:            "Replicated Stateful Data Fabric",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	pPostgres := (&models.Product{Name: "HA PostgreSQL & CDC Pipeline", Description: "Multi-region logical replication cluster with Debezium CDC"}).Stage(stage)
	pKafka := (&models.Product{Name: "Mirrored Kafka Event Mesh", Description: "Cross-region Kafka clusters with MirrorMaker2 and schema parity report"}).Stage(stage)
	pbsData.SubProducts = []*models.Product{pPostgres, pKafka}

	pbsCutover := (&models.Product{
		Name:            "Production Cutover & Decommission Dossier",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	pSLO := (&models.Product{Name: "Live Production Traffic & SLO Dashboards", Description: "100% cloud ingress serving under error-budget guardrails"}).Stage(stage)
	pDecomm := (&models.Product{Name: "Legacy DC Exit & FinOps Audit Certificate", Description: "Sanitized hardware decommission sign-off and FinOps cost realization report"}).Stage(stage)
	pbsCutover.SubProducts = []*models.Product{pSLO, pDecomm}

	pbsRoot.SubProducts = []*models.Product{pbsArch, pbsLZ, pbsData, pbsCutover}
	lib.RootProducts = []*models.Product{pbsRoot}

	// 2. RBS Engineering Teams Hierarchy
	rbsRoot := (&models.Resource{
		Name:            "Cloud Migration Program Office",
		Description:     "Executive steering and cross-regional architecture governance",
		LayoutDirection: models.Vertical,
		IsExpanded:      true,
	}).Stage(stage)

	teamArch := (&models.Resource{
		Name:            "Architecture & FinOps Practice",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	rPrincipalArch := (&models.Resource{Name: "Principal Cloud Architect", Description: "Leads multi-region active-active design and ARB gate reviews"}).Stage(stage)
	rFinOps := (&models.Resource{Name: "FinOps & Program Lead", Description: "Owns TCO baseline, wave scheduling, and legacy datacenter exit"}).Stage(stage)
	teamArch.SubResources = []*models.Resource{rPrincipalArch, rFinOps}

	teamPlatform := (&models.Resource{
		Name:            "Platform & Network Engineering",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	rNetEng := (&models.Resource{Name: "Cloud Network Transit Squad", Description: "Direct Connect BGP, hub-spoke transit mesh, and weighted DNS"}).Stage(stage)
	rK8sEng := (&models.Resource{Name: "Kubernetes & GitOps Squad", Description: "Terraform landing zone, multi-region K8s, and ArgoCD pipelines"}).Stage(stage)
	teamPlatform.SubResources = []*models.Resource{rNetEng, rK8sEng}

	teamSec := (&models.Resource{
		Name:            "Zero-Trust Security Engineering",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	rSecArch := (&models.Resource{Name: "IAM & Cryptography Squad", Description: "DORA threat modeling, SPIFFE/SPIRE mTLS, and HSM KMS"}).Stage(stage)
	teamSec.SubResources = []*models.Resource{rSecArch}

	teamDataSRE := (&models.Resource{
		Name:            "Stateful Data & SRE Operations",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	rDBRE := (&models.Resource{Name: "Database & Streaming Reliability Squad", Description: "PostgreSQL CDC replication, Kafka MirrorMaker2, and data parity"}).Stage(stage)
	rSRE := (&models.Resource{Name: "Production SRE & Chaos Squad", Description: "Failover GameDays, cutover rehearsals, and 24x7 hypercare"}).Stage(stage)
	teamDataSRE.SubResources = []*models.Resource{rDBRE, rSRE}

	rbsRoot.SubResources = []*models.Resource{teamArch, teamPlatform, teamSec, teamDataSRE}
	lib.RootResources = []*models.Resource{rbsRoot}

	// 3. Four Major Program Phases (TaskGroups)
	tgPhase1 := (&models.TaskGroup{Name: "1. Discovery & Architecture"}).Stage(stage)
	tgPhase2 := (&models.TaskGroup{Name: "2. Zero-Trust Landing Zone"}).Stage(stage)
	tgPhase3 := (&models.TaskGroup{Name: "3. Stateful DB & Kafka Migration"}).Stage(stage)
	tgPhase4 := (&models.TaskGroup{Name: "4. Production Cutover & Hypercare"}).Stage(stage)
	lib.RootTaskGroups = []*models.TaskGroup{tgPhase1, tgPhase2, tgPhase3, tgPhase4}

	// Phase 1 Tasks (April 6 - May 1, 2026)
	p1T1 := (&models.Task{
		Name:                          "Workload Inventory & Dependency Graph",
		Description:                   "Automated network flow discovery across 140 microservices and 18 databases",
		Start:                         utcDate(2026, time.April, 6),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgPhase1},
	}).Stage(stage)

	p1T2 := (&models.Task{
		Name:                          "Multi-Region Active-Active Architecture",
		Description:                   "Design EU-West and EU-Central cell topology, ingress routing, and quorum strategy",
		Start:                         utcDate(2026, time.April, 13),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  8,
		Predecessors:                  []*models.Task{p1T1},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgPhase1},
	}).Stage(stage)

	p1T3 := (&models.Task{
		Name:                          "DORA & SOC2 Threat Model Sign-Off",
		Description:                   "Data residency controls, customer-managed KMS policies, and resilience audit",
		Start:                         utcDate(2026, time.April, 21),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  4,
		Predecessors:                  []*models.Task{p1T2},
		DependencyType:                models.FINISH_TO_START,
		Outputs:                       []*models.Product{pRefArch},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgPhase1},
	}).Stage(stage)

	p1T4 := (&models.Task{
		Name:                          "FinOps TCO Baseline & Wave Runbooks",
		Description:                   "Committed-use reservation model and sequenced migration wave playbook",
		Start:                         utcDate(2026, time.April, 27),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{p1T3},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Outputs:                       []*models.Product{pInventory},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgPhase1},
	}).Stage(stage)

	mGate1 := (&models.Task{
		Name:           "Gate 1: Architecture Review Board Sign-Off",
		Description:    "Formal executive approval of target architecture, security controls, and FinOps budget",
		Start:          utcDate(2026, time.May, 2),
		End:            utcDate(2026, time.May, 2),
		IsMilestone:    true,
		Predecessors:   []*models.Task{p1T4},
		DependencyType: models.FINISH_TO_START,
		TaskGroups:     []*models.TaskGroup{tgPhase1},
	}).Stage(stage)

	// Phase 2 Tasks (May 4 - May 29, 2026)
	p2T1 := (&models.Task{
		Name:                          "Terraform IaC Foundation & Guardrails",
		Description:                   "Account vending machine, OPA policy-as-code checks, and immutable audit logging",
		Start:                         utcDate(2026, time.May, 4),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{p1T4},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Inputs:                        []*models.Product{pRefArch},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgPhase2},
	}).Stage(stage)

	p2T2 := (&models.Task{
		Name:                          "Hub-Spoke Transit Mesh & Direct Connect",
		Description:                   "Redundant 100G hybrid links, BGP failover policies, and private DNS resolvers",
		Start:                         utcDate(2026, time.May, 11),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  8,
		Predecessors:                  []*models.Task{p2T1},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Outputs:                       []*models.Product{pIaC},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_075,
		TaskGroups:                    []*models.TaskGroup{tgPhase2},
	}).Stage(stage)

	p2T3 := (&models.Task{
		Name:                          "SPIFFE Workload Identity & HSM Vault",
		Description:                   "Short-lived mTLS X.509 SVID attestation and regional KMS envelope encryption",
		Start:                         utcDate(2026, time.May, 19),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  4,
		Predecessors:                  []*models.Task{p2T2},
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_075,
		TaskGroups:                    []*models.TaskGroup{tgPhase2},
	}).Stage(stage)

	p2T4 := (&models.Task{
		Name:                          "Multi-Region Kubernetes & GitOps Mesh",
		Description:                   "Regional K8s control planes, Cilium eBPF network policies, and ArgoCD federation",
		Start:                         utcDate(2026, time.May, 25),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{p2T3},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Outputs:                       []*models.Product{pIdentity},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_050,
		TaskGroups:                    []*models.TaskGroup{tgPhase2},
	}).Stage(stage)

	mGate2 := (&models.Task{
		Name:           "Gate 2: Zero-Trust Authority to Operate",
		Description:    "CISO penetration sign-off and production network/identity readiness gate",
		Start:          utcDate(2026, time.May, 30),
		End:            utcDate(2026, time.May, 30),
		IsMilestone:    true,
		Predecessors:   []*models.Task{p2T4},
		DependencyType: models.FINISH_TO_START,
		TaskGroups:     []*models.TaskGroup{tgPhase2},
	}).Stage(stage)

	// Phase 3 Tasks (June 1 - June 26, 2026)
	p3T1 := (&models.Task{
		Name:                          "PostgreSQL Logical Replication & CDC",
		Description:                   "Zero-downtime initial snapshot, Debezium WAL streaming, and conflict monitors",
		Start:                         utcDate(2026, time.June, 1),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  8,
		Predecessors:                  []*models.Task{p2T4},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Inputs:                        []*models.Product{pIaC, pIdentity},
		Outputs:                       []*models.Product{pPostgres},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_050,
		TaskGroups:                    []*models.TaskGroup{tgPhase3},
	}).Stage(stage)

	p3T2 := (&models.Task{
		Name:                          "Kafka MirrorMaker2 & Schema Registry",
		Description:                   "Consumer offset translation, compacted topic sync, and Avro compatibility checks",
		Start:                         utcDate(2026, time.June, 9),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  4,
		Predecessors:                  []*models.Task{p3T1},
		DependencyType:                models.FINISH_TO_START,
		Outputs:                       []*models.Product{pKafka},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_025,
		TaskGroups:                    []*models.TaskGroup{tgPhase3},
	}).Stage(stage)

	p3T3 := (&models.Task{
		Name:                          "Shadow Traffic Replay & Checksum Parity",
		Description:                   "Dual-read traffic mirroring and automated row-hash reconciliation across regions",
		Start:                         utcDate(2026, time.June, 15),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  8,
		Predecessors:                  []*models.Task{p3T2},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_025,
		TaskGroups:                    []*models.TaskGroup{tgPhase3},
	}).Stage(stage)

	p3T4 := (&models.Task{
		Name:                          "Regional Chaos Failover GameDay",
		Description:                   "Simulated EU-West region isolation verifying RPO < 5s and RTO < 60s",
		Start:                         utcDate(2026, time.June, 23),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  4,
		Predecessors:                  []*models.Task{p3T3},
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_000,
		TaskGroups:                    []*models.TaskGroup{tgPhase3},
	}).Stage(stage)

	mGate3 := (&models.Task{
		Name:           "Gate 3: Data Parity & Failover Readiness",
		Description:    "100% checksum parity verified and regional failover SLA certified",
		Start:          utcDate(2026, time.June, 27),
		End:            utcDate(2026, time.June, 27),
		IsMilestone:    true,
		Predecessors:   []*models.Task{p3T4},
		DependencyType: models.FINISH_TO_START,
		TaskGroups:     []*models.TaskGroup{tgPhase3},
	}).Stage(stage)

	// Phase 4 Tasks (June 29 - July 24, 2026)
	p4T1 := (&models.Task{
		Name:                          "Dress Rehearsal Cutover & Rollback Drill",
		Description:                   "Full production runbook rehearsal including write-freeze and instant DNS rollback",
		Start:                         utcDate(2026, time.June, 29),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{p3T4},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Inputs:                        []*models.Product{pInventory, pPostgres, pKafka},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_000,
		TaskGroups:                    []*models.TaskGroup{tgPhase4},
	}).Stage(stage)

	p4T2 := (&models.Task{
		Name:                          "Progressive Weighted DNS Traffic Cutover",
		Description:                   "Canary ingress shift (10% -> 50% -> 100%) with automated SLO burn-rate gates",
		Start:                         utcDate(2026, time.July, 6),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{p4T1},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Outputs:                       []*models.Product{pSLO},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_000,
		TaskGroups:                    []*models.TaskGroup{tgPhase4},
	}).Stage(stage)

	p4T3 := (&models.Task{
		Name:                          "24x7 SRE Hypercare & Latency Tuning",
		Description:                   "Dedicated command-center rotation, connection-pool tuning, and alert calibration",
		Start:                         utcDate(2026, time.July, 13),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{p4T2},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_000,
		TaskGroups:                    []*models.TaskGroup{tgPhase4},
	}).Stage(stage)

	p4T4 := (&models.Task{
		Name:                          "Legacy Datacenter Exit & FinOps Audit",
		Description:                   "Cryptographic storage wipe, lease termination, and unit-economics audit",
		Start:                         utcDate(2026, time.July, 20),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{p4T3},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		Outputs:                       []*models.Product{pDecomm},
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_000,
		TaskGroups:                    []*models.TaskGroup{tgPhase4},
	}).Stage(stage)

	mGate4 := (&models.Task{
		Name:           "Gate 4: Legacy DC Exit & Program Closure",
		Description:    "Legacy datacenter powered down and multi-region platform handed to steady-state SRE",
		Start:          utcDate(2026, time.July, 25),
		End:            utcDate(2026, time.July, 25),
		IsMilestone:    true,
		Predecessors:   []*models.Task{p4T4},
		DependencyType: models.FINISH_TO_START,
		TaskGroups:     []*models.TaskGroup{tgPhase4},
	}).Stage(stage)

	tgPhase1.Tasks = []*models.Task{p1T1, p1T2, p1T3, p1T4, mGate1}
	tgPhase2.Tasks = []*models.Task{p2T1, p2T2, p2T3, p2T4, mGate2}
	tgPhase3.Tasks = []*models.Task{p3T1, p3T2, p3T3, p3T4, mGate3}
	tgPhase4.Tasks = []*models.Task{p4T1, p4T2, p4T3, p4T4, mGate4}

	// WBS Tree
	wbsP1 := (&models.Task{
		Name:            "Phase 1: Discovery & Architecture",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{p1T1, p1T2, p1T3, p1T4, mGate1},
	}).Stage(stage)
	wbsP2 := (&models.Task{
		Name:            "Phase 2: Zero-Trust Landing Zone",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{p2T1, p2T2, p2T3, p2T4, mGate2},
	}).Stage(stage)
	wbsP3 := (&models.Task{
		Name:            "Phase 3: Stateful DB & Kafka Migration",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{p3T1, p3T2, p3T3, p3T4, mGate3},
	}).Stage(stage)
	wbsP4 := (&models.Task{
		Name:            "Phase 4: Production Cutover & Hypercare",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{p4T1, p4T2, p4T3, p4T4, mGate4},
	}).Stage(stage)
	wbsRoot := (&models.Task{
		Name:            "Multi-Region Cloud Migration Program",
		LayoutDirection: models.Vertical,
		IsExpanded:      true,
		SubTasks:        []*models.Task{wbsP1, wbsP2, wbsP3, wbsP4},
	}).Stage(stage)
	lib.RootTasks = []*models.Task{wbsRoot}

	// Architecture Notes
	noteZeroTrust := (&models.Note{
		Name:  "Zero-Trust Guardrail: No static IAM credentials. All workloads authenticate via SPIFFE mTLS SVIDs and regional HSM envelope keys.",
		Tasks: []*models.Task{p2T3},
	}).Stage(stage)
	noteResilience := (&models.Note{
		Name:  "Resilience Target: RPO < 5s and RTO < 60s validated via Chaos Failover GameDay across EU-West and EU-Central.",
		Tasks: []*models.Task{p3T4},
	}).Stage(stage)
	noteCutover := (&models.Note{
		Name:  "Cutover Circuit-Breaker: Automatic weighted-DNS rollback triggers if p99 latency > 180ms or 5xx burn rate exceeds 2%.",
		Tasks: []*models.Task{p4T2},
	}).Stage(stage)
	lib.Notes = []*models.Note{noteZeroTrust, noteResilience, noteCutover}

	// Resource Assignments across all 16 tasks
	lib.ResourceTasks = []*models.ResourceTask{
		(&models.ResourceTask{Resource: rPrincipalArch, Task: p1T1, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 80}).Stage(stage),
		(&models.ResourceTask{Resource: rPrincipalArch, Task: p1T2, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rSecArch, Task: p1T3, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rFinOps, Task: p1T4, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rK8sEng, Task: p2T1, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rNetEng, Task: p2T2, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rSecArch, Task: p2T3, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rK8sEng, Task: p2T4, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rDBRE, Task: p3T1, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rDBRE, Task: p3T2, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rDBRE, Task: p3T3, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 80}).Stage(stage),
		(&models.ResourceTask{Resource: rSRE, Task: p3T4, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rSRE, Task: p4T1, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rNetEng, Task: p4T2, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 80}).Stage(stage),
		(&models.ResourceTask{Resource: rSRE, Task: p4T3, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rFinOps, Task: p4T4, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
	}

	// Diagram 1: Master Program Gantt Schedule (checked)
	ganttDiag := (&models.Diagram{
		Name:                           "Master Program Gantt Schedule",
		IsTimeDiagram:                  true,
		IsChecked:                      true,
		IsEditable_:                    true,
		IsExpanded:                     true,
		DrawVerticalTimeLines:          true,
		DrawSecondaryVerticalTimeLines: true,
		HideWeekendsPeriod:             true,
		TimeStep:                       1,
		TimeStepScale:                  models.MONTHS,
		SecondaryTimeStep:              1,
		SecondaryTimeStepScale:         models.WEEKS,
		LaneHeight:                     92.0,
		RatioBarToLaneHeight:           0.62,
		YTopMargin:                     45.0,
		XLeftText:                      15.0,
		TextHeight:                     15.0,
		XLeftLanes:                     275.0,
		XRightMargin:                   1620.0,
		DateYOffset:                    16.0,
		IsTaskGroupsNodeExpanded:       true,
		IsWBSNodeExpanded:              true,
		IsNotesNodeExpanded:            true,
	}).Stage(stage)

	ganttDiag.TaskGroupShapes = []*models.TaskGroupShape{
		(&models.TaskGroupShape{Name: "Master Gantt-Phase 1", TaskGroup: tgPhase1}).Stage(stage),
		(&models.TaskGroupShape{Name: "Master Gantt-Phase 2", TaskGroup: tgPhase2}).Stage(stage),
		(&models.TaskGroupShape{Name: "Master Gantt-Phase 3", TaskGroup: tgPhase3}).Stage(stage),
		(&models.TaskGroupShape{Name: "Master Gantt-Phase 4", TaskGroup: tgPhase4}).Stage(stage),
	}

	allScheduleTasks := []*models.Task{
		p1T1, p1T2, p1T3, p1T4, mGate1,
		p2T1, p2T2, p2T3, p2T4, mGate2,
		p3T1, p3T2, p3T3, p3T4, mGate3,
		p4T1, p4T2, p4T3, p4T4, mGate4,
	}
	for _, task := range allScheduleTasks {
		ts := (&models.TaskShape{
			Name:               ganttDiag.Name + "-" + task.Name,
			Task:               task,
			DisplayVerticalBar: task.IsMilestone,
		}).Stage(stage)
		ganttDiag.Task_Shapes = append(ganttDiag.Task_Shapes, ts)
	}

	// Intra-phase and cross-phase Finish-to-Start dependency arrows
	addGanttPredecessorLink(stage, ganttDiag, p1T1, p1T2, true)
	addGanttPredecessorLink(stage, ganttDiag, p1T2, p1T3, true)
	addGanttPredecessorLink(stage, ganttDiag, p1T3, p1T4, true)
	addGanttPredecessorLink(stage, ganttDiag, p1T4, p2T1, false)
	addGanttPredecessorLink(stage, ganttDiag, p2T1, p2T2, true)
	addGanttPredecessorLink(stage, ganttDiag, p2T2, p2T3, true)
	addGanttPredecessorLink(stage, ganttDiag, p2T3, p2T4, true)
	addGanttPredecessorLink(stage, ganttDiag, p2T4, p3T1, false)
	addGanttPredecessorLink(stage, ganttDiag, p3T1, p3T2, true)
	addGanttPredecessorLink(stage, ganttDiag, p3T2, p3T3, true)
	addGanttPredecessorLink(stage, ganttDiag, p3T3, p3T4, true)
	addGanttPredecessorLink(stage, ganttDiag, p3T4, p4T1, false)
	addGanttPredecessorLink(stage, ganttDiag, p4T1, p4T2, true)
	addGanttPredecessorLink(stage, ganttDiag, p4T2, p4T3, true)
	addGanttPredecessorLink(stage, ganttDiag, p4T3, p4T4, true)

	// Place the 3 non-overlapping architecture notes cleanly below the secondary time scale (ySecondaryTimeLine ~ 450)
	ganttDiag.Note_Shapes = []*models.NoteShape{
		(&models.NoteShape{
			Name: ganttDiag.Name + "-ZeroTrustNote",
			Note: noteZeroTrust,
			RectShape: models.RectShape{
				X: 280.0, Y: 520.0, Width: 410.0, Height: 84.0,
			},
		}).Stage(stage),
		(&models.NoteShape{
			Name: ganttDiag.Name + "-ResilienceNote",
			Note: noteResilience,
			RectShape: models.RectShape{
				X: 735.0, Y: 520.0, Width: 410.0, Height: 84.0,
			},
		}).Stage(stage),
		(&models.NoteShape{
			Name: ganttDiag.Name + "-CutoverNote",
			Note: noteCutover,
			RectShape: models.RectShape{
				X: 1190.0, Y: 520.0, Width: 410.0, Height: 84.0,
			},
		}).Stage(stage),
	}

	// Diagram 2: Program Work Breakdown Structure (WBS)
	wbsDiag := (&models.Diagram{
		Name:                "Program Work Breakdown Structure (WBS)",
		IsTimeDiagram:       false,
		IsChecked:           false,
		IsEditable_:         true,
		IsShowPrefix:        true,
		IsInAutoLayoutMode:  true,
		DefaultBoxWidth:     260.0,
		DefaultBoxHeigth:    74.0,
		IsWBSNodeExpanded:   true,
		IsNotesNodeExpanded: true,
	}).Stage(stage)
	addWBSRecursiveShapes(stage, wbsDiag, wbsRoot, 260.0, 74.0)
	wbsDiag.Note_Shapes = []*models.NoteShape{
		(&models.NoteShape{
			Name: wbsDiag.Name + "-ZeroTrustNote",
			Note: noteZeroTrust,
			RectShape: models.RectShape{
				X: 50.0, Y: 820.0, Width: 420.0, Height: 84.0,
			},
		}).Stage(stage),
		(&models.NoteShape{
			Name: wbsDiag.Name + "-ResilienceNote",
			Note: noteResilience,
			RectShape: models.RectShape{
				X: 520.0, Y: 820.0, Width: 420.0, Height: 84.0,
			},
		}).Stage(stage),
		(&models.NoteShape{
			Name: wbsDiag.Name + "-CutoverNote",
			Note: noteCutover,
			RectShape: models.RectShape{
				X: 990.0, Y: 820.0, Width: 420.0, Height: 84.0,
			},
		}).Stage(stage),
	}
	wbsDiag.NoteTaskShapes = []*models.NoteTaskShape{
		(&models.NoteTaskShape{
			Name: wbsDiag.Name + "-note-p2T3",
			Note: noteZeroTrust,
			Task: p2T3,
			LinkShape: models.LinkShape{
				StartOrientation: models.ORIENTATION_VERTICAL,
				EndOrientation:   models.ORIENTATION_VERTICAL,
				StartRatio:       0.5,
				EndRatio:         0.5,
			},
		}).Stage(stage),
		(&models.NoteTaskShape{
			Name: wbsDiag.Name + "-note-p3T4",
			Note: noteResilience,
			Task: p3T4,
			LinkShape: models.LinkShape{
				StartOrientation: models.ORIENTATION_VERTICAL,
				EndOrientation:   models.ORIENTATION_VERTICAL,
				StartRatio:       0.5,
				EndRatio:         0.5,
			},
		}).Stage(stage),
		(&models.NoteTaskShape{
			Name: wbsDiag.Name + "-note-p4T2",
			Note: noteCutover,
			Task: p4T2,
			LinkShape: models.LinkShape{
				StartOrientation: models.ORIENTATION_VERTICAL,
				EndOrientation:   models.ORIENTATION_VERTICAL,
				StartRatio:       0.5,
				EndRatio:         0.5,
			},
		}).Stage(stage),
	}

	// Diagram 3: Cloud Target Deliverables (PBS)
	pbsDiag := (&models.Diagram{
		Name:               "Cloud Target Deliverables (PBS)",
		IsTimeDiagram:      false,
		IsChecked:          false,
		IsEditable_:        true,
		IsShowPrefix:       true,
		IsInAutoLayoutMode: true,
		DefaultBoxWidth:    260.0,
		DefaultBoxHeigth:   74.0,
		IsPBSNodeExpanded:  true,
	}).Stage(stage)
	addPBSRecursiveShapes(stage, pbsDiag, pbsRoot, 260.0, 74.0)

	// Diagram 4: Engineering Organization (RBS)
	rbsDiag := (&models.Diagram{
		Name:                    "Engineering Organization (RBS)",
		IsTimeDiagram:           false,
		IsChecked:               false,
		IsEditable_:             true,
		IsShowPrefix:            true,
		IsInAutoLayoutMode:      true,
		DefaultBoxWidth:         260.0,
		DefaultBoxHeigth:        74.0,
		IsResourcesNodeExpanded: true,
	}).Stage(stage)
	addRBSRecursiveShapes(stage, rbsDiag, rbsRoot, 260.0, 74.0)

	lib.Diagrams = []*models.Diagram{ganttDiag, wbsDiag, pbsDiag, rbsDiag}

	settleAndMarshallProjectExample(t, stack, ganttDiag, filepath.Join("data", "cloud_platform_migration.go"))
}

func generateResourceAllocationSchedule(t *testing.T) {
	t.Helper()
	stack := level1stack.NewLevel1StackDelta("gen_resource_allocation_schedule", "", "", true, false, false)
	stage := stack.Stage

	lib := (&models.Library{
		Name:              "Real-Time Payment Gateway & Mobile SDK",
		IsRootLibrary:     true,
		IsExpanded:        true,
		NbPixPerCharacter: 8,
	}).Stage(stage)

	// 1. Resources (RBS)
	rTeam := (&models.Resource{
		Name:            "Payment Platform Engineering Squad",
		Description:     "Cross-functional engineering team delivering real-time ledger, risk scoring, and mobile SDKs",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
	}).Stage(stage)
	rAlice := (&models.Resource{
		Name:        "Alice Martin (Backend Lead)",
		Description: "Core API schema, payment ledger microservice, event pipeline, and throughput tuning",
	}).Stage(stage)
	rBruno := (&models.Resource{
		Name:        "Bruno Silva (Security & Risk)",
		Description: "HSM key setup, real-time fraud scoring rules, and PCI-DSS remediation",
	}).Stage(stage)
	rClara := (&models.Resource{
		Name:        "Clara Dubois (Mobile SDK)",
		Description: "iOS & Android native payment sheets and biometric 3DS2 checkout",
	}).Stage(stage)
	rDavid := (&models.Resource{
		Name:        "David Chen (QA & SRE)",
		Description: "Chaos test harness, sandbox E2E regression, load benchmarking, and production canary",
	}).Stage(stage)
	rTeam.SubResources = []*models.Resource{rAlice, rBruno, rClara, rDavid}
	lib.RootResources = []*models.Resource{rTeam}

	// 2. Task Groups (for comparison on the companion Gantt diagram)
	tgBackend := (&models.TaskGroup{Name: "1. Core Ledger & Event Platform"}).Stage(stage)
	tgSecMobile := (&models.TaskGroup{Name: "2. Security, Fraud & Mobile SDKs"}).Stage(stage)
	tgVerify := (&models.TaskGroup{Name: "3. Verification, Tuning & Cutover"}).Stage(stage)
	lib.RootTaskGroups = []*models.TaskGroup{tgBackend, tgSecMobile, tgVerify}

	// 3. Tasks across a 5-week schedule (May 4 - June 5, 2026)
	tApiSchema := (&models.Task{
		Name:                          "API Contracts & Domain Schema",
		Description:                   "Define OpenAPI v3 payment intents, idempotency keys, and ledger schema",
		Start:                         utcDate(2026, time.May, 4),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgBackend},
	}).Stage(stage)

	tLedger := (&models.Task{
		Name:                          "Payment Ledger Microservice",
		Description:                   "Double-entry settlement ledger with optimistic locking and audit journal",
		Start:                         utcDate(2026, time.May, 11),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  12,
		Predecessors:                  []*models.Task{tApiSchema},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_075,
		TaskGroups:                    []*models.TaskGroup{tgBackend},
	}).Stage(stage)

	tWebhooks := (&models.Task{
		Name:                          "Webhook & Event Bus Pipeline",
		Description:                   "Signed merchant webhook dispatcher with exponential retry and dead-letter queue",
		Start:                         utcDate(2026, time.May, 11),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  12,
		Predecessors:                  []*models.Task{tApiSchema},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_075,
		TaskGroups:                    []*models.TaskGroup{tgBackend},
	}).Stage(stage)

	tThreatModel := (&models.Task{
		Name:                          "Threat Model & HSM Key Setup",
		Description:                   "STRIDE threat review, envelope encryption policies, and cloud HSM key ceremony",
		Start:                         utcDate(2026, time.May, 4),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgSecMobile},
	}).Stage(stage)

	tFraudEngine := (&models.Task{
		Name:                          "Fraud Scoring & Velocity Rules",
		Description:                   "Sub-15ms streaming risk evaluation engine and configurable card velocity rules",
		Start:                         utcDate(2026, time.May, 11),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  12,
		Predecessors:                  []*models.Task{tThreatModel},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_075,
		TaskGroups:                    []*models.TaskGroup{tgSecMobile},
	}).Stage(stage)

	tIosSdk := (&models.Task{
		Name:                          "iOS Payment Sheet SDK",
		Description:                   "SwiftUI drop-in payment sheet, Apple Pay token bridge, and localization",
		Start:                         utcDate(2026, time.May, 4),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  12,
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgSecMobile},
	}).Stage(stage)

	tAndroidSdk := (&models.Task{
		Name:                          "Android Payment Sheet SDK",
		Description:                   "Jetpack Compose payment sheet, Google Pay integration, and ProGuard rules",
		Start:                         utcDate(2026, time.May, 4),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  12,
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgSecMobile},
	}).Stage(stage)

	t3dsCheckout := (&models.Task{
		Name:                          "Biometric 3DS2 Checkout Flow",
		Description:                   "Unified iOS/Android 3-D Secure 2.2 challenge flow with Passkey fallback",
		Start:                         utcDate(2026, time.May, 18),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  12,
		Predecessors:                  []*models.Task{tIosSdk, tAndroidSdk},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_050,
		TaskGroups:                    []*models.TaskGroup{tgSecMobile},
	}).Stage(stage)

	tChaosHarness := (&models.Task{
		Name:                          "Synthetic Chaos & Test Harness",
		Description:                   "Acquirer latency injection simulator and contract test suite",
		Start:                         utcDate(2026, time.May, 4),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  12,
		DependencyType:                models.FINISH_TO_START,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_100,
		TaskGroups:                    []*models.TaskGroup{tgVerify},
	}).Stage(stage)

	tSandboxE2E := (&models.Task{
		Name:                          "End-to-End Sandbox Regression",
		Description:                   "Full authorization, capture, refund, and webhook replay verification",
		Start:                         utcDate(2026, time.May, 18),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{tChaosHarness},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_075,
		TaskGroups:                    []*models.TaskGroup{tgVerify},
	}).Stage(stage)

	tLoadTuning := (&models.Task{
		Name:                          "High-Throughput Load Tuning",
		Description:                   "Sustained 10k TPS benchmark, DB connection pool tuning, and GC profiling",
		Start:                         utcDate(2026, time.May, 25),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{tLedger, tSandboxE2E},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_025,
		TaskGroups:                    []*models.TaskGroup{tgVerify},
	}).Stage(stage)

	tPartnerHotfix := (&models.Task{
		Name:                          "Partner Sandbox Hotfix & PCI Audit",
		Description:                   "Pilot merchant webhook edge-case fixes and PCI-DSS audit evidence sign-off",
		Start:                         utcDate(2026, time.May, 25),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{tFraudEngine, tWebhooks},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_025,
		TaskGroups:                    []*models.TaskGroup{tgVerify},
	}).Stage(stage)

	tCanaryCutover := (&models.Task{
		Name:                          "Production Canary & SDK Release",
		Description:                   "Progressive merchant traffic rollout, SLO monitoring, and public SDK publishing",
		Start:                         utcDate(2026, time.June, 1),
		IsAllDay:                      true,
		IsEndDateComputedFromDuration: true,
		DurationDays:                  5,
		Predecessors:                  []*models.Task{tLoadTuning, tPartnerHotfix, t3dsCheckout},
		DependencyType:                models.FINISH_TO_START,
		DependencyDurationDays:        2,
		IsWithCompletion:              true,
		Completion:                    models.PERCENT_000,
		TaskGroups:                    []*models.TaskGroup{tgVerify},
	}).Stage(stage)

	tgBackend.Tasks = []*models.Task{tApiSchema, tLedger, tWebhooks}
	tgSecMobile.Tasks = []*models.Task{tThreatModel, tFraudEngine, tIosSdk, tAndroidSdk, t3dsCheckout}
	tgVerify.Tasks = []*models.Task{tChaosHarness, tSandboxE2E, tLoadTuning, tPartnerHotfix, tCanaryCutover}

	// WBS Hierarchy
	wbsBackend := (&models.Task{
		Name:            "Core Ledger & Event Platform",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{tApiSchema, tLedger, tWebhooks},
	}).Stage(stage)
	wbsSecMobile := (&models.Task{
		Name:            "Security, Fraud & Mobile SDKs",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{tThreatModel, tFraudEngine, tIosSdk, tAndroidSdk, t3dsCheckout},
	}).Stage(stage)
	wbsVerify := (&models.Task{
		Name:            "Verification, Tuning & Cutover",
		LayoutDirection: models.Horizontal,
		IsExpanded:      true,
		SubTasks:        []*models.Task{tChaosHarness, tSandboxE2E, tLoadTuning, tPartnerHotfix, tCanaryCutover},
	}).Stage(stage)
	wbsRoot := (&models.Task{
		Name:            "Payment Gateway & Mobile SDK Program",
		LayoutDirection: models.Vertical,
		IsExpanded:      true,
		SubTasks:        []*models.Task{wbsBackend, wbsSecMobile, wbsVerify},
	}).Stage(stage)
	lib.RootTasks = []*models.Task{wbsRoot}

	// 4. Resource-to-Task Allocations with 50% and 100% contributions:
	// - Alice: 100% (W1) -> 50%+50%=100% stacked (W2-W3) -> 100%+50%=150% OVERLOAD (W4) -> 50% (W5)
	// - Bruno: 50% (W1) -> 100% (W2-W3) -> 50% (W4) -> 50% (W5)
	// - Clara: 50%+50%=100% stacked (W1-W2) -> 100% (W3-W4) -> 50% (W5)
	// - David: 50% (W1-W2) -> 100% (W3) -> 50%+50%=100% stacked (W4) -> 100% (W5)
	allAllocations := []*models.ResourceTask{
		// Alice Martin
		(&models.ResourceTask{Resource: rAlice, Task: tApiSchema, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rAlice, Task: tLedger, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rAlice, Task: tWebhooks, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rAlice, Task: tLoadTuning, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rAlice, Task: tPartnerHotfix, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rAlice, Task: tCanaryCutover, RACI: models.RACI_CONSULTED, ContributionPercentage: 50}).Stage(stage),

		// Bruno Silva
		(&models.ResourceTask{Resource: rBruno, Task: tThreatModel, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rBruno, Task: tFraudEngine, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rBruno, Task: tPartnerHotfix, RACI: models.RACI_ACCOUNTABLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rBruno, Task: tCanaryCutover, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 50}).Stage(stage),

		// Clara Dubois
		(&models.ResourceTask{Resource: rClara, Task: tIosSdk, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rClara, Task: tAndroidSdk, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rClara, Task: t3dsCheckout, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rClara, Task: tCanaryCutover, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 50}).Stage(stage),

		// David Chen
		(&models.ResourceTask{Resource: rDavid, Task: tChaosHarness, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rDavid, Task: tSandboxE2E, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rDavid, Task: tLoadTuning, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rDavid, Task: tPartnerHotfix, RACI: models.RACI_CONSULTED, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rDavid, Task: tCanaryCutover, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
	}
	lib.ResourceTasks = allAllocations

	noteStacking := (&models.Note{
		Name: "Stacked Capacity Guide: Bar height is proportional to ContributionPercentage (50% = half capacity, 100% = full capacity). Concurrent 50% + 50% tasks stack neatly up to the 100% dashed reference line.",
	}).Stage(stage)
	noteOverload := (&models.Note{
		Name:      "Week 4 Staffing Bottleneck: Alice Martin is allocated 100% on High-Throughput Load Tuning + 50% on Partner Sandbox Hotfix (150% peak). Click any bar to adjust ContributionPercentage in the form.",
		Resources: []*models.Resource{rAlice},
	}).Stage(stage)
	lib.Notes = []*models.Note{noteStacking, noteOverload}

	allLeafTasks := []*models.Task{
		tApiSchema, tLedger, tWebhooks,
		tThreatModel, tFraudEngine, tIosSdk, tAndroidSdk, t3dsCheckout,
		tChaosHarness, tSandboxE2E, tLoadTuning, tPartnerHotfix, tCanaryCutover,
	}

	// Diagram 1: Resource Contribution Time Diagram (checked by default)
	resContribDiag := (&models.Diagram{
		Name:                           "Resource Contribution Schedule",
		IsTimeDiagram:                  true,
		TimeDiagramType:                models.TIME_DIAGRAM_RESOURCE_CONTRIBUTION,
		IsChecked:                      true,
		IsEditable_:                    true,
		IsExpanded:                     true,
		DrawVerticalTimeLines:          true,
		DrawSecondaryVerticalTimeLines: true,
		HideWeekendsPeriod:             true,
		TimeStep:                       1,
		TimeStepScale:                  models.WEEKS,
		SecondaryTimeStep:              1,
		SecondaryTimeStepScale:         models.DAYS,
		LaneHeight:                     106.0,
		RatioBarToLaneHeight:           0.78,
		YTopMargin:                     45.0,
		XLeftText:                      12.0,
		TextHeight:                     15.0,
		XLeftLanes:                     270.0,
		XRightMargin:                   1480.0,
		DateYOffset:                    16.0,
		IsResourcesNodeExpanded:        true,
		IsWBSNodeExpanded:              true,
		IsNotesNodeExpanded:            true,
		ResourcesWhoseNodeIsExpanded:   []*models.Resource{rTeam},
	}).Stage(stage)

	for _, res := range []*models.Resource{rAlice, rBruno, rClara, rDavid} {
		rs := (&models.ResourceShape{
			Name:     resContribDiag.Name + "-" + res.Name,
			Resource: res,
		}).Stage(stage)
		resContribDiag.Resource_Shapes = append(resContribDiag.Resource_Shapes, rs)
	}
	for _, task := range allLeafTasks {
		ts := (&models.TaskShape{
			Name: resContribDiag.Name + "-" + task.Name,
			Task: task,
		}).Stage(stage)
		resContribDiag.Task_Shapes = append(resContribDiag.Task_Shapes, ts)
	}
	resContribDiag.Note_Shapes = []*models.NoteShape{
		(&models.NoteShape{
			Name: resContribDiag.Name + "-StackingGuide",
			Note: noteStacking,
			RectShape: models.RectShape{
				X: 270.0, Y: 620.0, Width: 580.0, Height: 86.0,
			},
		}).Stage(stage),
		(&models.NoteShape{
			Name: resContribDiag.Name + "-OverloadNote",
			Note: noteOverload,
			RectShape: models.RectShape{
				X: 890.0, Y: 620.0, Width: 590.0, Height: 86.0,
			},
		}).Stage(stage),
	}

	// Diagram 2: Companion Task Groups Gantt Schedule
	ganttDiag := (&models.Diagram{
		Name:                     "Task Groups Gantt Schedule",
		IsTimeDiagram:            true,
		TimeDiagramType:          models.TIME_DIAGRAM_TASK_GROUPS,
		IsChecked:                false,
		IsEditable_:              true,
		DrawVerticalTimeLines:    true,
		HideWeekendsPeriod:       true,
		TimeStep:                 1,
		TimeStepScale:            models.WEEKS,
		LaneHeight:               96.0,
		RatioBarToLaneHeight:     0.64,
		YTopMargin:               45.0,
		XLeftText:                15.0,
		TextHeight:               15.0,
		XLeftLanes:               270.0,
		XRightMargin:             1480.0,
		DateYOffset:              16.0,
		IsTaskGroupsNodeExpanded: true,
		IsWBSNodeExpanded:        true,
	}).Stage(stage)

	ganttDiag.TaskGroupShapes = []*models.TaskGroupShape{
		(&models.TaskGroupShape{Name: ganttDiag.Name + "-" + tgBackend.Name, TaskGroup: tgBackend}).Stage(stage),
		(&models.TaskGroupShape{Name: ganttDiag.Name + "-" + tgSecMobile.Name, TaskGroup: tgSecMobile}).Stage(stage),
		(&models.TaskGroupShape{Name: ganttDiag.Name + "-" + tgVerify.Name, TaskGroup: tgVerify}).Stage(stage),
	}
	for _, task := range allLeafTasks {
		ts := (&models.TaskShape{
			Name: ganttDiag.Name + "-" + task.Name,
			Task: task,
		}).Stage(stage)
		ganttDiag.Task_Shapes = append(ganttDiag.Task_Shapes, ts)
	}
	addGanttPredecessorLink(stage, ganttDiag, tApiSchema, tLedger, true)
	addGanttPredecessorLink(stage, ganttDiag, tThreatModel, tFraudEngine, true)
	addGanttPredecessorLink(stage, ganttDiag, tIosSdk, t3dsCheckout, true)
	addGanttPredecessorLink(stage, ganttDiag, tChaosHarness, tSandboxE2E, true)
	addGanttPredecessorLink(stage, ganttDiag, tSandboxE2E, tLoadTuning, true)
	addGanttPredecessorLink(stage, ganttDiag, tLoadTuning, tCanaryCutover, true)

	// Diagram 3: Structural WBS & RBS Overview
	allocGraphDiag := (&models.Diagram{
		Name:                    "WBS & Squad Structure (RBS)",
		IsTimeDiagram:           false,
		IsChecked:               false,
		IsEditable_:             true,
		IsShowPrefix:            true,
		IsInAutoLayoutMode:      true,
		DefaultBoxWidth:         260.0,
		DefaultBoxHeigth:        74.0,
		IsWBSNodeExpanded:       true,
		IsResourcesNodeExpanded: true,
	}).Stage(stage)
	addWBSRecursiveShapes(stage, allocGraphDiag, wbsRoot, 260.0, 74.0)
	addRBSRecursiveShapes(stage, allocGraphDiag, rTeam, 260.0, 74.0)

	lib.Diagrams = []*models.Diagram{resContribDiag, ganttDiag, allocGraphDiag}

	settleAndMarshallProjectExample(t, stack, resContribDiag, filepath.Join("data", "resource_allocation_schedule.go"))
}

func TestGenerateResourceAllocationExample(t *testing.T) {
	if os.Getenv("GENERATE_RESOURCE_EXAMPLE") != "1" {
		t.Skip("skipping; set GENERATE_RESOURCE_EXAMPLE=1 to regenerate data/resource_allocation_schedule.go")
	}
	generateResourceAllocationSchedule(t)
}

func TestGenerateExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("skipping example generation; set GENERATE_EXAMPLES=1 to regenerate data/ examples")
	}
	generateSimpleProductLaunch(t)
	generateSimpleSprintRelease(t)
	generateCloudPlatformMigration(t)
	generateResourceAllocationSchedule(t)
}

func TestExamplesLoadAndMenu(t *testing.T) {
	entries, err := os.ReadDir("data")
	if err != nil {
		t.Fatalf("failed reading data/ directory: %v", err)
	}

	var gotExamples []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if filepath.Ext(name) != ".go" || name == "stage.go" {
			continue
		}
		gotExamples = append(gotExamples, name)
	}
	slices.Sort(gotExamples)

	if !slices.Equal(gotExamples, expectedProjectExamples) {
		t.Fatalf("expected 5 example files %v in data/, got %v", expectedProjectExamples, gotExamples)
	}

	models.DataFS = &dataFS
	defer func() {
		models.DataFS = nil
	}()

	for _, name := range expectedProjectExamples {
		path := filepath.Join("data", name)
		t.Run(name, func(t *testing.T) {
			stack := level1stack.NewLevel1StackDelta("verify_"+name, path, "", true, false, false)
			stager := models.NewStager(stack.R, stack.Stage, stack.Probe, "")

			libs := stack.Stage.GetInstancesSorted[*models.Library]()
			if len(libs) == 0 {
				t.Fatalf("expected at least 1 Library in %s", path)
			}
			diags := stack.Stage.GetInstancesSorted[*models.Diagram]()
			if len(diags) == 0 {
				t.Fatalf("expected at least 1 Diagram in %s", path)
			}

			var checkedDiag *models.Diagram
			for _, d := range diags {
				if d.IsChecked {
					checkedDiag = d
					break
				}
			}
			if checkedDiag == nil {
				t.Fatalf("expected an active checked Diagram in %s", path)
			}

			totalDomainItems := len(stack.Stage.GetInstancesSorted[*models.Task]()) +
				len(stack.Stage.GetInstancesSorted[*models.Product]()) +
				len(stack.Stage.GetInstancesSorted[*models.Resource]())
			if totalDomainItems == 0 {
				t.Fatalf("expected non-empty domain instances (Tasks/Products/Resources) in %s", path)
			}

			svgObj := stager.GetSvgObject()
			if svgObj == nil || len(svgObj.Layers) == 0 {
				t.Fatalf("expected rendered SVG object for checked diagram %q in %s", checkedDiag.Name, path)
			}

			// Verify non-time diagrams have non-overlapping domain shapes (and Note shapes on generated examples)
			checkNotesOverlap := name != "starline_program.go"
			for _, d := range diags {
				if d.IsTimeDiagram {
					continue
				}
				type box struct {
					label      string
					x, y, w, h float64
				}
				var boxes []box
				for _, ps := range d.Product_Shapes {
					if !ps.IsHidden && ps.Width > 0 && ps.Height > 0 {
						boxes = append(boxes, box{"Product:" + ps.Name, ps.X, ps.Y, ps.Width, ps.Height})
					}
				}
				for _, ts := range d.Task_Shapes {
					if !ts.IsHidden && ts.Width > 0 && ts.Height > 0 {
						boxes = append(boxes, box{"Task:" + ts.Name, ts.X, ts.Y, ts.Width, ts.Height})
					}
				}
				for _, rs := range d.Resource_Shapes {
					if !rs.IsHidden && rs.Width > 0 && rs.Height > 0 {
						boxes = append(boxes, box{"Resource:" + rs.Name, rs.X, rs.Y, rs.Width, rs.Height})
					}
				}
				if checkNotesOverlap {
					for _, ns := range d.Note_Shapes {
						if !ns.IsHidden && ns.Width > 0 && ns.Height > 0 {
							boxes = append(boxes, box{"Note:" + ns.Name, ns.X, ns.Y, ns.Width, ns.Height})
						}
					}
				}
				for i := 0; i < len(boxes); i++ {
					for j := i + 1; j < len(boxes); j++ {
						a, b := boxes[i], boxes[j]
						if a.x < b.x+b.w && a.x+a.w > b.x && a.y < b.y+b.h && a.y+a.h > b.y {
							t.Errorf("diagram %q in %s has overlapping shapes %s (%.0f,%.0f,%.0fx%.0f) and %s (%.0f,%.0f,%.0fx%.0f)",
								d.Name, name, a.label, a.x, a.y, a.w, a.h, b.label, b.x, b.y, b.w, b.h)
						}
					}
				}
			}
		})
	}

	// Verify Examples menu node in UI tree contains the 5 buttons and excludes stage.go
	menuStack := level1stack.NewLevel1StackDelta("verify_examples_menu", "data/stage.go", "", true, false, false)
	menuStager := models.NewStager(menuStack.R, menuStack.Stage, menuStack.Probe, "")

	var examplesNode *tree_models.Node
	for node := range *menuStager.GetTreeStage().GetInstancesSet[*tree_models.Node]() {
		if node.Name == "Examples" {
			examplesNode = node
			break
		}
	}
	if examplesNode == nil || examplesNode.Menu == nil {
		t.Fatal("expected 'Examples' node with non-nil Menu in UI tree")
	}

	var buttonNames []string
	for _, btn := range examplesNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Fatal("stage.go must be hidden from Examples menu")
		}
		buttonNames = append(buttonNames, btn.Name)
	}
	slices.Sort(buttonNames)
	if !slices.Equal(buttonNames, expectedProjectExamples) {
		t.Fatalf("expected 5 Examples menu buttons %v, got %v", expectedProjectExamples, buttonNames)
	}
}
