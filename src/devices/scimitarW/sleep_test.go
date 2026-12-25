package scimitarW

import (
	"OpenLinkHub/src/config"
	"OpenLinkHub/src/logger"
	"os"
	"path/filepath"
	"testing"
)

// useTestFolder points the driver at an empty folder with a quiet logger, and
// returns the folder for profiles.
func useTestFolder(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	old, dir := pwd, t.TempDir()
	pwd = dir
	t.Cleanup(func() { pwd = old })

	if err = os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"logFile":"-","logLevel":"silent"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	config.Init()
	logger.Init()
	if err = os.Chdir(wd); err != nil {
		t.Fatal(err)
	}

	folder := filepath.Join(dir, "database", "profiles")
	if err = os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	return folder
}

// A stored 0 means that sleep is off. Only profiles without a sleep time get
// the default.
func TestLoadedSleepMode(t *testing.T) {
	folder := useTestFolder(t)

	for _, test := range []struct {
		json string
		want int
	}{
		{`{"Active": true, "Serial": "TEST"}`, 15},
		{`{"Active": true, "Serial": "TEST", "SleepMode": 0}`, 0},
		{`{"Active": true, "Serial": "TEST", "SleepMode": 30}`, 30},
	} {
		if err := os.WriteFile(filepath.Join(folder, "TEST.json"), []byte(test.json), 0600); err != nil {
			t.Fatal(err)
		}
		d := &Device{Serial: "TEST"}
		d.loadDeviceProfiles()
		if d.DeviceProfile == nil {
			t.Fatalf("%s: profile not loaded", test.json)
		}
		if got := d.DeviceProfile.SleepMode; got != test.want {
			t.Errorf("%s: got %d, want %d", test.json, got, test.want)
		}
	}
}

// Choosing "Off" must survive saving, which also reloads the profile.
func TestSleepOffSurvivesSaving(t *testing.T) {
	useTestFolder(t)
	d := &Device{Serial: "TEST"}
	d.saveDeviceProfile()
	if d.DeviceProfile == nil || d.DeviceProfile.SleepMode != 15 {
		t.Fatalf("a new profile should sleep after 15 minutes: %+v", d.DeviceProfile)
	}
	for _, minutes := range []int{0, 30, 0} {
		d.DeviceProfile.SleepMode = minutes
		d.saveDeviceProfile()
		if got := d.DeviceProfile.SleepMode; got != minutes {
			t.Fatalf("saved %d, loaded %d", minutes, got)
		}
	}
}
