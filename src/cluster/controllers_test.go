package cluster

import (
	"OpenLinkHub/src/common"
	"testing"
)

type testDriver struct{ name string }

func controllerFor(serial string, owner any) *common.ClusterController {
	return &common.ClusterController{Serial: serial, LedChannels: 1, WriteColorEx: func([]byte, int) {}, Owner: owner}
}

// newTestCluster seeds an unrelated member so additions never trigger the
// first-member renderer start.
func newTestCluster() *Device {
	return &Device{
		DeviceProfile: &DeviceProfile{RGBProfile: "static"},
		Controllers:   []*common.ClusterController{controllerFor("hub", nil)},
	}
}

func slotsFor(d *Device, serial string) []*common.ClusterController {
	var out []*common.ClusterController
	for _, c := range d.Controllers {
		if c.Serial == serial {
			out = append(out, c)
		}
	}
	return out
}

func TestSameOwnerReconnectReplacesRegistration(t *testing.T) {
	d := newTestCluster()
	wireless := &testDriver{"wireless"}
	first, second := controllerFor("mouse", wireless), controllerFor("mouse", wireless)

	d.AddDeviceController(first)
	d.AddDeviceController(second)

	slots := slotsFor(d, "mouse")
	if len(slots) != 1 || slots[0] != second {
		t.Fatalf("want one slot holding the newest registration, got %d", len(slots))
	}
	if len(d.standby["mouse"]) != 0 {
		t.Fatal("same-owner reconnect must not leave a standby entry")
	}
}

func TestOtherTransportTakesSlotAndHandsItBack(t *testing.T) {
	d := newTestCluster()
	wireless, cable := &testDriver{"wireless"}, &testDriver{"cable"}
	w, c := controllerFor("mouse", wireless), controllerFor("mouse", cable)

	d.AddDeviceController(w)
	d.AddDeviceController(c) // cable plugged in while wireless stays paired

	if slots := slotsFor(d, "mouse"); len(slots) != 1 || slots[0] != c {
		t.Fatal("cable driver should own the single slot")
	}

	d.RemoveDeviceControllerByOwner("mouse", cable) // cable unplugged

	if slots := slotsFor(d, "mouse"); len(slots) != 1 || slots[0] != w {
		t.Fatal("wireless driver should get the slot back")
	}
	if _, ok := d.standby["mouse"]; ok {
		t.Fatal("standby should be empty after promotion")
	}
	if got := d.runtimeState().Members; len(got) != 2 {
		t.Fatalf("want hub and mouse as members, got %v", got)
	}
}

func TestRemovingStandbyOwnerKeepsActiveSlot(t *testing.T) {
	d := newTestCluster()
	wireless, cable := &testDriver{"wireless"}, &testDriver{"cable"}
	w, c := controllerFor("mouse", wireless), controllerFor("mouse", cable)

	d.AddDeviceController(w)
	d.AddDeviceController(c)
	d.RemoveDeviceControllerByOwner("mouse", wireless) // wireless link drops while cabled

	if slots := slotsFor(d, "mouse"); len(slots) != 1 || slots[0] != c {
		t.Fatal("losing the wireless link must not remove the cable driver's slot")
	}
	if _, ok := d.standby["mouse"]; ok {
		t.Fatal("wireless standby entry should be gone")
	}
}

func TestRemoveBySerialClearsActiveAndStandby(t *testing.T) {
	d := newTestCluster()
	d.AddDeviceController(controllerFor("mouse", &testDriver{"wireless"}))
	d.AddDeviceController(controllerFor("mouse", &testDriver{"cable"}))

	d.RemoveDeviceControllerBySerial("mouse") // device leaves the Cluster

	if len(slotsFor(d, "mouse")) != 0 || len(d.standby) != 0 {
		t.Fatal("leaving the Cluster must drop every registration for the serial")
	}
	if len(slotsFor(d, "hub")) != 1 {
		t.Fatal("other members must be untouched")
	}
}

func TestOwnerlessControllersKeepOneSlotPerSerial(t *testing.T) {
	d := newTestCluster()
	first, second := controllerFor("strip", nil), controllerFor("strip", nil)

	d.AddDeviceController(first)
	d.AddDeviceController(second)

	if slots := slotsFor(d, "strip"); len(slots) != 1 || slots[0] != second {
		t.Fatal("ownerless re-registration should replace, not duplicate")
	}

	d.RemoveDeviceControllerByOwner("strip", &testDriver{"any"})
	if len(slotsFor(d, "strip")) != 0 {
		t.Fatal("an ownerless controller should match any owner on removal")
	}
}
