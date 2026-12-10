# OpenLinkHub Plasma backend integration reference

Delivery planning moved to [OpenLinkHub #14](https://github.com/kodiakdirus/OpenLinkHub/issues/14)
and its child issues. The existing filename is retained for issue links.
This document holds architecture, compatibility constraints and design
requirements; it does not maintain a phase schedule or current task status.

Implemented endpoint semantics are documented in [CONTRACT_V1.md](CONTRACT_V1.md)
and the lighting/cooling references linked from the [roadmap index](COMPLETION_PLAN.md).
[BACKEND_ROUTE_INVENTORY.md](BACKEND_ROUTE_INVENTORY.md) and
[control-coverage.json](control-coverage.json) are the source coverage references.
[G0_G1_VALIDATION.md](G0_G1_VALIDATION.md) records the dated G0/G1 candidate checks.

## Architecture

Keep one hardware authority and offer two first-class clients:

```text
Corsair hardware
       │
OpenLinkHub Go service
       ├── existing Web client
       ├── native Plasma client
       └── read-only monitoring integrations
```

The Go service remains responsible for USB access, device discovery, capability
truth, validation, safety limits, persistence, automation, and recovery. The
Plasma application presents that state through Qt models and submits typed
commands. It never opens HID devices or edits files in `database/` directly.

“Expose every capability” means that every registered route and every
service-owned feature has one documented disposition:

1. a clear user-facing control;
2. background state used by another control;
3. an advanced/diagnostic control;
4. an intentionally unavailable control with a reason; or
5. a backend contract gap that must be filled before the UI can expose it.

A raw API operation does not require its own button.

## Source-derived API facts

- Route counts and registration coverage are maintained only in
  [BACKEND_ROUTE_INVENTORY.md](BACKEND_ROUTE_INVENTORY.md). `/api/metrics` is
  conditional on `config.metrics`.
- The default listener is `127.0.0.1:27003`. The current API has no
  authentication boundary, so the desktop client must default to loopback and
  must not silently expose the listener on another interface.
- JSON responses use a loose envelope containing `code`, `status`, `message`,
  and one of `data`, `device`, `devices`, or `dashboard`.
- Many validation failures still return HTTP 200 with `status: 0`. The client
  must normalize both HTTP failures and envelope failures.
- Most writes decode one very large catch-all `requests.Payload`. The native
  client must use narrow command types rather than reproduce that object in QML.
- `/api/devices/` returns a partial wrapper whose per-device `GetDevice` value
  is a product-specific Go structure. The partial wrapper deliberately removes
  stable product/device type data, so UI capability inference from it is not a
  durable contract.
- The legacy Web UI injects state into HTML. The additive service/snapshot
  contract now exposes build, scheduler and LCD summaries; complete editor
  inventories, ranges and validation still need operation-specific contracts.
- Existing “user profiles” are device-local snapshots. They are not the
  cross-device global profiles represented by the prototype.
- Prometheus telemetry already covers product information, temperatures, RPM,
  storage temperature, CPU temperature, and GPU temperature when metrics are
  enabled.

## Native client boundary

The production client should keep QML presentation-only:

```text
QML pages and dialogs
        │ properties, signals, Qt roles
Application store / view models
        │ typed domain operations
Repositories and legacy adapters
        │ normalized models and errors
Qt network transport
        │ HTTP/JSON or file transfer
OpenLinkHub loopback API
```

Client boundary requirements:

- PyQt6/QML remains acceptable for the first production-capable client.
- Use Qt's asynchronous network stack so requests share the Qt event loop.
- QML must not construct URLs, decode arbitrary JSON, or decide whether a
  device supports a feature.
- One transport handles timeouts, cancellation, content types, response
  envelopes, and connection state.
- Narrow repositories expose inventory, telemetry, cooling profiles, lighting
  profiles, device profiles, global profiles, and service administration.
- Legacy adapters translate the current product-specific payloads into domain
  models until an additive versioned API is available.
- Mutations return a command result containing status, user-safe message,
  validation details, changed revision, and whether a refresh is required.

## Additive backend contract requirements

These are design requirements, not a list of wholly missing endpoints. Service,
capability and snapshot documents already implement part of this surface; use
[CONTRACT_V1.md](CONTRACT_V1.md) for their published semantics. Remaining feature
contracts belong to the workstreams under [#14](https://github.com/kodiakdirus/OpenLinkHub/issues/14),
and structural changes to [#13](https://github.com/kodiakdirus/OpenLinkHub/issues/13).
The existing Web UI must continue to work through compatible legacy routes.

### Service descriptor and health

Provide a machine-readable descriptor containing:

- API and service version;
- build information;
- listener mode and whether the connection is local;
- service/manual/frontend/metrics state;
- device discovery state;
- persistence health;
- feature flags;
- restart-required settings;
- warnings such as unavailable sensor sources or permissions.

The health response must not leak secrets, arbitrary paths, or log contents.

### Capability manifest

Add one normalized capability document. At minimum it should identify:

- stable device ID, product ID/type, semantic device type, firmware, online
  state, transport, battery support, and paired/dongle relationships;
- channels and their stable IDs, labels, temperature/RPM values, pump/fan/probe
  role, PWM mode, RGB zones/LED count, LCD attachment, and topology;
- supported operations and valid ranges/options for each device or channel;
- available profile types and whether hardware/offline profiles are supported;
- environment-dependent features such as PipeWire audio, virtual gamepad,
  motherboard PWM, memory control, OpenRGB, metrics, and display geometry.

The UI generates device tabs from these semantic features. Product names may
choose presentation details, but they must not be the authorization predicate.

### Complete read contracts

Coverage requirements for normalized reads, including existing summaries and
additional editor/job contracts:

- scheduler and lights-out state;
- build, version, system, and service configuration summaries;
- custom LCD profile/mode inventory;
- active and saved device profile inventory in normalized form;
- safe configuration values and restart requirements;
- long-running backup, restore, upload, or reinitialization job status.

### State revisions and events

Add a monotonically increasing state revision and an event stream or equivalent
change feed for device add/remove, telemetry, active-profile, job, and service
state changes. Polling remains a fallback. Commands should accept an expected
revision where stale writes could overwrite newer state.

### Validation and dry run

Safety-sensitive and compound changes need a backend validation operation that
returns:

- resolved targets and references;
- unsupported or offline devices;
- range and dependency errors;
- warnings;
- restart requirement;
- the state revision against which validation occurred.

The backend remains the final validator even when the UI has already constrained
inputs.

## Capability-to-interface map

This is a design mapping, not a statement that every listed control is live.

| User workspace | Backend capabilities presented there |
|---|---|
| Overview | Connection/health, active global profile, device health, CPU/GPU/storage telemetry, liquid/probe temperatures, fan/pump RPM, battery state, warnings, and user-selected dashboard cells |
| Profiles | Global compositions, purpose-specific cooling/lighting/LCD/audio/input/device profiles, app/game launch rules, missing-device policy, validation, import/export, and activation history |
| Devices | Discovery, topology, firmware/build identity, labels, positions, channel roles, per-device snapshots, hardware/offline behavior, pairing/dongle relationships, and only the tabs supported by the manifest |
| Cooling | Temperature sources, probes, fixed and graph curves, fan/pump assignment, zero-RPM policy, PWM operating mode, PSU fan mode, live RPM/temperature, and protected manual tests |
| Lighting | RGB profile editor, static/global/per-zone color, gradients, temperature reactions, clusters, adapters/strips, LED layout, hardware lighting, brightness, OpenRGB ownership, and lights-out behavior |
| Input | Keyboard profiles/layout/dial/polling/sleep/brightness/debounce, assignments, macros, actuation, performance locks, FlashTap, mouse DPI/gestures/polling/sensor options, controller maps/curves/emulation/vibration/sleep |
| Audio | Headset assignments, sleep, mute indicator, ANC, sidetone, wheel behavior, equalizers, output device, virtual audio, controller audio, and media state/control |
| Displays | LCD attachment, modes/custom layouts, sensor selection, rotation, brightness, images/animation uploads, panel placement, and Xeneon/display geometry |
| Automations | Existing time-based RGB/LCD schedule, display-idle lights out, global-profile process rules, priority/conflict policy, restore-on-exit, and automation history |
| Integrations | OpenRGB ownership, Prometheus, future Plasma System Monitor sensor publication, system tray, media/PipeWire, and environment capability checks |
| Service | Health/version, safe configuration, supported-device exclusions, backup/restore, language, diagnostics, permissions, logs, and restart-required changes |

Purpose-specific profiles remain independently editable. A global profile
references their stable IDs and versions; it does not flatten them into an
opaque duplicate.

## Registered route-family disposition

The detailed registration inventory is in [BACKEND_ROUTE_INVENTORY.md](BACKEND_ROUTE_INVENTORY.md). The
user-facing disposition is:

| Route family | Disposition |
|---|---|
| Versioned contract, root, CPU/GPU/storage, battery | Contract-first service/capability/snapshot reads and guarded commands plus compatibility/background telemetry; formatted and clean temperature duplicates collapse into one typed value |
| `devices`, `label`, `position`, `operatingMode` | Device inventory/topology and capability-gated device or cooling controls |
| `temperatures`, `speed`, `psu` | Cooling workspace; manual speed is a protected diagnostic session |
| `color`, `brightness`, `argb`, `hub`, `led`, `misc`, `scheduler` | Lighting editor, topology, hardware lighting, brightness, and Automations; helper reads stay internal |
| `keyboard`, `mouse`, `controller`, `input`, `macro` | Input workspace and reusable macro library; key lookup routes remain background helpers |
| `headset`, `audio`, `media` | Audio workspace; media reads/commands appear only when the environment supports them |
| `lcd`, `display` | Displays workspace with capability-gated file upload |
| `dashboard` | Migrate useful presentation preferences into client-local settings; backend-owned device selection remains a compatibility feature |
| `userProfile` | Per-device snapshot library, surfaced under the relevant device and available to global composition |
| `metrics` | Read-only Integrations feature; conditional and advanced |
| `systray` | Background compatibility data for tray integration |
| `backup`, `restore`, supported devices, language | Service workspace; restore is destructive and requires preview/confirmation |

No raw helper endpoint gets its own navigation destination merely to satisfy
coverage. Coverage is proven by mapping routes to a domain operation and testing
that every registered route has a disposition.

## Global profile contract

Design reference for [G6 / #7](https://github.com/kodiakdirus/OpenLinkHub/issues/7);
this composition engine is not an implemented API.

A global profile is backend-owned and contains stable references such as:

- cooling profile and per-channel exceptions;
- lighting scene plus hardware-lighting behavior;
- keyboard, mouse, controller, headset/audio, and LCD profile assignments;
- optional per-device snapshot references;
- automation rules, priority, restore-on-exit behavior, and fallback profile;
- missing/offline device policy;
- schema version and revision.

Names are presentation; references use immutable IDs. Renaming a component must
not break a global profile.

Suggested additive operations:

- list/read/create/update/delete global profiles;
- validate a draft against a specified state revision;
- preview the resolved change set;
- apply with an idempotency key and expected revision;
- read the active profile and last apply report;
- list automation rules and recent activation decisions.

Apply sequence:

1. snapshot relevant current service state;
2. resolve every referenced component;
3. validate every target, range, safety invariant, and missing-device rule;
4. produce the complete plan before touching hardware;
5. apply safety-critical cooling state and then the remaining components;
6. persist the active global profile only after success;
7. on failure, perform backend-owned best-effort rollback and return an explicit
   per-component report.

The UI must never approximate atomic apply with an untracked chain of legacy
requests.

## Cooling and destructive-operation safety

- Pump minimums, valid PWM modes, temperature-source validity, and emergency
  behavior are service policy, not client policy.
- A lost desktop connection must not stop the service's monitoring or fan
  control.
- Manual fan/pump output is an explicitly timed test with visible target,
  remaining duration, and automatic reversion.
- Cooling changes use edit, validate, apply, verify. The UI shows observed
  profile/RPM state after apply rather than assuming success.
- The client must not toggle the service's `manual` configuration merely because
  it is a custom UI; that mode disables normal temperature monitoring and
  automatic speed adjustment.
- Restore, supported-device removal, device reinitialization, and any future
  firmware operation require target-specific confirmation and a backout or
  recovery description.
- Backup and restore are file-transfer jobs, not ordinary JSON toggles.
- Remote/non-loopback service connections are out of initial scope. Supporting
  them later requires an authentication and transport-security design.

## Plasma System Monitor sensors

Design reference for [G7 / #3](https://github.com/kodiakdirus/OpenLinkHub/issues/3).

The existing optional Prometheus endpoint is useful but does not by itself make
Corsair telemetry native Plasma sensors.

Plan a read-only bridge with two layers:

1. the service publishes a normalized sensor catalog and current values, with
   stable sensor IDs, units, labels, availability, device/channel identity, and
   timestamps;
2. an optional KDE integration publishes those values through the Plasma system
   monitoring framework.

The bridge receives no hardware-control authority. The Plasma client exposes an
Integrations page where users can enable publication and choose sensors such as
coolant temperature, probe temperatures, pump/fan RPM, battery, and PSU values.
Prometheus remains available independently for non-Plasma monitoring.

The exact KDE plugin boundary should be confirmed against the installed Plasma
development API before implementation; the service-side sensor schema should
not depend on that choice.

## Shared command acceptance requirements

Each operation records its read source, valid targets/options/ranges, typed
command, persistence behavior, refresh/cache invalidation, verification, and
recovery behavior. Extend the existing application-service/adaptor boundary;
keep device access and policy in the Go service and URLs out of QML.

Acceptance requires capability-based authorization, stale-state rejection,
correct handling of HTTP-success/backend-failure responses, unplug/reconnect
and timeout cases, duplicate-submit protection, preserved drafts, keyboard
access, and Demo issuing no commands. Uncertain writes trigger observation,
not blind retries. Report observed service state, durable save, and physical
acceptance separately. Keep legacy Web UI behavior compatible and test
concurrent Web/GUI changes rather than assuming revision checks cover legacy
writers automatically.

Each implemented workflow produces a bounded PR, automated evidence, a current
capability matrix, and a short live acceptance procedure. Add tests for the behavior being
introduced; do not repeatedly run unrelated suites after unchanged checks pass.

## Verification strategy

- Unit tests for the envelope parser, error normalization, domain adapters,
  capability predicates, profile references, and stale revision handling.
- Golden fixture tests for every supported product family represented in
  `src/devices/`.
- A mock HTTP service for success, validation failure, malformed data, delay,
  disconnect, reconnect, device hotplug, and partial global-profile failure.
- Backend contract tests for additive endpoints and legacy-Web-UI compatibility.
- Route coverage test generated from `setRoutes()`.
- No-hardware smoke tests that instantiate every workspace and capability shell.
- Opt-in live-hardware tests with an inventory snapshot, explicit target list,
  observed-state verification, and a safe restoration step.
- Accessibility checks for keyboard navigation, focus, labels, contrast, reduced
  motion, and non-color status cues.

## Presentation state across refresh

The client treats periodic telemetry replacement as data
freshness, not navigation or a connection transition. Stable device IDs and tab
names preserve semantic selection, while a presentation-stable tab-button model
also preserves the control-owned visible indicator. Routine background polls
retain the last known connection state; only initial entry, Demo-to-Live, and
offline recovery present a Connecting state.

Header identity/capability data and device-lighting target/effect collections
are replaced only when their normalized signatures change. This allows live
measurements to refresh without rebuilding unchanged application chrome,
comboboxes, or effect-library delegates. Regressions cover both semantic tab
selection and the actual `TabBar.currentIndex`, plus the absence of a transient
Connecting state during an established background refresh.

The Devices workspace likewise keeps its search control and card model mounted
through telemetry-only replacement. Card order is normalized because the
legacy inventory originates in a Go map and therefore has no stable iteration
order. Hidden records are not treated uniformly: internal cluster/helper
records remain excluded, while recognizable receiver/dongle transports are
shown as user-relevant devices with an explicit warning when the legacy API
does not expose their paired-device inventory.

## VOID ELITE Wireless revision support

Tracked by [#6](https://github.com/kodiakdirus/OpenLinkHub/issues/6).

The recorded hardware inspection identified a separate service-support gap for the
connected CORSAIR VOID ELITE Wireless revision. Linux enumerates its headset and
dongle as USB product IDs `0a54` and `0a55`, but the current OpenLinkHub device
register includes only the earlier VOID ELITE dongle product ID `0a51`.
Consequently no headset object reaches `/api/devices/` or `/api/batteryStats`.
The client must not synthesize a controllable headset from raw USB presence;
support requires a separately reviewed backend driver/USB-ID change and
hardware validation before the normal capability adapter can expose it.
