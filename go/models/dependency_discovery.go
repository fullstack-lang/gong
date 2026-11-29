package models

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

// DiscoveredModelDep describes a Gong model package discovered in the dependency DAG.
type DiscoveredModelDep struct {
	Dir          string // Absolute filesystem directory of the dependency package
	ImportPath   string // Canonical Go import path
	IsSubpackage bool   // True iff Dir is a strict subdirectory under rootPkgPath
}

type parsedModInfo struct {
	dir     string
	modPath string
	modFile *modfile.File
}

type workModUse struct {
	dir     string
	modPath string
}

// ModuleResolver resolves Go package import paths across the current module,
// go.work workspaces, go.mod replace directives, vendor/, and GOMODCACHE.
type ModuleResolver struct {
	rootGoModDir string
	rootModPath  string
	rootModFile  *modfile.File

	goWorkDir  string
	goWorkFile *modfile.WorkFile
	workUses   []workModUse

	goModCache string
	modByDir   map[string]*parsedModInfo
}

// NewModuleResolver constructs a ModuleResolver rooted at startDir.
func NewModuleResolver(startDir string) *ModuleResolver {
	mr := &ModuleResolver{
		goModCache: defaultGoModCache(),
		modByDir:   make(map[string]*parsedModInfo),
	}
	if startDir == "" {
		return mr
	}
	absStart, err := filepath.Abs(startDir)
	if err != nil {
		return mr
	}

	if rootMod := mr.findNearestMod(absStart); rootMod != nil {
		mr.rootGoModDir = rootMod.dir
		mr.rootModPath = rootMod.modPath
		mr.rootModFile = rootMod.modFile
	}

	// Locate enclosing go.work if present
	curr := absStart
	for {
		workPath := filepath.Join(curr, "go.work")
		if buf, err := os.ReadFile(workPath); err == nil {
			if wf, err := modfile.ParseWork(workPath, buf, nil); err == nil {
				mr.goWorkDir = curr
				mr.goWorkFile = wf
				for _, u := range wf.Use {
					useDir := u.Path
					if !filepath.IsAbs(useDir) {
						useDir = filepath.Join(curr, useDir)
					}
					useDir = filepath.Clean(useDir)
					if m := mr.readModAtDir(useDir); m != nil && m.modPath != "" {
						mr.workUses = append(mr.workUses, workModUse{
							dir:     useDir,
							modPath: m.modPath,
						})
					}
				}
				break
			}
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}

	return mr
}

func defaultGoModCache() string {
	if env := os.Getenv("GOMODCACHE"); env != "" {
		return env
	}
	if gopath := os.Getenv("GOPATH"); gopath != "" {
		parts := filepath.SplitList(gopath)
		if len(parts) > 0 && parts[0] != "" {
			return filepath.Join(parts[0], "pkg", "mod")
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "go", "pkg", "mod")
	}
	return ""
}

func (mr *ModuleResolver) RootGoMod() (goModDir string, modPath string) {
	return mr.rootGoModDir, mr.rootModPath
}

func (mr *ModuleResolver) readModAtDir(dir string) *parsedModInfo {
	cleanDir := filepath.Clean(dir)
	if cached, ok := mr.modByDir[cleanDir]; ok {
		return cached
	}
	goModFile := filepath.Join(cleanDir, "go.mod")
	buf, err := os.ReadFile(goModFile)
	if err != nil {
		return nil
	}
	mf, err := modfile.Parse(goModFile, buf, nil)
	if err != nil || mf.Module == nil {
		return nil
	}
	info := &parsedModInfo{
		dir:     cleanDir,
		modPath: mf.Module.Mod.Path,
		modFile: mf,
	}
	mr.modByDir[cleanDir] = info
	return info
}

func (mr *ModuleResolver) findNearestMod(startDir string) *parsedModInfo {
	curr, err := filepath.Abs(startDir)
	if err != nil {
		return nil
	}
	if fi, statErr := os.Stat(curr); statErr == nil && !fi.IsDir() {
		curr = filepath.Dir(curr)
	}
	for {
		if info := mr.readModAtDir(curr); info != nil {
			return info
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}
	return nil
}

func hasImportPrefix(importPath, modPrefix string) bool {
	if modPrefix == "" {
		return false
	}
	return importPath == modPrefix || strings.HasPrefix(importPath, modPrefix+"/")
}

func trimImportPrefix(importPath, modPrefix string) string {
	rel := strings.TrimPrefix(importPath, modPrefix)
	return strings.TrimPrefix(rel, "/")
}

func isExistingDir(p string) (string, bool) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", false
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return "", false
	}
	return abs, true
}

func (mr *ModuleResolver) resolveInModCache(modPath, version, subRel string) (string, bool) {
	if mr.goModCache == "" || modPath == "" || version == "" {
		return "", false
	}
	escPath, err1 := module.EscapePath(modPath)
	escVer, err2 := module.EscapeVersion(version)
	if err1 != nil || err2 != nil {
		return "", false
	}
	modDir := filepath.Join(mr.goModCache, escPath+"@"+escVer)
	target := modDir
	if subRel != "" {
		target = filepath.Join(modDir, filepath.FromSlash(subRel))
	}
	return isExistingDir(target)
}

func resolveFromReplaceList(mr *ModuleResolver, replaces []*modfile.Replace, baseDir string, importPath string, reqVersions map[string]string) (pkgDir string, isLocal bool, ok bool) {
	var best *modfile.Replace
	for _, rep := range replaces {
		if !hasImportPrefix(importPath, rep.Old.Path) {
			continue
		}
		if rep.Old.Version != "" && len(reqVersions) > 0 {
			if reqV, hasReq := reqVersions[rep.Old.Path]; hasReq && reqV != rep.Old.Version {
				continue
			}
		}
		if best == nil || len(rep.Old.Path) > len(best.Old.Path) || (len(rep.Old.Path) == len(best.Old.Path) && best.Old.Version != "" && rep.Old.Version == "") {
			best = rep
		}
	}
	if best == nil {
		return "", false, false
	}
	subRel := trimImportPrefix(importPath, best.Old.Path)
	if best.New.Version == "" {
		repDir := best.New.Path
		if !filepath.IsAbs(repDir) {
			repDir = filepath.Join(baseDir, repDir)
		}
		target := repDir
		if subRel != "" {
			target = filepath.Join(repDir, filepath.FromSlash(subRel))
		}
		if abs, exists := isExistingDir(target); exists {
			return abs, true, true
		}
		return "", false, false
	}
	if abs, exists := mr.resolveInModCache(best.New.Path, best.New.Version, subRel); exists {
		return abs, false, true
	}
	return "", false, false
}

func resolveFromRequireList(mr *ModuleResolver, requires []*modfile.Require, importPath string) (string, bool) {
	var best *modfile.Require
	for _, req := range requires {
		if !hasImportPrefix(importPath, req.Mod.Path) {
			continue
		}
		if best == nil || len(req.Mod.Path) > len(best.Mod.Path) {
			best = req
		}
	}
	if best == nil {
		return "", false
	}
	subRel := trimImportPrefix(importPath, best.Mod.Path)
	return mr.resolveInModCache(best.Mod.Path, best.Mod.Version, subRel)
}

// ResolvePackageDir resolves a Go package import path (imported from fromDir) to an existing
// local filesystem directory. isLocalOrReplaced is true when the resolved directory lives in
// the current module, a go.work workspace module, or a local-path replace target.
func (mr *ModuleResolver) ResolvePackageDir(importPath string, fromDir string) (pkgDir string, isLocalOrReplaced bool, ok bool) {
	if importPath == "" || strings.HasPrefix(importPath, ".") {
		return "", false, false
	}

	var fromMod *parsedModInfo
	if fromDir != "" {
		fromMod = mr.findNearestMod(fromDir)
	}

	reqVersions := make(map[string]string)
	if fromMod != nil && fromMod.modFile != nil {
		for _, r := range fromMod.modFile.Require {
			reqVersions[r.Mod.Path] = r.Mod.Version
		}
	}
	if mr.rootModFile != nil {
		for _, r := range mr.rootModFile.Require {
			reqVersions[r.Mod.Path] = r.Mod.Version
		}
	}

	// 1. Check go.work replace and use directives
	if mr.goWorkFile != nil {
		if dir, isLoc, found := resolveFromReplaceList(mr, mr.goWorkFile.Replace, mr.goWorkDir, importPath, reqVersions); found {
			return dir, isLoc, true
		}
		var bestUse *workModUse
		for i := range mr.workUses {
			u := &mr.workUses[i]
			if hasImportPrefix(importPath, u.modPath) {
				if bestUse == nil || len(u.modPath) > len(bestUse.modPath) {
					bestUse = u
				}
			}
		}
		if bestUse != nil {
			subRel := trimImportPrefix(importPath, bestUse.modPath)
			target := bestUse.dir
			if subRel != "" {
				target = filepath.Join(bestUse.dir, filepath.FromSlash(subRel))
			}
			if abs, exists := isExistingDir(target); exists {
				return abs, true, true
			}
		}
	}

	// 2. Check root go.mod replace directives (main module replaces override transitive deps)
	if mr.rootModFile != nil {
		if dir, isLoc, found := resolveFromReplaceList(mr, mr.rootModFile.Replace, mr.rootGoModDir, importPath, reqVersions); found {
			return dir, isLoc, true
		}
	}

	// 3. Check root go.mod module path
	if mr.rootGoModDir != "" && hasImportPrefix(importPath, mr.rootModPath) {
		subRel := trimImportPrefix(importPath, mr.rootModPath)
		target := mr.rootGoModDir
		if subRel != "" {
			target = filepath.Join(mr.rootGoModDir, filepath.FromSlash(subRel))
		}
		if abs, exists := isExistingDir(target); exists {
			candMod := mr.findNearestMod(abs)
			if candMod == nil || candMod.dir == mr.rootGoModDir {
				return abs, true, true
			}
		}
	}

	// 4. Check fromDir's own go.mod (for transitive imports within or from an external/replaced module)
	if fromMod != nil && fromMod.dir != mr.rootGoModDir {
		if fromMod.modFile != nil {
			if dir, isLoc, found := resolveFromReplaceList(mr, fromMod.modFile.Replace, fromMod.dir, importPath, reqVersions); found {
				return dir, isLoc, true
			}
		}
		if hasImportPrefix(importPath, fromMod.modPath) {
			subRel := trimImportPrefix(importPath, fromMod.modPath)
			target := fromMod.dir
			if subRel != "" {
				target = filepath.Join(fromMod.dir, filepath.FromSlash(subRel))
			}
			if abs, exists := isExistingDir(target); exists {
				inModCache := mr.goModCache != "" && strings.HasPrefix(abs, filepath.Clean(mr.goModCache)+string(filepath.Separator))
				return abs, !inModCache, true
			}
		}
	}

	// 5. Check vendor/ under root module
	if mr.rootGoModDir != "" {
		vendorCand := filepath.Join(mr.rootGoModDir, "vendor", filepath.FromSlash(importPath))
		if abs, exists := isExistingDir(vendorCand); exists {
			return abs, false, true
		}
	}

	// 6. Check require directives against GOMODCACHE (root go.mod first, then fromMod)
	if mr.rootModFile != nil {
		if abs, exists := resolveFromRequireList(mr, mr.rootModFile.Require, importPath); exists {
			return abs, false, true
		}
	}
	if fromMod != nil && fromMod.modFile != nil && fromMod.dir != mr.rootGoModDir {
		if abs, exists := resolveFromRequireList(mr, fromMod.modFile.Require, importPath); exists {
			return abs, false, true
		}
	}

	return "", false, false
}

// ComputeImportPathReadOnly determines the Go import path of pkgDir from its nearest enclosing
// go.mod without running `go mod init` or mutating the filesystem.
func ComputeImportPathReadOnly(pkgDir string) string {
	goModDir, modPath := FindGoMod(pkgDir)
	if goModDir == "" || modPath == "" {
		return ""
	}
	absPkg, err := filepath.Abs(pkgDir)
	if err != nil {
		return ""
	}
	rel, errRel := filepath.Rel(goModDir, absPkg)
	if errRel != nil || strings.HasPrefix(rel, "..") {
		return ""
	}
	if rel == "." {
		return modPath
	}
	return modPath + "/" + filepath.ToSlash(rel)
}

func isGongFrameworkImport(importPath string) bool {
	const gongRoot = "github.com/fullstack-lang/gong"
	return hasImportPrefix(importPath, gongRoot+"/lib") ||
		hasImportPrefix(importPath, gongRoot+"/go") ||
		hasImportPrefix(importPath, gongRoot+"/pkg")
}

func isNonModelStackImport(importPath string, rootAbs string, targetAbs string) bool {
	if relToRoot, errRel := filepath.Rel(rootAbs, targetAbs); errRel == nil && !strings.HasPrefix(relToRoot, "..") {
		relSlash := filepath.ToSlash(relToRoot)
		if relSlash == "diagrams" || strings.HasPrefix(relSlash, "diagrams/") ||
			relSlash == "probe" || strings.HasPrefix(relSlash, "probe/") {
			return true
		}
	}
	nonModelSuffixes := []string{
		"/diagrams",
		"/probe",
		"/controllers",
		"/orm",
		"/db",
		"/fullstack",
		"/stack",
		"/level1stack",
		"/static",
	}
	for _, suf := range nonModelSuffixes {
		if strings.HasSuffix(importPath, suf) || strings.Contains(importPath, suf+"/") {
			return true
		}
	}
	if strings.Contains(importPath, "/cmd/") || strings.HasSuffix(importPath, "/cmd") {
		return true
	}
	return false
}

// DiscoverModelDependencies finds all direct and indirect Gong model package dependencies
// of rootPkgPath (including internal subpackages, sibling DSMs in the same module, and
// external Go module DSMs) in topological order (leaves first).
// It enforces strict DAG acyclicity and returns an error if an import cycle is detected.
func DiscoverModelDependencies(rootPkgPath string) ([]string, error) {
	deps, err := DiscoverModelDependenciesWithInfo(rootPkgPath)
	if err != nil {
		return nil, err
	}
	if len(deps) == 0 {
		return nil, nil
	}
	res := make([]string, len(deps))
	for i, d := range deps {
		res[i] = d.Dir
	}
	return res, nil
}

// DiscoverModelDependenciesWithInfo returns detailed metadata for all direct and indirect
// Gong model dependencies of rootPkgPath in topological order (leaves first).
func DiscoverModelDependenciesWithInfo(rootPkgPath string) ([]DiscoveredModelDep, error) {
	rootAbs, err := filepath.Abs(rootPkgPath)
	if err != nil {
		return nil, err
	}

	resolver := NewModuleResolver(rootAbs)
	if resolver.rootGoModDir == "" && resolver.goWorkFile == nil {
		return nil, nil
	}

	visited := make(map[string]bool)
	inStack := make(map[string]bool)
	var stack []string
	var result []DiscoveredModelDep

	formatCycle := func(target string) string {
		idx := slices.Index(stack, target)
		if idx < 0 {
			return target
		}
		chain := append([]string{}, stack[idx:]...)
		chain = append(chain, target)
		return strings.Join(chain, " -> ")
	}

	var dfs func(pkgDir string, pkgImportPath string) error
	dfs = func(pkgDir string, pkgImportPath string) error {
		if inStack[pkgDir] {
			return fmt.Errorf("import cycle detected in DSM dependency DAG: %s", formatCycle(pkgDir))
		}
		if visited[pkgDir] {
			return nil
		}

		inStack[pkgDir] = true
		stack = append(stack, pkgDir)

		fset := token.NewFileSet()
		pkgs, err := parser.ParseDir(fset, pkgDir, func(fi os.FileInfo) bool {
			return !strings.HasSuffix(fi.Name(), "_test.go")
		}, parser.ImportsOnly)
		if err == nil {
			importSet := make(map[string]bool)
			for _, pkg := range pkgs {
				for filePath, file := range pkg.Files {
					base := filepath.Base(filePath)
					if slices.Contains(GeneratedModelFiles, base) ||
						strings.HasPrefix(base, "zzz_gong") ||
						strings.HasPrefix(base, "yyy_") ||
						strings.HasPrefix(base, "stager") ||
						strings.HasSuffix(base, "_test.go") ||
						base == "docs.go" {
						continue
					}
					for _, imp := range file.Imports {
						importPath := strings.Trim(imp.Path.Value, "\"`")
						if importPath != "" {
							importSet[importPath] = true
						}
					}
				}
			}

			var impPaths []string
			for impPath := range importSet {
				impPaths = append(impPaths, impPath)
			}
			sort.Strings(impPaths)

			for _, impPath := range impPaths {
				targetAbs, isLocalOrReplaced, ok := resolver.ResolvePackageDir(impPath, pkgDir)
				if !ok {
					continue
				}

				relToRoot, errRel := filepath.Rel(rootAbs, targetAbs)
				isSubpackageUnderRoot := errRel == nil && relToRoot != "." && !strings.HasPrefix(relToRoot, "..") && !filepath.IsAbs(relToRoot)

				if !isSubpackageUnderRoot && isGongFrameworkImport(impPath) {
					continue
				}
				if isNonModelStackImport(impPath, rootAbs, targetAbs) {
					continue
				}

				// Check cycle before model-file check so cycles back to rootAbs are always caught
				// even if rootAbs has not yet had docs.go / zzz_gong.go generated.
				if inStack[targetAbs] {
					return fmt.Errorf("import cycle detected in DSM dependency DAG: %s", formatCycle(targetAbs))
				}

				if isGongModelPackage(targetAbs, isLocalOrReplaced) {
					if err := dfs(targetAbs, impPath); err != nil {
						return err
					}
				}
			}
		}

		stack = stack[:len(stack)-1]
		inStack[pkgDir] = false
		visited[pkgDir] = true

		if pkgDir != rootAbs {
			relToRoot, errRel := filepath.Rel(rootAbs, pkgDir)
			isSubpkg := errRel == nil && relToRoot != "." && !strings.HasPrefix(relToRoot, "..") && !filepath.IsAbs(relToRoot)
			if pkgImportPath == "" {
				pkgImportPath = ComputeImportPathReadOnly(pkgDir)
			}
			result = append(result, DiscoveredModelDep{
				Dir:          pkgDir,
				ImportPath:   pkgImportPath,
				IsSubpackage: isSubpkg,
			})
		}
		return nil
	}

	if err := dfs(rootAbs, ComputeImportPathReadOnly(rootAbs)); err != nil {
		return nil, err
	}

	return result, nil
}

// isGongModelPackage checks whether dir is a Gong model package containing user type declarations.
// For external module cache / vendor directories (!isLocalOrReplaced), it requires zzz_gong.go
// or Gong's generated docs.go header so ordinary third-party libraries are never misidentified.
func isGongModelPackage(dir string, isLocalOrReplaced bool) bool {
	_, errZzz := os.Stat(filepath.Join(dir, "zzz_gong.go"))
	hasZzzGong := errZzz == nil

	docsPath := filepath.Join(dir, "docs.go")
	docsBytes, errDocs := os.ReadFile(docsPath)
	hasDocs := errDocs == nil

	if isLocalOrReplaced {
		if !hasDocs && !hasZzzGong {
			return false
		}
	} else {
		hasGongDocs := hasDocs && (strings.Contains(string(docsBytes), "generated code") || strings.Contains(string(docsBytes), "models package"))
		if !hasZzzGong && !hasGongDocs {
			return false
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() ||
			!strings.HasSuffix(name, ".go") ||
			strings.HasSuffix(name, "_test.go") ||
			slices.Contains(GeneratedModelFiles, name) ||
			strings.HasPrefix(name, "zzz_gong") ||
			strings.HasPrefix(name, "yyy_") ||
			strings.HasPrefix(name, "stager") ||
			name == "docs.go" {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			continue
		}
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}
			for _, spec := range genDecl.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name != nil && ast.IsExported(ts.Name.Name) {
					return true
				}
			}
		}
	}
	return false
}
