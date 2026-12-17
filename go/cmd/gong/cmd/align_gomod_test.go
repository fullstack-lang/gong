package cmd

import (
	"archive/zip"
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"golang.org/x/mod/modfile"
)

func TestResolveGongVersionFromBuildInfo(t *testing.T) {
	tests := []struct {
		name    string
		bi      *debug.BuildInfo
		want    string
		wantErr bool
	}{
		{
			name: "clean pseudo-version on main module",
			bi: &debug.BuildInfo{
				Main: debug.Module{
					Path:    GongModulePath,
					Version: "v0.0.0-20261203072339-b16cebcd6504",
				},
			},
			want: "v0.0.0-20261203072339-b16cebcd6504",
		},
		{
			name: "dirty pseudo-version strips +dirty",
			bi: &debug.BuildInfo{
				Main: debug.Module{
					Path:    GongModulePath,
					Version: "v0.0.0-20261211021005-770c32c9ecc3+dirty",
				},
			},
			want: "v0.0.0-20261211021005-770c32c9ecc3",
		},
		{
			name: "tagged semver with +dirty",
			bi: &debug.BuildInfo{
				Main: debug.Module{
					Path:    GongModulePath,
					Version: "v0.4.2+dirty",
				},
			},
			want: "v0.4.2",
		},
		{
			name: "devel main falls back to vcs.revision",
			bi: &debug.BuildInfo{
				Main: debug.Module{
					Path:    GongModulePath,
					Version: "(devel)",
				},
				Settings: []debug.BuildSetting{
					{Key: "vcs", Value: "git"},
					{Key: "vcs.revision", Value: "770c32c9ecc3b808855b8c9ed5a11cc9b1037790"},
				},
			},
			want: "770c32c9ecc3b808855b8c9ed5a11cc9b1037790",
		},
		{
			name: "found in deps",
			bi: &debug.BuildInfo{
				Main: debug.Module{
					Path:    "example.com/wrapper",
					Version: "v0.1.0",
				},
				Deps: []*debug.Module{
					{
						Path:    GongModulePath,
						Version: "v0.0.0-20261128141716-d9096fd0b7d8+dirty",
					},
				},
			},
			want: "v0.0.0-20261128141716-d9096fd0b7d8",
		},
		{
			name: "devel without vcs.revision fails",
			bi: &debug.BuildInfo{
				Main: debug.Module{
					Path:    GongModulePath,
					Version: "(devel)",
				},
			},
			wantErr: true,
		},
		{
			name:    "nil build info fails",
			bi:      nil,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveGongVersionFromBuildInfo(tc.bi)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got version %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFindNearestGoModFile(t *testing.T) {
	tmp := t.TempDir()

	if _, err := FindNearestGoModFile(filepath.Join(tmp, "no/mod/here")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist when no go.mod exists, got %v", err)
	}

	projRoot := filepath.Join(tmp, "workspace")
	nestedModels := filepath.Join(projRoot, "dsm", "sub", "go", "models")
	if err := os.MkdirAll(nestedModels, 0o755); err != nil {
		t.Fatal(err)
	}
	wantGoMod := filepath.Join(projRoot, "go.mod")
	if err := os.WriteFile(wantGoMod, []byte("module example.com/workspace\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := FindNearestGoModFile(nestedModels)
	if err != nil {
		t.Fatalf("FindNearestGoModFile failed: %v", err)
	}
	if got != wantGoMod {
		t.Fatalf("got %q, want %q", got, wantGoMod)
	}
}

func TestAlignGoModWithBuildInfoProvider(t *testing.T) {
	targetVer := "v0.0.0-20261211021005-770c32c9ecc3"
	fakeBI := func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{
			Main: debug.Module{
				Path:    GongModulePath,
				Version: targetVer + "+dirty",
			},
		}, true
	}
	noBI := func() (*debug.BuildInfo, bool) {
		return nil, false
	}

	t.Run("skips when target module is gong itself", func(t *testing.T) {
		goModPath := filepath.Join(t.TempDir(), "go.mod")
		if err := os.WriteFile(goModPath, []byte("module "+GongModulePath+"\n\ngo 1.24\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		called := false
		aligned, err := alignGoModWithBuildInfoProvider(goModPath, noBI, func(dir, ver string) error {
			called = true
			return nil
		})
		if err != nil || aligned || called {
			t.Fatalf("expected skip (aligned=false, called=false, err=nil), got aligned=%v called=%v err=%v", aligned, called, err)
		}
	})

	t.Run("skips when go.mod has replace directive for gong", func(t *testing.T) {
		goModPath := filepath.Join(t.TempDir(), "go.mod")
		content := fmt.Sprintf("module example.com/app\n\ngo 1.24\n\nrequire %s v0.0.0\n\nreplace %s => ../gong\n",
			GongModulePath, GongModulePath)
		if err := os.WriteFile(goModPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		called := false
		aligned, err := alignGoModWithBuildInfoProvider(goModPath, noBI, func(dir, ver string) error {
			called = true
			return nil
		})
		if err != nil || aligned || called {
			t.Fatalf("expected skip (aligned=false, called=false, err=nil), got aligned=%v called=%v err=%v", aligned, called, err)
		}
	})

	t.Run("no-op when already aligned on exact version", func(t *testing.T) {
		goModPath := filepath.Join(t.TempDir(), "go.mod")
		content := fmt.Sprintf("module example.com/app\n\ngo 1.24\n\nrequire %s %s\n", GongModulePath, targetVer)
		if err := os.WriteFile(goModPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		called := false
		aligned, err := alignGoModWithBuildInfoProvider(goModPath, fakeBI, func(dir, ver string) error {
			called = true
			return nil
		})
		if err != nil || aligned || called {
			t.Fatalf("expected already aligned no-op, got aligned=%v called=%v err=%v", aligned, called, err)
		}
	})

	t.Run("no-op when aligned via vcs.revision suffix", func(t *testing.T) {
		goModPath := filepath.Join(t.TempDir(), "go.mod")
		content := fmt.Sprintf("module example.com/app\n\ngo 1.24\n\nrequire %s %s\n", GongModulePath, targetVer)
		if err := os.WriteFile(goModPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		revBI := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{
				Main: debug.Module{Path: GongModulePath, Version: "(devel)"},
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: "770c32c9ecc3b808855b8c9ed5a11cc9b1037790"},
				},
			}, true
		}
		called := false
		aligned, err := alignGoModWithBuildInfoProvider(goModPath, revBI, func(dir, ver string) error {
			called = true
			return nil
		})
		if err != nil || aligned || called {
			t.Fatalf("expected commit-hash match no-op, got aligned=%v called=%v err=%v", aligned, called, err)
		}
	})

	t.Run("runs go get when version differs", func(t *testing.T) {
		dir := t.TempDir()
		goModPath := filepath.Join(dir, "go.mod")
		content := fmt.Sprintf("module example.com/app\n\ngo 1.24\n\nrequire %s v0.0.0-20261101000000-000000000000\n", GongModulePath)
		if err := os.WriteFile(goModPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		var gotDir, gotVer string
		aligned, err := alignGoModWithBuildInfoProvider(goModPath, fakeBI, func(d, v string) error {
			gotDir = d
			gotVer = v
			return nil
		})
		if err != nil || !aligned {
			t.Fatalf("expected aligned=true err=nil, got aligned=%v err=%v", aligned, err)
		}
		if gotDir != dir || gotVer != targetVer {
			t.Fatalf("got (%q, %q), want (%q, %q)", gotDir, gotVer, dir, targetVer)
		}
	})

	t.Run("runs go get when gong require is missing", func(t *testing.T) {
		dir := t.TempDir()
		goModPath := filepath.Join(dir, "go.mod")
		if err := os.WriteFile(goModPath, []byte("module example.com/app\n\ngo 1.24\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var gotVer string
		aligned, err := alignGoModWithBuildInfoProvider(goModPath, fakeBI, func(d, v string) error {
			gotVer = v
			return nil
		})
		if err != nil || !aligned || gotVer != targetVer {
			t.Fatalf("expected missing require alignment to %q, got aligned=%v ver=%q err=%v", targetVer, aligned, gotVer, err)
		}
	})
}

func writeFakeProxyModuleVersion(t *testing.T, proxyRoot, modPath, version string) {
	t.Helper()
	vDir := filepath.Join(proxyRoot, filepath.FromSlash(modPath), "@v")
	if err := os.MkdirAll(vDir, 0o755); err != nil {
		t.Fatal(err)
	}

	modContent := fmt.Sprintf("module %s\n\ngo 1.24\n", modPath)
	infoContent := fmt.Sprintf(`{"Version":%q}`, version)

	if err := os.WriteFile(filepath.Join(vDir, version+".mod"), []byte(modContent), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vDir, version+".info"), []byte(infoContent), 0o644); err != nil {
		t.Fatal(err)
	}

	zipPath := filepath.Join(vDir, version+".zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	w, err := zw.Create(fmt.Sprintf("%s@%s/go.mod", modPath, version))
	if err != nil {
		zf.Close()
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(modContent)); err != nil {
		zf.Close()
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		zf.Close()
		t.Fatal(err)
	}
	if err := zf.Close(); err != nil {
		t.Fatal(err)
	}

	listPath := filepath.Join(vDir, "list")
	existing, _ := os.ReadFile(listPath)
	if !strings.Contains(string(existing), version) {
		if err := os.WriteFile(listPath, append(existing, []byte(version+"\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func readRequiredGongVersion(t *testing.T, goModPath string) string {
	t.Helper()
	raw, err := os.ReadFile(goModPath)
	if err != nil {
		t.Fatalf("read %s: %v", goModPath, err)
	}
	mf, err := modfile.Parse(goModPath, raw, nil)
	if err != nil {
		t.Fatalf("parse %s: %v", goModPath, err)
	}
	for _, req := range mf.Require {
		if req.Mod.Path == GongModulePath {
			return req.Mod.Version
		}
	}
	return ""
}

func TestEndToEndGongGenerateAlignGoMod(t *testing.T) {
	repoRoot, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}

	tmp := t.TempDir()
	gongBin := filepath.Join(tmp, "bin", "gong")

	buildCmd := exec.Command("go", "build", "-o", gongBin, "./go/cmd/gong")
	buildCmd.Dir = repoRoot
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build gong failed: %v\n%s", err, string(out))
	}

	bi, err := buildinfo.ReadFile(gongBin)
	if err != nil {
		t.Fatalf("buildinfo.ReadFile failed: %v", err)
	}
	expectedVersion, err := ResolveGongVersionFromBuildInfo(bi)
	if err != nil {
		t.Skipf("gong test build does not embed VCS/module version info in this environment: %v", err)
	}

	oldVersion := "v0.0.0-20260101000000-111111111111"
	if oldVersion == expectedVersion {
		oldVersion = "v0.0.0-20250101000000-222222222222"
	}

	proxyDir := filepath.Join(tmp, "proxy")
	modCacheDir := filepath.Join(tmp, "gomodcache")
	t.Cleanup(func() {
		// Module cache files are created read-only by Go; make writable before TempDir removal.
		_ = filepath.Walk(modCacheDir, func(p string, info os.FileInfo, err error) error {
			if err == nil {
				_ = os.Chmod(p, 0o755)
			}
			return nil
		})
	})

	writeFakeProxyModuleVersion(t, proxyDir, GongModulePath, oldVersion)
	writeFakeProxyModuleVersion(t, proxyDir, GongModulePath, expectedVersion)

	projDir := filepath.Join(tmp, "extproj")
	modelsDir := filepath.Join(projDir, "go", "models")
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	goModPath := filepath.Join(projDir, "go.mod")
	initialGoMod := fmt.Sprintf("module example.com/extproj\n\ngo 1.24\n\nrequire %s %s\n", GongModulePath, oldVersion)
	if err := os.WriteFile(goModPath, []byte(initialGoMod), 0o644); err != nil {
		t.Fatal(err)
	}
	modelSrc := "package models\n\ntype Item struct {\n\tName string\n}\n"
	if err := os.WriteFile(filepath.Join(modelsDir, "item.go"), []byte(modelSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	proxyURL := "file://" + filepath.ToSlash(proxyDir)
	baseEnv := append(os.Environ(),
		"GOWORK=off",
		"GOSUMDB=off",
		"GOMODCACHE="+modCacheDir,
	)

	// 1. Without --alignGoMod, go.mod must remain untouched on oldVersion.
	cmdNoAlign := exec.Command(gongBin, "generate", "--skipGoModCommands", "--skipGoBuild")
	cmdNoAlign.Dir = modelsDir
	cmdNoAlign.Env = append(append([]string{}, baseEnv...), "GOPROXY=off")
	if out, err := cmdNoAlign.CombinedOutput(); err != nil {
		t.Fatalf("gong generate without --alignGoMod failed: %v\n%s", err, string(out))
	}
	if got := readRequiredGongVersion(t, goModPath); got != oldVersion {
		t.Fatalf("without --alignGoMod: go.mod version changed to %q, want %q", got, oldVersion)
	}

	// 2. With --alignGoMod, go.mod must be aligned to expectedVersion.
	cmdAlign := exec.Command(gongBin, "generate", "--alignGoMod", "--skipGoModCommands", "--skipGoBuild")
	cmdAlign.Dir = modelsDir
	cmdAlign.Env = append(append([]string{}, baseEnv...), "GOPROXY="+proxyURL)
	if out, err := cmdAlign.CombinedOutput(); err != nil {
		t.Fatalf("gong generate --alignGoMod failed: %v\n%s", err, string(out))
	}
	if got := readRequiredGongVersion(t, goModPath); got != expectedVersion {
		t.Fatalf("after --alignGoMod: got go.mod gong version %q, want %q", got, expectedVersion)
	}

	// 3. Running --alignGoMod again when already aligned must NOT invoke go get (succeeds even with GOPROXY=off).
	cmdAlreadyAligned := exec.Command(gongBin, "generate", "--alignGoMod", "--skipGoModCommands", "--skipGoBuild")
	cmdAlreadyAligned.Dir = modelsDir
	cmdAlreadyAligned.Env = append(append([]string{}, baseEnv...), "GOPROXY=off")
	outAligned, err := cmdAlreadyAligned.CombinedOutput()
	if err != nil {
		t.Fatalf("gong generate --alignGoMod when already aligned failed: %v\n%s", err, string(outAligned))
	}
	if !strings.Contains(string(outAligned), "already aligned") {
		t.Fatalf("expected output to mention 'already aligned', got:\n%s", string(outAligned))
	}
}
