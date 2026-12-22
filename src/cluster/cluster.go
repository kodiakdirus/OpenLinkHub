package cluster

// Package: cluster
// Author: Nikola Jurkovic
// License: GPL-3.0 or later

import (
	"OpenLinkHub/src/application/lighting"
	"OpenLinkHub/src/common"
	"OpenLinkHub/src/config"
	"OpenLinkHub/src/logger"
	"OpenLinkHub/src/rgb"
	"OpenLinkHub/src/temperatures"
	"context"
	"encoding/json"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

var (
	pwd                   = ""
	d                     *Device
	deviceRefreshInterval = 1000
	rgbProfileUpgrade     = []string{"gradient", "pastelrainbow", "pastelspiralrainbow", "rain", "midnight-aurora"}
)

type DeviceProfile struct {
	RGBProfile         string
	BrightnessSlider   *uint8
	OriginalBrightness uint8
}

type Device struct {
	stopping        atomic.Bool
	Product         string `json:"product"`
	Serial          string `json:"serial"`
	DeviceProfile   *DeviceProfile
	Rgb             *rgb.RGB
	runtimeMu       sync.Mutex
	runtime         lighting.RuntimeState
	renderer        lighting.Renderer
	lifecycle       sync.Mutex
	stopOnce        sync.Once
	overlayMu       sync.Mutex
	overlayDevice   string
	overlayExpiry   time.Time
	Controllers     []*common.ClusterController
	standby         map[string][]*common.ClusterController // displaced controllers by serial, newest last
	followersMu     sync.Mutex
	followers       []*paletteFollower // members that follow colours, not frames
	lastPalette     string             // signature of the palette last sent to followers
	mutex           sync.RWMutex
	Exit            bool
	RGBModes        []string
	CpuTemp         float32
	GpuTemp         float32
	timer           *time.Ticker
	autoRefreshChan chan struct{}
}

// clusterRGBModes lists the effects the Cluster renderer can draw.
var clusterRGBModes = []string{
	"circle",
	"circleshift",
	"colorpulse",
	"colorshift",
	"colorwarp",
	"cpu-temperature",
	"flickering",
	"gpu-temperature",
	"gradient",
	"marquee",
	"nebula",
	"midnight-aurora",
	"rain",
	"rainbow",
	"pastelrainbow",
	"rotator",
	"sequential",
	"spinner",
	"spiralrainbow",
	"pastelspiralrainbow",
	"static",
	"storm",
	"visor",
	"watercolor",
	"wave",
}

func Init() *Device {
	// Set global working directory
	pwd = config.GetConfig().ConfigPath
	d = &Device{
		Product:         "Cluster",
		Serial:          "cluster",
		RGBModes:        slices.Clone(clusterRGBModes),
		autoRefreshChan: make(chan struct{}),
		timer:           &time.Ticker{},
		Controllers:     make([]*common.ClusterController, 0),
	}
	d.loadRgb()
	d.loadDeviceProfile()
	d.saveDeviceProfile()
	d.setAutoRefresh()
	return d
}

// Stop will stop all device operations and switch a device back to hardware mode
func (d *Device) Stop() {
	if d == nil {
		return
	}

	d.stopOnce.Do(func() {
		d.stopping.Store(true)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = d.renderer.Stop(ctx)
		d.overlayMu.Lock()
		d.overlayDevice = ""
		d.overlayMu.Unlock()
		if d.timer != nil {
			d.timer.Stop()
		}
		if d.autoRefreshChan != nil {
			close(d.autoRefreshChan)
		}
	})
}

func Get() *Device {
	return d
}

// AddDeviceController registers a controller with the Cluster. The Cluster
// keeps one active controller per serial. A controller from the same owner
// (a driver reconnecting) replaces its previous registration. A controller
// from a different owner (for example the USB-cable driver of a device that
// is also paired over a wireless receiver) takes the slot, and the displaced
// controller waits on standby until the new owner leaves.
func (d *Device) AddDeviceController(controller *common.ClusterController) {
	if controller == nil {
		return
	}

	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if d.stopping.Load() {
		return
	}

	d.mutex.Lock()
	replaced := false
	for i, c := range d.Controllers {
		if c == nil || c.Serial != controller.Serial {
			continue
		}
		if !sameOwner(c, controller) {
			if d.standby == nil {
				d.standby = make(map[string][]*common.ClusterController)
			}
			d.standby[c.Serial] = append(removeOwner(d.standby[c.Serial], controller.Owner), c)
		}
		d.Controllers[i] = controller
		replaced = true
		break
	}
	if !replaced {
		d.Controllers = append(d.Controllers, controller)
	}
	d.mutex.Unlock()

	d.updateRuntimeState()
	if !replaced && len(d.runtimeState().Members) == 1 {
		d.setDeviceColor()
	}
}

// RemoveDeviceControllerBySerial removes every controller, active or on
// standby, registered under serial. Use it when the device itself leaves the
// Cluster, whichever driver is serving it.
func (d *Device) RemoveDeviceControllerBySerial(serial string) {
	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if d.stopping.Load() {
		return
	}

	d.mutex.Lock()
	kept := d.Controllers[:0]
	for _, c := range d.Controllers {
		if c != nil && c.Serial != serial {
			kept = append(kept, c)
		}
	}
	clear(d.Controllers[len(kept):])
	d.Controllers = kept
	delete(d.standby, serial)
	empty := len(d.Controllers) == 0
	d.mutex.Unlock()
	d.updateRuntimeState()
	if empty {
		_ = d.stopRenderer()
	}
}

// RemoveDeviceControllerByOwner removes the controller that owner registered
// under serial and promotes the newest standby controller for that serial, if
// any. Use it when one transport of a device goes away (wireless link lost,
// USB cable unplugged) while another driver may still be serving the device.
// A controller registered without an owner matches any owner. A nil owner
// falls back to RemoveDeviceControllerBySerial.
func (d *Device) RemoveDeviceControllerByOwner(serial string, owner any) {
	if owner == nil {
		d.RemoveDeviceControllerBySerial(serial)
		return
	}

	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if d.stopping.Load() {
		return
	}

	d.mutex.Lock()
	if waiting, ok := d.standby[serial]; ok {
		d.standby[serial] = removeOwner(waiting, owner)
	}
	for i, c := range d.Controllers {
		if c == nil || c.Serial != serial || (c.Owner != nil && c.Owner != owner) {
			continue
		}
		if waiting := d.standby[serial]; len(waiting) > 0 {
			d.Controllers[i] = waiting[len(waiting)-1]
			d.standby[serial] = waiting[:len(waiting)-1]
		} else {
			d.Controllers = append(d.Controllers[:i], d.Controllers[i+1:]...)
		}
		break
	}
	if len(d.standby[serial]) == 0 {
		delete(d.standby, serial)
	}
	empty := len(d.Controllers) == 0
	d.mutex.Unlock()
	d.updateRuntimeState()
	if empty {
		_ = d.stopRenderer()
	}
}

// sameOwner reports whether two controllers come from the same driver
// instance. Controllers without an owner are treated as the same owner, which
// keeps the old one-registration-per-serial behaviour for drivers that do not
// set Owner.
func sameOwner(a, b *common.ClusterController) bool {
	return a.Owner == nil || b.Owner == nil || a.Owner == b.Owner
}

// removeOwner drops owner's controllers from a standby list.
func removeOwner(list []*common.ClusterController, owner any) []*common.ClusterController {
	if owner == nil || len(list) == 0 {
		return list
	}
	kept := list[:0]
	for _, c := range list {
		if c.Owner != owner {
			kept = append(kept, c)
		}
	}
	clear(list[len(kept):])
	return kept
}

// GetRgbProfiles will return RGB profiles for a target device
func (d *Device) GetRgbProfiles() interface{} {
	return d.Rgb
}

// GetRgbProfile will return rgb.Profile struct
func (d *Device) GetRgbProfile(profile string) *rgb.Profile {
	if d.Rgb == nil {
		return nil
	}

	if val, ok := d.Rgb.Profiles[profile]; ok {
		return &val
	}
	return nil
}

// ProcessNewGradientColor will create new gradient color
func (d *Device) ProcessNewGradientColor(profileName string) (uint8, uint) {
	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if err := d.stopRenderer(); err != nil {
		return 0, 0
	}
	defer d.setDeviceColor()

	if d.GetRgbProfile(profileName) == nil {
		logger.Log(logger.Fields{"serial": d.Serial, "profile": profileName}).Warn("Non-existing RGB profile")
		return 0, 0
	}

	pf := d.GetRgbProfile(profileName)
	if pf == nil {
		return 0, 0
	}

	if pf.Gradients == nil {
		return 0, 0
	}

	// find next available key
	nextID := 0
	for k := range pf.Gradients {
		if k >= nextID {
			nextID = k + 1
		}
	}
	pf.Gradients[nextID] = rgb.Color{Red: 0, Green: 255, Blue: 255}

	d.Rgb.Profiles[profileName] = *pf
	d.saveRgbProfile()
	return 1, uint(nextID)
}

// ProcessDeleteGradientColor will delete gradient color
func (d *Device) ProcessDeleteGradientColor(profileName string) (uint8, uint) {
	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if err := d.stopRenderer(); err != nil {
		return 0, 0
	}
	defer d.setDeviceColor()

	if d.GetRgbProfile(profileName) == nil {
		logger.Log(logger.Fields{"serial": d.Serial, "profile": profileName}).Warn("Non-existing RGB profile")
		return 0, 0
	}

	pf := d.GetRgbProfile(profileName)
	if pf == nil {
		return 0, 0
	}

	if len(pf.Gradients) < 3 {
		return 2, 0
	}

	maxKey := -1
	for k := range pf.Gradients {
		if k > maxKey {
			maxKey = k
		}
	}
	delete(pf.Gradients, maxKey)

	d.Rgb.Profiles[profileName] = *pf
	d.saveRgbProfile()
	return 1, uint(maxKey)
}

// UpdateRgbProfileData will update RGB profile data
func (d *Device) UpdateRgbProfileData(profileName string, profile rgb.Profile) uint8 {
	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if err := d.stopRenderer(); err != nil {
		return 0
	}
	defer d.setDeviceColor()

	if d.GetRgbProfile(profileName) == nil {
		logger.Log(logger.Fields{"serial": d.Serial, "profile": profile}).Warn("Non-existing RGB profile")
		return 0
	}

	pf := d.GetRgbProfile(profileName)
	if pf == nil {
		return 0
	}
	profile.StartColor.Brightness = pf.StartColor.Brightness
	profile.EndColor.Brightness = pf.EndColor.Brightness
	pf.StartColor = profile.StartColor
	pf.EndColor = profile.EndColor
	pf.Speed = profile.Speed
	pf.Gradients = profile.Gradients

	d.Rgb.Profiles[profileName] = *pf
	d.saveRgbProfile()
	return 1
}

// UpdateRgbProfile will update device RGB profile
func (d *Device) UpdateRgbProfile(_ int, profile string) uint8 {
	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if err := d.stopRenderer(); err != nil {
		return 0
	}
	defer d.setDeviceColor()

	if d.DeviceProfile == nil {
		return 0
	}
	pf := d.GetRgbProfile(profile)
	if pf == nil {
		logger.Log(logger.Fields{"serial": d.Serial, "profile": profile}).Warn("Non-existing RGB profile")
		return 0
	}
	d.DeviceProfile.RGBProfile = profile
	d.saveDeviceProfile()

	return 1
}

// ChangeDeviceBrightnessValue will change device brightness via slider
func (d *Device) ChangeDeviceBrightnessValue(value uint8) uint8 {
	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if err := d.stopRenderer(); err != nil {
		return 0
	}
	defer d.setDeviceColor()

	if value < 0 || value > 100 {
		return 0
	}

	d.DeviceProfile.BrightnessSlider = &value
	d.saveDeviceProfile()
	return 1
}

// SchedulerBrightness will change device brightness via scheduler
func (d *Device) SchedulerBrightness(value uint8) uint8 {
	d.lifecycle.Lock()
	defer d.lifecycle.Unlock()
	if err := d.stopRenderer(); err != nil {
		return 0
	}
	defer d.setDeviceColor()

	if value == 0 {
		d.DeviceProfile.OriginalBrightness = *d.DeviceProfile.BrightnessSlider
		d.DeviceProfile.BrightnessSlider = &value
	} else {
		d.DeviceProfile.BrightnessSlider = &d.DeviceProfile.OriginalBrightness
	}
	return 1
}

// saveRgbProfile will save rgb profile data
func (d *Device) saveRgbProfile() {
	rgbDirectory := pwd + "/database/rgb/"
	rgbFilename := rgbDirectory + d.Serial + ".json"
	if common.FileExists(rgbFilename) {
		if err := common.SaveJsonData(rgbFilename, d.Rgb); err != nil {
			logger.Log(logger.Fields{"error": err, "location": rgbFilename}).Error("Unable to save rgb profile data")
			return
		}
	}
}

// loadRgb will load RGB file if found, or create the default.
func (d *Device) loadRgb() {
	rgbDirectory := pwd + "/database/rgb/"
	rgbFilename := rgbDirectory + d.Serial + ".json"

	// Check if filename has .json extension
	if !common.IsValidExtension(rgbFilename, ".json") {
		return
	}

	if !common.FileExists(rgbFilename) {
		profile := rgb.GetRGB()
		profile.Device = d.Product

		if err := common.SaveJsonData(rgbFilename, profile); err != nil {
			logger.Log(logger.Fields{"error": err, "location": rgbFilename}).Error("Unable to save rgb profile data")
			return
		}
	}

	file, err := os.Open(rgbFilename)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": rgbFilename}).Warn("Unable to load RGB")
		return
	}
	if err = json.NewDecoder(file).Decode(&d.Rgb); err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": rgbFilename}).Warn("Unable to decode profile")
		return
	}
	err = file.Close()
	if err != nil {
		logger.Log(logger.Fields{"location": rgbFilename, "serial": d.Serial}).Warn("Failed to close file handle")
	}

	d.upgradeRgbProfile(rgbFilename, rgbProfileUpgrade)

	profiles := make(map[string]rgb.Profile, len(d.Rgb.Profiles))
	for key, value := range d.Rgb.Profiles {
		if slices.Contains(d.RGBModes, key) {
			profiles[key] = value
		}
	}
	d.Rgb.Profiles = profiles
}

// upgradeRgbProfile will upgrade current rgb profile list
func (d *Device) upgradeRgbProfile(path string, profiles []string) {
	save := false
	for _, profile := range profiles {
		pf := d.GetRgbProfile(profile)
		if pf == nil {
			save = true
			logger.Log(logger.Fields{"profile": profile}).Info("Upgrading RGB profile")
			template := rgb.GetRgbProfile(profile)
			if template == nil {
				d.Rgb.Profiles[profile] = rgb.Profile{}
			} else {
				d.Rgb.Profiles[profile] = *template
			}
		}
	}

	if save {
		if err := common.SaveJsonData(path, d.Rgb); err != nil {
			logger.Log(logger.Fields{"error": err, "location": path}).Error("Unable to save rgb profile data")
			return
		}
	}
}

// distributeColors splits the generated buffer across all controllers
func (d *Device) distributeColors(buff []byte) {
	d.mutex.RLock()
	controllers := make([]*common.ClusterController, len(d.Controllers))
	copy(controllers, d.Controllers) // copy slice to avoid race
	d.mutex.RUnlock()

	var wg sync.WaitGroup
	offset := 0

	for _, c := range controllers {
		if c == nil {
			continue
		}
		length := int(c.LedChannels) * 3

		if offset+length > len(buff) {
			break
		}

		slice := append([]byte(nil), buff[offset:offset+length]...)
		d.applyIdentification(c.Serial, slice)

		if c.WriteColorEx != nil {
			wg.Add(1)
			go func(ctrl *common.ClusterController, data []byte) {
				defer wg.Done()
				ctrl.WriteColorEx(data, ctrl.ChannelId)
			}(c, slice)
		}

		offset += length
	}

	wg.Wait() // wait for all goroutines to finish
}

// setDeviceColor will set cluster rgb effect
func (d *Device) setDeviceColor() {
	if d.stopping.Load() {
		return
	}
	d.updateRuntimeState()
	if d.DeviceProfile == nil {
		return
	}

	profile := d.GetRgbProfile(d.DeviceProfile.RGBProfile)
	if profile == nil {
		return
	}
	d.notifyPaletteFollowers()

	d.renderer.Start(func(ctx context.Context) {
		startTime := time.Now()
		active := rgb.Exit()
		active.RGBStartColor = rgb.GenerateRandomColor(1)
		active.RGBEndColor = rgb.GenerateRandomColor(1)
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}
			d.mutex.RLock()
			lightChannels := 0
			for _, c := range d.Controllers {
				lightChannels += int(c.LedChannels)
			}
			d.mutex.RUnlock()
			buff := d.generateRgbEffect(lightChannels, &startTime, d.DeviceProfile.RGBProfile, active)
			d.distributeColors(buff)
			d.renderer.Frame()
			select {
			case <-ctx.Done():
				return
			case <-time.After(20 * time.Millisecond):
			}
		}
	})
}

// generateRgbEffect will generate RGB effect for given device index
func (d *Device) generateRgbEffect(channels int, startTime *time.Time, rgbProfile string, active *rgb.ActiveRGB) []byte {
	buff := make([]byte, 0)
	rgbCustomColor := true

	profile := d.GetRgbProfile(rgbProfile)
	if profile == nil {
		for i := 0; i < channels; i++ {
			buff = []byte{0, 0, 0}
		}
		return buff
	}
	rgbModeSpeed := common.FClamp(profile.Speed, 0.1, 10)
	if (rgb.Color{}) == profile.StartColor || (rgb.Color{}) == profile.EndColor {
		rgbCustomColor = false
	}

	r := rgb.New(
		channels,
		rgbModeSpeed,
		nil,
		nil,
		profile.Brightness,
		common.Clamp(profile.Smoothness, 1, 100),
		time.Duration(rgbModeSpeed)*time.Second,
		rgbCustomColor,
	)

	if rgbCustomColor {
		r.RGBStartColor = &profile.StartColor
		r.RGBEndColor = &profile.EndColor
	} else {
		r.RGBStartColor = active.RGBStartColor
		r.RGBEndColor = active.RGBEndColor
	}

	// Brightness
	r.RGBBrightness = rgb.GetBrightnessValueFloat(*d.DeviceProfile.BrightnessSlider)
	r.RGBStartColor.Brightness = r.RGBBrightness
	r.RGBEndColor.Brightness = r.RGBBrightness

	r.MinTemp = profile.MinTemp
	r.MaxTemp = profile.MaxTemp

	switch rgbProfile {
	case "off":
		{
			for n := 0; n < channels; n++ {
				buff = append(buff, []byte{0, 0, 0}...)
			}
		}
	case "rainbow":
		{
			r.Rainbow(*startTime)
			buff = r.Output
		}
	case "spiralrainbow":
		{
			r.SpiralRainbow(*startTime)
			buff = r.Output
		}
	case "pastelrainbow":
		{
			r.PastelRainbow(*startTime)
			buff = r.Output
		}
	case "pastelspiralrainbow":
		{
			r.PastelSpiralRainbow(*startTime)
			buff = r.Output
		}
	case "rain":
		{
			r.Rain(*startTime)
			buff = r.Output
		}
	case "watercolor":
		{
			r.Watercolor(*startTime)
			buff = r.Output
		}
	case "gradient":
		{
			r.ColorshiftGradient(*startTime, profile.Gradients, profile.Speed)
			buff = r.Output
		}
	case "cpu-temperature":
		{
			r.Temperature(float64(d.CpuTemp))
			buff = r.Output
		}
	case "gpu-temperature":
		{
			r.Temperature(float64(d.GpuTemp))
			buff = r.Output
		}
	case "colorpulse":
		{
			r.Colorpulse(startTime)
			buff = r.Output
		}
	case "static":
		{
			r.Static()
			buff = r.Output
		}
	case "rotator":
		{
			r.Rotator(startTime)
			buff = r.Output
		}
	case "wave":
		{
			r.Wave(startTime)
			buff = r.Output
		}
	case "storm":
		{
			r.Storm()
			buff = r.Output
		}
	case "flickering":
		{
			r.Flickering(startTime)
			buff = r.Output
		}
	case "colorshift":
		{
			r.Colorshift(startTime, active)
			buff = r.Output
		}
	case "circleshift":
		{
			r.CircleShift(startTime)
			buff = r.Output
		}
	case "circle":
		{
			r.Circle(startTime)
			buff = r.Output
		}
	case "spinner":
		{
			r.Spinner(startTime)
			buff = r.Output
		}
	case "colorwarp":
		{
			r.Colorwarp(startTime, active)
			buff = r.Output
		}
	case "midnight-aurora":
		{
			r.MidnightAurora(startTime)
			buff = r.Output
		}
	case "nebula":
		{
			r.Nebula(startTime)
			buff = r.Output
		}
	case "visor":
		{
			r.Visor(startTime)
			buff = r.Output
		}
	case "marquee":
		{
			r.Marquee(startTime)
			buff = r.Output
		}
	case "sequential":
		{
			r.Sequential(startTime)
			buff = r.Output
		}
	}
	return buff
}

// saveDeviceProfile will save device profile for persistent configuration
func (d *Device) saveDeviceProfile() {
	var defaultBrightness = uint8(100)

	profilePath := pwd + "/database/profiles/" + d.Serial + ".json"
	deviceProfile := &DeviceProfile{
		BrightnessSlider:   &defaultBrightness,
		OriginalBrightness: 100,
	}

	if d.DeviceProfile == nil {
		deviceProfile.RGBProfile = "rainbow"
		d.DeviceProfile = deviceProfile
	} else {
		if d.DeviceProfile.BrightnessSlider == nil {
			deviceProfile.BrightnessSlider = &defaultBrightness
			d.DeviceProfile.BrightnessSlider = &defaultBrightness
		} else {
			deviceProfile.BrightnessSlider = d.DeviceProfile.BrightnessSlider
		}
		deviceProfile.RGBProfile = d.DeviceProfile.RGBProfile
		deviceProfile.OriginalBrightness = d.DeviceProfile.OriginalBrightness
	}

	if err := common.SaveJsonData(profilePath, deviceProfile); err != nil {
		logger.Log(logger.Fields{"error": err, "location": profilePath}).Error("Unable to save cluster profile data")
		return
	}
	d.loadDeviceProfile()
}

// loadDeviceProfiles will load custom user profiles
func (d *Device) loadDeviceProfile() {
	profileLocation := pwd + "/database/profiles/" + d.Serial + ".json"

	pf := &DeviceProfile{}

	if !common.IsValidExtension(profileLocation, ".json") {
		return
	}

	file, err := os.Open(profileLocation)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": profileLocation}).Warn("Unable to load profile")
		return
	}

	if err = json.NewDecoder(file).Decode(pf); err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": profileLocation}).Warn("Unable to decode profile")
		return
	}

	err = file.Close()
	if err != nil {
		logger.Log(logger.Fields{"location": profileLocation, "serial": d.Serial}).Warn("Failed to close file handle")
	}

	d.DeviceProfile = pf
}

// setCpuTemperature will store current CPU temperature
func (d *Device) setTemperatures() {
	d.CpuTemp = temperatures.GetCpuTemperature()
	d.GpuTemp = temperatures.GetGpuTemperature()
}

// setAutoRefresh will refresh device data
func (d *Device) setAutoRefresh() {
	d.timer = time.NewTicker(time.Duration(deviceRefreshInterval) * time.Millisecond)
	go func() {
		for {
			select {
			case <-d.timer.C:
				if d.Exit {
					return
				}
				d.setTemperatures()
			case <-d.autoRefreshChan:
				d.timer.Stop()
				return
			}
		}
	}()
}
