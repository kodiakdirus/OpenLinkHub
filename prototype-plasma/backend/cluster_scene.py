"""Persistent Cluster drafts and typed, capability-gated scene commands."""
from PyQt6.QtCore import QObject, pyqtProperty, pyqtSignal, pyqtSlot


class ClusterSceneController(QObject):
    changed = pyqtSignal()

    def __init__(self, backend):
        super().__init__(backend)
        self.backend = backend
        self._epoch = 0
        self._reading = False
        self._busy = False
        self._state = {}
        self._available = False
        self._profile = ""
        self._brightness = 100
        self._baseline = ("", 100)
        self._revision = 0
        self._message = "Connect to a compatible service to control the RGB Cluster."

    @staticmethod
    def valid(state):
        if not isinstance(state, dict):
            return False
        effects = state.get("effects")
        members = state.get("members")
        operations = state.get("operations")
        return (type(state.get("revision")) is int and 0 < state["revision"] <= 2**53 - 1
                and isinstance(state.get("profile"), str)
                and type(state.get("brightness")) is int and 0 <= state["brightness"] <= 100
                and isinstance(effects, list) and all(isinstance(e, dict)
                    and isinstance(e.get("id"), str) and bool(e["id"])
                    and isinstance(e.get("name"), str) and bool(e["name"]) for e in effects)
                and len({e["id"] for e in effects}) == len(effects)
                and isinstance(members, list) and all(isinstance(m, str) and m for m in members)
                and isinstance(operations, list) and all(o == "apply-scene" for o in operations)
                and state.get("renderer") in ("running", "stopped", "stalled", "unavailable"))

    @pyqtProperty("QVariantMap", notify=changed)
    def state(self): return self._state
    @pyqtProperty(str, notify=changed)
    def profile(self): return self._profile
    @pyqtProperty(int, notify=changed)
    def brightness(self): return self._brightness
    @pyqtProperty(str, notify=changed)
    def message(self): return self._message
    @pyqtProperty(bool, notify=changed)
    def busy(self): return self._busy
    @pyqtProperty(bool, notify=changed)
    def available(self): return self._available
    @pyqtProperty(bool, notify=changed)
    def dirty(self): return (self._profile, self._brightness) != self._baseline
    @pyqtProperty(bool, notify=changed)
    def stale(self): return self.dirty and self._revision != self._state.get("revision")
    @pyqtProperty(bool, notify=changed)
    def canApply(self):
        return (self.backend.mode == "live" and self._available and not self._busy
                and self.dirty and not self.stale
                and "apply-scene" in self._state.get("operations", [])
                and self._profile in [e["id"] for e in self._state.get("effects", [])])

    def reset(self):
        self._epoch += 1
        self._reading = self._busy = self._available = False
        self._state = {}
        self._profile, self._brightness = "", 100
        self._baseline, self._revision = ("", 100), 0
        self._message = "Connect to a compatible service to control the RGB Cluster."
        self.changed.emit()

    def _accept_state(self, state):
        dirty = self.dirty
        self._state, self._available = state, True
        if not dirty:
            self._profile, self._brightness = state["profile"], state["brightness"]
            self._baseline = (self._profile, self._brightness)
            self._revision = state["revision"]

    @pyqtSlot(str)
    def setProfile(self, value):
        if not self._busy and value in [e["id"] for e in self._state.get("effects", [])]:
            self._profile = value
            self.changed.emit()

    @pyqtSlot(int)
    def setBrightness(self, value):
        if not self._busy and 0 <= value <= 100:
            self._brightness = value
            self.changed.emit()

    @pyqtSlot()
    def discard(self):
        if not self._busy:
            self._profile, self._brightness = self._baseline
            self._message = "Draft discarded. Refresh to load the latest service settings."
            self.changed.emit()

    @pyqtSlot()
    def revert(self):
        if self._busy or not self._available:
            return
        self._profile, self._brightness = self._state["profile"], self._state["brightness"]
        self._baseline = (self._profile, self._brightness)
        self._revision = self._state["revision"]
        self._message = "Draft reverted to the latest reported settings."
        self.changed.emit()

    @pyqtSlot()
    def refresh(self):
        if self.backend.mode != "live" or self._busy or self._reading:
            return
        self._reading = True
        epoch = self._epoch
        def accepted(payload, error):
            if epoch != self._epoch:
                return
            self._reading = False
            if (error or not isinstance(payload, dict) or payload.get("apiVersion") != "1.0"
                    or payload.get("kind") != "cluster-scene" or not self.valid(payload.get("data"))
                    or payload.get("revision") != payload["data"]["revision"]):
                self._available = False
                self._message = "Cluster controls are unavailable. The service may need a compatible update, or another operation may be running. Your draft is retained."
            else:
                self._accept_state(payload["data"])
                if not self.dirty:
                    self._message = "Choose an effect and brightness, then apply to all Cluster members."
            self.changed.emit()
        self.backend._get_document("/api/v1/lighting/cluster", accepted)

    @pyqtSlot()
    def apply(self):
        if not self.canApply or self.backend.commandBusy or self.backend.coolingBusy:
            return
        self._epoch += 1
        self._reading = False
        epoch = self._epoch
        profile, brightness = self._profile, self._brightness
        self._busy = True
        self._message = "Saving and verifying the Cluster scene…"
        self.backend._set_command(True, "pending", self._message)
        self.changed.emit()
        def accepted(payload, error):
            if epoch != self._epoch:
                return
            self._busy = False
            self._message = "The service response could not verify the saved scene."
            result = payload.get("data") if isinstance(payload, dict) else None
            verified = False
            if (not error and isinstance(result, dict) and payload.get("apiVersion") == "1.0"
                    and payload.get("kind") == "cluster-scene-result"):
                state = result.get("state")
                if self.valid(state) and payload.get("revision") == state["revision"]:
                    self._accept_state(state)
                    verified = (result.get("status") == "applied" and result.get("persistence") == "verified"
                                and state["profile"] == profile and state["brightness"] == brightness
                                and state["renderer"] == "running")
                self._message = result.get("message") if isinstance(result.get("message"), str) else "Cluster outcome was not verified."
            if verified:
                self._baseline = (profile, brightness)
                self._revision = self._state["revision"]
                self._message = "Scene saved; renderer running. Visible output still depends on the devices."
            else:
                self._available = False
                self._message = "Not verified: " + self._message + " Refresh to review the actual settings; the draft is retained."
            self.backend._set_command(False, "succeeded" if verified else "unverified", self._message)
            self.changed.emit()
            self.backend.refreshLightingRuntime()
            self.backend.refresh()
            # Observe uncertain outcomes once; never retry the write.
            if not verified:
                self.refresh()
        self.backend._put_document("/api/v1/lighting/cluster", {
            "expectedRevision": self._revision, "profile": profile, "brightness": brightness,
        }, accepted)
