package slipstream

import (
	"OpenLinkHub/src/common"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakePaired records Connect() calls and flags any overlap between them.
type fakePaired struct {
	calls   atomic.Int32
	active  atomic.Int32
	overlap atomic.Bool
}

func (f *fakePaired) Connect() {
	if f.active.Add(1) > 1 {
		f.overlap.Store(true)
	}
	f.calls.Add(1)
	time.Sleep(20 * time.Millisecond)
	f.active.Add(-1)
}

func (f *fakePaired) SetConnected(bool) {}

const (
	keyboardProduct = uint16(7083)
	mouseProduct    = uint16(7131)
	receiverProduct = uint16(7132)
)

func newStatusTestDevice(keyboard, mouse *fakePaired) *Device {
	return &Device{
		slipstream:     &common.Slipstream{Connected: map[uint16]bool{}},
		pendingConnect: make(map[uint16]bool),
		Devices: map[int]*Devices{
			0: {ProductId: keyboardProduct},
			1: {ProductId: mouseProduct},
		},
		PairedDevices: map[uint16]any{keyboardProduct: keyboard, mouseProduct: mouse},
		DeviceList: map[string]*common.Device{
			"kbd":   {ProductId: keyboardProduct, DeviceType: common.DeviceTypeKeyboard},
			"mouse": {ProductId: mouseProduct, DeviceType: common.DeviceTypeMouse},
		},
	}
}

func waitForConnects(t *testing.T, d *Device) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		d.connectMu.Lock()
		pending := len(d.pendingConnect)
		d.connectMu.Unlock()
		if pending == 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("scheduled connects did not finish")
}

func withShortConnectDelay(t *testing.T) {
	t.Helper()
	saved := connectDelay
	connectDelay = 10
	t.Cleanup(func() { connectDelay = saved })
}

// A receiver-level report must connect each paired device once, not once per
// non-matching entry in d.Devices.
func TestReceiverStatusConnectsEachDeviceOnce(t *testing.T) {
	withShortConnectDelay(t)
	keyboard, mouse := &fakePaired{}, &fakePaired{}
	d := newStatusTestDevice(keyboard, mouse)

	d.setDeviceStatus(0x0c, receiverProduct)
	waitForConnects(t, d)

	if keyboard.calls.Load() != 1 || mouse.calls.Load() != 1 {
		t.Fatalf("want one Connect each, got keyboard=%d mouse=%d", keyboard.calls.Load(), mouse.calls.Load())
	}
	if !d.isPairedConnected(keyboardProduct) || !d.isPairedConnected(mouseProduct) {
		t.Fatal("both devices should be marked connected")
	}
}

// Keyboard-online followed quickly by both-online must not start a second,
// overlapping keyboard Connect().
func TestStatusBurstDoesNotOverlapConnect(t *testing.T) {
	withShortConnectDelay(t)
	keyboard, mouse := &fakePaired{}, &fakePaired{}
	d := newStatusTestDevice(keyboard, mouse)

	var wg sync.WaitGroup
	for _, status := range []byte{0x08, 0x0c, 0x08, 0x0c} {
		wg.Add(1)
		go func(s byte) {
			defer wg.Done()
			d.setDeviceStatus(s, receiverProduct)
		}(status)
	}
	wg.Wait()
	waitForConnects(t, d)

	if keyboard.overlap.Load() || mouse.overlap.Load() {
		t.Fatal("Connect() calls overlapped")
	}
	if keyboard.calls.Load() != 1 {
		t.Fatalf("want one keyboard Connect for the burst, got %d", keyboard.calls.Load())
	}
}
