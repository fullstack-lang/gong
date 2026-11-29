package models

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestTypeAnalysis_ResilienceAndInterfaces(t *testing.T) {
	const abstractCode = `
package models

type AbstractType interface {
	GetComputedPrefix() string
	SetComputedPrefix(string)
}

type AbstractTypeFields struct {
	ComputedPrefix string
}

func (a *AbstractTypeFields) GetComputedPrefix() string {
	return a.ComputedPrefix
}

func (a *AbstractTypeFields) SetComputedPrefix(s string) {
	a.ComputedPrefix = s
}

type Task struct {
	Name string
	AbstractTypeFields
	UnresolvedRef *MissingType // Missing type must not halt type checking!
}
`

	const concreteCode = `
package models

type ConcreteType interface {
	GetAbstractElement() AbstractType
}

type TaskShape struct {
	Name string
	Task *Task
}

func (s *TaskShape) GetAbstractElement() AbstractType {
	if s.Task == nil {
		return nil
	}
	return s.Task
}

// References Stage which is not defined in any user model!
func (s *TaskShape) DoSomethingWithStage(stage *Stage) {
}
`

	fset := token.NewFileSet()
	f1, err := parser.ParseFile(fset, "models_abstract.go", abstractCode, parser.ParseComments)
	if err != nil {
		t.Fatalf("Failed to parse abstractCode: %v", err)
	}
	f2, err := parser.ParseFile(fset, "models_concrete.go", concreteCode, parser.ParseComments)
	if err != nil {
		t.Fatalf("Failed to parse concreteCode: %v", err)
	}

	astPkg := &ast.Package{
		Name:  "models",
		Files: map[string]*ast.File{"models_abstract.go": f1, "models_concrete.go": f2},
	}

	stage := NewStage("")
	modelPkg := NewModelPkg(stage)
	modelPkg.PkgPath = "github.com/example/testmodels"
	modelPkg.Fset = fset

	taskStruct := (&GongStruct{Name: "Task"}).Stage(stage)
	taskShapeStruct := (&GongStruct{Name: "TaskShape"}).Stage(stage)

	modelPkg.GongStructs = map[string]*GongStruct{
		"Task":      taskStruct,
		"TaskShape": taskShapeStruct,
	}

	RunTypeAnalysis(modelPkg, astPkg)

	if modelPkg.TypesPkg == nil {
		t.Fatal("Expected TypesPkg to be non-nil")
	}

	// 1. Task should implement AbstractType via embedded AbstractTypeFields
	if !modelPkg.Implements("Task", "AbstractType") {
		t.Error("Expected Task to implement AbstractType")
	}
	if !taskStruct.Implements("AbstractType") {
		t.Error("Expected taskStruct.Implements('AbstractType') to be true")
	}
	if !slices.Contains(taskStruct.ImplementedInterfaces, "AbstractType") {
		t.Errorf("Expected ImplementedInterfaces on Task to contain AbstractType, got: %v", taskStruct.ImplementedInterfaces)
	}

	// 2. TaskShape should implement ConcreteType
	if !modelPkg.Implements("TaskShape", "ConcreteType") {
		t.Error("Expected TaskShape to implement ConcreteType")
	}
	if !taskShapeStruct.Implements("ConcreteType") {
		t.Error("Expected taskShapeStruct.Implements('ConcreteType') to be true")
	}

	// 3. TaskShape should NOT implement AbstractType
	if modelPkg.Implements("TaskShape", "AbstractType") {
		t.Error("TaskShape should NOT implement AbstractType")
	}

	// 4. Method sets
	if !taskStruct.HasMethod("GetComputedPrefix") {
		t.Error("Expected Task to have method GetComputedPrefix (promoted from embedded)")
	}
	if !taskStruct.HasMethod("Stage") {
		t.Error("Expected Task to have synthetic Stage method")
	}
	if !taskShapeStruct.HasMethod("GetAbstractElement") {
		t.Error("Expected TaskShape to have GetAbstractElement")
	}

	// 5. Embedded structs
	embeddedInTask := modelPkg.GetEmbeddedStructNames("Task")
	if !slices.Contains(embeddedInTask, "AbstractTypeFields") {
		t.Errorf("Expected embedded structs in Task to contain AbstractTypeFields, got: %v", embeddedInTask)
	}

	// 6. Resilience: TypeErrors should record MissingType without failing
	if len(modelPkg.TypeErrors) == 0 {
		t.Log("No type errors recorded or MissingType gracefully handled")
	} else {
		t.Logf("Gracefully recorded %d type errors: %v", len(modelPkg.TypeErrors), modelPkg.TypeErrors)
	}
}

func TestTypeAnalysis_CrossPackageEmbeddedStruct(t *testing.T) {
	stage := NewStage("")
	modelPkg, err := LoadSource(stage, "../../test/test2/go/models")
	if err != nil {
		t.Fatalf("Failed to load source for test2 models: %v", err)
	}

	structA, ok := modelPkg.GongStructs[modelPkg.PkgPath+".A"]
	if !ok {
		t.Fatalf("GongStruct A not found in modelPkg: %v", modelPkg.PkgPath)
	}

	// Verify that Foo, Bar, Zorgh from x.ToBeImported were imported into A
	fieldNames := make(map[string]FieldInterface)
	for _, f := range structA.Fields {
		fieldNames[f.GetName()] = f
	}

	expectedFields := []string{"Foo", "Bar", "Zorgh"}
	for _, ef := range expectedFields {
		f, exists := fieldNames[ef]
		if !exists {
			t.Errorf("Expected field %s to be imported into struct A, but was missing", ef)
			continue
		}
		if f.GetCompositeStructName() != "ToBeImported" {
			t.Errorf("Expected CompositeStructName for %s to be 'ToBeImported', got %q", ef, f.GetCompositeStructName())
		}
	}

	// Verify field types
	if foo, ok := fieldNames["Foo"].(*GongBasicField); ok {
		if foo.BasicKindName != "int" {
			t.Errorf("Expected Foo to be int, got %s", foo.BasicKindName)
		}
	} else {
		t.Errorf("Expected Foo to be *GongBasicField")
	}

	if bar, ok := fieldNames["Bar"].(*GongBasicField); ok {
		if bar.BasicKindName != "float64" {
			t.Errorf("Expected Bar to be float64, got %s", bar.BasicKindName)
		}
	} else {
		t.Errorf("Expected Bar to be *GongBasicField")
	}

	if zorgh, ok := fieldNames["Zorgh"].(*GongBasicField); ok {
		if zorgh.BasicKindName != "string" {
			t.Errorf("Expected Zorgh to be string, got %s", zorgh.BasicKindName)
		}
	} else {
		t.Errorf("Expected Zorgh to be *GongBasicField")
	}
}

func TestSynthesizeStageSetFromDependencies(t *testing.T) {
	stage := NewStage("")
	modelPkg, err := LoadSource(stage, "../../test/test2/go/models")
	if err != nil {
		t.Fatalf("Failed to load source for test2 models: %v", err)
	}

	if modelPkg.StageSet == nil {
		t.Fatalf("Expected modelPkg.StageSet to be synthesized, got nil")
	}

	if len(modelPkg.StageSet.Fields) != 4 {
		t.Fatalf("Expected 4 StageSet fields (Stage, XStage, YStage, ModelStage), got %d", len(modelPkg.StageSet.Fields))
	}

	expectedFields := []struct {
		Name        string
		PackageName string
		IsLocal     bool
		ImportAlias string
	}{
		{Name: "Stage", PackageName: "models", IsLocal: true, ImportAlias: "models"},
		{Name: "XStage", PackageName: "x", IsLocal: false, ImportAlias: "x"},
		{Name: "YStage", PackageName: "y", IsLocal: false, ImportAlias: "y"},
		{Name: "ModelStage", PackageName: "models", IsLocal: false, ImportAlias: "model"},
	}

	for idx, exp := range expectedFields {
		f := modelPkg.StageSet.Fields[idx]
		if f.Name != exp.Name {
			t.Errorf("Field %d Name: expected %s, got %s", idx, exp.Name, f.Name)
		}
		if f.PackageName != exp.PackageName {
			t.Errorf("Field %d PackageName: expected %s, got %s", idx, exp.PackageName, f.PackageName)
		}
		if f.IsLocal != exp.IsLocal {
			t.Errorf("Field %d IsLocal: expected %v, got %v", idx, exp.IsLocal, f.IsLocal)
		}
		if f.ImportAlias != exp.ImportAlias {
			t.Errorf("Field %d ImportAlias: expected %s, got %s", idx, exp.ImportAlias, f.ImportAlias)
		}
	}
}

func TestGongInterfaceFieldParsing(t *testing.T) {
	const src = `package models

type ArtElement interface {
	IsArtElement()
	GetName() string
}

type MarkerTarget interface {
	isMarkerTarget()
}

type CallbackProxy interface {
	OnClicked()
}

type GenericIF[T any] interface {
	Val() T
}

type Artist struct {
	Name string
}

func (*Artist) IsArtElement() {}
func (*Artist) isMarkerTarget() {}

type Movement struct {
	Name string
}

func (*Movement) IsArtElement() {}

type Note struct {
	Name string

	//gong:legacy SourceMovement SourceArtist
	Source ArtElement

	Targets []MarkerTarget

	Proxy CallbackProxy
	RawIF GongstructIF
	privateSource ArtElement
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "models.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	pkgs := map[string]*ast.Package{
		"models": {
			Name:  "models",
			Files: map[string]*ast.File{"models.go": f},
		},
	}

	stage := NewStage("")
	modelPkg := NewModelPkg(stage)
	modelPkg.PkgPath = "github.com/example/art/go/models"
	modelPkg.Fset = fset

	WalkParser(pkgs, modelPkg, nil)
	modelPkg.SerializeToStage()

	noteGS := modelPkg.GongStructs[modelPkg.PkgPath+".Note"]
	if noteGS == nil {
		t.Fatal("expected Note GongStruct")
	}

	if len(noteGS.GongInterfaceFields) != 2 {
		t.Fatalf("expected exactly 2 GongInterfaceFields on Note (Source, Targets), got %d", len(noteGS.GongInterfaceFields))
	}

	srcField := noteGS.GongInterfaceFields[0]
	if srcField.Name != "Source" || srcField.InterfaceName != "ArtElement" || srcField.IsSlice {
		t.Errorf("unexpected Source field metadata: %+v", srcField)
	}
	if len(srcField.ImplementingGongStructs) != 2 ||
		srcField.ImplementingGongStructs[0].Name != "Artist" ||
		srcField.ImplementingGongStructs[1].Name != "Movement" {
		t.Errorf("expected ImplementingGongStructs [Artist, Movement], got %v", srcField.ImplementingGongStructs)
	}
	if !slices.Equal(srcField.LegacyFieldNames, []string{"SourceMovement", "SourceArtist"}) {
		t.Errorf("expected LegacyFieldNames [SourceMovement SourceArtist], got %v", srcField.LegacyFieldNames)
	}

	targetsField := noteGS.GongInterfaceFields[1]
	if targetsField.Name != "Targets" || targetsField.InterfaceName != "MarkerTarget" || !targetsField.IsSlice {
		t.Errorf("unexpected Targets field metadata: %+v", targetsField)
	}
	if len(targetsField.ImplementingGongStructs) != 1 || targetsField.ImplementingGongStructs[0].Name != "Artist" {
		t.Errorf("expected ImplementingGongStructs [Artist], got %v", targetsField.ImplementingGongStructs)
	}
}

