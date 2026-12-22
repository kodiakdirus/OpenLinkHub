package cluster

import (
	"OpenLinkHub/src/application/lighting"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"
)

type SceneAdapter struct{}

func (SceneAdapter) Scene() (lighting.SceneState, error) {
	if Get() == nil {
		return lighting.SceneState{}, errors.New("Cluster is unavailable")
	}
	return Get().scene()
}
func (SceneAdapter) ApplyScene(ctx context.Context, c lighting.SceneCommand) lighting.SceneResult {
	if Get() == nil {
		return lighting.SceneResult{Status: "unavailable", Message: "Cluster is unavailable.", Persistence: "unchanged"}
	}
	return Get().applyScene(ctx, c)
}
func (d *Device) scene() (lighting.SceneState, error) {
	if !d.lifecycle.TryLock() {
		return lighting.SceneState{}, errors.New("A Cluster operation is still running")
	}
	defer d.lifecycle.Unlock()
	return d.sceneLocked(), nil
}
func (d *Device) sceneLocked() lighting.SceneState {
	state := lighting.SceneState{Effects: []lighting.SceneEffect{}, Members: []string{}, Operations: []string{}, Renderer: d.renderer.State()}
	if d.DeviceProfile != nil {
		state.Profile = d.DeviceProfile.RGBProfile
		if d.DeviceProfile.BrightnessSlider != nil {
			state.Brightness = int(*d.DeviceProfile.BrightnessSlider)
		}
	}
	if d.Rgb != nil {
		for _, id := range d.RGBModes {
			if p, ok := d.Rgb.Profiles[id]; ok {
				name := p.ProfileName
				if name == "" {
					name = id
				}
				state.Effects = append(state.Effects, lighting.SceneEffect{ID: id, Name: name})
			}
		}
	}
	sort.Slice(state.Effects, func(i, j int) bool { return state.Effects[i].ID < state.Effects[j].ID })
	d.mutex.RLock()
	for _, c := range d.Controllers {
		if c != nil && c.WriteColorEx != nil && c.LedChannels > 0 && !slices.Contains(state.Members, c.Serial) {
			state.Members = append(state.Members, c.Serial)
		}
	}
	d.mutex.RUnlock()
	for _, serial := range d.followerSerials() {
		if !slices.Contains(state.Members, serial) {
			state.Members = append(state.Members, serial)
		}
	}
	sort.Strings(state.Members)
	if !d.stopping.Load() && d.DeviceProfile != nil && d.DeviceProfile.BrightnessSlider != nil && len(state.Effects) > 0 && len(state.Members) > 0 {
		state.Operations = []string{"apply-scene"}
	}
	// Include the definitions, not only IDs: legacy edits must invalidate drafts.
	data, _ := json.Marshal([]any{state.Profile, state.Brightness, state.Effects, state.Members, d.Rgb, d.DeviceProfile})
	digest := sha256.Sum256(data)
	state.Revision = binary.BigEndian.Uint64(digest[:8]) >> 11
	if state.Revision == 0 {
		state.Revision = 1
	}
	return state
}
func (d *Device) applyScene(ctx context.Context, c lighting.SceneCommand) lighting.SceneResult {
	result := lighting.SceneResult{Status: "busy", Message: "A Cluster operation is still running.", Persistence: "unchanged"}
	if !d.lifecycle.TryLock() {
		return result
	}
	defer d.lifecycle.Unlock()
	finish := func(status, message, persistence string) lighting.SceneResult {
		state := d.sceneLocked()
		return lighting.SceneResult{Status: status, Message: message, Persistence: persistence, State: &state}
	}
	state := d.sceneLocked()
	if ctx.Err() != nil {
		return finish("timeout", "Command expired before applying.", "unchanged")
	}
	if c.ExpectedRevision != state.Revision {
		return finish("stale-revision", "Cluster settings changed. Revert to the current settings before applying.", "unchanged")
	}
	if !slices.Contains(state.Operations, "apply-scene") {
		return finish("unavailable", "Connect a Cluster member before applying a scene.", "unchanged")
	}
	if c.Brightness == nil || *c.Brightness < 0 || *c.Brightness > 100 || !slices.ContainsFunc(state.Effects, func(e lighting.SceneEffect) bool { return e.ID == c.Profile }) {
		return finish("invalid", "Choose a published Cluster effect and brightness from 0 to 100.", "unchanged")
	}
	d.overlayMu.Lock()
	identified := d.overlayDevice != "" && time.Now().Before(d.overlayExpiry)
	d.overlayMu.Unlock()
	if identified {
		return finish("busy", "End identification before changing the Cluster scene.", "unchanged")
	}
	if err := d.stopRenderer(); err != nil {
		return finish("busy", "Renderer still has an unfinished writer. Settings were not changed.", "unchanged")
	}
	restart := true
	defer func() {
		if restart {
			d.setDeviceColor()
		}
	}()
	if ctx.Err() != nil {
		return finish("timeout", "Command expired before saving. Settings were not changed.", "unchanged")
	}
	before := *d.DeviceProfile
	next := before
	brightness := uint8(*c.Brightness)
	next.RGBProfile = c.Profile
	next.BrightnessSlider = &brightness
	path := filepath.Join(pwd, "database", "profiles", d.Serial+".json")
	if err := saveSceneProfile(path, &next); err != nil {
		// No other scene writer can enter while lifecycle is held. Restore the whole
		// prior profile even when a directory sync failed after the rename.
		if restore := saveSceneProfile(path, &before); restore != nil {
			return finish("unverified", "Could not verify saving or restoring the scene. Check service storage before retrying.", "unverified")
		}
		return finish("failed-restored", "Saving failed; the previous saved scene was restored.", "restored")
	}
	d.DeviceProfile = &next
	d.setDeviceColor()
	restart = false
	// A completed frame is a renderer observation, not proof of physical LEDs.
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for d.renderer.State() != "running" {
		select {
		case <-ctx.Done():
			return finish("saved-unverified", "Scene saved, but the renderer did not verify. Refresh status before another change.", "verified")
		case <-ticker.C:
		}
	}
	return finish("applied", "Scene saved and renderer running. Physical output is not independently measured.", "verified")
}

// Persist both fields together, sync before rename, then verify a fresh read.
func saveSceneProfile(path string, profile *DeviceProfile) error {
	data, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".cluster-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	// CreateTemp makes the file 0600; keep the profile's existing mode so an
	// atomic replace does not hide it from other local readers.
	mode := os.FileMode(0644)
	if info, statErr := os.Stat(path); statErr == nil {
		mode = info.Mode().Perm()
	}
	if err = f.Chmod(mode); err != nil {
		f.Close()
		return err
	}
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	folder, err := os.Open(dir)
	if err != nil {
		return err
	}
	err = folder.Sync()
	folder.Close()
	if err != nil {
		return err
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var check DeviceProfile
	if err = json.Unmarshal(saved, &check); err != nil {
		return err
	}
	if check.RGBProfile != profile.RGBProfile || check.BrightnessSlider == nil || profile.BrightnessSlider == nil || *check.BrightnessSlider != *profile.BrightnessSlider || check.OriginalBrightness != profile.OriginalBrightness {
		return errors.New("Saved scene did not verify")
	}
	return nil
}
