//go:build !wasm

package models

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const phyllaBlenderBootstrapPy = `# -*- coding: utf-8 -*-
import os
import runpy
import bpy

@bpy.app.handlers.persistent
def _phylla_on_render_init(scene, *args):
    sc_name = getattr(scene, "name", "")
    samples = getattr(getattr(scene, "cycles", None), "samples", 0)
    rd = getattr(scene, "render", None)
    rx = getattr(rd, "resolution_x", 0) if rd is not None else 0
    ry = getattr(rd, "resolution_y", 0) if rd is not None else 0
    print(f"[PHYLLA_INIT] scene={sc_name}|samples={samples}|res={rx}x{ry}", flush=True)

@bpy.app.handlers.persistent
def _phylla_on_render_stats(stats, *args):
    print(f"[PHYLLA_STATS] {stats}", flush=True)

@bpy.app.handlers.persistent
def _phylla_on_render_write(scene, *args):
    sc_name = getattr(scene, "name", "")
    out_p = bpy.path.abspath(scene.render.filepath)
    print(f"[PHYLLA_SAVED] scene={sc_name}|path={out_p}", flush=True)

bpy.app.handlers.render_init.append(_phylla_on_render_init)
bpy.app.handlers.render_stats.append(_phylla_on_render_stats)
bpy.app.handlers.render_write.append(_phylla_on_render_write)

script_path = os.environ["PHYLLA_SCENE_SCRIPT"]
runpy.run_path(script_path, run_name="__main__")
`

var (
	sampleRe        = regexp.MustCompile(`Sample\s+(\d+)\s*/\s*(\d+)`)
	remainingRe     = regexp.MustCompile(`Remaining:\s*([0-9:.]+)`)
	memRe           = regexp.MustCompile(`Mem:\s*([0-9.]+[A-Za-z]+)`)
	usingCyclesRe   = regexp.MustCompile(`using Cycles \(([A-Za-z0-9_-]+)\)`)
	blenderBannerRe = regexp.MustCompile(`^(Blender\s+[0-9][^\r\n(]*)`)
)

func findBlenderExecutable() (string, error) {
	if envBin := strings.TrimSpace(os.Getenv("PHYLLA_BLENDER_BIN")); envBin != "" {
		if info, err := os.Stat(envBin); err == nil && !info.IsDir() {
			return envBin, nil
		}
		return "", fmt.Errorf("PHYLLA_BLENDER_BIN=%q does not point to a valid executable", envBin)
	}

	for _, cmdName := range []string{"blender", "Blender"} {
		if p, err := exec.LookPath(cmdName); err == nil && p != "" {
			return p, nil
		}
	}

	candidates := []string{
		"/Applications/Blender.app/Contents/MacOS/Blender",
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, "Applications/Blender.app/Contents/MacOS/Blender"))
	}
	candidates = append(candidates, "/usr/bin/blender", "/usr/local/bin/blender", "/snap/bin/blender")

	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}

	return "", errors.New("Blender executable not found (checked PATH and /Applications/Blender.app/Contents/MacOS/Blender; set PHYLLA_BLENDER_BIN to override)")
}

func scanLinesAndCarriageReturns(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	for i, b := range data {
		if b == '\n' {
			return i + 1, bytes.TrimRight(data[:i], "\r"), nil
		}
		if b == '\r' {
			if i+1 < len(data) && data[i+1] == '\n' {
				return i + 2, data[:i], nil
			}
			if !atEOF && i+1 == len(data) {
				// Wait for one more byte in case \r\n straddles buffer boundary
				return 0, nil, nil
			}
			return i + 1, data[:i], nil
		}
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func (stager *Stager) launchHeadlessBlenderJob(jobID uint64, kind RaytraceSceneKind, pyScript string, expectedScenes int) {
	sess := stager.ensureRaytraceSession()

	blenderBin, err := findBlenderExecutable()
	if err != nil {
		sess.mu.Lock()
		if sess.activeJobID == jobID {
			sess.status = raytraceStatusError
			sess.finishedAt = time.Now()
			sess.phaseText = "Blender executable not found"
			sess.errorMessage = err.Error()
		}
		sess.mu.Unlock()
		stager.refreshRaytraceStagesOnly()
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	sess.mu.Lock()
	if sess.activeJobID != jobID || sess.status != raytraceStatusRunning {
		sess.mu.Unlock()
		cancel()
		return
	}
	sess.cancelFn = cancel
	sess.mu.Unlock()

	go func() {
		defer cancel()

		tmpDir, err := os.MkdirTemp("", "phylla-cycles-*")
		if err != nil {
			stager.failRaytraceJob(jobID, "Failed to create temporary render directory", err.Error())
			return
		}
		defer os.RemoveAll(tmpDir)

		scenePath := filepath.Join(tmpDir, "phylla_scene.py")
		if err := os.WriteFile(scenePath, []byte(pyScript), 0o600); err != nil {
			stager.failRaytraceJob(jobID, "Failed to write Blender Python script", err.Error())
			return
		}

		bootstrapPath := filepath.Join(tmpDir, "_phylla_bootstrap.py")
		if err := os.WriteFile(bootstrapPath, []byte(phyllaBlenderBootstrapPy), 0o600); err != nil {
			stager.failRaytraceJob(jobID, "Failed to write Blender progress bootstrap", err.Error())
			return
		}

		cmd := exec.CommandContext(ctx, blenderBin, "--background", "--factory-startup", "--python", bootstrapPath)
		cmd.Dir = tmpDir
		cmd.Env = append(
			os.Environ(),
			"PHYLLA_OUT_DIR="+tmpDir,
			"PHYLLA_SCENE_SCRIPT="+scenePath,
			"PYTHONUNBUFFERED=1",
		)

		pipeReader, pipeWriter, err := os.Pipe()
		if err != nil {
			stager.failRaytraceJob(jobID, "Failed to open Blender output pipe", err.Error())
			return
		}
		cmd.Stdout = pipeWriter
		cmd.Stderr = pipeWriter

		if err := cmd.Start(); err != nil {
			_ = pipeWriter.Close()
			_ = pipeReader.Close()
			stager.failRaytraceJob(jobID, "Failed to start headless Blender", err.Error())
			return
		}
		_ = pipeWriter.Close()

		// Background 1s ticker so Elapsed time updates smoothly during quiet mesh-building / kernel phases
		tickerDone := make(chan struct{})
		go func() {
			ticker := time.NewTicker(1 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-tickerDone:
					return
				case <-ctx.Done():
					return
				case <-ticker.C:
					sess.mu.Lock()
					stillRunning := (sess.activeJobID == jobID && sess.status == raytraceStatusRunning)
					sess.mu.Unlock()
					if !stillRunning {
						return
					}
					stager.ux_raytraced_render()
				}
			}
		}()

		var lastUIRefresh time.Time
		savedPaths := make(map[string]bool)

		scanner := bufio.NewScanner(pipeReader)
		scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
		scanner.Split(scanLinesAndCarriageReturns)

		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}

			forceRefresh := stager.handleBlenderOutputLine(jobID, line, expectedScenes, savedPaths)
			now := time.Now()
			if forceRefresh {
				lastUIRefresh = now
				stager.refreshRaytraceStagesOnly()
			} else if now.Sub(lastUIRefresh) >= 250*time.Millisecond {
				lastUIRefresh = now
				stager.ux_raytraced_render()
			}
		}

		_ = pipeReader.Close()
		waitErr := cmd.Wait()
		close(tickerDone)

		// Fallback scan in tmpDir for any PNG written without triggering render_write
		if entries, readErr := os.ReadDir(tmpDir); readErr == nil {
			for _, ent := range entries {
				if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".png") {
					continue
				}
				fullP := filepath.Join(tmpDir, ent.Name())
				if !savedPaths[fullP] {
					if raw, rErr := os.ReadFile(fullP); rErr == nil && len(raw) > 0 {
						savedPaths[fullP] = true
						sess.mu.Lock()
						if sess.activeJobID == jobID {
							idx := len(sess.images)
							sess.images = append(sess.images, encodePNGForSession(idx, "", fullP, raw))
						}
						sess.mu.Unlock()
					}
				}
			}
		}

		sess.mu.Lock()
		if sess.activeJobID != jobID {
			sess.mu.Unlock()
			return
		}
		sess.cancelFn = nil
		sess.finishedAt = time.Now()

		if sess.status == raytraceStatusCancelled || ctx.Err() != nil {
			sess.status = raytraceStatusCancelled
			sess.phaseText = "Render cancelled by user"
		} else if waitErr != nil {
			sess.status = raytraceStatusError
			sess.phaseText = "Headless Blender exited with an error"
			sess.errorMessage = waitErr.Error()
		} else if len(sess.images) == 0 {
			sess.status = raytraceStatusError
			sess.phaseText = "Blender exited without producing a PNG image"
			sess.errorMessage = "No PNG file was written during headless execution."
		} else if kind == RaytraceSceneFlowerPotBrief {
			plantForBrief := sess.subjectPlant
			imgs := FlowerPotBriefImages{}
			for _, img := range sess.images {
				switch strings.ToLower(filepath.Base(img.fileName)) {
				case "01_mediterranean_garden.png":
					imgs.GardenHeroPNG = img.rawBytes
				case "02_empty_pot_high_angle.png":
					imgs.EmptyHighAnglePNG = img.rawBytes
				case "03_empty_pot_perspective.png":
					imgs.EmptyPerspectivePNG = img.rawBytes
				case "04_empty_pot_top.png":
					imgs.EmptyTopPNG = img.rawBytes
				case "05_empty_pot_bottom.png":
					imgs.EmptyBottomPNG = img.rawBytes
				case "06_empty_nested_shipping.png":
					imgs.EmptyNestedShippingPNG = img.rawBytes
				}
			}
			sess.phaseText = "Compiling 2D projections & editorial PDF brief..."
			sess.progressPct = 96.0
			sess.mu.Unlock()
			stager.refreshRaytraceStagesOnly()

			pdfBytes, pdfErr := CompileFlowerPotBriefPDF(ctx, plantForBrief, tmpDir, imgs)

			sess.mu.Lock()
			if sess.activeJobID != jobID {
				sess.mu.Unlock()
				return
			}
			sess.finishedAt = time.Now()
			if pdfErr != nil {
				sess.status = raytraceStatusError
				sess.phaseText = "Failed to compile Editor Brief PDF"
				sess.errorMessage = pdfErr.Error()
			} else {
				slug := "flower-pot"
				if plantForBrief != nil && strings.TrimSpace(plantForBrief.Name) != "" {
					slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(plantForBrief.Name), " ", "-"))
				}
				sess.pdfFileName = "phylla-" + slug + "-editor-brief.pdf"
				sess.pdfBase64 = base64.StdEncoding.EncodeToString(pdfBytes)
				sess.status = raytraceStatusCompleted
				sess.progressPct = 100.0
				sess.remainingETA = ""

				// Automatically save a copy into ~/Downloads so it is immediately available
				savedPathNote := ""
				if homeDir, hErr := os.UserHomeDir(); hErr == nil && homeDir != "" {
					dlDir := filepath.Join(homeDir, "Downloads")
					if info, sErr := os.Stat(dlDir); sErr == nil && info.IsDir() {
						dlFile := filepath.Join(dlDir, time.Now().Format("20060102 1504 ")+sess.pdfFileName)
						if wErr := os.WriteFile(dlFile, pdfBytes, 0o644); wErr == nil {
							savedPathNote = " — saved to " + dlFile
						}
					}
				}
				sess.phaseText = fmt.Sprintf("Editor Brief PDF ready (%d KB, %d views)%s", len(pdfBytes)/1024, len(sess.images), savedPathNote)
			}
		} else {
			sess.status = raytraceStatusCompleted
			sess.progressPct = 100.0
			sess.remainingETA = ""
			if len(sess.images) == 1 {
				sess.phaseText = "Rendered 1 raytraced image"
			} else {
				sess.phaseText = fmt.Sprintf("Rendered %d raytraced images", len(sess.images))
			}
		}
		sess.mu.Unlock()

		stager.refreshRaytraceStagesOnly()
	}()
}

func (stager *Stager) failRaytraceJob(jobID uint64, phase, errMsg string) {
	sess := stager.ensureRaytraceSession()
	sess.mu.Lock()
	if sess.activeJobID == jobID {
		sess.cancelFn = nil
		sess.status = raytraceStatusError
		sess.finishedAt = time.Now()
		sess.phaseText = phase
		sess.errorMessage = errMsg
	}
	sess.mu.Unlock()
	stager.refreshRaytraceStagesOnly()
}

func parseKeyValuesPipe(payload string) map[string]string {
	out := make(map[string]string)
	for _, part := range strings.Split(payload, "|") {
		if eq := strings.IndexByte(part, '='); eq > 0 {
			out[strings.TrimSpace(part[:eq])] = strings.TrimSpace(part[eq+1:])
		}
	}
	return out
}

func (stager *Stager) handleBlenderOutputLine(
	jobID uint64,
	line string,
	expectedScenes int,
	savedPaths map[string]bool,
) (forceImmediateUI bool) {
	sess := stager.ensureRaytraceSession()

	if strings.HasPrefix(line, "[PHYLLA_SAVED]") {
		kv := parseKeyValuesPipe(strings.TrimSpace(strings.TrimPrefix(line, "[PHYLLA_SAVED]")))
		outPath := kv["path"]
		scName := kv["scene"]
		if outPath != "" && !savedPaths[outPath] {
			if raw, err := os.ReadFile(outPath); err == nil && len(raw) > 0 {
				savedPaths[outPath] = true
				sess.mu.Lock()
				if sess.activeJobID == jobID {
					idx := len(sess.images)
					sess.images = append(sess.images, encodePNGForSession(idx, scName, outPath, raw))
					nScenes := max(sess.totalScenes, 1)
					donePct := 8.0 + 92.0*float64(len(sess.images))/float64(nScenes)
					if donePct > sess.progressPct {
						sess.progressPct = math.Min(donePct, 99.0)
					}
					sess.phaseText = fmt.Sprintf("Saved %s", filepath.Base(outPath))
				}
				sess.mu.Unlock()
				return true
			}
		}
		return false
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.activeJobID != jobID || sess.status != raytraceStatusRunning {
		return false
	}

	if strings.HasPrefix(line, "[PHYLLA_INIT]") {
		kv := parseKeyValuesPipe(strings.TrimSpace(strings.TrimPrefix(line, "[PHYLLA_INIT]")))
		sess.currentSceneIdx++
		if sess.currentSceneIdx > sess.totalScenes {
			sess.totalScenes = sess.currentSceneIdx
		}
		sess.currentSceneName = kv["scene"]
		if sVal, err := strconv.Atoi(kv["samples"]); err == nil && sVal > 0 {
			sess.totalSamples = sVal
		}
		sess.currentSample = 0
		if res := kv["res"]; res != "" && res != "0x0" {
			sess.currentResolution = res
		}
		basePct := 8.0 + 90.0*float64(sess.currentSceneIdx-1)/float64(max(expectedScenes, 1))
		if basePct > sess.progressPct {
			sess.progressPct = basePct
		}
		if sess.currentSceneName != "" {
			sess.phaseText = "Initializing Cycles for " + sess.currentSceneName + "…"
		} else {
			sess.phaseText = "Initializing Cycles render…"
		}
		return true
	}

	if strings.HasPrefix(line, "[PHYLLA_STATS]") {
		stats := strings.TrimSpace(strings.TrimPrefix(line, "[PHYLLA_STATS]"))
		if m := memRe.FindStringSubmatch(stats); len(m) == 2 {
			sess.memUsage = m[1]
		}
		if m := remainingRe.FindStringSubmatch(stats); len(m) == 2 {
			sess.remainingETA = m[1]
		}
		if m := sampleRe.FindStringSubmatch(stats); len(m) == 3 {
			curS, _ := strconv.Atoi(m[1])
			totS, _ := strconv.Atoi(m[2])
			if totS > 0 {
				sess.currentSample = curS
				sess.totalSamples = totS
				sceneIdx0 := max(sess.currentSceneIdx-1, 0)
				nScenes := max(sess.totalScenes, max(expectedScenes, 1))
				sceneSpan := 90.0 / float64(nScenes)
				sampleFrac := math.Max(0.0, math.Min(1.0, float64(curS)/float64(totS)))
				pct := 8.0 + float64(sceneIdx0)*sceneSpan + (0.08+0.88*sampleFrac)*sceneSpan
				if pct > sess.progressPct {
					sess.progressPct = math.Min(pct, 99.0)
				}
				if sess.currentSceneName != "" && nScenes > 1 {
					sess.phaseText = fmt.Sprintf("Path tracing %s", sess.currentSceneName)
				} else {
					sess.phaseText = "Path tracing with Cycles…"
				}
			}
			return false
		}

		// Extract human-readable last segment from Cycles status line
		parts := strings.Split(stats, "|")
		tail := strings.TrimSpace(parts[len(parts)-1])
		if tail != "" && !strings.HasPrefix(tail, "Time:") && !strings.HasPrefix(tail, "Mem:") {
			sess.phaseText = tail
			if strings.Contains(tail, "Loading render kernels") || strings.Contains(tail, "Building BVH") {
				if sess.progressPct < 8.0 {
					sess.progressPct = 8.0
				}
			} else if strings.Contains(tail, "Denoising") || strings.Contains(tail, "denoising") {
				sess.remainingETA = ""
			}
		}
		return false
	}

	sess.appendLogLineLocked(line)

	if m := blenderBannerRe.FindStringSubmatch(line); len(m) == 2 {
		sess.blenderVersion = strings.TrimSpace(m[1])
	}
	if m := usingCyclesRe.FindStringSubmatch(line); len(m) == 2 {
		sess.computeDevice = strings.TrimSpace(m[1])
		if sess.progressPct < 6.0 {
			sess.progressPct = 6.0
		}
		sess.phaseText = "Scene geometry built — starting Cycles (" + sess.computeDevice + ")…"
		return true
	}

	return false
}
