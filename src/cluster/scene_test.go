package cluster

import (
	"OpenLinkHub/src/application/lighting"
	"OpenLinkHub/src/common"
	"OpenLinkHub/src/rgb"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func sceneFixture(t *testing.T) *Device {
	t.Helper()
	old := pwd
	pwd = t.TempDir()
	t.Cleanup(func() { pwd = old })
	if err := os.MkdirAll(filepath.Join(pwd, "database/profiles"), 0700); err != nil {
		t.Fatal(err)
	}
	brightness := uint8(70)
	device := &Device{Serial: "cluster", DeviceProfile: &DeviceProfile{RGBProfile: "static", BrightnessSlider: &brightness, OriginalBrightness: 70}, RGBModes: []string{"static", "nebula"}, Rgb: &rgb.RGB{Profiles: map[string]rgb.Profile{
		"static": {Speed: 1, Brightness: 1, StartColor: rgb.Color{Red: 20, Brightness: 1}}, "nebula": {Speed: 1, Brightness: 1},
	}}, Controllers: []*common.ClusterController{{Serial: "hub", LedChannels: 1, WriteColorEx: func([]byte, int) {}}}}
	t.Cleanup(device.Stop)
	return device
}
func sceneCommand(d *Device, profile string, brightness int) lighting.SceneCommand {
	return lighting.SceneCommand{ExpectedRevision: d.sceneLocked().Revision, Profile: profile, Brightness: &brightness}
}
func TestSceneSaveRestoreAndReload(t *testing.T) {
	device := sceneFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	result := device.applyScene(ctx, sceneCommand(device, "nebula", 45))
	if result.Status != "applied" || result.Persistence != "verified" {
		t.Fatalf("%+v", result)
	}
	loaded := &Device{Serial: "cluster"}
	loaded.loadDeviceProfile()
	if loaded.DeviceProfile == nil || loaded.DeviceProfile.RGBProfile != "nebula" || *loaded.DeviceProfile.BrightnessSlider != 45 {
		t.Fatal("saved scene did not survive reload")
	}
	result = device.applyScene(ctx, sceneCommand(device, "static", 70))
	if result.Status != "applied" {
		t.Fatalf("restore: %+v", result)
	}
	loaded.loadDeviceProfile()
	if loaded.DeviceProfile.RGBProfile != "static" || *loaded.DeviceProfile.BrightnessSlider != 70 {
		t.Fatal("restoration did not persist")
	}
}
func TestSceneRejectsStaleInvalidEmptyAndIdentify(t *testing.T) {
	for _, kind := range []string{"stale", "invalid", "empty", "identify", "stopping"} {
		t.Run(kind, func(t *testing.T) {
			device := sceneFixture(t)
			c := sceneCommand(device, "nebula", 40)
			switch kind {
			case "stale":
				b := uint8(55)
				device.DeviceProfile.BrightnessSlider = &b
			case "invalid":
				c.Profile = "not-published"
			case "empty":
				device.Controllers = nil
				c.ExpectedRevision = device.sceneLocked().Revision
			case "identify":
				device.overlayDevice = "hub"
				device.overlayExpiry = time.Now().Add(time.Second)
			case "stopping":
				device.stopping.Store(true)
			}
			result := device.applyScene(context.Background(), c)
			if result.Status == "applied" || device.DeviceProfile.RGBProfile != "static" {
				t.Fatalf("invalid dispatch: %+v", result)
			}
			if _, err := os.Stat(filepath.Join(pwd, "database/profiles/cluster.json")); !os.IsNotExist(err) {
				t.Fatal("rejected command wrote a profile")
			}
		})
	}
}
func TestSceneBlockedRendererDoesNotSaveOrOverlap(t *testing.T) {
	device := sceneFixture(t)
	release, started := make(chan struct{}), make(chan struct{})
	device.renderer.Start(func(context.Context) { close(started); <-release })
	<-started
	defer close(release)
	result := device.applyScene(context.Background(), sceneCommand(device, "nebula", 40))
	if result.Status != "busy" || device.DeviceProfile.RGBProfile != "static" {
		t.Fatalf("%+v", result)
	}
}
func TestSceneStorageFailureIsNotSuccess(t *testing.T) {
	device := sceneFixture(t)
	// A directory at the final profile path reliably fails even under root tests.
	if err := os.Mkdir(filepath.Join(pwd, "database/profiles/cluster.json"), 0700); err != nil {
		t.Fatal(err)
	}
	result := device.applyScene(context.Background(), sceneCommand(device, "nebula", 40))
	if result.Status != "unverified" || device.DeviceProfile.RGBProfile != "static" {
		t.Fatalf("%+v", result)
	}
}
func TestSceneRevisionTracksLegacySettingsLibraryAndMembers(t *testing.T) {
	device := sceneFixture(t)
	before := device.sceneLocked().Revision
	device.DeviceProfile.RGBProfile = "nebula"
	if device.sceneLocked().Revision == before {
		t.Fatal("legacy effect change not reflected")
	}
	before = device.sceneLocked().Revision
	p := device.Rgb.Profiles["static"]
	p.Speed = 2
	device.Rgb.Profiles["static"] = p
	if device.sceneLocked().Revision == before {
		t.Fatal("legacy parameter edit not reflected")
	}
	before = device.sceneLocked().Revision
	device.Controllers = nil
	if device.sceneLocked().Revision == before {
		t.Fatal("membership change not reflected")
	}
}

func TestSceneRejectsDraftAfterLegacyBrightnessWrite(t *testing.T) {
	device := sceneFixture(t)
	command := sceneCommand(device, "nebula", 40)
	if device.ChangeDeviceBrightnessValue(55) != 1 {
		t.Fatal("legacy brightness write failed")
	}
	result := device.applyScene(context.Background(), command)
	if result.Status != "stale-revision" || *device.DeviceProfile.BrightnessSlider != 55 {
		t.Fatalf("legacy settings overwritten: %+v", result)
	}
}

func TestSceneDoesNotWaitForCompetingLifecycleOperation(t *testing.T) {
	device := sceneFixture(t)
	command := sceneCommand(device, "nebula", 40)
	device.lifecycle.Lock()
	defer device.lifecycle.Unlock()
	if _, err := device.scene(); err == nil {
		t.Fatal("read entered an active lifecycle operation")
	}
	if result := device.applyScene(context.Background(), command); result.Status != "busy" {
		t.Fatalf("write entered an active lifecycle operation: %+v", result)
	}
}

// The accepted live scene is Midnight Aurora at 100 %. With the production
// mode list and the shipped RGB library it must be published, applied and
// persisted like any other effect, so acceptance can restore it exactly.
func TestSceneAppliesMidnightAuroraFromProductionLibrary(t *testing.T) {
	device := sceneFixture(t)
	data, err := os.ReadFile("../../database/rgb.json")
	if err != nil {
		t.Fatal(err)
	}
	var library rgb.RGB
	if err := json.Unmarshal(data, &library); err != nil {
		t.Fatal(err)
	}
	device.RGBModes = slices.Clone(clusterRGBModes)
	device.Rgb = &library
	state := device.sceneLocked()
	if !slices.ContainsFunc(state.Effects, func(e lighting.SceneEffect) bool { return e.ID == "midnight-aurora" && e.Name == "Midnight Aurora" }) {
		t.Fatalf("Midnight Aurora not published: %+v", state.Effects)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if result := device.applyScene(ctx, sceneCommand(device, "midnight-aurora", 100)); result.Status != "applied" || result.Persistence != "verified" {
		t.Fatalf("%+v", result)
	}
	loaded := &Device{Serial: "cluster"}
	loaded.loadDeviceProfile()
	if loaded.DeviceProfile == nil || loaded.DeviceProfile.RGBProfile != "midnight-aurora" || *loaded.DeviceProfile.BrightnessSlider != 100 {
		t.Fatal("Midnight Aurora scene did not survive reload")
	}
}

func TestSaveSceneProfileKeepsFileMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cluster.json")
	brightness := uint8(50)
	profile := &DeviceProfile{RGBProfile: "nebula", BrightnessSlider: &brightness, OriginalBrightness: 50}

	if err := saveSceneProfile(path, profile); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0644 {
		t.Fatalf("new profile mode = %v, want 0644", info.Mode().Perm())
	}

	for _, want := range []os.FileMode{0644, 0640} {
		if err := os.Chmod(path, want); err != nil {
			t.Fatal(err)
		}
		if err := saveSceneProfile(path, profile); err != nil {
			t.Fatal(err)
		}
		if info, _ := os.Stat(path); info.Mode().Perm() != want {
			t.Fatalf("mode after save = %v, want %v", info.Mode().Perm(), want)
		}
	}
}
