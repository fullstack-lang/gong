package cmd

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"

	"golang.org/x/mod/modfile"
)

const GongModulePath = "github.com/fullstack-lang/gong"

// FindNearestGoModFile walks up from startDir until it finds a go.mod file.
func FindNearestGoModFile(startDir string) (string, error) {
	curr, err := filepath.Abs(startDir)
	if err != nil {
		return "", err
	}
	if fi, errStat := os.Stat(curr); errStat == nil && !fi.IsDir() {
		curr = filepath.Dir(curr)
	}
	for {
		candidate := filepath.Join(curr, "go.mod")
		if fi, errStat := os.Stat(candidate); errStat == nil && !fi.IsDir() {
			return candidate, nil
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}
	return "", os.ErrNotExist
}

// ResolveGongVersionFromBuildInfo extracts the target module version (or VCS commit hash)
// of github.com/fullstack-lang/gong from the running binary's debug.BuildInfo.
// Any "+dirty" suffix from local uncommitted builds is stripped so the version is valid for "go get".
func ResolveGongVersionFromBuildInfo(bi *debug.BuildInfo) (string, error) {
	if bi == nil {
		return "", fmt.Errorf("binary build info is unavailable")
	}

	if bi.Main.Path == GongModulePath {
		if bi.Main.Replace != nil && bi.Main.Replace.Path == GongModulePath {
			if rv := cleanBuildInfoVersion(bi.Main.Replace.Version); rv != "" {
				return rv, nil
			}
		}
		if v := cleanBuildInfoVersion(bi.Main.Version); v != "" {
			return v, nil
		}
	}

	for _, dep := range bi.Deps {
		if dep == nil || dep.Path != GongModulePath {
			continue
		}
		if dep.Replace != nil && dep.Replace.Path == GongModulePath {
			if rv := cleanBuildInfoVersion(dep.Replace.Version); rv != "" {
				return rv, nil
			}
		}
		if v := cleanBuildInfoVersion(dep.Version); v != "" {
			return v, nil
		}
	}

	if bi.Main.Path == GongModulePath || bi.Main.Path == "" {
		for _, setting := range bi.Settings {
			if setting.Key == "vcs.revision" && strings.TrimSpace(setting.Value) != "" {
				return strings.TrimSpace(setting.Value), nil
			}
		}
	}

	return "", fmt.Errorf("cannot determine %s version from binary build info (main=%s@%s)",
		GongModulePath, bi.Main.Path, bi.Main.Version)
}

func cleanBuildInfoVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimSuffix(v, "+dirty")
	if v == "" || v == "(devel)" {
		return ""
	}
	return v
}

func isGongVersionAligned(currentReqVersion, targetVersion string) bool {
	if currentReqVersion == "" || targetVersion == "" {
		return false
	}
	if currentReqVersion == targetVersion {
		return true
	}
	// If targetVersion came from vcs.revision (raw hex commit hash), match the 12-char pseudo-version suffix.
	if !strings.HasPrefix(targetVersion, "v") && len(targetVersion) >= 12 && isHexString(targetVersion) {
		shortRev := strings.ToLower(targetVersion[:12])
		if strings.HasSuffix(strings.ToLower(currentReqVersion), "-"+shortRev) {
			return true
		}
	}
	return false
}

func isHexString(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return len(s) > 0
}

// AlignGoModOnGongVersion checks whether goModFilePath requires the same version of
// github.com/fullstack-lang/gong as the running gong binary, and runs "go get" to align it if not.
func AlignGoModOnGongVersion(goModFilePath string) error {
	_, err := alignGoModWithBuildInfoProvider(goModFilePath, debug.ReadBuildInfo, runGoGetGongVersion)
	return err
}

func alignGoModWithBuildInfoProvider(
	goModFilePath string,
	readBuildInfo func() (*debug.BuildInfo, bool),
	runGoGet func(goModDir, targetVersion string) error,
) (bool, error) {
	buf, err := os.ReadFile(goModFilePath)
	if err != nil {
		return false, fmt.Errorf("reading %s: %w", goModFilePath, err)
	}
	modFile, err := modfile.Parse(goModFilePath, buf, nil)
	if err != nil {
		return false, fmt.Errorf("parsing %s: %w", goModFilePath, err)
	}

	// Skip if the target module is github.com/fullstack-lang/gong itself.
	if modFile.Module != nil && modFile.Module.Mod.Path == GongModulePath {
		log.Printf("Target module is %s itself, skipping go.mod alignment", GongModulePath)
		return false, nil
	}

	// Skip if go.mod has a replace directive for github.com/fullstack-lang/gong.
	for _, rep := range modFile.Replace {
		if rep != nil && rep.Old.Path == GongModulePath {
			log.Printf("go.mod has a replace directive for %s, skipping go.mod alignment", GongModulePath)
			return false, nil
		}
	}

	bi, ok := readBuildInfo()
	if !ok || bi == nil {
		return false, fmt.Errorf("unable to read gong binary build info")
	}
	targetVersion, err := ResolveGongVersionFromBuildInfo(bi)
	if err != nil {
		return false, err
	}

	var currentVersion string
	matchCount := 0
	for _, req := range modFile.Require {
		if req != nil && req.Mod.Path == GongModulePath {
			currentVersion = req.Mod.Version
			matchCount++
		}
	}

	if matchCount == 1 && isGongVersionAligned(currentVersion, targetVersion) {
		log.Printf("go.mod %s dependency is already aligned on %s", GongModulePath, currentVersion)
		return false, nil
	}

	goModDir := filepath.Dir(goModFilePath)
	if matchCount > 0 {
		log.Printf("Aligning %s in %s from %s to %s", GongModulePath, goModFilePath, currentVersion, targetVersion)
	} else {
		log.Printf("Aligning %s in %s to %s", GongModulePath, goModFilePath, targetVersion)
	}

	if err := runGoGet(goModDir, targetVersion); err != nil {
		return false, err
	}
	return true, nil
}

func runGoGetGongVersion(goModDir string, targetVersion string) error {
	cmd := exec.Command("go", "get", fmt.Sprintf("%s@%s", GongModulePath, targetVersion))
	cmd.Dir = goModDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Printf("Running %s in directory %s and waiting for it to finish...\n", cmd.String(), cmd.Dir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed aligning %s to %s in %s: %w", GongModulePath, targetVersion, goModDir, err)
	}
	return nil
}
