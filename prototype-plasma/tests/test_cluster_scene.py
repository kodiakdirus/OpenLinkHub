from pathlib import Path
import copy
import sys
import unittest
from PyQt6.QtCore import QCoreApplication
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from backend.controller import BackendController


def state(revision=1, profile="nebula", brightness=70):
    return {"revision": revision, "profile": profile, "brightness": brightness,
            "effects": [{"id": "nebula", "name": "Nebula"}, {"id": "static", "name": "Static"}],
            "members": ["hub"], "operations": ["apply-scene"], "renderer": "running"}


def document(value, kind="cluster-scene"):
    return {"apiVersion": "1.0", "kind": kind, "revision": value["revision"], "data": value}


class ClusterSceneTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.app = QCoreApplication.instance() or QCoreApplication([])

    def setUp(self):
        self.client = BackendController()
        self.reads, self.writes = [], []
        self.client._get_document = lambda path, callback, **kw: self.reads.append((path, callback))
        self.client._put_document = lambda path, body, callback, **kw: self.writes.append((path, body, callback))
        self.scene = self.client.clusterScene

    def load(self, value=None):
        self.client._mode = "live"
        self.scene.refresh()
        self.reads.pop()[1](document(value or state()), None)

    def test_demo_has_no_transport(self):
        self.scene.refresh(); self.scene.setBrightness(40); self.scene.apply()
        self.assertEqual(self.reads + self.writes, [])

    def test_draft_survives_refresh_and_stale_state_requires_revert(self):
        self.load(); self.scene.setProfile("static"); self.scene.setBrightness(45)
        self.load()
        self.assertEqual((self.scene.profile, self.scene.brightness), ("static", 45))
        self.load(state(2, brightness=60))
        self.assertTrue(self.scene.stale)
        self.scene.apply(); self.assertEqual(self.writes, [])
        self.scene.revert()
        self.assertEqual((self.scene.profile, self.scene.brightness), ("nebula", 60))
        self.assertFalse(self.scene.dirty)

    def test_apply_is_one_command_and_requires_verified_readback(self):
        self.load(); self.scene.setProfile("static"); self.scene.setBrightness(45)
        self.scene.apply(); self.scene.apply()
        self.assertEqual(len(self.writes), 1)
        path, body, callback = self.writes[0]
        self.assertEqual(body, {"expectedRevision": 1, "profile": "static", "brightness": 45})
        self.assertEqual(path, "/api/v1/lighting/cluster")
        self.client.setMode("demo")
        self.assertEqual(self.client.mode, "live")
        self.client.refresh = lambda: None
        self.client.refreshLightingRuntime = lambda: None
        callback({"apiVersion": "1.0", "kind": "cluster-scene-result", "revision": 2,
                  "data": {"status": "applied", "persistence": "verified", "state": state(2, "static", 45)}}, None)
        self.assertFalse(self.scene.dirty)
        self.assertFalse(self.scene.busy)
        self.assertEqual(self.client.commandStatus, "succeeded")

    def test_false_success_keeps_draft_and_only_reads_again(self):
        self.load(); self.scene.setProfile("static"); self.scene.apply()
        self.client.refresh = lambda: None
        self.client.refreshLightingRuntime = lambda: None
        self.writes[0][2]({"apiVersion": "1.0", "kind": "cluster-scene-result", "revision": 1,
                  "data": {"status": "applied", "persistence": "verified", "state": state()}}, None)
        self.assertTrue(self.scene.dirty)
        self.assertEqual(self.client.commandStatus, "unverified")
        self.assertEqual(len(self.writes), 1)
        self.assertEqual(self.reads[-1][0], "/api/v1/lighting/cluster")

    def test_old_poll_cannot_overwrite_command_result(self):
        self.load(); self.scene.setProfile("static")
        self.scene.refresh(); old = self.reads.pop()[1]
        self.scene.apply()
        old(document(state(3)), None)
        self.assertEqual(self.scene.state["revision"], 1)

    def test_failure_or_legacy_disables_writes_and_preserves_draft(self):
        self.load(); self.scene.setProfile("static")
        self.scene.refresh(); self.reads.pop()[1]({"status": 1, "data": {}}, None)
        self.assertFalse(self.scene.canApply)
        self.assertTrue(self.scene.dirty)
        self.assertEqual(self.scene.profile, "static")

    def test_malformed_catalog_is_rejected(self):
        for field, value in [("effects", None), ("effects", [{"id": "x"}]), ("operations", None),
                             ("operations", [{}]), ("renderer", {}),
                             ("brightness", True), ("brightness", 101), ("revision", True), ("members", [5])]:
            bad = copy.deepcopy(state()); bad[field] = value
            self.assertFalse(self.scene.valid(bad), (field, value))

    def test_disconnect_after_submit_keeps_draft_and_reconnect_observes_without_retry(self):
        self.load(); self.scene.setProfile("static"); self.scene.apply()
        self.client.refresh = lambda: None
        self.client.refreshLightingRuntime = lambda: None
        self.writes[0][2](None, "Request timed out")
        self.assertFalse(self.scene.busy)
        self.assertTrue(self.scene.dirty)
        self.assertEqual(self.client.commandStatus, "unverified")
        self.reads.pop()[1](None, "Connection refused")
        self.assertFalse(self.scene.canApply)
        self.load(state(2, "static"))
        self.assertTrue(self.scene.stale)
        self.assertEqual(len(self.writes), 1)
        self.scene.revert()
        self.assertFalse(self.scene.dirty)

    def test_no_members_or_operation_does_not_allow_apply(self):
        empty = state(); empty.update(members=[], operations=[])
        self.load(empty); self.scene.setProfile("static"); self.scene.apply()
        self.assertFalse(self.scene.canApply)
        self.assertEqual(self.writes, [])

    def test_mode_change_cannot_discard_dirty_draft_and_late_read_is_ignored(self):
        self.load(); self.scene.setProfile("static")
        self.client.setMode("demo"); self.assertEqual(self.client.mode, "live")
        self.scene.discard(); self.scene.refresh(); old = self.reads.pop()[1]
        self.client.setMode("demo"); old(document(state()), None)
        self.assertFalse(self.scene.available)
        self.assertEqual(self.scene.state, {})
