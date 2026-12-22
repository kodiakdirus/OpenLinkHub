package cluster

import (
	"OpenLinkHub/src/rgb"
	"fmt"
	"strings"
	"sync"
)

// paletteFollower is a Cluster member that cannot take per-frame colour data,
// such as a keyboard reached through a wireless receiver that only accepts
// firmware effects. Instead of frames it receives the active effect's colour
// stops whenever the Cluster effect, its colours or its brightness change.
type paletteFollower struct {
	serial string
	owner  any
	apply  func([]rgb.Color)

	mu      sync.Mutex // guards pending
	pending []rgb.Color
	applyMu sync.Mutex // one apply at a time, newest palette wins
}

// push queues a palette and applies the newest queued palette in the
// background. Rapid changes coalesce instead of queuing radio writes.
func (f *paletteFollower) push(palette []rgb.Color) {
	f.mu.Lock()
	f.pending = palette
	f.mu.Unlock()

	go func() {
		f.applyMu.Lock()
		defer f.applyMu.Unlock()

		f.mu.Lock()
		next := f.pending
		f.pending = nil
		f.mu.Unlock()

		if next != nil {
			f.apply(next)
		}
	}()
}

// AddPaletteFollower registers a member that follows the Cluster's colours
// rather than its frames, and sends it the current palette. A registration
// from the same serial and owner replaces the previous one.
func (d *Device) AddPaletteFollower(serial string, owner any, apply func([]rgb.Color)) {
	if apply == nil {
		return
	}

	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if d.stopping.Load() {
		return
	}

	follower := &paletteFollower{serial: serial, owner: owner, apply: apply}
	d.followersMu.Lock()
	replaced := false
	for i, f := range d.followers {
		if f.serial == serial && f.owner == owner {
			d.followers[i] = follower
			replaced = true
			break
		}
	}
	if !replaced {
		d.followers = append(d.followers, follower)
	}
	d.followersMu.Unlock()

	d.updateRuntimeState()
	if palette := d.ActivePalette(); palette != nil {
		follower.push(palette)
	}
}

// RemovePaletteFollower removes the follower registered by owner under serial.
// A nil owner removes every follower for serial.
func (d *Device) RemovePaletteFollower(serial string, owner any) {
	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if d.stopping.Load() {
		return
	}

	d.followersMu.Lock()
	kept := d.followers[:0]
	for _, f := range d.followers {
		if f.serial == serial && (owner == nil || f.owner == owner) {
			continue
		}
		kept = append(kept, f)
	}
	clear(d.followers[len(kept):])
	d.followers = kept
	d.followersMu.Unlock()

	d.updateRuntimeState()
}

// ActivePalette returns the colour stops of the Cluster's current effect at
// the current brightness, or nil when no effect is configured.
func (d *Device) ActivePalette() []rgb.Color {
	if d.DeviceProfile == nil {
		return nil
	}
	profile := d.GetRgbProfile(d.DeviceProfile.RGBProfile)
	if profile == nil {
		return nil
	}
	brightness := 1.0
	if d.DeviceProfile.BrightnessSlider != nil {
		brightness = rgb.GetBrightnessValueFloat(*d.DeviceProfile.BrightnessSlider)
	}
	return rgb.EffectPalette(d.DeviceProfile.RGBProfile, *profile, brightness)
}

// notifyPaletteFollowers sends the current palette to every follower when it
// differs from the last one sent.
func (d *Device) notifyPaletteFollowers() {
	palette := d.ActivePalette()
	if palette == nil {
		return
	}

	signature := paletteSignature(palette)
	d.followersMu.Lock()
	if signature == d.lastPalette {
		d.followersMu.Unlock()
		return
	}
	d.lastPalette = signature
	followers := append([]*paletteFollower(nil), d.followers...)
	d.followersMu.Unlock()

	for _, f := range followers {
		f.push(palette)
	}
}

// isPaletteFollower reports whether serial is served only as a follower.
func (d *Device) isPaletteFollower(serial string) bool {
	d.followersMu.Lock()
	defer d.followersMu.Unlock()
	for _, f := range d.followers {
		if f.serial == serial {
			return true
		}
	}
	return false
}

// followerSerials lists follower serials for runtime membership.
func (d *Device) followerSerials() []string {
	d.followersMu.Lock()
	defer d.followersMu.Unlock()
	serials := make([]string, 0, len(d.followers))
	for _, f := range d.followers {
		serials = append(serials, f.serial)
	}
	return serials
}

func paletteSignature(palette []rgb.Color) string {
	var b strings.Builder
	for _, c := range palette {
		fmt.Fprintf(&b, "%.0f,%.0f,%.0f,%.3f,%.3f;", c.Red, c.Green, c.Blue, c.Brightness, c.Position)
	}
	return b.String()
}
