//go:build !wasm

package models

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func findHeadlessChromeExecutable() (string, error) {
	if envBin := strings.TrimSpace(os.Getenv("PHYLLA_CHROME_BIN")); envBin != "" {
		if info, err := os.Stat(envBin); err == nil && !info.IsDir() {
			return envBin, nil
		}
		return "", fmt.Errorf("PHYLLA_CHROME_BIN=%q does not point to a valid executable", envBin)
	}

	candidates := []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
		"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
	}
	for _, cmdName := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(cmdName); err == nil && p != "" {
			candidates = append(candidates, p)
		}
	}

	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}
	return "", errors.New("Google Chrome / Chromium executable not found for HTML-to-PDF conversion (set PHYLLA_CHROME_BIN to override)")
}

// CompileFlowerPotBriefPDF writes the editorial HTML document into workDir and invokes
// headless Chrome (--print-to-pdf) to compile the final PDF bytes.
func CompileFlowerPotBriefPDF(ctx context.Context, plant *PlantAbstract, workDir string, imgs FlowerPotBriefImages) ([]byte, error) {
	htmlContent, _, ok := GenerateFlowerPotBriefHTML(plant, imgs)
	if !ok {
		return nil, errors.New("failed to generate Flower Pot brief HTML from plant geometry")
	}

	chromeBin, err := findHeadlessChromeExecutable()
	if err != nil {
		return nil, err
	}

	htmlPath := filepath.Join(workDir, "flower_pot_brief.html")
	pdfPath := filepath.Join(workDir, "flower_pot_brief.pdf")
	if err := os.WriteFile(htmlPath, []byte(htmlContent), 0o600); err != nil {
		return nil, fmt.Errorf("failed to write brief HTML: %w", err)
	}

	fileURL := "file://" + htmlPath
	cmd := exec.CommandContext(
		ctx,
		chromeBin,
		"--headless=new",
		"--disable-gpu",
		"--no-sandbox",
		"--no-pdf-header-footer",
		"--print-to-pdf="+pdfPath,
		fileURL,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("headless Chrome PDF export failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	pdfBytes, err := os.ReadFile(pdfPath)
	if err != nil || len(pdfBytes) == 0 {
		return nil, fmt.Errorf("failed to read generated brief PDF: %w", err)
	}
	return pdfBytes, nil
}
