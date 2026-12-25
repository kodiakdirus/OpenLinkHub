package cluster

import (
	"OpenLinkHub/src/rgb"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Every effect must follow the brightness, whatever moment it is drawn at.
func TestEveryEffectFollowsBrightness(t *testing.T) {
	data, err := os.ReadFile("../../database/rgb.json")
	if err != nil {
		t.Fatal(err)
	}
	var library rgb.RGB
	if err = json.Unmarshal(data, &library); err != nil {
		t.Fatal(err)
	}
	// Two different full colours, so that no effect falls back to random ones.
	for _, name := range []string{"sequential", "rain"} {
		profile := library.Profiles[name]
		profile.StartColor = rgb.Color{Red: 255, Brightness: 1}
		profile.EndColor = rgb.Color{Blue: 255, Brightness: 1}
		library.Profiles[name] = profile
	}

	const channels = 24
	for _, name := range clusterRGBModes {
		t.Run(name, func(t *testing.T) {
			if _, ok := library.Profiles[name]; !ok {
				t.Fatal("no default profile")
			}
			brightest := func(percent uint8) (highest byte) {
				d := &Device{
					DeviceProfile: &DeviceProfile{RGBProfile: name, BrightnessSlider: &percent},
					Rgb:           &library,
					CpuTemp:       50,
					GpuTemp:       50,
				}
				active := rgb.Exit()
				active.RGBStartColor = rgb.GenerateRandomColor(1)
				active.RGBEndColor = rgb.GenerateRandomColor(1)
				for step := range 40 {
					start := time.Now().Add(-time.Duration(step) * 270 * time.Millisecond)
					frame := d.generateRgbEffect(channels, &start, name, active)
					if len(frame) != channels*3 {
						t.Fatalf("frame has %d bytes, want %d", len(frame), channels*3)
					}
					for _, value := range frame {
						highest = max(highest, value)
					}
				}
				return highest
			}
			if got := brightest(100); got == 0 {
				t.Error("dark at 100%")
			}
			if got := brightest(40); got > 103 {
				t.Errorf("channel reaches %d at 40%%", got)
			}
			if got := brightest(0); got != 0 {
				t.Errorf("channel reaches %d at 0%%", got)
			}
		})
	}
}
