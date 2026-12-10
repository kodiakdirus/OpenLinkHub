# G1 RGB Cluster scene control

Contract and acceptance reference for [G1 / #11](https://github.com/kodiakdirus/OpenLinkHub/issues/11).
Review, deployment and physical acceptance status are tracked in that issue.

Implemented entry: **Lighting → RGB Cluster…**, available independently of the
selected device. The embedded Cluster editor uses the same controller/draft.
Effect and brightness apply to all current Cluster members. **Edit members…**
opens the existing guarded membership workflow. Parameter editing is G2.

This implementation is locally testable without a service upgrade. The deployed
host build recorded in [G0_CONTROL_INVENTORY.md](G0_CONTROL_INVENTORY.md) predates
the scene command; Live controls stay unavailable until a compatible candidate
is deployed. Missing/legacy/malformed responses never enable speculative writes.

## Read and write contract

`GET /api/v1/lighting/cluster` returns a no-store contract `1.0` envelope with
kind `cluster-scene`, revision and data:

```json
{
  "revision": 123,
  "profile": "nebula",
  "brightness": 70,
  "effects": [{"id": "nebula", "name": "Nebula"}],
  "members": ["device-serial"],
  "operations": ["apply-scene"],
  "renderer": "running"
}
```

Values above are illustrative. Effects come from the Cluster's own RGB library
intersected with the Cluster renderer's modes, not from a selected member's
saved individual profile. Empty members or a stopping/uninitialized Cluster
remove `apply-scene`. No library or current effect is synthesized by the GUI.

`PUT /api/v1/lighting/cluster` accepts exactly one JSON document, at most 4096
bytes, with no unknown fields:

```json
{"expectedRevision": 123, "profile": "nebula", "brightness": 70}
```

Brightness is a required integer from 0 through 100. Profile must be a published
effect ID. Revision is a positive JSON-safe 53-bit value derived from settings,
the effect definitions and current controller membership. It is not a timestamp
or an ordering counter. The driver rechecks it under the lifecycle lock used by
legacy Web UI brightness/effect/profile writers. The HTTP route also shares the
lighting mutation gate with ownership/recovery/identify and legacy lighting
writes. An identification lease prevents scene writes until restoration.

After validation the previous renderer must stop within its existing bound.
An unfinished writer prevents both persistence and a new renderer. Both fields
are saved together by temporary-file write, file sync, rename, directory sync
and a fresh disk read before the active profile changes. Failure attempts to
restore the previous full profile under the same lock. The existing RGB library
definitions and scheduler restoration brightness are retained.

Results use kind `cluster-scene-result`, with `status`, `message`, `persistence`
and, when available, the current `state`. The envelope revision matches state.

| Status | HTTP | Meaning |
| --- | --- | --- |
| applied | 200 | Saved fields verified; restarted renderer completed a frame |
| invalid | 400 | Invalid command/effect/range; unchanged |
| stale-revision / busy | 409 | Another change, identification or blocked writer; unchanged |
| unavailable | 422 | Cluster/member operation unavailable; unchanged |
| timeout | 504 | Context expired before save; unchanged |
| failed-restored | 503 | Save failed; previous durable profile verified restored |
| unverified | 503 | Save and restoration could not both be verified |
| saved-unverified | 503 | Disk save verified but renderer observation did not verify |

Malformed requests and shared gate/lease failures can return plain HTTP errors.
The handler has a three-second request budget. As with the existing bounded
handlers, an HTTP timeout cannot forcibly cancel an operating-system file call
already in progress; the shared gate remains occupied until work exits. The GUI
never automatically retries an uncertain write. A subsequent read observes what
actually happened. `applied` is not independent confirmation of physical LEDs.

## Draft and verification behavior

Opening/refreshing performs reads only; Demo performs no transport. Polling
retains a dirty draft, and an externally changed revision requires Revert before
Apply. Navigation and closing the panel preserve the draft. Exiting asks before
discarding it; switching data mode is disabled while dirty/busy. Loss of service
retains the draft, disables Apply and allows explicit discard. Duplicate submits
and changes during verification are blocked.

A successful result needs the correct typed envelope, matching state/revision,
exact submitted effect/brightness, `persistence=verified`, and renderer running.
The UI refreshes normal inventory/runtime afterward. Unknown/failed results
retain the draft and issue observation only. Membership changes also invalidate
draft revisions. Revert adopts the latest reported state, not assumed defaults.

## Automated and physical acceptance

Tests cover save/reload/restore, stale settings and actual legacy brightness
writes, library/member revision changes, unavailable/stopping Cluster, active
identification, shared gate contention, blocked renderer, storage failure,
strict HTTP validation, Demo silence, duplicate submit, response validation,
disconnect/reconnect and retained drafts. QML checks exercise the actual
independent entry, controls, navigation, stale Apply, Revert, verified Apply and
exit protection under Basic and Breeze. Loading a fresh device profile from disk
tests persistence; a full running-service restart still needs live acceptance.

The following is one proposed host acceptance batch, pending authorization.

**Candidate base.** Build from merged `main` (#17 audio, #21 Midnight Aurora and
LCD pacing, then this G1 work) with the CanisLabus K100 AIR toggle patch applied
at build time; it is not part of any source branch. The running service is
`0.8.9-midnight-aurora.6.cdf70b5f`, which already contains audio, Midnight
Aurora and the K100 patch, so a candidate built from G1 alone would regress them.
Its saved scene is **Midnight Aurora at 100 %**. Steps 2–5 restore and verify
whatever scene step 2 records, not an assumed default.

1. Review the candidate manifest and source/patch hashes, effective unit,
   working directory and Web UI overrides. Stage the candidate and matching
   patched assets without replacing the current files. Keep the listener local.
2. Close any Web UI editors, record current Cluster effect/brightness/members,
   and stop the service once for a consistent backup of profiles, RGB data,
   configuration, assets and all unit/drop-in definitions. Retain the current
   executable. A restart briefly interrupts lighting and device handling,
   including K100 input customization.
3. Activate the reviewed candidate using a separately named final drop-in and
   matching assets. Start and verify build identity, contract, inventory, the
   recorded effect (Midnight Aurora published and selected), original
   brightness, Web UI and retained K100 toggle functionality. Watch the AIO LCD
   animation play at its authored speed with refreshing readings (#20). Stop
   acceptance if any check differs unexpectedly.
4. On the agreed Hub, K100 AIR and Scimitar Cluster members, select another
   published effect (Static if present), Apply, then adjust brightness within
   the original level. Confirm visible changes. Restore the recorded effect
   (Midnight Aurora) and the exact recorded brightness; verify the typed state
   and saved profile.
5. Restart the service and verify retained scene/brightness, membership and GUI
   reconnect. Confirm visible output. Record physical observations separately
   from API/renderer evidence. Do not alter cooling, assignments or membership.
6. If unsuccessful: stop the candidate, remove only its new activation drop-in,
   restore the consistent data/assets backup and previous unit definitions,
   reload systemd, restart the original executable and verify its identity,
   saved scene, devices and input. If restoration is unverified, stop dependent
   writes and report it; do not report rollback success from a command exit alone.

No service replacement or hardware acceptance is performed merely by building
this candidate. This manual procedure does not implement the in-app installer.
