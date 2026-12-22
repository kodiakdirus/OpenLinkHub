package cluster

import (
	"OpenLinkHub/src/rgb"
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type paletteRecorder struct {
	mu       sync.Mutex
	palettes [][]rgb.Color
}

func (r *paletteRecorder) apply(p []rgb.Color) {
	r.mu.Lock()
	r.palettes = append(r.palettes, p)
	r.mu.Unlock()
}

func (r *paletteRecorder) waitFor(t *testing.T, n int) []rgb.Color {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		r.mu.Lock()
		if len(r.palettes) >= n {
			last := r.palettes[len(r.palettes)-1]
			r.mu.Unlock()
			return last
		}
		r.mu.Unlock()
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("follower did not receive palette %d", n)
	return nil
}

func (r *paletteRecorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.palettes)
}

func newPaletteCluster(effect string) *Device {
	brightness := uint8(50)
	return &Device{
		DeviceProfile: &DeviceProfile{RGBProfile: effect, BrightnessSlider: &brightness},
		Rgb: &rgb.RGB{Profiles: map[string]rgb.Profile{
			"midnight-aurora": {},
			"static":          {StartColor: rgb.Color{Red: 255}},
		}},
	}
}

func TestFollowerReceivesPaletteOnJoin(t *testing.T) {
	d := newPaletteCluster("midnight-aurora")
	rec := &paletteRecorder{}
	d.AddPaletteFollower("keyboard", rec, rec.apply)

	got := rec.waitFor(t, 1)
	want := rgb.EffectPalette("midnight-aurora", rgb.Profile{}, 0.5)
	if paletteSignature(got) != paletteSignature(want) {
		t.Fatal("follower got a different palette than the active effect")
	}
	if !slices.Contains(d.runtimeState().Members, "keyboard") {
		t.Fatal("follower should be listed as a Cluster member")
	}
}

func TestFollowerIsNotifiedOnlyWhenPaletteChanges(t *testing.T) {
	d := newPaletteCluster("midnight-aurora")
	rec := &paletteRecorder{}
	d.AddPaletteFollower("keyboard", rec, rec.apply)
	rec.waitFor(t, 1)

	d.notifyPaletteFollowers() // first notification records the signature
	time.Sleep(50 * time.Millisecond)
	base := rec.count()

	d.notifyPaletteFollowers() // unchanged: no radio write
	time.Sleep(50 * time.Millisecond)
	if rec.count() != base {
		t.Fatal("unchanged palette should not be resent")
	}

	d.DeviceProfile.RGBProfile = "static"
	d.notifyPaletteFollowers()
	got := rec.waitFor(t, base+1)
	if got[0].Red != 255 {
		t.Fatalf("follower should get the static colour, got %+v", got[0])
	}
}

func TestRemovedFollowerLeavesMembership(t *testing.T) {
	d := newPaletteCluster("midnight-aurora")
	a, b := &paletteRecorder{}, &paletteRecorder{}
	d.AddPaletteFollower("keyboard", a, a.apply)
	d.AddPaletteFollower("keyboard", b, b.apply) // another driver, same serial

	d.RemovePaletteFollower("keyboard", a)
	if !slices.Contains(d.runtimeState().Members, "keyboard") {
		t.Fatal("the other driver's follower should keep the membership")
	}
	d.RemovePaletteFollower("keyboard", b)
	if slices.Contains(d.runtimeState().Members, "keyboard") {
		t.Fatal("membership should end with the last follower")
	}
}

func TestIdentifyRejectsPaletteFollower(t *testing.T) {
	d := newPaletteCluster("midnight-aurora")
	rec := &paletteRecorder{}
	d.AddPaletteFollower("keyboard", rec, rec.apply)
	release, started := make(chan struct{}), make(chan struct{})
	defer close(release)
	d.renderer.Start(func(context.Context) { close(started); <-release })
	<-started

	saved := Get()
	t.Cleanup(func() { setForTest(saved) })
	setForTest(d)

	err := RuntimeAdapter{}.Identify(context.Background(), d.runtimeState().Revision, "keyboard", time.Now().Add(time.Second))
	if err == nil || !strings.Contains(err.Error(), "firmware effect") {
		t.Fatalf("want a firmware-effect refusal, got %v", err)
	}
}

// setForTest swaps the package-level Cluster used by the runtime adapter.
func setForTest(cluster *Device) { d = cluster }
