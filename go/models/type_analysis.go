package models

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/mod/modfile"
)

// FindGoMod traverses upwards to locate the nearest go.mod and extracts the module path.
func FindGoMod(startDir string) (goModDir string, modPath string) {
	curr, err := filepath.Abs(startDir)
	if err != nil {
		return "", ""
	}
	if fi, statErr := os.Stat(curr); statErr == nil && !fi.IsDir() {
		curr = filepath.Dir(curr)
	}
	for {
		goModFile := filepath.Join(curr, "go.mod")
		if buf, err := os.ReadFile(goModFile); err == nil {
			if mf, err := modfile.Parse(goModFile, buf, nil); err == nil && mf.Module != nil {
				return curr, mf.Module.Mod.Path
			}
			return curr, ""
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}
	return "", ""
}

// tolerantImporter wraps a standard types.Importer, resolves sibling and external module
// packages from source (via ModuleResolver) if the underlying importer fails, injects
// synthetic Gong stubs for Gong model packages, and falls back to an empty package so
// unresolved third-party dependencies never crash type analysis.
type tolerantImporter struct {
	underlying     types.Importer
	packages       map[string]*types.Package
	fset           *token.FileSet
	resolver       *ModuleResolver
	defaultFromDir string
}

func newTolerantImporter(underlying types.Importer, fset *token.FileSet, sampleDir string) *tolerantImporter {
	return &tolerantImporter{
		underlying:     underlying,
		packages:       make(map[string]*types.Package),
		fset:           fset,
		resolver:       NewModuleResolver(sampleDir),
		defaultFromDir: sampleDir,
	}
}

func (ti *tolerantImporter) Import(path string) (*types.Package, error) {
	return ti.ImportFrom(path, ti.defaultFromDir, 0)
}

func (ti *tolerantImporter) ImportFrom(path, dir string, _ types.ImportMode) (*types.Package, error) {
	if pkg, ok := ti.packages[path]; ok {
		return pkg, nil
	}

	// 1. Try underlying importer (standard library, pre-built packages)
	if ti.underlying != nil {
		pkg, err := ti.underlying.Import(path)
		if err == nil {
			ti.packages[path] = pkg
			return pkg, nil
		}
	}

	fromDir := dir
	if fromDir == "" {
		fromDir = ti.defaultFromDir
	}

	// 2. Try loading same-module, sibling, replaced, workspace, or GOMODCACHE package from source
	if ti.resolver != nil {
		if pkgDir, _, ok := ti.resolver.ResolvePackageDir(path, fromDir); ok {
			entries, err := os.ReadDir(pkgDir)
			if err == nil {
				var astFiles []*ast.File
				for _, entry := range entries {
					name := entry.Name()
					if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
						continue
					}
					if slices.Contains(GeneratedModelFiles, name) || strings.HasPrefix(name, "zzz_gong") || name == "docs.go" {
						continue
					}
					filePath := filepath.Join(pkgDir, name)
					f, err := parser.ParseFile(ti.fset, filePath, nil, parser.ParseComments)
					if err == nil {
						astFiles = append(astFiles, f)
					}
				}

				if len(astFiles) > 0 {
					pkgGoName := astFiles[0].Name.Name
					// If pkgDir is a Gong model package, inject synthetic Stage/GongStruct/GongEnum stubs
					// since zzz_gong*.go were skipped above.
					if isLikelyGongDir(pkgDir) {
						if stubFile := buildSyntheticGongStubsFromAST(ti.fset, pkgDir, pkgGoName, astFiles, nil); stubFile != nil {
							astFiles = append(astFiles, stubFile)
						}
					}

					subConf := types.Config{
						IgnoreFuncBodies:         true,
						DisableUnusedImportCheck: true,
						Importer:                 ti,
						Error:                    func(err error) {},
					}
					// Pre-cache dummy package to prevent infinite recursion on import cycles
					dummy := types.NewPackage(path, pkgGoName)
					ti.packages[path] = dummy

					subPkg, _ := subConf.Check(path, ti.fset, astFiles, nil)
					if subPkg != nil {
						ti.packages[path] = subPkg
						return subPkg, nil
					}
				}
			}
		}
	}

	// 3. Fallback dummy package so missing/unbuilt imports never halt type analysis
	pkg := types.NewPackage(path, filepath.Base(path))
	pkg.MarkComplete()
	ti.packages[path] = pkg
	return pkg, nil
}

func isLikelyGongDir(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "zzz_gong.go")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "docs.go")); err == nil {
		return true
	}
	return false
}

func buildSyntheticGongStubsFromAST(
	fset *token.FileSet,
	dir string,
	pkgName string,
	userAstFiles []*ast.File,
	knownGongStructs map[string]*GongStruct,
) *ast.File {
	if pkgName == "" {
		pkgName = "models"
	}

	existingTypes := make(map[string]bool)
	existingMethods := make(map[string]map[string]bool)
	mapStructWithName := make(map[string]any)
	var candidateStructs []string
	type enumCandidate struct {
		name string
		kind string // "string" or "int"
	}
	var candidateEnums []enumCandidate

	for _, f := range userAstFiles {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || ts.Name == nil {
						continue
					}
					tName := ts.Name.Name
					existingTypes[tName] = true
					if !unicode.IsUpper(rune(tName[0])) {
						continue
					}
					switch ut := ts.Type.(type) {
					case *ast.StructType:
						if IsNamedStructWithoutEmbedded(ut, nil) {
							mapStructWithName[tName] = true
						}
					case *ast.Ident:
						if ut.Name == "string" || ut.Name == "int" {
							candidateEnums = append(candidateEnums, enumCandidate{name: tName, kind: ut.Name})
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil || len(d.Recv.List) == 0 || d.Name == nil {
					continue
				}
				recvExpr := d.Recv.List[0].Type
				if star, ok := recvExpr.(*ast.StarExpr); ok {
					recvExpr = star.X
				}
				if ident, ok := recvExpr.(*ast.Ident); ok {
					if existingMethods[ident.Name] == nil {
						existingMethods[ident.Name] = make(map[string]bool)
					}
					existingMethods[ident.Name][d.Name.Name] = true
				}
			}
		}
	}

	if knownGongStructs != nil {
		for _, gs := range knownGongStructs {
			candidateStructs = append(candidateStructs, gs.Name)
		}
	} else {
		for _, f := range userAstFiles {
			for _, decl := range f.Decls {
				genDecl, ok := decl.(*ast.GenDecl)
				if !ok || genDecl.Tok != token.TYPE {
					continue
				}
				for _, spec := range genDecl.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || ts.Name == nil || !unicode.IsUpper(rune(ts.Name.Name[0])) {
						continue
					}
					if st, ok := ts.Type.(*ast.StructType); ok {
						if IsNamedStructWithoutEmbedded(st, mapStructWithName) {
							candidateStructs = append(candidateStructs, ts.Name.Name)
						}
					}
				}
			}
		}
	}
	slices.Sort(candidateStructs)
	candidateStructs = slices.Compact(candidateStructs)

	var stubBuf strings.Builder
	stubBuf.WriteString("package " + pkgName + "\n\n")
	if !existingTypes["Stage"] {
		stubBuf.WriteString("type Stage struct{}\n")
	}
	if !existingTypes["StageStruct"] {
		stubBuf.WriteString("type StageStruct = Stage\n")
	}
	if !existingTypes["GongstructIF"] {
		stubBuf.WriteString("type GongstructIF any\n")
	}
	stubBuf.WriteString("\n")

	for _, sName := range candidateStructs {
		declared := existingMethods[sName]
		if !declared["Stage"] {
			stubBuf.WriteString(fmt.Sprintf("func (*%s) Stage(...*Stage) *%s { return nil }\n", sName, sName))
		}
		if !declared["Unstage"] {
			stubBuf.WriteString(fmt.Sprintf("func (*%s) Unstage(...*Stage) *%s { return nil }\n", sName, sName))
		}
		if !declared["StageVoid"] {
			stubBuf.WriteString(fmt.Sprintf("func (*%s) StageVoid(*Stage) {}\n", sName))
		}
		if !declared["UnstageVoid"] {
			stubBuf.WriteString(fmt.Sprintf("func (*%s) UnstageVoid(*Stage) {}\n", sName))
		}
		if !declared["GetName"] {
			stubBuf.WriteString(fmt.Sprintf("func (*%s) GetName() string { return \"\" }\n", sName))
		}
		if !declared["SetName"] {
			stubBuf.WriteString(fmt.Sprintf("func (*%s) SetName(string) {}\n", sName))
		}
	}

	if knownGongStructs == nil {
		for _, ec := range candidateEnums {
			declared := existingMethods[ec.name]
			if !declared["ToCodeString"] {
				stubBuf.WriteString(fmt.Sprintf("func (%s) ToCodeString() string { return \"\" }\n", ec.name))
			}
			if !declared["FromCodeString"] {
				stubBuf.WriteString(fmt.Sprintf("func (*%s) FromCodeString(string) error { return nil }\n", ec.name))
			}
			if !declared["Codes"] {
				stubBuf.WriteString(fmt.Sprintf("func (%s) Codes() []string { return nil }\n", ec.name))
			}
			if ec.kind == "string" {
				if !declared["CodeValues"] {
					stubBuf.WriteString(fmt.Sprintf("func (%s) CodeValues() []string { return nil }\n", ec.name))
				}
				if !declared["ToString"] {
					stubBuf.WriteString(fmt.Sprintf("func (%s) ToString() string { return \"\" }\n", ec.name))
				}
			} else {
				if !declared["CodeValues"] {
					stubBuf.WriteString(fmt.Sprintf("func (%s) CodeValues() []int { return nil }\n", ec.name))
				}
			}
		}
	}

	stubPath := "synthetic_gong_stubs.go"
	if dir != "" {
		stubPath = filepath.Join(dir, "synthetic_gong_stubs.go")
	}
	stubFile, err := parser.ParseFile(fset, stubPath, stubBuf.String(), 0)
	if err != nil {
		return nil
	}
	return stubFile
}

// RunTypeAnalysis performs resilient type checking on the parsed AST files.
// It injects synthetic stubs for missing framework symbols (Stage, StageStruct, .Stage() methods)
// and uses an error-tolerant configuration so incomplete code does not cause failures.
func RunTypeAnalysis(modelPkg *ModelPkg, astPackage *ast.Package) {
	if astPackage == nil || len(astPackage.Files) == 0 {
		return
	}

	if modelPkg.Fset == nil {
		modelPkg.Fset = token.NewFileSet()
	}

	// Determine minFilePathLength to exclude files in subdirectories
	minFilePathLength := math.MaxInt
	for filePath := range astPackage.Files {
		directories := make([]string, 0)
		workingFilePath := filePath
		for {
			dir := filepath.Dir(workingFilePath)
			if dir == workingFilePath {
				break
			}
			directories = append(directories, dir)
			workingFilePath = dir
		}
		if len(directories) < minFilePathLength {
			minFilePathLength = len(directories)
		}
	}

	// Filter user AST files (exclude generated files, test files, and subdirectories)
	var userAstFiles []*ast.File
	for filePath, file := range astPackage.Files {
		baseName := filepath.Base(filePath)
		if slices.Contains(GeneratedModelFiles, baseName) || strings.HasPrefix(baseName, "zzz_gong") || strings.HasSuffix(baseName, "_test.go") {
			continue
		}

		directories := make([]string, 0)
		workingFilePath := filePath
		for {
			dir := filepath.Dir(workingFilePath)
			if dir == workingFilePath {
				break
			}
			directories = append(directories, dir)
			workingFilePath = dir
		}
		if len(directories) > minFilePathLength {
			continue
		}

		userAstFiles = append(userAstFiles, file)
	}

	var sampleDir string
	for filePath := range astPackage.Files {
		sampleDir = filepath.Dir(filePath)
		break
	}

	pkgName := astPackage.Name
	if pkgName == "" {
		pkgName = "models"
	}

	if stubFile := buildSyntheticGongStubsFromAST(modelPkg.Fset, sampleDir, pkgName, userAstFiles, modelPkg.GongStructs); stubFile != nil {
		userAstFiles = append(userAstFiles, stubFile)
	}

	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Scopes:     make(map[ast.Node]*types.Scope),
	}

	conf := types.Config{
		IgnoreFuncBodies:         true,
		DisableUnusedImportCheck: true,
		Importer:                 newTolerantImporter(importer.Default(), modelPkg.Fset, sampleDir),
		Error: func(err error) {
			modelPkg.TypeErrors = append(modelPkg.TypeErrors, err)
		},
	}

	checkPkgPath := modelPkg.PkgPath
	if checkPkgPath == "" {
		checkPkgPath = pkgName
	}

	typesPkg, _ := conf.Check(checkPkgPath, modelPkg.Fset, userAstFiles, info)
	modelPkg.TypesPkg = typesPkg
	modelPkg.TypesInfo = info

	// Link GongStructs back to modelPkg and populate ImplementedInterfaces
	for _, gongStruct := range modelPkg.GongStructs {
		gongStruct.ModelPkg = modelPkg
		gongStruct.ImplementedInterfaces = modelPkg.GetImplementedInterfaces(gongStruct.Name)
	}
}
