package runtime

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

// FormatExportIdentifier returns the canonical exported E__ variable name for an instance.
func FormatExportIdentifier(dirAlias string, structName string, order uint) string {
	return fmt.Sprintf("E__%s__%s_%06d", dirAlias, structName, order)
}

// ParsedExportVar describes a package-level var E__... declaration in a persisted stage_*.go file.
type ParsedExportVar struct {
	Ident        string
	PkgAlias     string
	StructName   string
	InstanceName string
	Order        uint
	HasOrder     bool
	IsTombstone  bool
}

// ParseFileExportedVars extracts all package-level E__ variable declarations (active or nil tombstones)
// from a parsed stage_*.go AST file.
func ParseFileExportedVars(inFile *ast.File) []ParsedExportVar {
	if inFile == nil {
		return nil
	}
	var out []ParsedExportVar
	for _, decl := range inFile.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.VAR {
			continue
		}
		for _, spec := range genDecl.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Names) == 0 {
				continue
			}
			for i, nameId := range vs.Names {
				if nameId == nil || nameId.Name == "_" || !strings.HasPrefix(nameId.Name, "E__") {
					continue
				}
				ev := ParsedExportVar{
					Ident: nameId.Name,
				}
				if ord, err := ExtractMiddleUint(nameId.Name); err == nil {
					ev.Order = ord
					ev.HasOrder = true
				}

				if vs.Type != nil {
					if star, ok := vs.Type.(*ast.StarExpr); ok {
						switch xt := star.X.(type) {
						case *ast.SelectorExpr:
							if pkgId, ok := xt.X.(*ast.Ident); ok {
								ev.PkgAlias = pkgId.Name
							}
							ev.StructName = xt.Sel.Name
						case *ast.Ident:
							ev.StructName = xt.Name
						}
					}
				}

				var valExpr ast.Expr
				if i < len(vs.Values) {
					valExpr = vs.Values[i]
				} else if len(vs.Values) == 1 {
					valExpr = vs.Values[0]
				}

				if valExpr == nil {
					if ev.StructName != "" {
						ev.IsTombstone = true
						out = append(out, ev)
					}
					continue
				}

				if id, ok := valExpr.(*ast.Ident); ok && id.Name == "nil" {
					ev.IsTombstone = true
					if ev.StructName == "" {
						// Infer struct name from E__<alias>__<Struct>_<digits> if type was omitted
						ev.PkgAlias, ev.StructName = inferAliasAndStructFromExportIdent(nameId.Name)
					}
					if ev.StructName != "" {
						out = append(out, ev)
					}
					continue
				}

				var foundCompLit bool
				ast.Inspect(valExpr, func(n ast.Node) bool {
					switch expr := n.(type) {
					case *ast.CompositeLit:
						switch ct := expr.Type.(type) {
						case *ast.SelectorExpr:
							if pkgId, ok := ct.X.(*ast.Ident); ok {
								ev.PkgAlias = pkgId.Name
							}
							ev.StructName = ct.Sel.Name
							foundCompLit = true
						case *ast.Ident:
							ev.StructName = ct.Name
							foundCompLit = true
						}
						for _, elt := range expr.Elts {
							if kv, ok := elt.(*ast.KeyValueExpr); ok {
								if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "Name" {
									ev.InstanceName = ExtractString(kv.Value)
								}
							}
						}
						return false
					case *ast.CallExpr:
						if funId, ok := expr.Fun.(*ast.Ident); ok && funId.Name == "new" && len(expr.Args) == 1 {
							if sel, ok := expr.Args[0].(*ast.SelectorExpr); ok {
								if pkgId, ok := sel.X.(*ast.Ident); ok {
									ev.PkgAlias = pkgId.Name
								}
								ev.StructName = sel.Sel.Name
								foundCompLit = true
								return false
							}
						}
					}
					return true
				})

				if foundCompLit && ev.StructName != "" {
					ev.IsTombstone = false
					out = append(out, ev)
				}
			}
		}
	}
	return out
}

func inferAliasAndStructFromExportIdent(ident string) (alias string, structName string) {
	trimmed := strings.TrimPrefix(ident, "E__")
	aliasPart, rest, ok := strings.Cut(trimmed, "__")
	if !ok {
		return "", ""
	}
	lastUnderscore := strings.LastIndexByte(rest, '_')
	if lastUnderscore <= 0 {
		return aliasPart, rest
	}
	return aliasPart, rest[:lastUnderscore]
}

// ScanDiskFileExportedVars parses filePath if it exists on disk and returns its package-level E__ declarations.
func ScanDiskFileExportedVars(filePath string) []ParsedExportVar {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	}
	return ScanBytesExportedVars(filepath.Base(filePath), raw)
}

// ScanBytesExportedVars parses raw Go source bytes and returns its package-level E__ declarations.
func ScanBytesExportedVars(fileName string, raw []byte) []ParsedExportVar {
	if len(raw) == 0 {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, fileName, raw, parser.ParseComments)
	if err != nil {
		return nil
	}
	return ParseFileExportedVars(inFile)
}

// CollectReferencedExportIdentsInDir inspects all non-test .go files in dirPath except excludeFileNames
// and returns the set of package-scope E__ identifiers referenced inside function bodies.
func CollectReferencedExportIdentsInDir(dirPath string, excludeFileNames map[string]bool) map[string]bool {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil
	}
	files := make(map[string][]byte)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if excludeFileNames != nil && excludeFileNames[name] {
			continue
		}
		if raw, errRead := os.ReadFile(filepath.Join(dirPath, name)); errRead == nil {
			files[name] = raw
		}
	}
	return CollectReferencedExportIdentsInFiles(files, nil)
}

// CollectReferencedExportIdentsInFiles inspects all non-test .go files in files except excludeFileNames
// and returns the set of package-scope E__ identifiers referenced inside function bodies.
func CollectReferencedExportIdentsInFiles(files map[string][]byte, excludeFileNames map[string]bool) map[string]bool {
	referenced := make(map[string]bool)
	fset := token.NewFileSet()
	for name, raw := range files {
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if excludeFileNames != nil && excludeFileNames[name] {
			continue
		}
		inFile, err := parser.ParseFile(fset, name, raw, 0)
		if err != nil {
			continue
		}
		for _, decl := range inFile.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok {
					// If sel.X is a package alias (e.g. ref_lib.E__...), sel.Sel is not a local package E__.
					// If sel.X is E__... (e.g. E__structure__System_000000.Stage(stage) or .IF_to_...), walk sel.X.
					if xId, ok := sel.X.(*ast.Ident); ok && strings.HasPrefix(xId.Name, "E__") {
						referenced[xId.Name] = true
					}
					return false
				}
				if id, ok := n.(*ast.Ident); ok && strings.HasPrefix(id.Name, "E__") {
					referenced[id.Name] = true
				}
				return true
			})
		}
	}
	return referenced
}

// VerifyDirectoryConsistency verifies that every package-scope E__ identifier referenced inside
// any non-test .go file in dirPath is declared at package scope in dirPath.
func VerifyDirectoryConsistency(dirPath string) error {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return err
	}
	files := make(map[string][]byte)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, errRead := os.ReadFile(filepath.Join(dirPath, name))
		if errRead != nil {
			return errRead
		}
		files[name] = raw
	}
	return VerifyDirectoryFilesConsistency(files)
}

// VerifyDirectoryFilesConsistency checks in-memory stage_*.go files for unresolved package-scope E__ references.
func VerifyDirectoryFilesConsistency(files map[string][]byte) error {
	declared := make(map[string]bool)
	parsedFiles := make(map[string]*ast.File)
	fset := token.NewFileSet()

	var names []string
	for name := range files {
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			names = append(names, name)
		}
	}
	sort.Strings(names)

	for _, name := range names {
		inFile, err := parser.ParseFile(fset, name, files[name], 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", name, err)
		}
		parsedFiles[name] = inFile
		for _, decl := range inFile.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || (genDecl.Tok != token.VAR && genDecl.Tok != token.CONST) {
				continue
			}
			for _, spec := range genDecl.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					for _, id := range vs.Names {
						if id != nil && id.Name != "_" {
							declared[id.Name] = true
						}
					}
				}
			}
		}
	}

	var unresolved []string
	for _, name := range names {
		inFile := parsedFiles[name]
		for _, decl := range inFile.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok {
					if xId, ok := sel.X.(*ast.Ident); ok && strings.HasPrefix(xId.Name, "E__") {
						if !declared[xId.Name] {
							unresolved = append(unresolved, fmt.Sprintf("%s:%s", name, xId.Name))
						}
					}
					return false
				}
				if id, ok := n.(*ast.Ident); ok && strings.HasPrefix(id.Name, "E__") {
					if !declared[id.Name] {
						unresolved = append(unresolved, fmt.Sprintf("%s:%s", name, id.Name))
					}
				}
				return true
			})
		}
	}
	if len(unresolved) > 0 {
		sort.Strings(unresolved)
		unresolved = slices.Compact(unresolved)
		return fmt.Errorf("cross-stage consistency error: undeclared exported E__ symbols referenced: %s", strings.Join(unresolved, ", "))
	}
	return nil
}

// ResolvedDataImport describes an upstream persistence data package imported by a persistence directory.
type ResolvedDataImport struct {
	Alias      string // Import alias used in the importing file (or base package name)
	ImportPath string // Canonical Go import path of the upstream data package
	Dir        string // Resolved local directory containing stage_*.go files
	ModPath    string // Enclosing Go module path of Dir (if any)
	ModDir     string // Enclosing Go module root directory of Dir (if any)
}

// IsDataPersistenceDir reports whether dir contains at least one stage_*.go file.
func IsDataPersistenceDir(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && strings.HasPrefix(name, "stage_") && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			return true
		}
	}
	return false
}

// ResolveDataModuleImports discovers all direct and transitive persistence data package imports
// referenced in dirPath's stage_*.go files in topological order (leaves first), enforcing
// strict Dataset DAG acyclicity (returning an error on any import cycle).
func ResolveDataModuleImports(dirPath string, nonDataImportPaths map[string]bool) ([]ResolvedDataImport, error) {
	absDir, err := filepath.Abs(dirPath)
	if err != nil {
		return nil, nil
	}
	if fi, errStat := os.Stat(absDir); errStat != nil || !fi.IsDir() {
		return nil, nil
	}

	visited := make(map[string]bool)
	inStack := make(map[string]bool)
	var stack []string
	var ordered []ResolvedDataImport

	formatCycle := func(target string) string {
		idx := slices.Index(stack, target)
		if idx < 0 {
			return target
		}
		chain := append([]string{}, stack[idx:]...)
		chain = append(chain, target)
		return strings.Join(chain, " -> ")
	}

	var dfs func(curDir string, viaAlias string, viaImportPath string) error
	dfs = func(curDir string, viaAlias string, viaImportPath string) error {
		cleanCur := filepath.Clean(curDir)
		if inStack[cleanCur] {
			return fmt.Errorf("import cycle detected in persistence data module DAG: %s", formatCycle(cleanCur))
		}
		if visited[cleanCur] {
			return nil
		}
		inStack[cleanCur] = true
		stack = append(stack, cleanCur)

		entries, errRead := os.ReadDir(cleanCur)
		if errRead == nil {
			type candidateImp struct {
				alias string
				path  string
			}
			seenImp := make(map[string]string)
			fset := token.NewFileSet()
			for _, e := range entries {
				name := e.Name()
				if e.IsDir() || !strings.HasPrefix(name, "stage_") || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
					continue
				}
				f, errParse := parser.ParseFile(fset, filepath.Join(cleanCur, name), nil, parser.ImportsOnly)
				if errParse != nil {
					continue
				}
				for _, imp := range f.Imports {
					impPath := strings.Trim(imp.Path.Value, "\"`")
					if impPath == "" || impPath == "time" || impPath == "slices" || impPath == "fmt" {
						continue
					}
					if nonDataImportPaths != nil && nonDataImportPaths[impPath] {
						continue
					}
					if strings.HasSuffix(impPath, "/go/models") || strings.Contains(impPath, "/go/models/") {
						continue
					}
					alias := filepath.Base(impPath)
					if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
						alias = imp.Name.Name
					}
					if _, exists := seenImp[impPath]; !exists {
						seenImp[impPath] = alias
					}
				}
			}

			var sortedPaths []string
			for p := range seenImp {
				sortedPaths = append(sortedPaths, p)
			}
			sort.Strings(sortedPaths)

			for _, impPath := range sortedPaths {
				targetDir, ok := resolveImportDirFromDataDir(cleanCur, impPath)
				if !ok {
					continue
				}
				cleanTarget := filepath.Clean(targetDir)
				if inStack[cleanTarget] {
					return fmt.Errorf("import cycle detected in persistence data module DAG: %s", formatCycle(cleanTarget))
				}
				if IsDataPersistenceDir(cleanTarget) {
					if err := dfs(cleanTarget, seenImp[impPath], impPath); err != nil {
						return err
					}
				}
			}
		}

		stack = stack[:len(stack)-1]
		inStack[cleanCur] = false
		visited[cleanCur] = true

		if cleanCur != absDir {
			modDir, modPath := FindNearestGoMod(cleanCur)
			ordered = append(ordered, ResolvedDataImport{
				Alias:      viaAlias,
				ImportPath: viaImportPath,
				Dir:        cleanCur,
				ModPath:    modPath,
				ModDir:     modDir,
			})
		}
		return nil
	}

	if err := dfs(absDir, "", ""); err != nil {
		return nil, err
	}
	return ordered, nil
}

// FindNearestGoMod finds the nearest enclosing go.mod directory and module path starting at startDir.
func FindNearestGoMod(startDir string) (modDir string, modPath string) {
	curr, err := filepath.Abs(startDir)
	if err != nil {
		return "", ""
	}
	if fi, errStat := os.Stat(curr); errStat == nil && !fi.IsDir() {
		curr = filepath.Dir(curr)
	}
	for {
		cand := filepath.Join(curr, "go.mod")
		if buf, errRead := os.ReadFile(cand); errRead == nil {
			if mf, errParse := modfile.Parse(cand, buf, nil); errParse == nil && mf.Module != nil {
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

func resolveImportDirFromDataDir(fromDir string, importPath string) (string, bool) {
	hasPrefixSeg := func(p, pref string) bool {
		return pref != "" && (p == pref || strings.HasPrefix(p, pref+"/"))
	}
	trimPrefixSeg := func(p, pref string) string {
		return strings.TrimPrefix(strings.TrimPrefix(p, pref), "/")
	}
	checkDir := func(p string) (string, bool) {
		abs, err := filepath.Abs(p)
		if err != nil {
			return "", false
		}
		if fi, errStat := os.Stat(abs); errStat == nil && fi.IsDir() {
			return abs, true
		}
		return "", false
	}

	// Walk enclosing go.work and go.mod files from fromDir upwards
	curr, err := filepath.Abs(fromDir)
	if err != nil {
		return "", false
	}
	var modDirs []string
	for {
		if _, errStat := os.Stat(filepath.Join(curr, "go.mod")); errStat == nil {
			modDirs = append(modDirs, curr)
		}
		workFile := filepath.Join(curr, "go.work")
		if buf, errRead := os.ReadFile(workFile); errRead == nil {
			if wf, errParse := modfile.ParseWork(workFile, buf, nil); errParse == nil {
				for _, rep := range wf.Replace {
					if hasPrefixSeg(importPath, rep.Old.Path) && rep.New.Version == "" {
						repDir := rep.New.Path
						if !filepath.IsAbs(repDir) {
							repDir = filepath.Join(curr, repDir)
						}
						sub := trimPrefixSeg(importPath, rep.Old.Path)
						target := repDir
						if sub != "" {
							target = filepath.Join(repDir, filepath.FromSlash(sub))
						}
						if d, ok := checkDir(target); ok {
							return d, true
						}
					}
				}
				for _, u := range wf.Use {
					uDir := u.Path
					if !filepath.IsAbs(uDir) {
						uDir = filepath.Join(curr, uDir)
					}
					_, uMod := FindNearestGoMod(uDir)
					if hasPrefixSeg(importPath, uMod) {
						sub := trimPrefixSeg(importPath, uMod)
						target := uDir
						if sub != "" {
							target = filepath.Join(uDir, filepath.FromSlash(sub))
						}
						if d, ok := checkDir(target); ok {
							return d, true
						}
					}
				}
			}
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}

	goModCache := os.Getenv("GOMODCACHE")
	if goModCache == "" {
		if gopath := os.Getenv("GOPATH"); gopath != "" {
			parts := filepath.SplitList(gopath)
			if len(parts) > 0 && parts[0] != "" {
				goModCache = filepath.Join(parts[0], "pkg", "mod")
			}
		} else if home, errHome := os.UserHomeDir(); errHome == nil && home != "" {
			goModCache = filepath.Join(home, "go", "pkg", "mod")
		}
	}

	for _, mDir := range modDirs {
		buf, errRead := os.ReadFile(filepath.Join(mDir, "go.mod"))
		if errRead != nil {
			continue
		}
		mf, errParse := modfile.Parse(filepath.Join(mDir, "go.mod"), buf, nil)
		if errParse != nil {
			continue
		}
		// 1. Check replace directives
		var bestRep *modfile.Replace
		for _, rep := range mf.Replace {
			if hasPrefixSeg(importPath, rep.Old.Path) {
				if bestRep == nil || len(rep.Old.Path) > len(bestRep.Old.Path) {
					bestRep = rep
				}
			}
		}
		if bestRep != nil {
			sub := trimPrefixSeg(importPath, bestRep.Old.Path)
			if bestRep.New.Version == "" {
				repDir := bestRep.New.Path
				if !filepath.IsAbs(repDir) {
					repDir = filepath.Join(mDir, repDir)
				}
				target := repDir
				if sub != "" {
					target = filepath.Join(repDir, filepath.FromSlash(sub))
				}
				if d, ok := checkDir(target); ok {
					return d, true
				}
			} else if goModCache != "" {
				if escP, e1 := module.EscapePath(bestRep.New.Path); e1 == nil {
					if escV, e2 := module.EscapeVersion(bestRep.New.Version); e2 == nil {
						target := filepath.Join(goModCache, escP+"@"+escV, filepath.FromSlash(sub))
						if d, ok := checkDir(target); ok {
							return d, true
						}
					}
				}
			}
		}

		// 2. Check same module
		if mf.Module != nil && hasPrefixSeg(importPath, mf.Module.Mod.Path) {
			sub := trimPrefixSeg(importPath, mf.Module.Mod.Path)
			target := mDir
			if sub != "" {
				target = filepath.Join(mDir, filepath.FromSlash(sub))
			}
			if d, ok := checkDir(target); ok {
				return d, true
			}
		}

		// 3. Check require directives in GOMODCACHE
		if goModCache != "" {
			var bestReq *modfile.Require
			for _, req := range mf.Require {
				if hasPrefixSeg(importPath, req.Mod.Path) {
					if bestReq == nil || len(req.Mod.Path) > len(bestReq.Mod.Path) {
						bestReq = req
					}
				}
			}
			if bestReq != nil {
				sub := trimPrefixSeg(importPath, bestReq.Mod.Path)
				if escP, e1 := module.EscapePath(bestReq.Mod.Path); e1 == nil {
					if escV, e2 := module.EscapeVersion(bestReq.Mod.Version); e2 == nil {
						target := filepath.Join(goModCache, escP+"@"+escV, filepath.FromSlash(sub))
						if d, ok := checkDir(target); ok {
							return d, true
						}
					}
				}
			}
		}
	}

	return "", false
}
