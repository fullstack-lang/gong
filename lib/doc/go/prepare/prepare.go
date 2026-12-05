package prepare

import (
	"embed"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fullstack-lang/gong/lib/doc/go/models"

	form_fullstack "github.com/fullstack-lang/gong/lib/form/go/fullstack"
	svg_fullstack "github.com/fullstack-lang/gong/lib/svg/go/fullstack"
	tree_fullstack "github.com/fullstack-lang/gong/lib/tree/go/fullstack"

	gong "github.com/fullstack-lang/gong/go/models"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

// EmbeddedModelPackage supplies an embedded Go models FS for an imported sibling or external DSM.
type EmbeddedModelPackage struct {
	PkgPath     string
	GoModelsDir embed.FS
}

// hook marhalling to stage
type beforeCommitImplementation struct {
	marshallOnCommit string

	packageName string
}

func (beforeCommitImplementation *beforeCommitImplementation) BeforeCommit(stage *models.Stage) {

	// the ".go" is not provided
	filename := beforeCommitImplementation.marshallOnCommit
	if !strings.HasSuffix(filename, ".go") {
		filename = filename + ".go"
	}

	file, err := os.Create(fmt.Sprintf("./%s", filename))
	if err != nil {
		log.Fatal(err.Error())
	}
	defer file.Close()

	packageName := beforeCommitImplementation.packageName
	if packageName == "" {
		packageName = "main"
	}

	stage.Marshall(file, "github.com/fullstack-lang/gong/lib/doc/go/models", packageName)
}

func Prepare(
	r *http.ServeMux,
	embeddedDiagrams bool,
	docStackName string,
	goModelsDir embed.FS,
	goDiagramsDir embed.FS,
	receivingAsSplitArea *split.AsSplitArea, // split area that will receive the doc areas
	map_GongStructName_InstancesNb map[string]int,
) (stager *models.Stager) {
	stage, treeStage, svgStage, gongStage, formStage, treeNavigationStage := prepareStagesSet(r, embeddedDiagrams, docStackName, nil, goModelsDir, goDiagramsDir)

	return models.NewStager(
		r,
		receivingAsSplitArea,
		stage,
		treeStage,
		svgStage,
		gongStage,
		formStage,
		treeNavigationStage,
		embeddedDiagrams,
		map_GongStructName_InstancesNb)
}

func loadEmbeddedFSForRootPkg(
	stage *gong.Stage,
	embeddedFS embed.FS,
	basePkgPath string,
	metaPackageImports []*models.MetaPackageImport,
	loadedPkgPaths map[string]bool,
	allPkgs map[string]map[string]*ast.Package,
	keyPrefix string,
) {
	dirsWithGoFiles := make(map[string]bool)
	_ = fs.WalkDir(embeddedFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() && filepath.Ext(path) == ".go" {
			dir := filepath.ToSlash(filepath.Dir(path))
			if !strings.Contains(dir, "diagrams") && !strings.Contains(dir, "probe") {
				dirsWithGoFiles[dir] = true
			}
		}
		return nil
	})

	for dir := range dirsWithGoFiles {
		modelPkg := gong.NewModelPkg(stage)
		modelPkg.Fset = token.NewFileSet()
		pkgs := gong.ParseEmbedModelWithFset(embeddedFS, dir, modelPkg.Fset)
		if len(pkgs) == 0 {
			continue
		}

		resolvedPkgPath := ""
		if basePkgPath != "" {
			if dir == "." || dir == "models" {
				resolvedPkgPath = basePkgPath
			} else if strings.HasPrefix(dir, "models/") {
				resolvedPkgPath = basePkgPath + "/" + strings.TrimPrefix(dir, "models/")
			} else {
				resolvedPkgPath = basePkgPath + "/" + dir
			}
		}
		if resolvedPkgPath == "" {
			for _, imp := range metaPackageImports {
				cleanPath := strings.Trim(imp.Path, "\"")
				if dir == "." && (cleanPath == "models" || strings.HasSuffix(cleanPath, "/models")) {
					resolvedPkgPath = cleanPath
					break
				} else if dir != "." && (cleanPath == dir || strings.HasSuffix(cleanPath, "/"+dir)) {
					resolvedPkgPath = cleanPath
					break
				}
			}
		}

		if resolvedPkgPath != "" && loadedPkgPaths[resolvedPkgPath] {
			continue
		}

		gong.WalkParser(pkgs, modelPkg, nil)
		if resolvedPkgPath != "" {
			modelPkg.PkgPath = resolvedPkgPath
			loadedPkgPaths[resolvedPkgPath] = true
		}
		for _, gs := range modelPkg.GongStructs {
			gs.ModelPkg = modelPkg
		}
		for _, gi := range modelPkg.GongInterfaces {
			gi.ModelPkg = modelPkg
		}
		modelPkg.SerializeToStage()
		allPkgs[keyPrefix+dir] = pkgs
	}
}

func loadDiskPackageFallback(
	stage *gong.Stage,
	pkgPath string,
	pkgDir string,
	loadedPkgPaths map[string]bool,
	allPkgs map[string]map[string]*ast.Package,
) {
	if loadedPkgPaths[pkgPath] {
		return
	}
	entries, err := os.ReadDir(pkgDir)
	if err != nil {
		return
	}
	fset := token.NewFileSet()
	astPkg := &ast.Package{
		Files: make(map[string]*ast.File),
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") ||
			slices.Contains(gong.GeneratedModelFiles, name) || strings.HasPrefix(name, "zzz_gong") {
			continue
		}
		fullFile := filepath.Join(pkgDir, name)
		f, parseErr := parser.ParseFile(fset, fullFile, nil, parser.ParseComments)
		if parseErr != nil || f == nil {
			continue
		}
		astPkg.Files[fullFile] = f
		if astPkg.Name == "" && f.Name != nil {
			astPkg.Name = f.Name.Name
		}
	}
	if len(astPkg.Files) == 0 {
		return
	}
	if astPkg.Name == "" {
		astPkg.Name = filepath.Base(pkgDir)
	}
	pkgs := map[string]*ast.Package{astPkg.Name: astPkg}
	modelPkg := gong.NewModelPkg(stage)
	modelPkg.Fset = fset
	modelPkg.PkgPath = pkgPath
	gong.WalkParser(pkgs, modelPkg, nil)
	modelPkg.PkgPath = pkgPath
	for _, gs := range modelPkg.GongStructs {
		gs.ModelPkg = modelPkg
	}
	for _, gi := range modelPkg.GongInterfaces {
		gi.ModelPkg = modelPkg
	}
	modelPkg.SerializeToStage()
	loadedPkgPaths[pkgPath] = true
	allPkgs["disk:"+pkgPath] = pkgs
}

func loadEmbeddedPackages(
	stage *gong.Stage,
	goModelsDir embed.FS,
	metaPackageImports []*models.MetaPackageImport,
	extraEmbeddedModels ...EmbeddedModelPackage,
) {
	var rootPkgPath string
	pkgPathToAlias := make(map[string]string)
	for _, imp := range metaPackageImports {
		cleanPath := strings.Trim(imp.Path, "\"")
		alias := strings.TrimPrefix(imp.Alias, "ref_")
		pkgPathToAlias[cleanPath] = alias
		if imp.Alias == "ref_models" {
			rootPkgPath = cleanPath
		}
	}

	loadedPkgPaths := make(map[string]bool)
	allPkgs := make(map[string]map[string]*ast.Package)

	// 1. Load primary goModelsDir
	loadEmbeddedFSForRootPkg(stage, goModelsDir, rootPkgPath, metaPackageImports, loadedPkgPaths, allPkgs, "root:")

	// 2. Load any extra embedded sibling/external DSM packages
	for _, extra := range extraEmbeddedModels {
		if extra.PkgPath == "" {
			continue
		}
		loadEmbeddedFSForRootPkg(stage, extra.GoModelsDir, extra.PkgPath, metaPackageImports, loadedPkgPaths, allPkgs, "extra:"+extra.PkgPath+":")
	}

	// 3. Fallback on native disk via ModuleResolver if any MetaPackageImport was not embedded
	var resolver *gong.ModuleResolver
	for _, imp := range metaPackageImports {
		cleanPath := strings.Trim(imp.Path, "\"")
		if cleanPath == "" || loadedPkgPaths[cleanPath] {
			continue
		}
		if resolver == nil {
			resolver = gong.NewModuleResolver(".")
		}
		if depDir, _, ok := resolver.ResolvePackageDir(cleanPath, "."); ok {
			loadDiskPackageFallback(stage, cleanPath, depDir, loadedPkgPaths, allPkgs)
		}
	}

	if len(allPkgs) == 0 {
		return
	}

	// Index all staged GongStructs by package path, canonical alias, package Go name, and struct name
	structsByPkgPathAndName := make(map[string]*gong.GongStruct)
	structsByPkgAndName := make(map[string]*gong.GongStruct)
	structsByName := make(map[string]*gong.GongStruct)
	pkgKeyByAstMap := make(map[string]string)
	for mPkg := range *stage.GetInstancesSet[*gong.ModelPkg]() {
		if mPkg.PkgPath != "" {
			pkgKeyByAstMap[mPkg.PkgPath] = mPkg.PkgPath
		}
	}
	_ = pkgKeyByAstMap

	for gs := range *stage.GetInstancesSet[*gong.GongStruct]() {
		if _, exists := structsByName[gs.Name]; !exists {
			structsByName[gs.Name] = gs
		}
		if gs.ModelPkg != nil {
			if gs.ModelPkg.PkgPath != "" {
				structsByPkgPathAndName[gs.ModelPkg.PkgPath+"."+gs.Name] = gs
				if alias, ok := pkgPathToAlias[gs.ModelPkg.PkgPath]; ok && alias != "" {
					structsByPkgAndName[alias+"."+gs.Name] = gs
				}
			}
			if gs.ModelPkg.PkgGoName != "" {
				if _, exists := structsByPkgAndName[gs.ModelPkg.PkgGoName+"."+gs.Name]; !exists || gs.ModelPkg.PkgPath == rootPkgPath {
					structsByPkgAndName[gs.ModelPkg.PkgGoName+"."+gs.Name] = gs
				}
			}
		}
	}

	// Index all AST struct declarations by package and name (including non-GongStruct embedded groups)
	astStructsByPkgAndName := make(map[string]*ast.StructType)
	astStructsByPkgPathAndName := make(map[string]*ast.StructType)
	modelPkgByAstPkg := make(map[*ast.Package]string)
	for key, pkgs := range allPkgs {
		var inferredPkgPath string
		if strings.HasPrefix(key, "disk:") {
			inferredPkgPath = strings.TrimPrefix(key, "disk:")
		} else if strings.HasPrefix(key, "extra:") {
			rest := strings.TrimPrefix(key, "extra:")
			if idx := strings.LastIndex(rest, ":"); idx != -1 {
				base := rest[:idx]
				dir := rest[idx+1:]
				if dir == "." || dir == "models" {
					inferredPkgPath = base
				} else if strings.HasPrefix(dir, "models/") {
					inferredPkgPath = base + "/" + strings.TrimPrefix(dir, "models/")
				}
			}
		} else if strings.HasPrefix(key, "root:") && rootPkgPath != "" {
			dir := strings.TrimPrefix(key, "root:")
			if dir == "." || dir == "models" {
				inferredPkgPath = rootPkgPath
			} else if strings.HasPrefix(dir, "models/") {
				inferredPkgPath = rootPkgPath + "/" + strings.TrimPrefix(dir, "models/")
			} else {
				inferredPkgPath = rootPkgPath + "/" + dir
			}
		}

		for _, astPkg := range pkgs {
			if inferredPkgPath != "" {
				modelPkgByAstPkg[astPkg] = inferredPkgPath
			}
			for _, file := range astPkg.Files {
				for _, decl := range file.Decls {
					genDecl, ok := decl.(*ast.GenDecl)
					if !ok || genDecl.Tok != token.TYPE {
						continue
					}
					for _, spec := range genDecl.Specs {
						typeSpec, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						if st, ok := typeSpec.Type.(*ast.StructType); ok {
							astStructsByPkgAndName[astPkg.Name+"."+typeSpec.Name.Name] = st
							if inferredPkgPath != "" {
								astStructsByPkgPathAndName[inferredPkgPath+"."+typeSpec.Name.Name] = st
							}
						}
					}
				}
			}
		}
	}

	resolveTargetGS := func(owningPkgPath string, owningPkgName string, fileImports map[string]string, expr ast.Expr) *gong.GongStruct {
		switch x := expr.(type) {
		case *ast.SelectorExpr:
			pkgIdent, isIdent := x.X.(*ast.Ident)
			targetName := x.Sel.Name
			if isIdent {
				if impPath, ok := fileImports[pkgIdent.Name]; ok {
					if gs := structsByPkgPathAndName[impPath+"."+targetName]; gs != nil {
						return gs
					}
				}
				if gs := structsByPkgAndName[pkgIdent.Name+"."+targetName]; gs != nil {
					return gs
				}
			}
			return structsByName[targetName]
		case *ast.Ident:
			if owningPkgPath != "" {
				if gs := structsByPkgPathAndName[owningPkgPath+"."+x.Name]; gs != nil {
					return gs
				}
			}
			if gs := structsByPkgAndName[owningPkgName+"."+x.Name]; gs != nil {
				return gs
			}
			return structsByName[x.Name]
		}
		return nil
	}

	var scanCrossPackageStructFields func(owningPkgPath string, pkgName string, fileImports map[string]string, structType *ast.StructType, owningGS *gong.GongStruct, existingFields map[string]bool)
	scanCrossPackageStructFields = func(owningPkgPath string, pkgName string, fileImports map[string]string, structType *ast.StructType, owningGS *gong.GongStruct, existingFields map[string]bool) {
		if structType == nil || structType.Fields == nil {
			return
		}
		for _, field := range structType.Fields.List {
			if len(field.Names) == 0 {
				switch emb := field.Type.(type) {
				case *ast.Ident:
					if owningPkgPath != "" {
						if embST, ok := astStructsByPkgPathAndName[owningPkgPath+"."+emb.Name]; ok {
							scanCrossPackageStructFields(owningPkgPath, pkgName, fileImports, embST, owningGS, existingFields)
							continue
						}
					}
					if embST, ok := astStructsByPkgAndName[pkgName+"."+emb.Name]; ok {
						scanCrossPackageStructFields(owningPkgPath, pkgName, fileImports, embST, owningGS, existingFields)
					}
				case *ast.SelectorExpr:
					if pkgIdent, ok := emb.X.(*ast.Ident); ok {
						if impPath, hasImp := fileImports[pkgIdent.Name]; hasImp {
							if embST, ok := astStructsByPkgPathAndName[impPath+"."+emb.Sel.Name]; ok {
								scanCrossPackageStructFields(impPath, pkgIdent.Name, nil, embST, owningGS, existingFields)
								continue
							}
						}
						if embST, ok := astStructsByPkgAndName[pkgIdent.Name+"."+emb.Sel.Name]; ok {
							scanCrossPackageStructFields("", pkgIdent.Name, nil, embST, owningGS, existingFields)
						}
					}
				}
				continue
			}
			fieldName := field.Names[0].Name
			if existingFields[fieldName] {
				continue
			}

			switch ft := field.Type.(type) {
			case *ast.Ident:
				switch ft.Name {
				case "string", "int", "float64", "bool":
					basicField := (&gong.GongBasicField{
						Name:          fieldName,
						BasicKindName: ft.Name,
						DeclaredType:  ft.Name,
						Index:         len(owningGS.Fields),
					}).Stage(stage)
					owningGS.Fields = append(owningGS.Fields, basicField)
					owningGS.GongBasicFields = append(owningGS.GongBasicFields, basicField)
					existingFields[fieldName] = true
				}
			case *ast.StarExpr:
				if targetGS := resolveTargetGS(owningPkgPath, pkgName, fileImports, ft.X); targetGS != nil {
					ptrField := (&gong.PointerToGongStructField{
						Name:       fieldName,
						GongStruct: targetGS,
						Index:      len(owningGS.Fields),
					}).Stage(stage)
					owningGS.Fields = append(owningGS.Fields, ptrField)
					owningGS.PointerToGongStructFields = append(owningGS.PointerToGongStructFields, ptrField)
					existingFields[fieldName] = true
				}
			case *ast.ArrayType:
				if star, ok := ft.Elt.(*ast.StarExpr); ok {
					if targetGS := resolveTargetGS(owningPkgPath, pkgName, fileImports, star.X); targetGS != nil {
						sliceField := (&gong.SliceOfPointerToGongStructField{
							Name:       fieldName,
							GongStruct: targetGS,
							Index:      len(owningGS.Fields),
						}).Stage(stage)
						owningGS.Fields = append(owningGS.Fields, sliceField)
						owningGS.SliceOfPointerToGongStructFields = append(owningGS.SliceOfPointerToGongStructFields, sliceField)
						existingFields[fieldName] = true
					}
				}
			}
		}
	}

	// Scan ASTs for cross-package pointer and slice fields that single-package parser skips
	for _, pkgs := range allPkgs {
		for _, astPkg := range pkgs {
			owningPkgPath := modelPkgByAstPkg[astPkg]
			for _, file := range astPkg.Files {
				fileImports := make(map[string]string)
				for _, imp := range file.Imports {
					impP := strings.Trim(imp.Path.Value, "\"`")
					alias := filepath.Base(impP)
					if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
						alias = imp.Name.Name
					}
					fileImports[alias] = impP
				}
				for _, decl := range file.Decls {
					genDecl, ok := decl.(*ast.GenDecl)
					if !ok || genDecl.Tok != token.TYPE {
						continue
					}
					for _, spec := range genDecl.Specs {
						typeSpec, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						structType, ok := typeSpec.Type.(*ast.StructType)
						if !ok {
							continue
						}
						var owningGS *gong.GongStruct
						if owningPkgPath != "" {
							owningGS = structsByPkgPathAndName[owningPkgPath+"."+typeSpec.Name.Name]
						}
						if owningGS == nil {
							owningGS = structsByPkgAndName[astPkg.Name+"."+typeSpec.Name.Name]
						}
						if owningGS == nil {
							owningGS = structsByName[typeSpec.Name.Name]
						}
						if owningGS == nil {
							continue
						}

						existingFields := make(map[string]bool)
						for _, f := range owningGS.Fields {
							existingFields[f.GetName()] = true
						}

						scanCrossPackageStructFields(owningPkgPath, astPkg.Name, fileImports, structType, owningGS, existingFields)
					}
				}
			}
		}
	}

	// Link intra-package pointer targets if any are placeholder instances
	for gs := range *stage.GetInstancesSet[*gong.GongStruct]() {
		pkgName := ""
		pkgPath := ""
		if gs.ModelPkg != nil {
			pkgName = gs.ModelPkg.PkgGoName
			pkgPath = gs.ModelPkg.PkgPath
		}
		for _, ptrField := range gs.PointerToGongStructFields {
			if ptrField.GongStruct != nil {
				if ptrField.GongStruct.ModelPkg != nil && ptrField.GongStruct.ModelPkg.PkgGoName != "" {
					continue
				}
				if pkgPath != "" {
					if actual, ok := structsByPkgPathAndName[pkgPath+"."+ptrField.GongStruct.Name]; ok && ptrField.GongStruct != actual {
						ptrField.GongStruct = actual
						continue
					}
				}
				if pkgName != "" {
					if actual, ok := structsByPkgAndName[pkgName+"."+ptrField.GongStruct.Name]; ok && ptrField.GongStruct != actual {
						ptrField.GongStruct = actual
						continue
					}
				}
				if actual, ok := structsByName[ptrField.GongStruct.Name]; ok && ptrField.GongStruct != actual {
					ptrField.GongStruct = actual
				}
			}
		}
		for _, sliceField := range gs.SliceOfPointerToGongStructFields {
			if sliceField.GongStruct != nil {
				if sliceField.GongStruct.ModelPkg != nil && sliceField.GongStruct.ModelPkg.PkgGoName != "" {
					continue
				}
				if pkgPath != "" {
					if actual, ok := structsByPkgPathAndName[pkgPath+"."+sliceField.GongStruct.Name]; ok && sliceField.GongStruct != actual {
						sliceField.GongStruct = actual
						continue
					}
				}
				if pkgName != "" {
					if actual, ok := structsByPkgAndName[pkgName+"."+sliceField.GongStruct.Name]; ok && sliceField.GongStruct != actual {
						sliceField.GongStruct = actual
						continue
					}
				}
				if actual, ok := structsByName[sliceField.GongStruct.Name]; ok && sliceField.GongStruct != actual {
					sliceField.GongStruct = actual
				}
			}
		}
	}

	// Link cross-package GongInterface implementations (both explicit var _ pkg.IF = (*T)(nil) and method sets)
	ifacesByPkgPathAndName := make(map[string]*gong.GongInterface)
	ifacesByPkgAndName := make(map[string]*gong.GongInterface)
	ifacesByName := make(map[string]*gong.GongInterface)
	for gi := range *stage.GetInstancesSet[*gong.GongInterface]() {
		if _, exists := ifacesByName[gi.Name]; !exists {
			ifacesByName[gi.Name] = gi
		}
		if gi.ModelPkg != nil {
			if gi.ModelPkg.PkgPath != "" {
				ifacesByPkgPathAndName[gi.ModelPkg.PkgPath+"."+gi.Name] = gi
				if alias, ok := pkgPathToAlias[gi.ModelPkg.PkgPath]; ok && alias != "" {
					ifacesByPkgAndName[alias+"."+gi.Name] = gi
				}
			}
			if gi.ModelPkg.PkgGoName != "" {
				if _, exists := ifacesByPkgAndName[gi.ModelPkg.PkgGoName+"."+gi.Name]; !exists || gi.ModelPkg.PkgPath == rootPkgPath {
					ifacesByPkgAndName[gi.ModelPkg.PkgGoName+"."+gi.Name] = gi
				}
			}
		}
	}

	resolveTargetGI := func(owningPkgPath string, owningPkgName string, fileImports map[string]string, expr ast.Expr) *gong.GongInterface {
		switch x := expr.(type) {
		case *ast.SelectorExpr:
			pkgIdent, isIdent := x.X.(*ast.Ident)
			targetName := x.Sel.Name
			if isIdent {
				if impPath, ok := fileImports[pkgIdent.Name]; ok {
					if gi := ifacesByPkgPathAndName[impPath+"."+targetName]; gi != nil {
						return gi
					}
				}
				if gi := ifacesByPkgAndName[pkgIdent.Name+"."+targetName]; gi != nil {
					return gi
				}
			}
			return ifacesByName[targetName]
		case *ast.Ident:
			if owningPkgPath != "" {
				if gi := ifacesByPkgPathAndName[owningPkgPath+"."+x.Name]; gi != nil {
					return gi
				}
			}
			if gi := ifacesByPkgAndName[owningPkgName+"."+x.Name]; gi != nil {
				return gi
			}
			return ifacesByName[x.Name]
		}
		return nil
	}

	addImplementor := func(gi *gong.GongInterface, gs *gong.GongStruct) {
		if gi == nil || gs == nil || slices.Contains(gi.ImplementingGongStructs, gs) {
			return
		}
		gi.ImplementingGongStructs = append(gi.ImplementingGongStructs, gs)
	}

	methodsByGS := make(map[*gong.GongStruct]map[string]bool)
	for gs := range *stage.GetInstancesSet[*gong.GongStruct]() {
		methodsByGS[gs] = map[string]bool{"GetName": true}
	}

	extractStructIdentFromNilCast := func(expr ast.Expr) ast.Expr {
		call, ok := expr.(*ast.CallExpr)
		if !ok {
			return nil
		}
		paren, ok := call.Fun.(*ast.ParenExpr)
		if !ok {
			return nil
		}
		star, ok := paren.X.(*ast.StarExpr)
		if !ok {
			return nil
		}
		return star.X
	}

	for _, pkgs := range allPkgs {
		for _, astPkg := range pkgs {
			owningPkgPath := modelPkgByAstPkg[astPkg]
			for _, file := range astPkg.Files {
				fileImports := make(map[string]string)
				for _, imp := range file.Imports {
					impP := strings.Trim(imp.Path.Value, "\"`")
					alias := filepath.Base(impP)
					if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
						alias = imp.Name.Name
					}
					fileImports[alias] = impP
				}

				for _, decl := range file.Decls {
					switch d := decl.(type) {
					case *ast.FuncDecl:
						if d.Recv == nil || len(d.Recv.List) == 0 || d.Name == nil {
							continue
						}
						recvExpr := d.Recv.List[0].Type
						if star, ok := recvExpr.(*ast.StarExpr); ok {
							recvExpr = star.X
						}
						if gs := resolveTargetGS(owningPkgPath, astPkg.Name, fileImports, recvExpr); gs != nil {
							methodsByGS[gs][d.Name.Name] = true
						}
					case *ast.GenDecl:
						if d.Tok != token.VAR {
							continue
						}
						for _, spec := range d.Specs {
							vs, ok := spec.(*ast.ValueSpec)
							if !ok || vs.Type == nil || len(vs.Values) == 0 {
								continue
							}
							gi := resolveTargetGI(owningPkgPath, astPkg.Name, fileImports, vs.Type)
							if gi == nil {
								continue
							}
							for _, val := range vs.Values {
								if structExpr := extractStructIdentFromNilCast(val); structExpr != nil {
									if gs := resolveTargetGS(owningPkgPath, astPkg.Name, fileImports, structExpr); gs != nil {
										addImplementor(gi, gs)
									}
								}
							}
						}
					}
				}
			}
		}
	}

	for gi := range *stage.GetInstancesSet[*gong.GongInterface]() {
		if len(gi.GongInterfaceMethods) > 0 {
			for gs, mset := range methodsByGS {
				allFound := true
				for _, m := range gi.GongInterfaceMethods {
					if !mset[m.Name] {
						allFound = false
						break
					}
				}
				if allFound {
					addImplementor(gi, gs)
				}
			}
		}
		slices.SortFunc(gi.ImplementingGongStructs, func(a, b *gong.GongStruct) int {
			return strings.Compare(a.Name, b.Name)
		})
	}
	for gif := range *stage.GetInstancesSet[*gong.GongInterfaceField]() {
		if gif.GongInterface != nil && len(gif.GongInterface.ImplementingGongStructs) > 0 {
			gif.ImplementingGongStructs = gif.GongInterface.ImplementingGongStructs
		}
	}

	stage.Commit()
}

func prepareStagesSet(
	r *http.ServeMux,
	embeddedDiagrams bool,
	docStackName string,
	metaPackageImports []*models.MetaPackageImport,
	goModelsDir embed.FS,
	goDiagramsDir embed.FS,
	extraEmbeddedModels ...EmbeddedModelPackage,
) (
	stage *models.Stage,
	treeStage *tree.Stage,
	svgStage *svg.Stage,
	gongStage *gong.Stage,
	formStage *form.Stage,
	treeNavigationStage *tree.Stage,
) {
	stage = models.NewStage(docStackName)
	if len(metaPackageImports) == 0 {
		splits := strings.Split(docStackName, ":")
		stage.MetaPackageImportAlias = "ref_models"
		stage.MetaPackageImportPath = `"` + splits[0] + `/models"`
		metaPackageImports = []*models.MetaPackageImport{
			{Alias: "ref_models", Path: `"` + splits[0] + `/models"`},
		}
	}
	stage.MetaPackageImports = metaPackageImports

	if !embeddedDiagrams {
		diagramsPath := "../../models/diagrams/diagrams_set.go"
		if _, err := os.Stat(diagramsPath); os.IsNotExist(err) {
			if _, errLocal := os.Stat("diagrams/diagrams_set.go"); errLocal == nil {
				diagramsPath = "diagrams/diagrams_set.go"
			} else if _, errOld := os.Stat("../../diagrams/diagrams_set.go"); errOld == nil {
				diagramsPath = "../../diagrams/diagrams_set.go"
			}
		}

		err := stage.ParseAstFile(diagramsPath, true)
		if err != nil {
			log.Println("no file to read " + err.Error())
		}

		BeforeCommitImplementation := &beforeCommitImplementation{
			marshallOnCommit: diagramsPath,
			packageName:      "diagrams",
		}
		stage.OnInitCommitCallback = BeforeCommitImplementation

		stage.SetDeltaMode(true)
		stage.ComputeReferenceAndOrders()
	} else {
		err := stage.ParseAstEmbeddedFile(goDiagramsDir, "models/diagrams/diagrams_set.go")
		if err != nil {
			err = stage.ParseAstEmbeddedFile(goDiagramsDir, "diagrams/diagrams_set.go")
		}
		if err != nil {
			log.Println("no file to read " + err.Error())
		}
		if len(*stage.GetInstancesSet[*models.DiagramPackage]()) == 0 {
			(&models.DiagramPackage{Name: "Diagram Package"}).Stage(stage)
		}
	}

	treeStage, _ = tree_fullstack.NewStackInstance(r, docStackName+":doc-sidebar", "", "")
	svgStage, _ = svg_fullstack.NewStackInstance(r, docStackName+":doc-svg", "", "", "")
	gongStage = gong.NewStage(docStackName + ":doc-gong")
	formStage, _ = form_fullstack.NewStackInstance(r, docStackName+":doc-diagramForm", "", "")
	treeNavigationStage, _ = tree_fullstack.NewStackInstance(r, docStackName+":doc-sidebar-navigation", "", "")

	loadEmbeddedPackages(gongStage, goModelsDir, metaPackageImports, extraEmbeddedModels...)

	return
}

func PrepareStageSet(
	r *http.ServeMux,
	embeddedDiagrams bool,
	docStackName string,
	metaPackageImports []*models.MetaPackageImport,
	goModelsDir embed.FS,
	goDiagramsDir embed.FS,
	receivingAsSplitArea *split.AsSplitArea,
	map_GongStructName_InstancesNb map[string]int,
	extraEmbeddedModels ...EmbeddedModelPackage,
) (stager *models.Stager) {
	stage, treeStage, svgStage, gongStage, formStage, treeNavigationStage := prepareStagesSet(
		r,
		embeddedDiagrams,
		docStackName,
		metaPackageImports,
		goModelsDir,
		goDiagramsDir,
		extraEmbeddedModels...,
	)

	return models.NewStager(
		r,
		receivingAsSplitArea,
		stage,
		treeStage,
		svgStage,
		gongStage,
		formStage,
		treeNavigationStage,
		embeddedDiagrams,
		map_GongStructName_InstancesNb,
	)
}
