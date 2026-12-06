//go:build js && wasm

package models

import "time"

func (stager *Stager) launchHeadlessBlenderJob(jobID uint64, _ RaytraceSceneKind, _ string, _ int) {
	sess := stager.ensureRaytraceSession()
	sess.mu.Lock()
	if sess.activeJobID == jobID {
		sess.cancelFn = nil
		sess.status = raytraceStatusError
		sess.finishedAt = time.Now()
		sess.phaseText = "Headless Blender requires local desktop mode"
		sess.errorMessage = "Autonomous headless Blender execution is only available when running the native Phylla Go server locally (not inside browser WASM). Use the Blender (.py) export button in the tree menu instead."
	}
	sess.mu.Unlock()
	stager.refreshRaytraceStagesOnly()
}
