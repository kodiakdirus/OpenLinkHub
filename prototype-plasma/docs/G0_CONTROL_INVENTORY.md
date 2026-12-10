# G0 control and deployment inventory

Recorded 2026-09-17 against `5bf095c1` plus the G1 implementation. This is the
dated scope baseline for [roadmap #14](https://github.com/kodiakdirus/OpenLinkHub/issues/14),
not a claim that every listed feature works in Live mode. Current workstream
status and ordering live in GitHub; the [reference index](COMPLETION_PLAN.md)
maps the gate identifiers below to their owning issues.

## Coverage

[control-coverage.json](control-coverage.json) assigns a disposition and owning
gate to all 35 QML sources, all 154 literal Demo control definitions, and all
174 backend API registrations. Each source entry covers its shared widgets and
actions; Demo definitions include their title, description, family/workspace
and tab. Route details remain in [BACKEND_ROUTE_INVENTORY.md](BACKEND_ROUTE_INVENTORY.md).
The inventory tests catch newly added sources, widget counts, Demo definitions
and API routes that have not been recorded. They do not certify behavior merely
because an item has been counted.

| Workflow / displayed controls | Current disposition | Remaining gate |
| --- | --- | --- |
| Navigation, search, device selection, refresh, theme, arrangement, local presentation persistence | Working local actions; Demo edits are explicitly previews | G0 |
| Live inventory, telemetry, firmware, capability/status rows | Versioned snapshot and compatibility reads; absent data says not reported | G0 |
| Device/channel labels | Guarded write on targets published by the backend | G0 |
| Individual lighting effect assignment | Existing LINK channels only; backend advertises exact targets/effects and excludes Timewarp conflicts | G2 broadens family coverage |
| RGB Cluster membership / controller changes | Guarded whole-device transition on LINK, K100 AIR wireless and supported Scimitar wireless; no arbitrary partial-zone transition | G0 |
| Runtime state, Recover saved scene, Identify / Cancel | Existing guarded runtime commands; saved individual effects are separate from Cluster output | G0 |
| Cluster library, selected effect, brightness, Apply/Revert | G1 typed read/write and UI implemented; candidate deployment and physical acceptance pending | G1 |
| Effect speed, direction, colors, gradients, temperature source, zone/key lighting, hardware lighting, Timewarp, OpenRGB ownership, topology, schedules | Missing native write adapters and family-specific read contracts. Existing parameter previews explicitly read-only; Demo editors remain Demo | G2 |
| Existing fan-curve points/save/revert | Legacy fan-only save, baseline comparison, backup and full-profile read-back; a concurrent legacy writer can still race the check | G3 conditional backend command |
| Curve creation/duplicate/delete, channel assignment, PWM/zero RPM/PSU, pumps/manual output | Missing native adapters and, for manual/pump writes, bounded limits and recovery. Protection/virtual-probe concepts also need explicit backend contracts | G3 |
| DPI, polling, sleep, bindings/macros, keyboard actuation/performance/layout/dial, controller curves/vibration/emulation | Live workspace reports data only; Demo editors do not write. Pairing has no complete native-consumable contract | G4 |
| Headset EQ/ANC/sidetone/mute/wheel, output routing and media | Live read-only; missing adapters/ranges and session access. Headset button bindings belong to G4; headset LEDs to G2 | G5 |
| LCD mode/source/binding, rotation/brightness, assets/upload, custom profiles, XENEON widgets | Live read-only; missing native editors, inventory/validation contracts and upload workflow | G5 |
| Device-local profiles | Legacy backend operations exist; native adapter/read contracts missing | G6 |
| Global compositions, activation rules/history, automation priority/fallback | New backend behavior, not simply existing route wiring | G6 |
| Integration settings, Plasma sensor export, metrics, backup/restore, exclusions, service restart/configuration | Live diagnostics/read-only features exist; writes/helper and exporter are missing | G7 |
| Backend startup reminder, dismiss, inspect/check connection, guide link | Working guidance. No installer or implicit installation at launch | I0–I3 |

`read-contract-gap` means the native client still needs a normalized read or
range/target definition, even when a legacy route returns some of the data.
`write-adapter-gap` means a backend operation exists but the native command and
its verification/recovery are missing. Some legacy reads use POST; conversely
`GET /api/media/` mutates playback. Dashboard routes are Web UI presentation,
not new device controls. `covered-by-versioned-command` marks legacy operations
whose supported native subset already uses the guarded API.

## Contract baseline

The native client uses contract `1.0` envelopes and backend-published operations,
never a button's presence or a device family name as write authorization.
Labels, effect assignment and ownership use their existing conditional commands.
Runtime recovery/identification have separate runtime revisions and leases.
G1's independent [Cluster scene contract](CLUSTER_SCENE.md) specifies its effect
catalog, brightness, revision, atomic saved profile and result semantics.

Later command adapters must specify their read source, target/range validation,
revision scope (including legacy writers), durable read-back, cache refresh,
timeout and restoration behavior before enabling controls. Missing data does
not become a guessed range or a successful write. G3's existing curve-save race,
G4/G5's incomplete typed reads, G6's absent composition engine and G7/I0–I3's
absent privileged helper remain open work. No installer gate is passed by G0.

## Initial acceptance matrix

| Target | Evidence today | Intended acceptance scope |
| --- | --- | --- |
| Ubuntu 26.04.1 LTS, x86_64, Qt/PyQt6 with KDE Breeze | Current host; native QML checks available | First native GUI + backend candidate walkthrough |
| Kubuntu 26.04 x86_64 systemd | Not yet VM-tested | Primary Plasma install/upgrade/bootstrap matrix, I0 |
| Ubuntu 24.04 LTS x86_64 systemd | Not yet VM-tested | Additional desktop and package-handler test, I0 |
| Flatpak client | Existing packaging baseline; new wheel/QML source checks do not substitute for a new installed Flatpak walkthrough | I0 sandbox bootstrap and release gate |
| iCUE LINK System Hub, firmware 3.12.650 | Present on host | G1 synchronized lighting; later channel/cooling gates separate |
| K100 AIR wireless via Slipstream | Present; custom key-toggle patch required | G1 synchronized lighting; no key-assignment changes in acceptance |
| SCIMITAR ELITE wireless via Slipstream | Present | G1 synchronized lighting; no DPI/button changes in acceptance |
| Slipstream receiver, firmware 5.4.17 | Present transport | Connectivity observation, not an independent Cluster output |
| TITAN LCD, other keyboards/mice, headsets/controllers, XENEON | No new physical acceptance recorded | G2–G5 fixtures/family gates; do not infer writes from similar controls |

The service descriptor's family/product normalization is not enough to certify
a driver: the current Hub's normalized product ID is zero and some wireless
firmware fields are absent. Exact operation advertisements and real read-back
remain necessary. The Cluster runtime read reports Nebula and three members;
it does not measure emitted light.

## Existing host installation provenance

Read-only inspection on 2026-09-17 found:

- Reported build: `0.8.9-canislabus-runtime-review.2db13d3b`, contract `1.0`.
  Reported `modified=false` is not proof that no out-of-tree patches exist.
- Loopback listener `127.0.0.1:27003`; system service, Web frontend enabled,
  metrics disabled. Descriptor persistence is unknown.
- Unit `/etc/systemd/system/OpenLinkHub.service`, service user `openlinkhub`.
- Effective executable
  `/usr/local/lib/canislabus/openlinkhub/OpenLinkHub-0.8.9-runtime-review-k100-toggle-2db13d3b`.
- Drop-ins in `/etc/systemd/system/OpenLinkHub.service.d/`:
  `10-canislabus-k100-toggle.conf`, `20-canislabus-api-v1.conf`,
  `30-canislabus-lighting-assignment.conf`, `40-canislabus-lighting-ownership.conf`,
  `50-canislabus-lighting-ownership-command.conf`,
  `60-canislabus-lighting-ownership-readback.conf`, `70-canislabus-lighting-runtime.conf`.
- Local patch source:
  `/home/kodi/Developer/CanisLabus/provisioning/patches/openlinkhub-0.8.9-k100air-key-toggle.patch`.
  It covers wired/wireless K100 handling, shared payloads and Web UI assets.

The G1 candidate must preserve that patch and carry exact source/patch/binary
hashes. New upstream Web UI files must be reconciled with the existing override
assets; matching the old binary's name is insufficient. Candidate preparation
does not overwrite the active executable, data, units or overrides. A reviewed
host transaction needs a consistent stopped-service backup, retained prior
executable/assets, health checks and the restoration sequence in CLUSTER_SCENE.md.
