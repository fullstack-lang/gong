package models

import (
	"encoding/base64"
	"fmt"
	"html"
	"math"
	"path/filepath"
	"strings"
	"sync"
	"time"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	load "github.com/fullstack-lang/gong/lib/load/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
)

type RaytraceSceneKind string

const (
	RaytraceSceneSuspension          RaytraceSceneKind = "suspension"
	RaytraceSceneTelescopicStool     RaytraceSceneKind = "telescopic_stool"
	RaytraceSceneCrystalVase         RaytraceSceneKind = "crystal_vase"
	RaytraceSceneTerracePlanter      RaytraceSceneKind = "terrace_planter"
	RaytraceSceneFlowerPotBrief      RaytraceSceneKind = "flower_pot_brief"
	RaytraceSceneStoolHaussmann      RaytraceSceneKind = "stool_haussmann"
	RaytraceSceneClockMuseum         RaytraceSceneKind = "clock_museum"
	RaytraceSceneMirrorMuseum        RaytraceSceneKind = "mirror_museum"
	RaytraceSceneTableSalon          RaytraceSceneKind = "table_salon"
	RaytraceSceneTableStoolsDetached RaytraceSceneKind = "table_stools_detached"
	RaytraceSceneSofaMuseum          RaytraceSceneKind = "sofa_museum"
	RaytraceSceneGalleryMuseum       RaytraceSceneKind = "gallery_museum"
)

type raytraceJobStatus string

const (
	raytraceStatusIdle      raytraceJobStatus = "idle"
	raytraceStatusRunning   raytraceJobStatus = "running"
	raytraceStatusCompleted raytraceJobStatus = "completed"
	raytraceStatusCancelled raytraceJobStatus = "cancelled"
	raytraceStatusError     raytraceJobStatus = "error"
)

type raytracedOutputImage struct {
	pngKey     string
	fileName   string
	sceneLabel string
	base64PNG  string
	rawBytes   []byte
}

type raytraceSessionState struct {
	mu                sync.Mutex
	stageMu           sync.Mutex
	jobCounter        uint64
	activeJobID       uint64
	status            raytraceJobStatus
	sceneKind         RaytraceSceneKind
	sceneTitle        string
	subjectName       string
	precision         RenderingPrecision
	computeDevice     string
	blenderVersion    string
	phaseText         string
	currentSceneIdx   int
	totalScenes       int
	currentSceneName  string
	currentResolution string
	currentSample     int
	totalSamples      int
	remainingETA      string
	memUsage          string
	progressPct       float64
	startedAt         time.Time
	finishedAt        time.Time
	errorMessage      string
	logTail           []string
	images            []raytracedOutputImage
	subjectPlant      *PlantAbstract
	pdfFileName       string
	pdfBase64         string
	cancelFn          func()
}

func (stager *Stager) ensureRaytraceSession() *raytraceSessionState {
	if stager.raytraceSession == nil {
		stager.raytraceSession = &raytraceSessionState{
			status: raytraceStatusIdle,
		}
	}
	return stager.raytraceSession
}

func IsFlowerPotPlanter(plant *PlantAbstract) bool {
	if plant == nil || plant.PlantType != VaseTrapeze {
		return false
	}
	if v := plant.TubeVaseAbstract; v != nil {
		if v.HasRingBottom || v.HasDrainageHole || v.HasFillLevelLine || v.HasFootRim {
			return true
		}
	}
	lower := strings.ToLower(strings.TrimSpace(plant.Name))
	return strings.Contains(lower, "pot") || strings.Contains(lower, "planter") || strings.Contains(lower, "terrace")
}

func (kind RaytraceSceneKind) TitleAndExpectedScenes() (string, int) {
	switch kind {
	case RaytraceSceneSuspension:
		return "Architectural Suspension (Daylight & Void Lamps)", 2
	case RaytraceSceneTelescopicStool:
		return "Sleek Architectural Pavilion Telescopic Stool", 1
	case RaytraceSceneCrystalVase:
		return "East-of-France Lead Crystal Vase & Bouquet", 1
	case RaytraceSceneTerracePlanter:
		return "Mediterranean Terrace Terra Cotta Planter", 1
	case RaytraceSceneFlowerPotBrief:
		return "Flower Pot Editor Brief (PDF — 6 Views + 2D Projections)", 6
	case RaytraceSceneStoolHaussmann:
		return "Haussmannian Salon Monolithic Walnut Stool", 1
	case RaytraceSceneClockMuseum:
		return "Museum Wall Clock Presentation (3 Views)", 3
	case RaytraceSceneMirrorMuseum:
		return "Parisian Museum Wall Mirror (2 Views)", 2
	case RaytraceSceneTableSalon:
		return "Parisian Salon Modular Low Table", 1
	case RaytraceSceneTableStoolsDetached:
		return "Salon Low Table Beside Stools (Detached Ring)", 1
	case RaytraceSceneSofaMuseum:
		return "Museum Anamorphic Perspective Sofa (2 Views)", 2
	case RaytraceSceneGalleryMuseum:
		return "Gallery Museum Complete Exhibition", 1
	default:
		return "Cycles Raytraced Scene", 1
	}
}

func (stager *Stager) SwitchToRaytracedRenderView(plant *PlantAbstract) {
	stager.forceRaytracedView = true
	if plant != nil {
		for p := range *stager.stage.GetInstancesSet[*PlantAbstract]() {
			p.IsSelected = (p == plant)
		}
		stager.selectedLibrary = nil
		stager.selectedPlant = plant
		plant.CurrentView = VIEW_RAYTRACED_RENDER
		stager.stage.Commit()
		return
	}
	if cur := stager.GetCurrentPlant(); cur != nil {
		if cur.CurrentView != VIEW_RAYTRACED_RENDER {
			cur.CurrentView = VIEW_RAYTRACED_RENDER
			stager.stage.Commit()
			return
		}
	}
	stager.createViews()
	stager.ux_raytraced_render()
	stager.ux_button_render()
}

func (stager *Stager) StartRaytraceRender(kind RaytraceSceneKind, plant *PlantAbstract) {
	sess := stager.ensureRaytraceSession()

	if plant == nil && kind != RaytraceSceneGalleryMuseum {
		plant = stager.GetCurrentPlant()
	}

	var pyScript string
	subjectName := "Phylla Collection"
	precision := stager.GetRenderingPrecision()

	switch kind {
	case RaytraceSceneSuspension:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = GenerateTubeVaseSuspensionBlenderPy(plant)
		}
	case RaytraceSceneTelescopicStool:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = stager.GenerateTelescopicStoolBlenderPy(plant)
		}
	case RaytraceSceneCrystalVase:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = GenerateVaseTrapezeCrystalTableBlenderPy(plant)
		}
	case RaytraceSceneTerracePlanter:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = GenerateVaseTrapezeTerraceBlenderPy(plant)
		}
	case RaytraceSceneFlowerPotBrief:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = GenerateFlowerPotBriefBlenderPy(plant)
		}
	case RaytraceSceneStoolHaussmann:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = stager.GenerateStoolHaussmannBlenderPy(plant)
		}
	case RaytraceSceneClockMuseum:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = stager.GenerateClockMuseumBlenderPy(plant)
		}
	case RaytraceSceneMirrorMuseum:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = stager.GenerateMirrorMuseumBlenderPy(plant)
		}
	case RaytraceSceneTableSalon:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = stager.GenerateTableMuseumBlenderPy(plant)
		}
	case RaytraceSceneTableStoolsDetached:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = stager.GenerateTableStoolsDetachedBlenderPy(plant)
		}
	case RaytraceSceneSofaMuseum:
		if plant != nil {
			subjectName = plant.Name
			precision = stager.ResolvePlantRenderingPrecision(plant)
			pyScript = stager.GenerateSofaMuseumBlenderPy(plant)
		}
	case RaytraceSceneGalleryMuseum:
		if root := stager.GetRootLibrary(); root != nil && root.Name != "" {
			subjectName = root.Name
			precision = stager.ResolveLibraryRenderingPrecision(root)
		}
		pyScript = stager.GenerateGalleryMuseumBlenderPy()
	}

	sceneTitle, expectedScenes := kind.TitleAndExpectedScenes()

	sess.mu.Lock()
	if sess.cancelFn != nil {
		sess.cancelFn()
		sess.cancelFn = nil
	}
	sess.jobCounter++
	jobID := sess.jobCounter
	sess.activeJobID = jobID
	sess.sceneKind = kind
	sess.sceneTitle = sceneTitle
	sess.subjectName = subjectName
	sess.precision = precision
	sess.computeDevice = ""
	sess.currentSceneIdx = 0
	sess.totalScenes = expectedScenes
	sess.currentSceneName = ""
	sess.currentResolution = ""
	sess.currentSample = 0
	sess.totalSamples = 0
	sess.remainingETA = ""
	sess.memUsage = ""
	sess.progressPct = 2.0
	sess.startedAt = time.Now()
	sess.finishedAt = time.Time{}
	sess.errorMessage = ""
	sess.logTail = nil
	sess.images = nil
	sess.subjectPlant = plant
	sess.pdfFileName = ""
	sess.pdfBase64 = ""

	if strings.TrimSpace(pyScript) == "" {
		sess.status = raytraceStatusError
		sess.finishedAt = time.Now()
		sess.phaseText = "Unable to generate Blender scene script"
		sess.errorMessage = "Scene geometry could not be generated for the current selection. Check that the plant curves/parameters are valid."
		sess.mu.Unlock()
		stager.SwitchToRaytracedRenderView(plant)
		stager.refreshRaytraceStagesOnly()
		return
	}

	sess.status = raytraceStatusRunning
	sess.phaseText = "Launching headless Blender & building 3D scene..."
	sess.mu.Unlock()

	if kind == RaytraceSceneGalleryMuseum {
		stager.SwitchToRaytracedRenderView(nil)
	} else {
		stager.SwitchToRaytracedRenderView(plant)
	}
	stager.refreshRaytraceStagesOnly()

	stager.launchHeadlessBlenderJob(jobID, kind, pyScript, expectedScenes)
}

func (stager *Stager) CancelRaytraceRender() {
	sess := stager.ensureRaytraceSession()
	sess.mu.Lock()
	cancel := sess.cancelFn
	sess.cancelFn = nil
	if sess.status == raytraceStatusRunning {
		sess.status = raytraceStatusCancelled
		sess.finishedAt = time.Now()
		sess.phaseText = "Render cancelled by user"
	}
	sess.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	stager.refreshRaytraceStagesOnly()
}

func (stager *Stager) refreshRaytraceStagesOnly() {
	stager.ux_raytraced_render()
	stager.ux_button_render()
}

func (sess *raytraceSessionState) appendLogLineLocked(line string) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return
	}
	const maxLines = 28
	sess.logTail = append(sess.logTail, trimmed)
	if len(sess.logTail) > maxLines {
		sess.logTail = sess.logTail[len(sess.logTail)-maxLines:]
	}
}

func formatDurationClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	totalTenths := int(d.Milliseconds() / 100)
	mins := totalTenths / 600
	secs := (totalTenths % 600) / 10
	tenths := totalTenths % 10
	if mins > 0 {
		return fmt.Sprintf("%02d:%02d.%d", mins, secs, tenths)
	}
	return fmt.Sprintf("%d.%ds", secs, tenths)
}

func (stager *Stager) ux_raytraced_render() {
	if stager.renderMarkdownStage == nil {
		return
	}
	sess := stager.ensureRaytraceSession()
	sess.stageMu.Lock()
	defer sess.stageMu.Unlock()

	sess.mu.Lock()
	status := sess.status
	sceneTitle := sess.sceneTitle
	subjectName := sess.subjectName
	precision := sess.precision
	computeDevice := sess.computeDevice
	blenderVersion := sess.blenderVersion
	phaseText := sess.phaseText
	curSceneIdx := sess.currentSceneIdx
	totalScenes := sess.totalScenes
	curSceneName := sess.currentSceneName
	curRes := sess.currentResolution
	curSample := sess.currentSample
	totalSamples := sess.totalSamples
	remainingETA := sess.remainingETA
	memUsage := sess.memUsage
	progressPct := sess.progressPct
	startedAt := sess.startedAt
	finishedAt := sess.finishedAt
	errMsg := sess.errorMessage
	imagesCopy := make([]raytracedOutputImage, len(sess.images))
	copy(imagesCopy, sess.images)
	logsCopy := make([]string, len(sess.logTail))
	copy(logsCopy, sess.logTail)
	sess.mu.Unlock()

	stage := stager.renderMarkdownStage
	stage.Reset()

	var elapsed time.Duration
	if !startedAt.IsZero() {
		if status == raytraceStatusRunning || finishedAt.IsZero() {
			elapsed = time.Since(startedAt)
		} else {
			elapsed = finishedAt.Sub(startedAt)
		}
	}

	statusSvg := buildRaytraceStatusCardSVG(
		status,
		sceneTitle,
		subjectName,
		precision,
		computeDevice,
		blenderVersion,
		phaseText,
		curSceneIdx,
		totalScenes,
		curSceneName,
		curRes,
		curSample,
		totalSamples,
		remainingETA,
		memUsage,
		progressPct,
		elapsed,
	)
	(&markdown.SvgImage{
		Name:    "raytrace_status_card",
		Content: statusSvg,
	}).Stage(stage)

	for _, img := range imagesCopy {
		(&markdown.PngImage{
			Name:          img.pngKey,
			Base64Content: img.base64PNG,
		}).Stage(stage)
	}

	var md strings.Builder
	md.WriteString("![Raytraced Render Status](svg:raytrace_status_card?width=920px)\n\n")

	if status == raytraceStatusError && errMsg != "" {
		md.WriteString("### Render Diagnostic\n\n")
		md.WriteString("> **Error:** " + errMsg + "\n\n")
		if len(logsCopy) > 0 {
			md.WriteString("```text\n")
			for _, l := range logsCopy {
				md.WriteString(l + "\n")
			}
			md.WriteString("```\n\n")
		}
	}

	if len(imagesCopy) > 0 {
		for idx, img := range imagesCopy {
			if len(imagesCopy) > 1 {
				title := img.sceneLabel
				if title == "" {
					title = img.fileName
				}
				md.WriteString(fmt.Sprintf("### %d. %s (`%s`)\n\n", idx+1, title, img.fileName))
			} else {
				md.WriteString(fmt.Sprintf("### Rendered Output (`%s`)\n\n", img.fileName))
			}
			md.WriteString(fmt.Sprintf("![%s](png:%s?width=920px)\n\n", img.fileName, img.pngKey))
		}
	} else if status == raytraceStatusIdle {
		md.WriteString("### Autonomous Headless Blender Cycles in Phylla\n\n")
		md.WriteString("- Use the **Render ... (Cycles)** buttons in the toolbar above (or the camera buttons in the left tree) to launch headless Blender directly from Gong.\n")
		md.WriteString("- Adjust **Rendering Precision** (`Draft`, `Preview`, `Standard`, `High`) on the Library node to trade render speed vs. resolution & sample count.\n")
		md.WriteString("- Multi-view scenes (**Suspension** and **Museum Clock**) stream each completed PNG into this view as soon as it finishes.\n")
	}

	(&markdown.Content{
		Name:    "Raytraced Render",
		Content: md.String(),
	}).Stage(stage)

	stage.Commit()
}

func buildRaytraceStatusCardSVG(
	status raytraceJobStatus,
	sceneTitle string,
	subjectName string,
	precision RenderingPrecision,
	computeDevice string,
	blenderVersion string,
	phaseText string,
	curSceneIdx int,
	totalScenes int,
	curSceneName string,
	curRes string,
	curSample int,
	totalSamples int,
	remainingETA string,
	memUsage string,
	progressPct float64,
	elapsed time.Duration,
) string {
	const w = 920
	const h = 158

	badgeBg := "#e2e8f0"
	badgeFg := "#334155"
	badgeLabel := "READY"
	barColor := "#2563eb"
	borderStroke := "#cbd5e1"

	switch status {
	case raytraceStatusRunning:
		badgeBg = "#dbeafe"
		badgeFg = "#1d4ed8"
		badgeLabel = "RENDERING"
		barColor = "#2563eb"
		borderStroke = "#93c5fd"
	case raytraceStatusCompleted:
		badgeBg = "#dcfce7"
		badgeFg = "#15803d"
		badgeLabel = "COMPLETED"
		barColor = "#16a34a"
		borderStroke = "#86efac"
		progressPct = 100.0
	case raytraceStatusCancelled:
		badgeBg = "#fef3c7"
		badgeFg = "#b45309"
		badgeLabel = "CANCELLED"
		barColor = "#d97706"
		borderStroke = "#fcd34d"
	case raytraceStatusError:
		badgeBg = "#fee2e2"
		badgeFg = "#b91c1c"
		badgeLabel = "ERROR"
		barColor = "#dc2626"
		borderStroke = "#fca5a5"
	}

	if sceneTitle == "" {
		sceneTitle = "Cycles Raytracing Studio"
	}
	if phaseText == "" {
		if status == raytraceStatusIdle {
			phaseText = "Select a scene above or from the plant/library tree to start rendering."
		}
	}

	pctClamped := math.Max(0.0, math.Min(100.0, progressPct))
	const barX = 24.0
	const barY = 116.0
	const barW = 872.0
	const barH = 14.0
	fillW := barW * (pctClamped / 100.0)

	var metaParts []string
	if subjectName != "" {
		metaParts = append(metaParts, "Subject: "+subjectName)
	}
	if precision != "" {
		metaParts = append(metaParts, "Precision: "+string(precision))
	}
	if curRes != "" {
		metaParts = append(metaParts, curRes)
	}
	if computeDevice != "" {
		metaParts = append(metaParts, "Cycles "+computeDevice)
	} else if blenderVersion != "" {
		metaParts = append(metaParts, blenderVersion)
	}
	if totalScenes > 1 && curSceneIdx > 0 {
		scTag := fmt.Sprintf("Scene %d/%d", curSceneIdx, totalScenes)
		if curSceneName != "" {
			scTag += " (" + curSceneName + ")"
		}
		metaParts = append(metaParts, scTag)
	}
	metaLine := strings.Join(metaParts, "  •  ")

	var rightMetrics []string
	if totalSamples > 0 && status == raytraceStatusRunning {
		rightMetrics = append(rightMetrics, fmt.Sprintf("Sample %d / %d", curSample, totalSamples))
	}
	if remainingETA != "" && status == raytraceStatusRunning {
		rightMetrics = append(rightMetrics, "ETA "+remainingETA)
	}
	if memUsage != "" && status == raytraceStatusRunning {
		rightMetrics = append(rightMetrics, "Mem "+memUsage)
	}
	if status != raytraceStatusIdle {
		rightMetrics = append(rightMetrics, "Elapsed "+formatDurationClock(elapsed))
		rightMetrics = append(rightMetrics, fmt.Sprintf("%.0f%%", pctClamped))
	}
	rightText := strings.Join(rightMetrics, "  •  ")

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="100%%" height="auto">`, w, h))
	sb.WriteString(fmt.Sprintf(`<rect x="1" y="1" width="%d" height="%d" rx="12" fill="#f8fafc" stroke="%s" stroke-width="1.5" stroke-opacity="1.0"/>`, w-2, h-2, borderStroke))

	// Status badge
	sb.WriteString(fmt.Sprintf(`<rect x="24" y="20" width="108" height="26" rx="13" fill="%s"/>`, badgeBg))
	sb.WriteString(fmt.Sprintf(`<text x="78" y="37" font-family="system-ui, -apple-system, sans-serif" font-size="11.5" font-weight="700" fill="%s" text-anchor="middle">%s</text>`, badgeFg, html.EscapeString(badgeLabel)))

	// Title
	sb.WriteString(fmt.Sprintf(`<text x="146" y="38" font-family="system-ui, -apple-system, sans-serif" font-size="16.5" font-weight="700" fill="#0f172a">%s</text>`, html.EscapeString(truncateForSVG(sceneTitle, 68))))

	// Metadata subtitle
	if metaLine != "" {
		sb.WriteString(fmt.Sprintf(`<text x="24" y="66" font-family="system-ui, -apple-system, sans-serif" font-size="12.5" font-weight="500" fill="#475569">%s</text>`, html.EscapeString(truncateForSVG(metaLine, 112))))
	}

	// Phase & right-hand live metrics
	sb.WriteString(fmt.Sprintf(`<text x="24" y="96" font-family="system-ui, -apple-system, sans-serif" font-size="13" font-weight="600" fill="#1e293b">%s</text>`, html.EscapeString(truncateForSVG(phaseText, 68))))
	if rightText != "" {
		sb.WriteString(fmt.Sprintf(`<text x="896" y="96" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="12.5" font-weight="600" fill="#334155" text-anchor="end">%s</text>`, html.EscapeString(rightText)))
	}

	// Progress track & fill
	sb.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="7" fill="#e2e8f0"/>`, barX, barY, barW, barH))
	if fillW > 0.5 {
		sb.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="7" fill="%s"/>`, barX, barY, math.Max(fillW, 10.0), barH, barColor))
	}

	sb.WriteString(`</svg>`)
	return sb.String()
}

func truncateForSVG(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes-1]) + "…"
}

func (stager *Stager) ux_button_render() {
	if stager.renderButtonStage == nil {
		return
	}
	sess := stager.ensureRaytraceSession()
	sess.stageMu.Lock()
	defer sess.stageMu.Unlock()

	sess.mu.Lock()
	status := sess.status
	lastKind := sess.sceneKind
	imagesCopy := make([]raytracedOutputImage, len(sess.images))
	copy(imagesCopy, sess.images)
	pdfFileName := sess.pdfFileName
	pdfBase64 := sess.pdfBase64
	sess.mu.Unlock()

	stager.renderButtonStage.Reset()

	layout := new(button.Layout).Stage(stager.renderButtonStage)
	group := new(button.Group).Stage(stager.renderButtonStage)
	group.Percentage = 100
	layout.Groups = append(layout.Groups, group)

	var btns []*button.Button
	addBtn := func(label, icon, tooltip string, palette button.MatButtonPaletteType, action func()) {
		b := button.NewButton(
			&raytraceActionButtonProxy{
				stage:  stager.renderButtonStage,
				action: action,
			},
			label,
			icon,
			label,
		)
		b.ToolTipText = tooltip
		b.HasToolTip = (tooltip != "")
		b.MatButtonType = button.MatButtonTypeBasic
		b.MatButtonAppearance = button.MatButtonAppearanceOutlined
		b.Color = palette
		btns = append(btns, b)
	}

	plant := stager.GetCurrentPlant()

	if status == raytraceStatusRunning {
		addBtn(
			"Cancel Render",
			string(buttons.BUTTON_cancel),
			"Stop the running headless Blender Cycles process",
			button.MatButtonPaletteTypeWarn,
			func() {
				stager.CancelRaytraceRender()
			},
		)
	} else {
		if plant != nil {
			switch plant.PlantType {
			case Suspension:
				p := plant
				addBtn(
					"Render Suspension",
					string(buttons.BUTTON_photo_camera),
					"Render Daylight & Void Lamps scenes via headless Blender Cycles",
					button.MatButtonPaletteTypePrimary,
					func() { stager.StartRaytraceRender(RaytraceSceneSuspension, p) },
				)
			case TelescopicStool:
				p := plant
				addBtn(
					"Render Telescopic Stool",
					string(buttons.BUTTON_photo_camera),
					"Render Telescopic Stool in Sleek Architectural Pavilion via headless Blender Cycles",
					button.MatButtonPaletteTypePrimary,
					func() { stager.StartRaytraceRender(RaytraceSceneTelescopicStool, p) },
				)
			case VaseTrapeze:
				p := plant
				if IsFlowerPotPlanter(p) {
					addBtn(
						"Generate Editor Brief (PDF)",
						string(buttons.BUTTON_picture_as_pdf),
						"Render Mediterranean garden + 4 empty-pot studio views + 2D dimensioned projections and compile editorial submission PDF",
						button.MatButtonPaletteTypePrimary,
						func() { stager.StartRaytraceRender(RaytraceSceneFlowerPotBrief, p) },
					)
					addBtn(
						"Render Terrace Planter",
						string(buttons.BUTTON_photo_camera),
						"Render Mediterranean Terrace Terra Cotta Planter via headless Blender Cycles",
						button.MatButtonPaletteTypePrimary,
						func() { stager.StartRaytraceRender(RaytraceSceneTerracePlanter, p) },
					)
					addBtn(
						"Render Crystal Vase",
						string(buttons.BUTTON_photo_camera),
						"Render East-of-France Lead Crystal Vase & Bouquet via headless Blender Cycles",
						button.MatButtonPaletteTypePrimary,
						func() { stager.StartRaytraceRender(RaytraceSceneCrystalVase, p) },
					)
				} else {
					addBtn(
						"Render Crystal Vase",
						string(buttons.BUTTON_photo_camera),
						"Render East-of-France Lead Crystal Vase & Bouquet via headless Blender Cycles",
						button.MatButtonPaletteTypePrimary,
						func() { stager.StartRaytraceRender(RaytraceSceneCrystalVase, p) },
					)
					addBtn(
						"Render Terrace Planter",
						string(buttons.BUTTON_photo_camera),
						"Render Mediterranean Terrace Terra Cotta Planter via headless Blender Cycles",
						button.MatButtonPaletteTypePrimary,
						func() { stager.StartRaytraceRender(RaytraceSceneTerracePlanter, p) },
					)
				}
			case Stool:
				p := plant
				addBtn(
					"Render Haussmann Stool",
					string(buttons.BUTTON_photo_camera),
					"Render Monolithic Walnut Stool in Haussmannian Salon via headless Blender Cycles",
					button.MatButtonPaletteTypePrimary,
					func() { stager.StartRaytraceRender(RaytraceSceneStoolHaussmann, p) },
				)
			case Clock:
				p := plant
				addBtn(
					"Render Museum Clock",
					string(buttons.BUTTON_photo_camera),
					"Render 3-View Wall Clock Museum Presentation via headless Blender Cycles",
					button.MatButtonPaletteTypePrimary,
					func() { stager.StartRaytraceRender(RaytraceSceneClockMuseum, p) },
				)
			case Mirror:
				p := plant
				addBtn(
					"Render Museum Mirror",
					string(buttons.BUTTON_photo_camera),
					"Render 2-View Parisian Museum Wall Mirror via headless Blender Cycles",
					button.MatButtonPaletteTypePrimary,
					func() { stager.StartRaytraceRender(RaytraceSceneMirrorMuseum, p) },
				)
			case Table:
				p := plant
				addBtn(
					"Render Salon Low Table",
					string(buttons.BUTTON_photo_camera),
					"Render Modular Phyllotactic Low Table in Parisian Salon via headless Blender Cycles",
					button.MatButtonPaletteTypePrimary,
					func() { stager.StartRaytraceRender(RaytraceSceneTableSalon, p) },
				)
				addBtn(
					"Render Table & Stools (Detached Ring)",
					string(buttons.BUTTON_chair_alt),
					"Render Low Table beside carved Walnut Stools with one outer crescent ring detached via headless Blender Cycles",
					button.MatButtonPaletteTypePrimary,
					func() { stager.StartRaytraceRender(RaytraceSceneTableStoolsDetached, p) },
				)
			case Sofa:
				p := plant
				addBtn(
					"Render Anamorphic Sofa",
					string(buttons.BUTTON_photo_camera),
					"Render 2-View Museum Anamorphic Perspective Sofa via headless Blender Cycles",
					button.MatButtonPaletteTypePrimary,
					func() { stager.StartRaytraceRender(RaytraceSceneSofaMuseum, p) },
				)
			}
		}

		addBtn(
			"Render Gallery Museum",
			string(buttons.BUTTON_auto_awesome),
			"Render the complete 7-piece Gallery Museum exhibition via headless Blender Cycles",
			button.MatButtonPaletteTypePrimary,
			func() { stager.StartRaytraceRender(RaytraceSceneGalleryMuseum, nil) },
		)

		if lastKind != "" && status != raytraceStatusIdle && len(btns) == 1 && lastKind != RaytraceSceneGalleryMuseum {
			k := lastKind
			addBtn(
				"Re-render Last Scene",
				string(buttons.BUTTON_replay),
				"Re-run the previous raytraced scene",
				button.MatButtonPaletteTypePrimary,
				func() { stager.StartRaytraceRender(k, plant) },
			)
		}
	}

	if pdfBase64 != "" {
		dlName := pdfFileName
		dlData := pdfBase64
		addBtn(
			"Download Editor Brief (.pdf)",
			string(buttons.BUTTON_picture_as_pdf),
			"Download the compiled Flower Pot Editor Brief PDF ("+dlName+")",
			button.MatButtonPaletteTypeAccent,
			func() {
				stager.downloadGeneratedPDF(dlName, dlData)
			},
		)
	}

	for _, img := range imagesCopy {
		imgCaptured := img
		dlLabel := "Download PNG"
		if len(imagesCopy) > 1 {
			dlLabel = "Download " + filepath.Base(imgCaptured.fileName)
		}
		addBtn(
			dlLabel,
			string(buttons.BUTTON_download),
			"Download rendered PNG file ("+imgCaptured.fileName+")",
			button.MatButtonPaletteTypePrimary,
			func() {
				stager.downloadRenderedPNG(imgCaptured)
			},
		)
	}

	if len(btns) == 0 {
		group.NbColumns = 1
	} else if len(btns) > 4 {
		group.NbColumns = 4
	} else {
		group.NbColumns = len(btns)
	}
	group.Buttons = btns

	stager.renderButtonStage.Commit()
}

func (stager *Stager) downloadGeneratedPDF(fileName, base64PDF string) {
	if stager.loadStage == nil || base64PDF == "" {
		return
	}
	stager.loadStage.Reset()
	fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)
	fileToDownload.Base64EncodedContent = base64PDF
	name := fileName
	if name == "" {
		name = "phylla-flower-pot-editor-brief.pdf"
	}
	fileToDownload.Name = time.Now().Format("20060102 1504 ") + name
	stager.loadStage.Commit()

	go func() {
		time.Sleep(1 * time.Second)
		if !stager.IsEmbedded() {
			stager.load()
		}
	}()
}

func (stager *Stager) downloadRenderedPNG(img raytracedOutputImage) {
	if stager.loadStage == nil || img.base64PNG == "" {
		return
	}
	stager.loadStage.Reset()
	fileToDownload := new(load.FileToDownload).Stage(stager.loadStage)
	fileToDownload.Base64EncodedContent = img.base64PNG
	name := img.fileName
	if name == "" {
		name = "phylla-render.png"
	}
	fileToDownload.Name = time.Now().Format("20060102 1504 ") + name
	stager.loadStage.Commit()

	go func() {
		time.Sleep(1 * time.Second)
		if !stager.IsEmbedded() {
			stager.load()
		}
	}()
}

func encodePNGForSession(idx int, sceneLabel, fullPath string, raw []byte) raytracedOutputImage {
	return raytracedOutputImage{
		pngKey:     fmt.Sprintf("raytrace_png_%d", idx),
		fileName:   filepath.Base(fullPath),
		sceneLabel: sceneLabel,
		base64PNG:  base64.StdEncoding.EncodeToString(raw),
		rawBytes:   raw,
	}
}

type raytraceActionButtonProxy struct {
	stage  *button.Stage
	action func()
}

func (p *raytraceActionButtonProxy) GetButtonsStage() *button.Stage {
	return p.stage
}

func (p *raytraceActionButtonProxy) OnAfterUpdateButton() {
	if p.action != nil {
		p.action()
	}
}
