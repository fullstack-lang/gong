package level1stack

import "fmt"

func GetLevel1StackTemplate() string {
	staticPkg := "split_static"
	staticImport := `split_static "github.com/fullstack-lang/gong/lib/split/go/static"`

	beforeCommitStructField := "\n\tstage *models.Stage"
	beforeCommitMarshall := `	if impl.stage != nil {
		targetPath := filename
		if !filepath.IsAbs(targetPath) && !strings.HasPrefix(targetPath, "./") && !strings.HasPrefix(targetPath, "../") {
			targetPath = "./" + targetPath
		}
		impl.stage.MarshallFile(targetPath, packageName)
	}`
	level1StackFields := ""
	constructorsAndImpl := fmt.Sprintf(`func NewLevel1Stack(
	stackPath string,
	unmarshallFromCode string,
	marshallOnCommit string,
	withProbe bool,
	embeddedDiagrams bool,
	skipGoMod ...bool,
) (level1Stack *Level1Stack) {
	return NewLevel1StackDelta(stackPath, unmarshallFromCode, marshallOnCommit, withProbe, embeddedDiagrams, false, skipGoMod...)
}

func NewLevel1StackDelta(
	stackPath string,
	unmarshallFromCode string,
	marshallOnCommit string,
	withProbe bool,
	embeddedDiagrams bool,
	deltaMode bool,
	skipGoMod ...bool,
) (level1Stack *Level1Stack) {
	return newLevel1Stack(stackPath, unmarshallFromCode, marshallOnCommit, withProbe, embeddedDiagrams, deltaMode, skipGoMod...)
}

func newLevel1Stack(
	stackPath string,
	unmarshallFromCode string,
	marshallOnCommit string,
	withProbe bool,
	embeddedDiagrams bool,
	deltaMode bool,
	skipGoMod ...bool,
) (level1Stack *Level1Stack) {

	level1Stack = new(Level1Stack)
	stage := models.NewStage(stackPath)

	if deltaMode {
		stage.SetDeltaMode(true)
	}
	if len(skipGoMod) > 0 && skipGoMod[0] {
		stage.SetSkipGoMod(true)
	}

	level1Stack.Stage = stage

	level1Stack.R = %s.ServeStaticFiles(false)
	if withProbe {
		// if the application edits the diagrams via the probe, it is surmised
		// that the application is launched from "go/cmd/<appl>/". Therefore, to reach
		// "go/models/diagrams/diagrams_set.go", the path is "../../models/diagrams/diagrams_set.go"
		level1Stack.Probe = probe.NewProbe(
			level1Stack.R,
			embeddedgo.GoModelsDir,
			embeddedgo.GoDiagramsDir,
			embeddedDiagrams,
			stage,
		)

		stage.SetProbeIF(level1Stack.Probe)
	}

	if unmarshallFromCode != "" {
		err := stage.ParseAstFile(unmarshallFromCode, true)

		// if the application is run with -unmarshallFromCode=xxx.go -marshallOnCommit
		// xxx.go might be absent the first time. However, this shall not be a show stopper.
		if err != nil {
			log.Println("no file to read " + err.Error())
		}

		stage.ComputeReverseMaps()
		stage.ComputeInstancesNb()
		stage.ComputeReferenceAndOrders()
	} else {
		// in case the database is used, checkout the content to the stage
		stage.Checkout()
	}

	// hook automatic marshall to go code at every commit
	if marshallOnCommit != "" {
		hook := new(BeforeCommitImplementation)
		hook.marshallOnCommit = marshallOnCommit
		hook.stage = stage
		stage.OnInitCommitCallback = hook
		if gong_runtime.IsDirectoryPath(marshallOnCommit) {
			targetPath := marshallOnCommit
			if !filepath.IsAbs(targetPath) && !strings.HasPrefix(targetPath, "./") && !strings.HasPrefix(targetPath, "../") {
				targetPath = "./" + targetPath
			}
			if err := stage.MarshallDirectory(targetPath); err != nil {
				log.Println("Error initializing persistence directory: " + err.Error())
			}
		}
	}

	// add orchestration
	// insertion point{{`+string(rune(ModelGongNLevel1tackInstanceSet))+`}}

	return
}`, staticPkg)

	return fmt.Sprintf(`// do not modify, generated file
package level1stack

import (
	"log"
	"path/filepath"
	"strings"

	"{{PkgPathRoot}}/models"
	"{{PkgPathRoot}}/models/probe"

	embeddedgo "{{PkgPathRoot}}"
	gong_runtime "github.com/fullstack-lang/gong/pkg/runtime"

	"net/http"

	%s
)

// hook marhalling to stage
type BeforeCommitImplementation struct {
	marshallOnCommit string

	packageName string%s
}

func (impl *BeforeCommitImplementation) GetMarshallOnCommit() string {
	return impl.marshallOnCommit
}

func (impl *BeforeCommitImplementation) BeforeCommit(stage *models.Stage) {
	if gong_runtime.IsDirectoryPath(impl.marshallOnCommit) {
		if impl.stage != nil {
			targetPath := impl.marshallOnCommit
			if !filepath.IsAbs(targetPath) && !strings.HasPrefix(targetPath, "./") && !strings.HasPrefix(targetPath, "../") {
				targetPath = "./" + targetPath
			}
			if stage.IsSquashing() {
				if err := impl.stage.SquashDirectory(targetPath); err != nil {
					log.Println("Error squashing directory: " + err.Error())
				}
			} else if err := impl.stage.MarshallDirectory(targetPath); err != nil {
				log.Println("Error marshalling directory: " + err.Error())
			}
		}
		return
	}

	if stage.GetGongMarshallingMode() == models.GongMarshallingAppendCommit {
		stage.ComputeForwardAndBackwardCommits()
		stage.ComputeReferenceAndOrders()
	}

	// the ".go" is not provided
	filename := impl.marshallOnCommit
	if !strings.HasSuffix(filename, ".go") {
		filename = filename + ".go"
	}

	packageName := impl.packageName
	if packageName == "" {
		packageName = "main"
	}

%s
}

type Level1Stack struct {
	Stage *models.Stage%s
	Probe *probe.Probe
	R     *http.ServeMux
}

func (stack *Level1Stack) Run(addr string) error {
	return %s.RunServer(stack.R, addr)
}

%s
`,
		staticImport,
		beforeCommitStructField,
		beforeCommitMarshall,
		level1StackFields,
		staticPkg,
		constructorsAndImpl,
	)
}

var Level1StackInstanceTemplate = GetLevel1StackTemplate()

type ModelGongNLevel1tackInstanceStructInsertionId int

const (
	ModelGongNLevel1tackInstanceSet ModelGongNLevel1tackInstanceStructInsertionId = iota
)

var ModelGongNLevel1tackInstanceStructSubTemplateCode map[string]string = // new line
map[string]string{
	string(rune(ModelGongNLevel1tackInstanceSet)): `
	stage.SetOrchestratorOnAfterUpdate[models.{{Structname}}]()`,
}
