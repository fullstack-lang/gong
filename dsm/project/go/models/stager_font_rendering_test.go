package models

import (
	"net/http"
	"testing"
	"time"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
)

func TestProductAndTaskFontRenderingMatchWithoutStroke(t *testing.T) {
	mux := http.NewServeMux()
	stage := NewStage("font_rendering_test")
	probe := &stubProbe{formStage: form.NewStage("font_rendering_test-form")}

	lib := (&Library{
		Name:              "Root",
		IsRootLibrary:     true,
		NbPixPerCharacter: 8.0,
	}).Stage(stage)

	task := (&Task{
		Name:  "Security Review",
		Start: time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
	}).Stage(stage)
	lib.RootTasks = append(lib.RootTasks, task)

	tg := (&TaskGroup{
		Name:  "Engineering",
		Tasks: []*Task{task},
	}).Stage(stage)
	lib.RootTaskGroups = append(lib.RootTaskGroups, tg)

	prod := (&Product{
		Name: "Hello",
	}).Stage(stage)
	lib.RootProducts = append(lib.RootProducts, prod)

	diag := (&Diagram{
		Name:                 "gantt",
		IsChecked:            true,
		IsEditable_:          true,
		IsTimeDiagram:        true,
		Width:                1200,
		Height:               400,
		DefaultBoxWidth:      250,
		DefaultBoxHeigth:     70,
		LaneHeight:           85,
		RatioBarToLaneHeight: 0.7,
		YTopMargin:           40,
		XLeftText:            15,
		TextHeight:           15,
		XLeftLanes:           240,
		XRightMargin:         1000,
		TimeStep:             1,
		TimeStepScale:        DAYS,
	}).Stage(stage)
	lib.Diagrams = append(lib.Diagrams, diag)

	tgShape := (&TaskGroupShape{
		Name:      "gantt-Engineering",
		TaskGroup: tg,
	}).Stage(stage)
	diag.TaskGroupShapes = append(diag.TaskGroupShapes, tgShape)

	taskShape := (&TaskShape{
		Name: "gantt-Security Review",
		Task: task,
	}).Stage(stage)
	diag.Task_Shapes = append(diag.Task_Shapes, taskShape)

	prodShape := (&ProductShape{
		Name:    "gantt-Hello",
		Product: prod,
		RectShape: RectShape{
			X:                        100,
			Y:                        280,
			Width:                    250,
			Height:                   70,
			IsPresentationOverridden: true,
			Stroke:                   "black",
			StrokeWidth:              1,
			StrokeOpacity:            1,
			RX:                       3,
			FontSize:                 "14px",
			FontWeight:               "normal",
			FontColor:                "black",
		},
	}).Stage(stage)
	diag.Product_Shapes = append(diag.Product_Shapes, prodShape)

	stager := NewStager(mux, stage, probe, "")
	stage.Commit()

	taskRect := diag.map_Task_Rect[task]
	if taskRect == nil || len(taskRect.RectAnchoredTexts) == 0 {
		t.Fatal("expected Gantt task rect with anchored text")
	}
	prodRect := diag.map_Product_Rect[prod]
	if prodRect == nil || len(prodRect.RectAnchoredTexts) == 0 {
		t.Fatal("expected Product rect with anchored text")
	}

	taskTitle := taskRect.RectAnchoredTexts[0]
	prodTitle := prodRect.RectAnchoredTexts[0]

	if prodTitle.Stroke != "" || prodTitle.StrokeWidth != 0 || prodTitle.StrokeOpacity != 0 {
		t.Fatalf("expected unstroked product text matching tasks, got Stroke=%q StrokeWidth=%v StrokeOpacity=%v",
			prodTitle.Stroke, prodTitle.StrokeWidth, prodTitle.StrokeOpacity)
	}
	if taskTitle.Stroke != "" || taskTitle.StrokeWidth != 0 || taskTitle.StrokeOpacity != 0 {
		t.Fatalf("expected unstroked task text, got Stroke=%q StrokeWidth=%v StrokeOpacity=%v",
			taskTitle.Stroke, taskTitle.StrokeWidth, taskTitle.StrokeOpacity)
	}
	if prodTitle.FontSize != "14px" || prodTitle.FontWeight != "normal" || prodTitle.Color != "black" {
		t.Fatalf("expected overridden font attributes applied cleanly, got FontSize=%q FontWeight=%q Color=%q",
			prodTitle.FontSize, prodTitle.FontWeight, prodTitle.Color)
	}
	_ = stager
}
