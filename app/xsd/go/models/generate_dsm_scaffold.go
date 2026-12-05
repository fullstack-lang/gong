package models

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// GenerateDSMScaffold generates the DSM Stager, Tree UI, Dual Go/XML Drop-in & Export,
// and XSD Semantic Constraint Enforcement files in ctx.TargetModelsDir.
func (ctx *MultiGenerateContext) GenerateDSMScaffold() error {
	if err := ctx.generateStagerFile(); err != nil {
		return err
	}
	if err := ctx.generateStagerCreateViewsFile(); err != nil {
		return err
	}
	if err := ctx.generateStagerTreeFile(); err != nil {
		return err
	}
	if err := ctx.generateStagerXMLIOFile(); err != nil {
		return err
	}
	if err := ctx.generateStagerEnforceSemanticFile(); err != nil {
		return err
	}
	if ctx.hasGMLMaplibre() {
		if err := ctx.generateStagerMaplibreFile(); err != nil {
			return err
		}
		if err := ctx.generateStagerCesiumFile(); err != nil {
			return err
		}
	}
	return nil
}

func (ctx *MultiGenerateContext) findTargetPackage(alias string) *TargetPackage {
	for _, pkg := range ctx.SG.TargetPackages {
		if pkg.ImportAlias == alias {
			return pkg
		}
	}
	return nil
}

func (ctx *MultiGenerateContext) hasStruct(pkgAlias, structName string) bool {
	pkg := ctx.findTargetPackage(pkgAlias)
	if pkg == nil {
		return false
	}
	for _, s := range ctx.StructsByPkg[pkg] {
		if s.GoName == structName {
			return true
		}
	}
	return false
}

func (ctx *MultiGenerateContext) hasGMLMaplibre() bool {
	return ctx.hasStruct("gml", "DirectPositionType")
}

func (ctx *MultiGenerateContext) subPkgImportsCode() (importsBlock string, blankVarsBlock string) {
	var impLines []string
	var blankLines []string

	var aliases []string
	pkgByAlias := make(map[string]*TargetPackage)
	for _, pkg := range ctx.SG.TargetPackages {
		if !pkg.IsRoot && len(ctx.StructsByPkg[pkg]) > 0 {
			aliases = append(aliases, pkg.ImportAlias)
			pkgByAlias[pkg.ImportAlias] = pkg
		}
	}
	slices.Sort(aliases)

	for _, alias := range aliases {
		pkg := pkgByAlias[alias]
		if alias == filepath.Base(pkg.ImportPath) {
			impLines = append(impLines, fmt.Sprintf("\t%q", pkg.ImportPath))
		} else {
			impLines = append(impLines, fmt.Sprintf("\t%s %q", alias, pkg.ImportPath))
		}
		blankLines = append(blankLines, fmt.Sprintf("\t_ *%s.%s", alias, ctx.StructsByPkg[pkg][0].GoName))
	}
	return strings.Join(impLines, "\n"), strings.Join(blankLines, "\n")
}

func (ctx *MultiGenerateContext) hasAIXMAirspace() bool {
	return ctx.hasGMLMaplibre() &&
		ctx.hasStruct("aixmfeatures", "AirspaceType") &&
		ctx.hasStruct("aixmfeatures", "GeoBorderType")
}

func (ctx *MultiGenerateContext) hasAIXMNavaid() bool {
	return ctx.hasGMLMaplibre() &&
		ctx.hasStruct("aixmfeatures", "NavaidType") &&
		ctx.hasStruct("aixmfeatures", "DesignatedPointType")
}

func (ctx *MultiGenerateContext) generateStagerFile() error {
	targetPath := filepath.Join(ctx.TargetModelsDir, "stager.go")
	if ctx.hasAIXMAirspace() {
		if existing, err := os.ReadFile(targetPath); err == nil && strings.Contains(string(existing), "selectedAirspace") {
			return nil
		}
	}
	if ctx.hasAIXMNavaid() {
		if existing, err := os.ReadFile(targetPath); err == nil && strings.Contains(string(existing), "selectedFeatureKey") {
			return nil
		}
	}

	maplibreImports := ""
	maplibreFields := ""
	maplibreInit := ""
	maplibreAfter := ""
	maplibreGetter := ""
	if ctx.hasGMLMaplibre() {
		aixmImp := ""
		aixmFields := ""
		aixmReset := ""
		if ctx.hasAIXMAirspace() {
			if pkg := ctx.findTargetPackage("aixmfeatures"); pkg != nil {
				aixmImp = fmt.Sprintf("\t%q\n\n", pkg.ImportPath)
				aixmFields = "\tselectedAirspace     *aixmfeatures.AirspaceTimeSliceType\n\tselectedGeoBorder    *aixmfeatures.GeoBorderTimeSliceType\n\tfocusOnSelected      bool\n\tresetCameraToBounds  bool\n\thiddenAirspaces      map[*aixmfeatures.AirspaceType]bool\n\thiddenGeoBorders     map[*aixmfeatures.GeoBorderType]bool\n\texpandedCategories   map[string]bool\n\tisAirspacesExpanded  bool\n\tisGeoBordersExpanded bool\n"
				aixmReset = "\t\tstager.selectedAirspace = nil\n\t\tstager.selectedGeoBorder = nil\n\t\tstager.focusOnSelected = false\n\t\tstager.resetCameraToBounds = true\n\t\tstager.hiddenAirspaces = make(map[*aixmfeatures.AirspaceType]bool)\n\t\tstager.hiddenGeoBorders = make(map[*aixmfeatures.GeoBorderType]bool)\n\t\tstager.expandedCategories = make(map[string]bool)\n"
			}
		} else if ctx.hasAIXMNavaid() {
			if pkg := ctx.findTargetPackage("aixmfeatures"); pkg != nil {
				aixmImp = fmt.Sprintf("\t%q\n\n", pkg.ImportPath)
				aixmFields = "\tselectedFeatureKey             string\n\tfocusOnSelected                bool\n\tresetCameraToBounds            bool\n\thiddenFeatures                 map[string]bool\n\texpandedCategories             map[string]bool\n\texpandedFeatures               map[string]bool\n\tisNavaidSystemsExpanded        bool\n\tisRadioEquipmentExpanded       bool\n\tisApproachGuidanceExpanded     bool\n\tisWaypointsExpanded            bool\n\tisIndicationsExpanded          bool\n\tisCheckpointsAndRadarsExpanded bool\n"
				aixmReset = "\t\tstager.selectedFeatureKey = \"\"\n\t\tstager.focusOnSelected = false\n\t\tstager.resetCameraToBounds = true\n\t\tstager.hiddenFeatures = make(map[string]bool)\n\t\tstager.expandedCategories = make(map[string]bool)\n\t\tstager.expandedFeatures = make(map[string]bool)\n"
			}
		}
		maplibreImports = fmt.Sprintf(`
%s	cesium "github.com/fullstack-lang/gong/lib/cesium/go/models"
	cesium_stack "github.com/fullstack-lang/gong/lib/cesium/go/stack"

	maplibre "github.com/fullstack-lang/gong/lib/maplibre/go/models"
	maplibre_stack "github.com/fullstack-lang/gong/lib/maplibre/go/stack"
`, aixmImp)
		maplibreFields = "\tmaplibreStage  *maplibre.Stage\n\tcesiumStage    *cesium.Stage\n\textrude3D      bool\n" + aixmFields
		maplibreInit = "\tstager.maplibreStage = maplibre_stack.NewStack(r, \"maplibre\", \"\", \"\", \"\", true, true).Stage\n\tstager.cesiumStage = cesium_stack.NewStack(r, \"cesium\", \"\", \"\", \"\", true, true).Stage\n"
		maplibreAfter = aixmReset + "\t\tstager.ux_maplibre()\n"
		maplibreGetter = `
func (stager *Stager) GetMaplibreStage() *maplibre.Stage {
	return stager.maplibreStage
}

func (stager *Stager) GetCesiumStage() *cesium.Stage {
	return stager.cesiumStage
}
`
	}

	subProbeRefreshBody := `	if stager.treeStage != nil {
		if p := stager.treeStage.GetProbeIF(); p != nil {
			p.Refresh()
		}
	}
`
	if ctx.hasGMLMaplibre() {
		subProbeRefreshBody += `	if stager.cesiumStage != nil {
		if p := stager.cesiumStage.GetProbeIF(); p != nil {
			p.Refresh()
		}
	}
	if stager.maplibreStage != nil {
		if p := stager.maplibreStage.GetProbeIF(); p != nil {
			p.Refresh()
		}
	}
`
	}

	code := fmt.Sprintf(`// generated by xsd2gong - DSM Stager
package models

import (
	"net/http"
	"sync"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	load_stack "github.com/fullstack-lang/gong/lib/load/go/stack"
%s
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	split_stack "github.com/fullstack-lang/gong/lib/split/go/stack"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	tree_stack "github.com/fullstack-lang/gong/lib/tree/go/stack"
)

type Stager struct {
	mu             sync.Mutex
	stage          *Stage
	splitStage     *split.Stage
	probeForm      ProbeIF
	treeStage      *tree.Stage
	loadStageGo    *load.Stage
	loadStageXML   *load.Stage
	buttonStage    *button.Stage
%s	fileName       string
	semanticErrors []string
}

func NewStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
) (stager *Stager) {
	stager = new(Stager)
	stager.stage = stage
	stager.probeForm = probeForm
	stager.fileName = "document"

	stager.splitStage = split_stack.NewStack(r, "", "", "", "", false, false).Stage
	stager.treeStage = tree_stack.NewStack(r, "", "", "", "", true, true).Stage
	stager.loadStageGo = load_stack.NewStack(r, "go", "", "", "", true, true).Stage
	stager.loadStageXML = load_stack.NewStack(r, "xml", "", "", "", true, true).Stage
	stager.buttonStage = button_stack.NewStack(r, "", "", "", "", true, true).Stage
%s
	stager.createViews()
	stager.splitStage.Commit()

	beforeCommit := func(stage *Stage) {
		stager.mu.Lock()
		defer stager.mu.Unlock()
		stager.enforceSemantic()
	}
	afterCommit := func(stage *Stage) {
		stager.mu.Lock()
		defer stager.mu.Unlock()
		stager.ux_tree()
		stager.ux_load()
		stager.ux_button()
%s		if stager.probeForm != nil {
			stager.probeForm.Refresh()
		}
		stager.refreshSubProbes()
	}

	stager.stage.RegisterBeforeCommit(beforeCommit)
	stager.stage.RegisterAfterCommit(afterCommit)
	beforeCommit(stager.stage)
	afterCommit(stager.stage)

	return
}

func (stager *Stager) refreshSubProbes() {
%s}

func (stager *Stager) GetSemanticErrors() []string {
	return stager.semanticErrors
}

func (stager *Stager) GetSplitStage() *split.Stage {
	return stager.splitStage
}

func (stager *Stager) GetTreeStage() *tree.Stage {
	return stager.treeStage
}
%s`, maplibreImports, maplibreFields, maplibreInit, maplibreAfter, subProbeRefreshBody, maplibreGetter)
	return os.WriteFile(filepath.Join(ctx.TargetModelsDir, "stager.go"), []byte(code), 0o644)
}

func (ctx *MultiGenerateContext) generateStagerCreateViewsFile() error {
	sidebarSize := 40
	formSize := 60
	mapAreaBlock := ""
	cesiumViewBlock := ""
	geoProbesBlock := ""
	if ctx.hasGMLMaplibre() {
		sidebarSize = 25
		formSize = 30
		mapAreaBlock = `			{
				Name:             "AIXM Aeronautical Map (MapLibre)",
				Size:             45,
				ShowNameInHeader: false,
				Maplibre: &split.Maplibre{
					StackName: stager.maplibreStage.GetName(),
				},
			},
`
		cesiumViewTitle := "3D Cesium Airspace Globe"
		if ctx.hasAIXMNavaid() {
			cesiumViewTitle = "3D Cesium Navaid Globe"
		}
		cesiumViewBlock = fmt.Sprintf(`
	stager.splitStage.StageBranch(&split.View{
		Name:      %q,
		Direction: split.Horizontal,`, cesiumViewTitle) + `
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Name:             "Document Tree, Drop-in & Export",
				ShowNameInHeader: false,
				Size:             25,
				AsSplit: &split.AsSplit{
					Name:      "cesium sidebar split",
					Direction: split.Vertical,
					AsSplitAreas: []*split.AsSplitArea{
						{
							Name:             "Document & Semantic Tree",
							Size:             65,
							ShowNameInHeader: false,
							Tree: &split.Tree{
								StackName: stager.treeStage.GetName(),
							},
						},
						{
							Name:             "Load Multi-Stage Go File",
							Size:             12,
							ShowNameInHeader: false,
							Load: &split.Load{
								StackName: stager.loadStageGo.GetName(),
							},
						},
						{
							Name:             "Load XML Document",
							Size:             12,
							ShowNameInHeader: false,
							Load: &split.Load{
								StackName: stager.loadStageXML.GetName(),
							},
						},
						{
							Name:             "Export Actions",
							Size:             11,
							ShowNameInHeader: false,
							Button: &split.Button{
								StackName: stager.buttonStage.GetName(),
							},
						},
					},
				},
			},
			{
				Name:             "AIXM 3D Aeronautical Globe (Cesium)",
				Size:             45,
				ShowNameInHeader: false,
				Cesium: &split.Cesium{
					StackName: stager.cesiumStage.GetName(),
				},
			},
			{
				Name:             "Inspector Form",
				Size:             30,
				ShowNameInHeader: false,
				Form: &split.Form{
					StackName: formStageName,
				},
			},
		},
	})
`
		geoProbesBlock = `
	stager.splitStage.StageBranch(&split.View{
		Name:            "Cesium Probe",
		IsSecondaryView: true,
		OnClick: func() {
			if p := stager.cesiumStage.GetProbeIF(); p != nil {
				p.Refresh()
			}
		},
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.cesiumStage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "MapLibre Probe",
		IsSecondaryView: true,
		OnClick: func() {
			if p := stager.maplibreStage.GetProbeIF(); p != nil {
				p.Refresh()
			}
		},
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.maplibreStage.GetProbeSplitStageName(),
				},
			},
		},
	})
`
	}

	code := fmt.Sprintf(`// generated by xsd2gong - DSM Split Views
package models

import (
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func (stager *Stager) createViews() {
	stager.splitStage.Reset()

	if stager.stage != nil && stager.stage.GetName() != "" {
		(&split.Title{
			Name: stager.stage.GetName(),
		}).Stage(stager.splitStage)
	}

	var formStageName string
	if stager.probeForm != nil && stager.probeForm.GetFormStage() != nil {
		formStageName = stager.probeForm.GetFormStage().GetName()
	}

	stager.splitStage.StageBranch(&split.View{
		Name:           "XSD DSM Explorer & Validator",
		Direction:      split.Horizontal,
		IsSelectedView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Name:             "Document Tree, Drop-in & Export",
				ShowNameInHeader: false,
				Size:             %d,
				AsSplit: &split.AsSplit{
					Name:      "sidebar split",
					Direction: split.Vertical,
					AsSplitAreas: []*split.AsSplitArea{
						{
							Name:             "Document & Semantic Tree",
							Size:             65,
							ShowNameInHeader: false,
							Tree: &split.Tree{
								StackName: stager.treeStage.GetName(),
							},
						},
						{
							Name:             "Load Multi-Stage Go File",
							Size:             12,
							ShowNameInHeader: false,
							Load: &split.Load{
								StackName: stager.loadStageGo.GetName(),
							},
						},
						{
							Name:             "Load XML Document",
							Size:             12,
							ShowNameInHeader: false,
							Load: &split.Load{
								StackName: stager.loadStageXML.GetName(),
							},
						},
						{
							Name:             "Export Actions",
							Size:             11,
							ShowNameInHeader: false,
							Button: &split.Button{
								StackName: stager.buttonStage.GetName(),
							},
						},
					},
				},
			},
%s			{
				Name:             "Inspector Form",
				Size:             %d,
				ShowNameInHeader: false,
				Form: &split.Form{
					StackName: formStageName,
				},
			},
		},
	})
%s
	stager.splitStage.StageBranch(&split.View{
		Name: "Data Probe & Multi-Stage Model",
		OnClick: func() {
			if stager.probeForm != nil {
				stager.probeForm.Refresh()
			}
		},
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.stage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name:            "Tree Probe",
		IsSecondaryView: true,
		OnClick: func() {
			if p := stager.treeStage.GetProbeIF(); p != nil {
				p.Refresh()
			}
		},
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.treeStage.GetProbeSplitStageName(),
				},
			},
		},
	})
%s}
`, sidebarSize, mapAreaBlock, formSize, cesiumViewBlock, geoProbesBlock)
	return os.WriteFile(filepath.Join(ctx.TargetModelsDir, "stager_ux_create_views.go"), []byte(code), 0o644)
}

func (ctx *MultiGenerateContext) generateStagerTreeFile() error {
	targetPath := filepath.Join(ctx.TargetModelsDir, "stager_ux_tree.go")
	if ctx.hasAIXMAirspace() {
		if existing, err := os.ReadFile(targetPath); err == nil && strings.Contains(string(existing), "selectedAirspace") {
			return nil
		}
	}
	if ctx.hasAIXMNavaid() {
		if existing, err := os.ReadFile(targetPath); err == nil && strings.Contains(string(existing), "selectedFeatureKey") {
			return nil
		}
	}
	var rootNodeBuilders strings.Builder
	for _, rs := range ctx.RootStructs {
		rootNodeBuilders.WriteString(fmt.Sprintf(`
	for _, inst := range stager.stage.GetInstancesSorted[*%s]() {
		inst := inst
		node := &tree.Node{
			Name:            fmt.Sprintf("<%s> %%s", inst.Name),
			IsExpanded:      true,
			IsNodeClickable: true,
			OnClick: func(frontNode *tree.Node) {
				if stager.probeForm != nil {
					stager.probeForm.FillUpFormFromGongstruct(inst, %q)
				}
			},
		}
		docRootNode.Children = append(docRootNode.Children, node)
	}
`, rs.GoName, rs.XMLRootName, rs.GoName))
	}

	var stageSummaryBuilders strings.Builder
	for _, pkg := range ctx.SG.TargetPackages {
		if pkg.IsRoot {
			stageSummaryBuilders.WriteString(`
	{
		pkgNode := &tree.Node{
			Name:       "Package: models (root)",
			IsExpanded: false,
		}
		stagesNode.Children = append(stagesNode.Children, pkgNode)
	}
`)
		} else {
			stageSummaryBuilders.WriteString(fmt.Sprintf(`
	if stager.stage.%s != nil {
		pkgNode := &tree.Node{
			Name:       %q,
			IsExpanded: false,
		}
		stagesNode.Children = append(stagesNode.Children, pkgNode)
	}
`, pkg.StageField, fmt.Sprintf("Sub-Package: %s (%s)", pkg.PackageName, pkg.StageField)))
		}
	}

	code := fmt.Sprintf(`// generated by xsd2gong - DSM Tree UI
package models

import (
	"embed"
	"fmt"
	"log"
	"path/filepath"
	"strings"

	tree_buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

var _ = fmt.Sprint

var DataFS *embed.FS

func (stager *Stager) buildExamplesNode() *tree.Node {
	if DataFS == nil {
		return nil
	}
	entries, err := DataFS.ReadDir("data")
	if err != nil {
		return nil
	}
	examplesNode := &tree.Node{
		Name:            "Examples",
		IsNodeClickable: true,
		IsExpanded:      true,
		Menu: &tree.Menu{
			Name: "Examples Menu",
		},
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		entryName := entry.Name()
		if entryName == "dummy.go" {
			continue
		}
		lower := strings.ToLower(entryName)
		if !strings.HasSuffix(lower, ".go") && !strings.HasSuffix(lower, ".xml") {
			continue
		}
		examplesNode.Menu.Buttons = append(examplesNode.Menu.Buttons, &tree.Button{
			Name: entryName,
			Icon: string(tree_buttons.BUTTON_file_open),
			OnClick: func() {
				content, err := DataFS.ReadFile("data/" + entryName)
				if err != nil {
					log.Printf("Failed reading embedded example %%s: %%v", entryName, err)
					return
				}
				stager.stage.OnInitCommitCallback = nil
				stager.stage.Reset()

				ext := filepath.Ext(entryName)
				if strings.EqualFold(ext, ".xml") {
					if err := UnmarshallXMLToStage(stager.stage, content); err != nil {
						log.Printf("Failed unmarshalling XML example %%s: %%v", entryName, err)
						return
					}
				} else {
					if err := stager.stage.ParseAstString(string(content), true); err != nil {
						log.Printf("Failed parsing Multi-Stage Go AST example %%s: %%v", entryName, err)
						return
					}
					stager.stage.ComputeReverseMaps()
					stager.stage.ComputeInstancesNb()
					stager.stage.ComputeReferenceAndOrders()
				}
				stager.fileName = strings.TrimSuffix(entryName, ext)
				stager.stage.Commit()
			},
		})
	}
	if len(examplesNode.Menu.Buttons) == 0 {
		return nil
	}
	return examplesNode
}

func (stager *Stager) ux_tree() {
	stager.treeStage.Reset()

	treeInstance := &tree.Tree{
		Name:       "XSD Document & Validation Tree",
		HaveSearch: true,
	}

	if stager.probeForm != nil {
		stager.probeForm.AddCommitNavigationNode(func(gni GongNodeIF) {
			treeInstance.RootNodes = append(treeInstance.RootNodes, gni.(*tree.Node))
		})
	}

	if examplesNode := stager.buildExamplesNode(); examplesNode != nil {
		treeInstance.RootNodes = append(treeInstance.RootNodes, examplesNode)
	}

	// 1. Semantic Validation Status Node
	statusNode := &tree.Node{
		IsExpanded: true,
	}
	if len(stager.semanticErrors) == 0 {
		statusNode.Name = "XSD Semantic Validation: Valid (0 errors)"
	} else {
		statusNode.Name = fmt.Sprintf("XSD Semantic Validation: %%d error(s)", len(stager.semanticErrors))
		for _, errMsg := range stager.semanticErrors {
			statusNode.Children = append(statusNode.Children, &tree.Node{
				Name: errMsg,
			})
		}
	}
	treeInstance.RootNodes = append(treeInstance.RootNodes, statusNode)

	// 2. Document Root Elements Node
	docRootNode := &tree.Node{
		Name:       "XML Document Root Elements",
		IsExpanded: true,
	}
	treeInstance.RootNodes = append(treeInstance.RootNodes, docRootNode)
%s
	// 3. Multi-Package Stages Overview
	stagesNode := &tree.Node{
		Name:       "Multi-Package Stages",
		IsExpanded: false,
	}
	treeInstance.RootNodes = append(treeInstance.RootNodes, stagesNode)
%s
	stager.treeStage.StageBranch(treeInstance)
	stager.treeStage.Commit()
}
`, rootNodeBuilders.String(), stageSummaryBuilders.String())

	return os.WriteFile(filepath.Join(ctx.TargetModelsDir, "stager_ux_tree.go"), []byte(code), 0o644)
}

func (ctx *MultiGenerateContext) generateStagerXMLIOFile() error {
	var unmarshalCases strings.Builder
	var marshalCases strings.Builder

	for _, rs := range ctx.RootStructs {
		xmlName := rs.XMLRootName
		if xmlName == "" {
			xmlName = rs.GoName
		}
		unmarshalCases.WriteString(fmt.Sprintf(`	case %q:
		var rootObj %s
		if err := xml.Unmarshal(utf8Bytes, &rootObj); err != nil {
			return fmt.Errorf("xml unmarshal into %s failed: %%w", err)
		}
		stage.StageBranch(&rootObj)
		propagateCrossStageBranches(stage)
		enforceInstanceNames(stage)
		return nil
`, xmlName, rs.GoName, rs.GoName))

		marshalCases.WriteString(fmt.Sprintf(`	if insts := stage.GetInstancesSorted[*%s](); len(insts) > 0 {
		out, err := xml.MarshalIndent(insts[0], "", "  ")
		if err != nil {
			return nil, err
		}
		return append([]byte(xml.Header), out...), nil
	}
`, rs.GoName))
	}

	var defaultUnmarshalFallback string
	if len(ctx.RootStructs) > 0 {
		rs := ctx.RootStructs[0]
		expectedRootName := rs.XMLRootName
		if expectedRootName == "" {
			expectedRootName = rs.GoName
		}
		defaultUnmarshalFallback = fmt.Sprintf(`	default:
		var rootObj %s
		if err := unmarshalXMLWithExpectedRoot(utf8Bytes, %q, &rootObj); err != nil {
			return fmt.Errorf("xml unmarshal into %s failed: %%w", err)
		}
		stage.StageBranch(&rootObj)
		propagateCrossStageBranches(stage)
		enforceInstanceNames(stage)
		return nil`, rs.GoName, expectedRootName, rs.GoName)
	} else if len(ctx.StructsByPkg[ctx.SG.RootPackage]) > 0 {
		rs := ctx.StructsByPkg[ctx.SG.RootPackage][0]
		expectedRootName := rs.XMLRootName
		if expectedRootName == "" {
			expectedRootName = rs.GoName
		}
		defaultUnmarshalFallback = fmt.Sprintf(`	default:
		var rootObj %s
		if err := unmarshalXMLWithExpectedRoot(utf8Bytes, %q, &rootObj); err != nil {
			return fmt.Errorf("xml unmarshal into %s failed: %%w", err)
		}
		stage.StageBranch(&rootObj)
		propagateCrossStageBranches(stage)
		enforceInstanceNames(stage)
		return nil`, rs.GoName, expectedRootName, rs.GoName)
		marshalCases.WriteString(fmt.Sprintf(`	if insts := stage.GetInstancesSorted[*%s](); len(insts) > 0 {
		out, err := xml.MarshalIndent(insts[0], "", "  ")
		if err != nil {
			return nil, err
		}
		return append([]byte(xml.Header), out...), nil
	}
`, rs.GoName))
	} else {
		defaultUnmarshalFallback = `	default:
		return fmt.Errorf("no root element struct available for XML element %q", rootElementName)`
	}

	toggle3DBlock := "\tgroup1.Buttons = append(group1.Buttons, btnExportGo, btnExportXML)"
	if ctx.hasGMLMaplibre() {
		toggle3DName := "Toggle 2D / 3D Airspace Volumes"
		toggle3DTooltip := "Switch MapLibre between 2D Aeronautical Chart and 3D Extruded Airspace Volumes"
		if ctx.hasAIXMNavaid() {
			toggle3DName = "Toggle 2D / 3D Navaid Volumes"
			toggle3DTooltip = "Switch MapLibre between 2D Aeronautical Chart and 3D Extruded Navaid Coverage & ILS Glidepath Volumes"
		}
		toggle3DBlock = fmt.Sprintf(`	btnToggle3D := (&button.Button{
		Name:        %q,
		Icon:        string(tree_buttons.BUTTON_visibility),
		Label:       "Toggle 2D / 3D Volumes",
		HasToolTip:  true,
		ToolTipText: %q,
		OnClick: func() {
			stager.mu.Lock()
			defer stager.mu.Unlock()
			stager.extrude3D = !stager.extrude3D
			stager.ux_maplibre()
		},
	}).Stage(stager.buttonStage)

	group1.Buttons = append(group1.Buttons, btnExportGo, btnExportXML, btnToggle3D)`, toggle3DName, toggle3DTooltip)
	}

	code := fmt.Sprintf(`// generated by xsd2gong - Dual Go Multi-Stage & XML File Drop-in and Export
package models

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"strings"
	"unicode/utf16"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	tree_buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	load "github.com/fullstack-lang/gong/lib/load/go/models"
)

// UnmarshallXMLToStage unmarshals an XML document into stage (and its sub-stages),
// staging all reachable instances and assigning deterministic Gong Names.
func UnmarshallXMLToStage(stage *Stage, xmlBytes []byte) error {
	utf8Bytes := ensureUTF8XML(xmlBytes)
	rootElementName := detectRootXMLElementLocalName(utf8Bytes)

	switch rootElementName {
%s%s
	}
}

// MarshallStageToXML serializes the staged root XML element back to indented XML bytes.
func MarshallStageToXML(stage *Stage) ([]byte, error) {
%s	return nil, fmt.Errorf("no root XML element instance is currently staged")
}

func detectRootXMLElementLocalName(data []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return ""
		}
		if se, ok := tok.(xml.StartElement); ok {
			return se.Name.Local
		}
	}
	return ""
}

func unmarshalXMLWithExpectedRoot(data []byte, expectedRootLocalName string, v any) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		if se, ok := tok.(xml.StartElement); ok {
			se.Name.Local = expectedRootLocalName
			se.Name.Space = ""
			return dec.DecodeElement(v, &se)
		}
	}
}

func ensureUTF8XML(data []byte) []byte {
	if len(data) >= 2 {
		// Check UTF-16 LE BOM (FF FE) or UTF-16 BE BOM (FE FF)
		if data[0] == 0xFF && data[1] == 0xFE {
			u16s := make([]uint16, (len(data)-2)/2)
			for i := range u16s {
				u16s[i] = uint16(data[2+2*i]) | (uint16(data[2+2*i+1]) << 8)
			}
			runes := utf16.Decode(u16s)
			out := string(runes)
			out = strings.Replace(out, "encoding=\"UTF-16\"", "encoding=\"UTF-8\"", 1)
			out = strings.Replace(out, "encoding='UTF-16'", "encoding='UTF-8'", 1)
			return []byte(out)
		}
		if data[0] == 0xFE && data[1] == 0xFF {
			u16s := make([]uint16, (len(data)-2)/2)
			for i := range u16s {
				u16s[i] = (uint16(data[2+2*i]) << 8) | uint16(data[2+2*i+1])
			}
			runes := utf16.Decode(u16s)
			out := string(runes)
			out = strings.Replace(out, "encoding=\"UTF-16\"", "encoding=\"UTF-8\"", 1)
			out = strings.Replace(out, "encoding='UTF-16'", "encoding='UTF-8'", 1)
			return []byte(out)
		}
	}
	return data
}

type goFileUploadCallback struct {
	stager *Stager
}

func (cb *goFileUploadCallback) OnFileUpload(loadedFile *load.FileToUpload) error {
	decodedBytes, err := base64.StdEncoding.DecodeString(loadedFile.Base64EncodedContent)
	if err != nil {
		log.Printf("Failed decoding base64 Go file: %%v", err)
		return err
	}

	cb.stager.stage.Reset()
	if err := cb.stager.stage.ParseAstString(string(decodedBytes), true); err != nil {
		log.Printf("Failed parsing Multi-Stage Go AST: %%v", err)
		return err
	}

	ext := filepath.Ext(loadedFile.Name)
	cb.stager.fileName = strings.TrimSuffix(loadedFile.Name, ext)
	cb.stager.stage.Commit()
	return nil
}

type xmlFileUploadCallback struct {
	stager *Stager
}

func (cb *xmlFileUploadCallback) OnFileUpload(loadedFile *load.FileToUpload) error {
	decodedBytes, err := base64.StdEncoding.DecodeString(loadedFile.Base64EncodedContent)
	if err != nil {
		log.Printf("Failed decoding base64 XML file: %%v", err)
		return err
	}

	cb.stager.stage.Reset()
	if err := UnmarshallXMLToStage(cb.stager.stage, decodedBytes); err != nil {
		log.Printf("Failed unmarshalling XML file: %%v", err)
		return err
	}

	ext := filepath.Ext(loadedFile.Name)
	cb.stager.fileName = strings.TrimSuffix(loadedFile.Name, ext)
	cb.stager.stage.Commit()
	return nil
}

func (stager *Stager) ux_load() {
	stager.loadStageGo.Reset()
	fileToUploadGo := (&load.FileToUpload{
		Name:              "fileGo",
		FileToUploadProxy: &goFileUploadCallback{stager: stager},
	}).Stage(stager.loadStageGo)
	_ = fileToUploadGo
	(&load.Message{
		Name: "Drop Multi-Stage .go file here",
	}).Stage(stager.loadStageGo)
	stager.loadStageGo.Commit()

	stager.loadStageXML.Reset()
	fileToUploadXML := (&load.FileToUpload{
		Name:              "fileXML",
		FileToUploadProxy: &xmlFileUploadCallback{stager: stager},
	}).Stage(stager.loadStageXML)
	_ = fileToUploadXML
	(&load.Message{
		Name: "Drop .xml file here",
	}).Stage(stager.loadStageXML)
	stager.loadStageXML.Commit()
}

func (stager *Stager) exportGoFile() {
	log.Println("Button: Export MultiStage as Go file")
	stager.loadStageGo.Reset()

	stager.stage.ComputeReferenceAndOrders()
	data, err := stager.stage.MarshallToString("", "main")
	if err != nil {
		log.Printf("Error marshalling MultiStage to Go string: %%v", err)
		return
	}

	baseName := stager.fileName
	if baseName == "" {
		baseName = "stage"
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(data))
	(&load.FileToDownload{
		Name:                 baseName + ".go",
		Base64EncodedContent: encoded,
	}).Stage(stager.loadStageGo)

	stager.loadStageGo.Commit()
}

func (stager *Stager) exportXMLFile() {
	log.Println("Button: Export XML")
	stager.loadStageXML.Reset()

	xmlBytes, err := MarshallStageToXML(stager.stage)
	if err != nil {
		log.Printf("Error marshalling Stage to XML: %%v", err)
		return
	}

	baseName := stager.fileName
	if baseName == "" {
		baseName = "document"
	}
	encoded := base64.StdEncoding.EncodeToString(xmlBytes)
	(&load.FileToDownload{
		Name:                 baseName + ".xml",
		Base64EncodedContent: encoded,
	}).Stage(stager.loadStageXML)

	stager.loadStageXML.Commit()
}

func (stager *Stager) ux_button() {
	stager.buttonStage.Reset()

	layout := new(button.Layout).Stage(stager.buttonStage)
	group1 := new(button.Group).Stage(stager.buttonStage)
	group1.Percentage = 100
	layout.Groups = append(layout.Groups, group1)

	btnExportGo := (&button.Button{
		Name:        "Export MultiStage as Go file",
		Icon:        string(tree_buttons.BUTTON_fact_check),
		Label:       "Export MultiStage as Go file",
		HasToolTip:  true,
		ToolTipText: "Serialize all packages/stages to a single deterministic Go file",
		OnClick: func() {
			stager.exportGoFile()
		},
	}).Stage(stager.buttonStage)

	btnExportXML := (&button.Button{
		Name:        "Export XML",
		Icon:        string(tree_buttons.BUTTON_code),
		Label:       "Export XML",
		HasToolTip:  true,
		ToolTipText: "Serialize the root document element to an XML file",
		OnClick: func() {
			stager.exportXMLFile()
		},
	}).Stage(stager.buttonStage)

%s

	stager.buttonStage.Commit()
}
`, unmarshalCases.String(), defaultUnmarshalFallback, marshalCases.String(), toggle3DBlock)

	return os.WriteFile(filepath.Join(ctx.TargetModelsDir, "stager_xml_io.go"), []byte(code), 0o644)
}

func (ctx *MultiGenerateContext) generateStagerEnforceSemanticFile() error {
	subImp, subBlank := ctx.subPkgImportsCode()

	// 1. Build propagateCrossStageBranches body
	// Traverse packages from Root down to leaves (reverse of SG.TargetPackages)
	var crossStageBody strings.Builder
	for i := len(ctx.SG.TargetPackages) - 1; i >= 0; i-- {
		pkg := ctx.SG.TargetPackages[i]
		for _, sInfo := range ctx.StructsByPkg[pkg] {
			var crossFields []GeneratedField
			for _, f := range sInfo.Fields {
				if (f.IsPointer || f.IsSlice) && f.TargetPkg != nil && f.TargetPkg != pkg {
					crossFields = append(crossFields, f)
				}
			}
			if len(crossFields) == 0 {
				continue
			}

			var stageExpr string
			var typeExpr string
			var getSetExpr string
			if pkg.IsRoot {
				stageExpr = "stage"
				typeExpr = sInfo.GoName
				getSetExpr = fmt.Sprintf("*%s.GetInstancesSet[*%s]()", stageExpr, typeExpr)
			} else {
				stageExpr = "stage." + pkg.StageField
				typeExpr = pkg.ImportAlias + "." + sInfo.GoName
				getSetExpr = fmt.Sprintf("*%s.GetInstancesSet[*%s]()", stageExpr, typeExpr)
			}

			crossStageBody.WriteString(fmt.Sprintf("\tif %s != nil {\n\t\tfor inst := range %s {\n", stageExpr, getSetExpr))
			for _, cf := range crossFields {
				targetStageExpr := "stage"
				if !cf.TargetPkg.IsRoot {
					targetStageExpr = "stage." + cf.TargetPkg.StageField
				}
				if cf.IsPointer {
					crossStageBody.WriteString(fmt.Sprintf("\t\t\tif inst.%s != nil && %s != nil {\n\t\t\t\t%s.StageBranch(inst.%s)\n\t\t\t}\n", cf.GoName, targetStageExpr, targetStageExpr, cf.GoName))
				} else if cf.IsSlice {
					crossStageBody.WriteString(fmt.Sprintf("\t\t\tfor _, child := range inst.%s {\n\t\t\t\tif child != nil && %s != nil {\n\t\t\t\t\t%s.StageBranch(child)\n\t\t\t\t}\n\t\t\t}\n", cf.GoName, targetStageExpr, targetStageExpr))
				}
			}
			crossStageBody.WriteString("\t\t}\n\t}\n")
		}
	}

	// 2. Build enforceInstanceNames body
	var nameEnforceBody strings.Builder
	for _, pkg := range ctx.SG.TargetPackages {
		stageExpr := "stage"
		if !pkg.IsRoot {
			stageExpr = "stage." + pkg.StageField
		}
		if len(ctx.StructsByPkg[pkg]) == 0 {
			continue
		}
		nameEnforceBody.WriteString(fmt.Sprintf("\tif %s != nil {\n", stageExpr))
		for _, sInfo := range ctx.StructsByPkg[pkg] {
			typeExpr := sInfo.GoName
			if !pkg.IsRoot {
				typeExpr = pkg.ImportAlias + "." + sInfo.GoName
			}

			// Pick candidate string fields for human-readable naming
			var candidateFields []string
			for _, f := range sInfo.Fields {
				if f.GoType == "string" {
					low := strings.ToLower(f.GoName)
					if low == "id" || low == "isbn" || low == "title" || low == "namexsd" ||
						low == "credit_type" || low == "part_name" || low == "designator" ||
						low == "identifier" || low == "code" || low == "enclosedtext" {
						candidateFields = append(candidateFields, f.GoName)
					}
				}
			}

			nameEnforceBody.WriteString(fmt.Sprintf("\t\t{\n\t\t\tidx := 1\n\t\t\tfor inst := range *%s.GetInstancesSet[*%s]() {\n\t\t\t\tif inst.Name == \"\" {\n", stageExpr, typeExpr))
			for _, cand := range candidateFields {
				nameEnforceBody.WriteString(fmt.Sprintf("\t\t\t\t\tif inst.Name == \"\" && inst.%s != \"\" {\n\t\t\t\t\t\tinst.Name = fmt.Sprintf(\"%%s_%%d\", inst.%s, idx)\n\t\t\t\t\t}\n", cand, cand))
			}
			nameEnforceBody.WriteString(fmt.Sprintf("\t\t\t\t\tif inst.Name == \"\" {\n\t\t\t\t\t\tinst.Name = fmt.Sprintf(\"%s_%%d\", idx)\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t\tidx++\n\t\t\t}\n\t\t}\n", sInfo.GoName))
		}
		nameEnforceBody.WriteString("\t}\n")
	}

	// 3. Build Regex Pattern Map & Constraint Checks
	regexMap := make(map[string]string) // regex pattern string -> varName
	var regexDecls strings.Builder
	var validationBody strings.Builder

	getRegexVar := func(rawPattern string) string {
		pattern := strings.ReplaceAll(rawPattern, `\i`, `[A-Za-z_:]`)
		pattern = strings.ReplaceAll(pattern, `\c`, `[A-Za-z0-9._:-]`)
		fullExpr := "^(?:" + pattern + ")$"
		if _, err := regexp.Compile(fullExpr); err != nil {
			return ""
		}
		if v, ok := regexMap[fullExpr]; ok {
			return v
		}
		v := fmt.Sprintf("__xsdRegex_%d", len(regexMap)+1)
		regexMap[fullExpr] = v
		regexDecls.WriteString(fmt.Sprintf("\t%s = regexp.MustCompile(%q)\n", v, fullExpr))
		return v
	}

	// Track ID and IDREF fields for document-wide referential integrity
	hasIDChecks := false
	var idCollectBody strings.Builder
	var idRefCheckBody strings.Builder

	for _, pkg := range ctx.SG.TargetPackages {
		stageExpr := "stage"
		if !pkg.IsRoot {
			stageExpr = "stage." + pkg.StageField
		}

		for _, sInfo := range ctx.StructsByPkg[pkg] {
			typeExpr := sInfo.GoName
			if !pkg.IsRoot {
				typeExpr = pkg.ImportAlias + "." + sInfo.GoName
			}

			var structChecks strings.Builder

			// Check ChoiceGroups mutual exclusivity
			for _, cg := range sInfo.ChoiceGroups {
				if len(cg) < 2 {
					continue
				}
				structChecks.WriteString("\t\t\t{\n\t\t\t\tactiveBranches := 0\n\t\t\t\tvar activeNames []string\n")
				for _, fName := range cg {
					var fld *GeneratedField
					for idx := range sInfo.Fields {
						if sInfo.Fields[idx].GoName == fName {
							fld = &sInfo.Fields[idx]
							break
						}
					}
					if fld == nil {
						continue
					}
					if fld.IsPointer {
						structChecks.WriteString(fmt.Sprintf("\t\t\t\tif inst.%s != nil {\n\t\t\t\t\tactiveBranches++\n\t\t\t\t\tactiveNames = append(activeNames, %q)\n\t\t\t\t}\n", fld.GoName, fld.XSDName))
					} else if fld.IsSlice {
						structChecks.WriteString(fmt.Sprintf("\t\t\t\tif len(inst.%s) > 0 {\n\t\t\t\t\tactiveBranches++\n\t\t\t\t\tactiveNames = append(activeNames, %q)\n\t\t\t\t}\n", fld.GoName, fld.XSDName))
					} else if fld.GoType == "string" || strings.HasPrefix(fld.GoType, "Enum_") || strings.Contains(fld.GoType, ".Enum_") {
						structChecks.WriteString(fmt.Sprintf("\t\t\t\tif string(inst.%s) != \"\" {\n\t\t\t\t\tactiveBranches++\n\t\t\t\t\tactiveNames = append(activeNames, %q)\n\t\t\t\t}\n", fld.GoName, fld.XSDName))
					} else if fld.GoType == "int" || fld.GoType == "float64" {
						structChecks.WriteString(fmt.Sprintf("\t\t\t\tif inst.%s != 0 {\n\t\t\t\t\tactiveBranches++\n\t\t\t\t\tactiveNames = append(activeNames, %q)\n\t\t\t\t}\n", fld.GoName, fld.XSDName))
					} else if fld.GoType == "bool" {
						structChecks.WriteString(fmt.Sprintf("\t\t\t\tif inst.%s {\n\t\t\t\t\tactiveBranches++\n\t\t\t\t\tactiveNames = append(activeNames, %q)\n\t\t\t\t}\n", fld.GoName, fld.XSDName))
					}
				}
				structChecks.WriteString(fmt.Sprintf("\t\t\t\tif activeBranches > 1 {\n\t\t\t\t\terrors = append(errors, fmt.Sprintf(\"xs:choice exclusivity violation on %s %%q: multiple branches populated (%%v)\", inst.Name, activeNames))\n\t\t\t\t}\n\t\t\t}\n", sInfo.GoName))
			}

			// Check individual field constraints (facets, required attributes, ID/IDREF)
			for _, f := range sInfo.Fields {
				rawLocal := Name(f.RawXSDType)

				// ID / IDREF tracking
				if rawLocal == "ID" && f.GoType == "string" {
					hasIDChecks = true
					idCollectBody.WriteString(fmt.Sprintf("\tif %s != nil {\n\t\tfor inst := range *%s.GetInstancesSet[*%s]() {\n\t\t\tif inst.%s != \"\" {\n\t\t\t\tif prevOwner, exists := definedIDs[inst.%s]; exists {\n\t\t\t\t\terrors = append(errors, fmt.Sprintf(\"xs:ID duplicate value %%q on %s %%q (already defined on %%s)\", inst.%s, inst.Name, prevOwner))\n\t\t\t\t} else {\n\t\t\t\t\tdefinedIDs[inst.%s] = fmt.Sprintf(\"%s:%%s\", inst.Name)\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n",
						stageExpr, stageExpr, typeExpr, f.GoName, f.GoName, sInfo.GoName, f.GoName, f.GoName, sInfo.GoName))
				}
				if rawLocal == "IDREF" && f.GoType == "string" {
					hasIDChecks = true
					idRefCheckBody.WriteString(fmt.Sprintf("\tif %s != nil {\n\t\tfor inst := range *%s.GetInstancesSet[*%s]() {\n\t\t\tif inst.%s != \"\" {\n\t\t\t\tif _, ok := definedIDs[inst.%s]; !ok {\n\t\t\t\t\terrors = append(errors, fmt.Sprintf(\"xs:IDREF unresolved reference %%q on %s.%%s (%%q)\", inst.%s, %q, inst.Name))\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n",
						stageExpr, stageExpr, typeExpr, f.GoName, f.GoName, sInfo.GoName, f.GoName, f.GoName))
				}

				// Required string attribute check
				if f.IsAttribute && f.IsRequired && f.GoType == "string" && f.FixedValue == "" && f.DefaultValue == "" {
					structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s == \"\" {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"required attribute %%q is missing on %s %%q\", %q, inst.Name))\n\t\t\t}\n", f.GoName, sInfo.GoName, f.XSDName))
				}

				// Built-in positiveInteger / nonNegativeInteger checks on int fields
				if f.GoType == "int" {
					if rawLocal == "positiveInteger" && !f.IsAttribute {
						structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s < 0 {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"xs:positiveInteger violation on %s.%s (%%q): got %%d\", inst.Name, inst.%s))\n\t\t\t}\n", f.GoName, sInfo.GoName, f.GoName, f.GoName))
					}
				}

				// SimpleType Restriction Facets
				if f.SimpleTypeRef != nil && f.SimpleTypeRef.Restriction != nil {
					r := f.SimpleTypeRef.Restriction

					// WhiteSpace normalization on string fields
					if r.WhiteSpace != nil && f.GoType == "string" {
						switch r.WhiteSpace.Value {
						case "replace":
							structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" {\n\t\t\t\tinst.%s = normalizeWhiteSpaceReplace(inst.%s)\n\t\t\t}\n", f.GoName, f.GoName, f.GoName))
						case "collapse":
							structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" {\n\t\t\t\tinst.%s = normalizeWhiteSpaceCollapse(inst.%s)\n\t\t\t}\n", f.GoName, f.GoName, f.GoName))
						}
					}

					// Numeric bounds on int or float64 fields
					if f.GoType == "int" {
						if r.MinInclusive != nil {
							if minVal, err := strconv.Atoi(strings.TrimSpace(r.MinInclusive.Value)); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != 0 && inst.%s < %d {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"minInclusive violation on %s.%s (%%q): value %%d < %d\", inst.Name, inst.%s))\n\t\t\t}\n",
									f.GoName, f.GoName, minVal, sInfo.GoName, f.GoName, minVal, f.GoName))
							}
						}
						if r.MaxInclusive != nil {
							if maxVal, err := strconv.Atoi(strings.TrimSpace(r.MaxInclusive.Value)); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != 0 && inst.%s > %d {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"maxInclusive violation on %s.%s (%%q): value %%d > %d\", inst.Name, inst.%s))\n\t\t\t}\n",
									f.GoName, f.GoName, maxVal, sInfo.GoName, f.GoName, maxVal, f.GoName))
							}
						}
						if r.MinExclusive != nil {
							if minVal, err := strconv.Atoi(strings.TrimSpace(r.MinExclusive.Value)); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != 0 && inst.%s <= %d {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"minExclusive violation on %s.%s (%%q): value %%d <= %d\", inst.Name, inst.%s))\n\t\t\t}\n",
									f.GoName, f.GoName, minVal, sInfo.GoName, f.GoName, minVal, f.GoName))
							}
						}
						if r.MaxExclusive != nil {
							if maxVal, err := strconv.Atoi(strings.TrimSpace(r.MaxExclusive.Value)); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != 0 && inst.%s >= %d {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"maxExclusive violation on %s.%s (%%q): value %%d >= %d\", inst.Name, inst.%s))\n\t\t\t}\n",
									f.GoName, f.GoName, maxVal, sInfo.GoName, f.GoName, maxVal, f.GoName))
							}
						}
					} else if f.GoType == "float64" {
						if r.MinInclusive != nil {
							if minVal, err := strconv.ParseFloat(strings.TrimSpace(r.MinInclusive.Value), 64); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != 0 && inst.%s < %v {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"minInclusive violation on %s.%s (%%q): value %%v < %v\", inst.Name, inst.%s))\n\t\t\t}\n",
									f.GoName, f.GoName, minVal, sInfo.GoName, f.GoName, minVal, f.GoName))
							}
						}
						if r.MaxInclusive != nil {
							if maxVal, err := strconv.ParseFloat(strings.TrimSpace(r.MaxInclusive.Value), 64); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != 0 && inst.%s > %v {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"maxInclusive violation on %s.%s (%%q): value %%v > %v\", inst.Name, inst.%s))\n\t\t\t}\n",
									f.GoName, f.GoName, maxVal, sInfo.GoName, f.GoName, maxVal, f.GoName))
							}
						}
						if r.MinExclusive != nil {
							if minVal, err := strconv.ParseFloat(strings.TrimSpace(r.MinExclusive.Value), 64); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != 0 && inst.%s <= %v {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"minExclusive violation on %s.%s (%%q): value %%v <= %v\", inst.Name, inst.%s))\n\t\t\t}\n",
									f.GoName, f.GoName, minVal, sInfo.GoName, f.GoName, minVal, f.GoName))
							}
						}
						if r.MaxExclusive != nil {
							if maxVal, err := strconv.ParseFloat(strings.TrimSpace(r.MaxExclusive.Value), 64); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != 0 && inst.%s >= %v {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"maxExclusive violation on %s.%s (%%q): value %%v >= %v\", inst.Name, inst.%s))\n\t\t\t}\n",
									f.GoName, f.GoName, maxVal, sInfo.GoName, f.GoName, maxVal, f.GoName))
							}
						}
					} else if f.GoType == "string" && (r.MinInclusive != nil || r.MaxInclusive != nil || r.MinExclusive != nil || r.MaxExclusive != nil) {
						if r.MinInclusive != nil {
							if minVal, err := strconv.ParseFloat(strings.TrimSpace(r.MinInclusive.Value), 64); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" {\n\t\t\t\tif numVal, err := strconv.ParseFloat(strings.TrimSpace(inst.%s), 64); err == nil && numVal < %v {\n\t\t\t\t\terrors = append(errors, fmt.Sprintf(\"minInclusive violation on %s.%s (%%q): value %%v < %v\", inst.Name, numVal))\n\t\t\t\t}\n\t\t\t}\n",
									f.GoName, f.GoName, minVal, sInfo.GoName, f.GoName, minVal))
							}
						}
						if r.MaxInclusive != nil {
							if maxVal, err := strconv.ParseFloat(strings.TrimSpace(r.MaxInclusive.Value), 64); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" {\n\t\t\t\tif numVal, err := strconv.ParseFloat(strings.TrimSpace(inst.%s), 64); err == nil && numVal > %v {\n\t\t\t\t\terrors = append(errors, fmt.Sprintf(\"maxInclusive violation on %s.%s (%%q): value %%v > %v\", inst.Name, numVal))\n\t\t\t\t}\n\t\t\t}\n",
									f.GoName, f.GoName, maxVal, sInfo.GoName, f.GoName, maxVal))
							}
						}
						if r.MinExclusive != nil {
							if minVal, err := strconv.ParseFloat(strings.TrimSpace(r.MinExclusive.Value), 64); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" {\n\t\t\t\tif numVal, err := strconv.ParseFloat(strings.TrimSpace(inst.%s), 64); err == nil && numVal <= %v {\n\t\t\t\t\terrors = append(errors, fmt.Sprintf(\"minExclusive violation on %s.%s (%%q): value %%v <= %v\", inst.Name, numVal))\n\t\t\t\t}\n\t\t\t}\n",
									f.GoName, f.GoName, minVal, sInfo.GoName, f.GoName, minVal))
							}
						}
						if r.MaxExclusive != nil {
							if maxVal, err := strconv.ParseFloat(strings.TrimSpace(r.MaxExclusive.Value), 64); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" {\n\t\t\t\tif numVal, err := strconv.ParseFloat(strings.TrimSpace(inst.%s), 64); err == nil && numVal >= %v {\n\t\t\t\t\terrors = append(errors, fmt.Sprintf(\"maxExclusive violation on %s.%s (%%q): value %%v >= %v\", inst.Name, numVal))\n\t\t\t\t}\n\t\t\t}\n",
									f.GoName, f.GoName, maxVal, sInfo.GoName, f.GoName, maxVal))
							}
						}
					}

					// String facets (Pattern, MinLength, MaxLength, Length)
					if f.GoType == "string" {
						if r.Pattern != nil && r.Pattern.Value != "" {
							// Ensure pattern compiles as Go RE2 before emitting
							if regVar := getRegexVar(r.Pattern.Value); regVar != "" {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" && !%s.MatchString(inst.%s) {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"pattern violation on %s.%s (%%q): value %%q does not match %%q\", inst.Name, inst.%s, %q))\n\t\t\t}\n",
									f.GoName, regVar, f.GoName, sInfo.GoName, f.GoName, f.GoName, r.Pattern.Value))
							}
						}
						if r.MinLength != nil {
							if minLen, err := strconv.Atoi(strings.TrimSpace(r.MinLength.Value)); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" && len(inst.%s) < %d {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"minLength violation on %s.%s (%%q): length %%d < %d\", inst.Name, len(inst.%s)))\n\t\t\t}\n",
									f.GoName, f.GoName, minLen, sInfo.GoName, f.GoName, minLen, f.GoName))
							}
						}
						if r.MaxLength != nil {
							if maxLen, err := strconv.Atoi(strings.TrimSpace(r.MaxLength.Value)); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" && len(inst.%s) > %d {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"maxLength violation on %s.%s (%%q): length %%d > %d\", inst.Name, len(inst.%s)))\n\t\t\t}\n",
									f.GoName, f.GoName, maxLen, sInfo.GoName, f.GoName, maxLen, f.GoName))
							}
						}
						if r.Length != nil {
							if exactLen, err := strconv.Atoi(strings.TrimSpace(r.Length.Value)); err == nil {
								structChecks.WriteString(fmt.Sprintf("\t\t\tif inst.%s != \"\" && len(inst.%s) != %d {\n\t\t\t\terrors = append(errors, fmt.Sprintf(\"length violation on %s.%s (%%q): length %%d != %d\", inst.Name, len(inst.%s)))\n\t\t\t}\n",
									f.GoName, f.GoName, exactLen, sInfo.GoName, f.GoName, exactLen, f.GoName))
							}
						}
					}
				}
			}

			if structChecks.Len() > 0 {
				validationBody.WriteString(fmt.Sprintf("\tif %s != nil {\n\t\tfor inst := range *%s.GetInstancesSet[*%s]() {\n%s\t\t}\n\t}\n",
					stageExpr, stageExpr, typeExpr, structChecks.String()))
			}
		}
	}

	if hasIDChecks {
		validationBody.WriteString("\tdefinedIDs := make(map[string]string)\n")
		validationBody.WriteString(idCollectBody.String())
		validationBody.WriteString(idRefCheckBody.String())
	}

	code := fmt.Sprintf(`// generated by xsd2gong - XSD Semantic Enforcement & Validation
package models

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

%s
)

var (
	_ = fmt.Sprint
	_ = regexp.MustCompile
	_ = slices.Sort[[]string]
	_ = strconv.ParseFloat
	_ = strings.TrimSpace
	_ = time.Now
%s
%s)

func (stager *Stager) enforceSemantic() (needCommit bool) {
	propagateCrossStageBranches(stager.stage)
	enforceInstanceNames(stager.stage)
	stager.semanticErrors = ValidateXSDConstraints(stager.stage)

	if stager.probeForm != nil {
		stager.probeForm.ResetNotifications()
		for _, errMsg := range stager.semanticErrors {
			stager.probeForm.AddNotification(time.Now(), errMsg)
		}
		stager.probeForm.CommitNotificationTable()
	}
	return false
}

// propagateCrossStageBranches ensures that any cross-package pointers from staged instances
// are also staged into their respective sub-package stages.
func propagateCrossStageBranches(stage *Stage) {
	if stage == nil {
		return
	}
%s}

// enforceInstanceNames assigns deterministic, unique Gong Names to any staged instance whose Name is empty.
func enforceInstanceNames(stage *Stage) {
	if stage == nil {
		return
	}
%s}

// ValidateXSDConstraints evaluates all XSD facet, cardinality, xs:choice, and xs:ID/xs:IDREF rules
// across all stages and returns a deterministically sorted slice of semantic error messages.
func ValidateXSDConstraints(stage *Stage) []string {
	if stage == nil {
		return nil
	}
	var errors []string
%s
	slices.Sort(errors)
	return errors
}

func normalizeWhiteSpaceReplace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\t' || r == '\n' || r == '\r' {
			b.WriteByte(' ')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func normalizeWhiteSpaceCollapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
`, subImp, subBlank, regexDecls.String(), crossStageBody.String(), nameEnforceBody.String(), validationBody.String())

	return os.WriteFile(filepath.Join(ctx.TargetModelsDir, "stager_enforce_semantic.go"), []byte(code), 0o644)
}

func (ctx *MultiGenerateContext) generateStagerMaplibreFile() error {
	gmlPkg := ctx.findTargetPackage("gml")
	if gmlPkg == nil {
		return nil
	}

	targetPath := filepath.Join(ctx.TargetModelsDir, "stager_ux_maplibre.go")
	// If a custom stager_ux_maplibre.go already exists in the target directory, preserve it
	if _, err := os.Stat(targetPath); err == nil {
		return nil
	}

	code := fmt.Sprintf(`// generated by xsd2gong - GML MapLibre Geospatial Projection
package models

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	%q
	maplibre "github.com/fullstack-lang/gong/lib/maplibre/go/models"
)

func (stager *Stager) ux_maplibre() {
	if stager.maplibreStage == nil {
		return
	}
	stager.maplibreStage.Reset()

	mapView := &maplibre.MapView{
		Name:      "AIXM Aeronautical Map",
		StyleURL:  "offline",
		Latitude:  48.8566,
		Longitude: 2.3522,
		Zoom:      5.5,
		Pitch:     20,
		Bearing:   0,
	}

	layerMarkers := &maplibre.Layer{Name: "GML Positions (SVG)", IsVisible: true}
	var allCoords [][2]float64

	if stager.stage.GmlStage != nil {
		for _, pos := range stager.stage.GmlStage.GetInstancesSorted[*gml.DirectPositionType]() {
			fields := strings.Fields(pos.EnclosedText)
			if len(fields) >= 2 {
				lat, err1 := strconv.ParseFloat(fields[0], 64)
				lon, err2 := strconv.ParseFloat(fields[1], 64)
				if err1 == nil && err2 == nil {
					if math.Abs(lat) > 90.0 && math.Abs(lon) <= 90.0 {
						lat, lon = lon, lat
					}
					layerMarkers.Markers = append(layerMarkers.Markers, &maplibre.Marker{
						Name:      fmt.Sprintf("Pos_%%s", pos.Name),
						Label:     pos.Name,
						Latitude:  lat,
						Longitude: lon,
						Color:     "#1565c0",
						Scale:     1.0,
						PopupHTML: pos.Name,
					})
					allCoords = append(allCoords, [2]float64{lat, lon})
				}
			}
		}
	}

	if len(layerMarkers.Markers) > 0 {
		mapView.Layers = append(mapView.Layers, layerMarkers)
	}
	if len(allCoords) > 0 {
		minLat, maxLat := allCoords[0][0], allCoords[0][0]
		minLon, maxLon := allCoords[0][1], allCoords[0][1]
		for _, c := range allCoords[1:] {
			if c[0] < minLat {
				minLat = c[0]
			}
			if c[0] > maxLat {
				maxLat = c[0]
			}
			if c[1] < minLon {
				minLon = c[1]
			}
			if c[1] > maxLon {
				maxLon = c[1]
			}
		}
		mapView.Latitude = (minLat + maxLat) * 0.5
		mapView.Longitude = (minLon + maxLon) * 0.5
	}

	stager.maplibreStage.StageBranch(mapView)
	stager.maplibreStage.Commit()
	stager.ux_cesium()
}
`, gmlPkg.ImportPath)

	return os.WriteFile(targetPath, []byte(code), 0o644)
}

func (ctx *MultiGenerateContext) generateStagerCesiumFile() error {
	targetPath := filepath.Join(ctx.TargetModelsDir, "stager_ux_cesium.go")
	if _, err := os.Stat(targetPath); err == nil {
		return nil
	}
	code := `// generated by xsd2gong - AIXM & GML Cesium 3D Globe Projection
package models

import (
	cesium "github.com/fullstack-lang/gong/lib/cesium/go/models"
	maplibre "github.com/fullstack-lang/gong/lib/maplibre/go/models"
)

func (stager *Stager) ux_cesium() {
	if stager.cesiumStage == nil || stager.maplibreStage == nil {
		return
	}

	stager.cesiumStage.Reset()

	mlViews := stager.maplibreStage.GetInstancesSorted[*maplibre.MapView]()
	if len(mlViews) == 0 {
		stager.cesiumStage.Commit()
		return
	}
	mlView := mlViews[0]

	pitch := mlView.Pitch
	if pitch < 45.0 {
		pitch = 48.0
	}

	cesiumView := &cesium.MapView{
		Name:      "AIXM 3D Aeronautical Globe",
		StyleURL:  "offline",
		Latitude:  mlView.Latitude,
		Longitude: mlView.Longitude,
		Zoom:      mlView.Zoom,
		Pitch:     pitch,
		Bearing:   mlView.Bearing,
	}

	topAltByLabel := make(map[string]float64)

	for _, mlLayer := range mlView.Layers {
		if mlLayer == nil {
			continue
		}
		cLayer := &cesium.Layer{
			Name:      mlLayer.Name,
			IsVisible: mlLayer.IsVisible,
		}

		for _, mlPoly := range mlLayer.Polygons {
			if mlPoly == nil {
				continue
			}
			mlPoly := mlPoly
			baseAlt := mlPoly.BaseAltitude
			topAlt := mlPoly.ExtrusionHeight
			extrudeHeight := topAlt - baseAlt
			if extrudeHeight < 150 {
				extrudeHeight = 350
			}
			actualTop := baseAlt + extrudeHeight
			if mlPoly.Label != "" && actualTop > topAltByLabel[mlPoly.Label] {
				topAltByLabel[mlPoly.Label] = actualTop
			}

			cPoly := &cesium.Polygon{
				Name:            mlPoly.Name,
				Label:           mlPoly.Label,
				PopupHTML:       mlPoly.PopupHTML,
				FillColor:       mlPoly.FillColor,
				FillOpacity:     mlPoly.FillOpacity,
				StrokeColor:     mlPoly.StrokeColor,
				StrokeOpacity:   mlPoly.StrokeOpacity,
				StrokeWidth:     mlPoly.StrokeWidth,
				IsExtruded:      true,
				BaseAltitude:    baseAlt,
				ExtrusionHeight: extrudeHeight,
			}
			if mlPoly.OnClick != nil {
				cPoly.OnClick = func(_ *cesium.Polygon) {
					mlPoly.OnClick(mlPoly)
				}
			}
			for _, coord := range mlPoly.Coordinates {
				if coord == nil {
					continue
				}
				cPoly.Coordinates = append(cPoly.Coordinates, &cesium.Coordinate{
					Name:      coord.Name,
					Latitude:  coord.Latitude,
					Longitude: coord.Longitude,
					Altitude:  baseAlt,
				})
			}
			cLayer.Polygons = append(cLayer.Polygons, cPoly)
		}

		for _, mlLine := range mlLayer.Polylines {
			if mlLine == nil {
				continue
			}
			mlLine := mlLine
			lineAlt := 120.0
			if mlLine.Label != "" && topAltByLabel[mlLine.Label] > 0 {
				lineAlt = topAltByLabel[mlLine.Label] + 20
			}
			cLine := &cesium.Polyline{
				Name:            mlLine.Name,
				Label:           mlLine.Label,
				PopupHTML:       mlLine.PopupHTML,
				StrokeColor:     mlLine.StrokeColor,
				StrokeOpacity:   mlLine.StrokeOpacity,
				StrokeWidth:     mlLine.StrokeWidth,
				StrokeDashArray: mlLine.StrokeDashArray,
			}
			if mlLine.OnClick != nil {
				cLine.OnClick = func(_ *cesium.Polyline) {
					mlLine.OnClick(mlLine)
				}
			}
			for _, coord := range mlLine.Coordinates {
				if coord == nil {
					continue
				}
				cLine.Coordinates = append(cLine.Coordinates, &cesium.Coordinate{
					Name:      coord.Name,
					Latitude:  coord.Latitude,
					Longitude: coord.Longitude,
					Altitude:  lineAlt,
				})
			}
			cLayer.Polylines = append(cLayer.Polylines, cLine)
		}

		for _, mlMarker := range mlLayer.Markers {
			if mlMarker == nil {
				continue
			}
			mlMarker := mlMarker
			markerAlt := mlMarker.Altitude
			if markerAlt <= 0 {
				if top := topAltByLabel[mlMarker.Label]; top > 0 {
					markerAlt = top + 120
				} else {
					markerAlt = 200
				}
			}
			cMarker := &cesium.Marker{
				Name:              mlMarker.Name,
				Label:             mlMarker.Label,
				PopupHTML:         mlMarker.PopupHTML,
				Longitude:         mlMarker.Longitude,
				Latitude:          mlMarker.Latitude,
				Altitude:          markerAlt,
				SVG:               mlMarker.SVG,
				Color:             mlMarker.Color,
				Scale:             mlMarker.Scale,
				Rotation:          mlMarker.Rotation,
				RotationAlignment: cesium.MarkerPitchAlignmentEnum(mlMarker.RotationAlignment),
				PitchAlignment:    cesium.MarkerPitchAlignmentEnum(mlMarker.PitchAlignment),
				Anchor:            cesium.MarkerAnchorEnum(mlMarker.Anchor),
				IsDraggable:       mlMarker.IsDraggable,
			}
			if mlMarker.OnClick != nil {
				cMarker.OnClick = func(_ *cesium.Marker) {
					mlMarker.OnClick(mlMarker)
				}
			}
			cLayer.Markers = append(cLayer.Markers, cMarker)
		}

		cesiumView.Layers = append(cesiumView.Layers, cLayer)
	}

	stager.cesiumStage.StageBranch(cesiumView)
	stager.cesiumStage.Commit()
}
`
	return os.WriteFile(targetPath, []byte(code), 0o644)
}
