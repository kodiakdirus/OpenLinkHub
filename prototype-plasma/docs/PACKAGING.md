# Independent client packaging

Application ID: `io.github.kodiakdirus.OpenLinkHubPlasma`.
Executable: `openlinkhub-plasma`. Current alpha: `0.1.0a2`.
The ID belongs to this community fork; adoption upstream can be discussed
without blocking testing. Preserve one source tree while shipping the client
on its own schedule. This package does not include the Go service.

## Build

Install Flatpak, flatpak-builder, AppStream compose/validation tools, Python 3,
and setuptools >=77. Add Flathub to your user installation:

```bash
flatpak remote-add --user --if-not-exists flathub https://flathub.org/repo/flathub.flatpakrepo
python3 prototype-plasma/scripts/build-release.py --output prototype-plasma/dist
prototype-plasma/scripts/build-flatpak.sh
```

The Flatpak script fetches the matching KDE Platform/SDK and PyQt BaseApp,
builds the package, runs Demo smoke and fixture tests, then emits a `.flatpak`
bundle and checksum under `prototype-plasma/dist`. `FLATPAK_BUILDER` can point
to a specific builder executable. All build/dependency installation is per-user.
The runtime branch is pinned in the manifest; individual runtime commits track
that maintained branch. Build outputs record the actual commits in Flatpak metadata.

The source script emits a wheel, client-only source archive, and `SHA256SUMS`.
The wheel includes all QML and desktop assets. Native installation requires
distro-provided PyQt6, Kirigami, Qt Quick Controls/Layouts/Dialogs, the KDE desktop
style and Breeze icons. Do not mix a pip-downloaded Qt runtime with incompatible
distro QML plugins. For a native development install, use a virtual environment
with system site packages and install the wheel with `--no-deps`.

The client source archive builds outside the Go repository. Service-source audit
tests need the full repository; runtime/client tests use bundled fixtures.

## Release workflow

Publication and release acceptance are tracked in
[#9](https://github.com/kodiakdirus/OpenLinkHub/issues/9). These are build and
review procedures, not a claim that a candidate has been published.

`.github/workflows/plasma-package.yml` builds on relevant pull requests and
manual dispatch. Artifacts are available from the workflow run. A
`plasma-v0.1.0a2` tag additionally creates a **draft prerelease**, leaving public
publication to a maintainer. Tag and application versions must match.

Before publishing that draft:

- Review the bundle, wheel, source archive, checksums and release notes.
- Record the tested service build/commit and which features were exercised.
- Check a clean user installation and a non-Plasma desktop, including the
  diagnostics save portal; automated offscreen tests do not cover the real portal.
- Attach Demo screenshots without private device names and retain the alpha label.

Publish downloadable bundles first. A signed Flatpak repository/update feed and
Flathub submission can follow once the app identity and compatibility policy
are settled. The initial workflow does not submit to Flathub or update a service.

## Upstream contribution boundaries

Prepare focused reviews for (1) additive service/API changes with their own
service tests, and (2) this optional desktop client and its packaging. Describe
the client as an HTTP consumer and keep device access, policy, and persistence
in the service. Upstream builds must not acquire GUI dependencies unless the
desktop target is explicitly selected. Do not create a separately maintained
copy of the client just to distribute binaries.

The client carries the repository's GPLv3 license. Release artifacts retain it;
the source archive accompanies the binary package. AppStream metadata is CC0.

References: [KDE Python Flatpak packaging](https://develop.kde.org/docs/getting-started/python/python-flatpak/),
[Flatpak sandbox permissions](https://docs.flatpak.org/en/latest/sandbox-permissions.html).

## Backend installer design constraints

The installer is not implemented. [#5](https://github.com/kodiakdirus/OpenLinkHub/issues/5)
owns the I0–I3 sequence, dependencies and acceptance status. The following
constraints retain the transaction design from the former completion plan.

The user-facing action is **Install compatible backend** or **Upgrade backend**.
Use a versioned, tested backend package built from a known upstream commit plus
the published compatibility changes. Do not compile or apply an unreviewed
source patch on the user's machine. Preserve the installed service's provenance
and explicitly handle locally modified builds, including device-specific fixes.

The initial target matrix is recorded in [G0_CONTROL_INVENTORY.md](G0_CONTROL_INVENTORY.md).
Support for additional package formats and distributions gets its own evidence;
manual, user-service, container and custom installations are detected and given
a truthful supported action or migration explanation.

The Flatpak permission model limits host filesystem, process and D-Bus access;
use a specific helper bus name rather than broad host access. The bootstrap
must be proven in the target sandbox. [Flatpak permissions](https://docs.flatpak.org/en/latest/sandbox-permissions.html)

The OpenURI portal can hand a file to a host application; it does not itself
install packages. Test package-handler availability and the return-to-app flow
on each claimed desktop. [OpenURI portal](https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.OpenURI.html)

The helper, rather than the GUI, checks authorization using polkit, with the
desktop's authentication agent handling credentials. Separate install/upgrade,
rollback and destructive removal actions. [polkit architecture](https://raw.githubusercontent.com/polkit-org/polkit/master/docs/man/polkit.xml)

PackageKit exposes package transactions, but adapter availability and policy
must be verified on the supported distributions; it is not a universal bootstrap
assumption. [PackageKit transaction interface](https://raw.githubusercontent.com/PackageKit/PackageKit/main/src/org.freedesktop.PackageKit.Transaction.xml)

### Transaction and recovery requirements

1. Inspect installation ownership, active system/user units, executable/version,
   API capabilities, relevant permissions, package provenance, disk space,
   dependencies and competing instances. Do not equate a connection failure with
   an absent service. Keep the listener local.
2. Fetch and verify a pinned release before stopping the current service. Show
   current → proposed version, feature changes, affected service/data/rules,
   restart interruption, backup location and rollback eligibility.
3. Obtain authorization for that reviewed transaction. The helper accepts a
   bounded operation/release identity, not arbitrary shell text or file targets.
   Use root-controlled staging and reject invalid archives and symlink/path
   traversal. Recheck the observed installation before mutation.
4. Take a consistent backup of executable/package identity, unit/drop-ins,
   configuration, profiles/assets and owned permission rules. Record which
   files and rules pre-existed; do not remove unrelated udev rules. Keep the
   current service running through download/staging and bound the stop interval.
5. Activate through the supported package/install mechanism. Verify service
   health, expected build and API, persistence and retained settings. Device
   inventory differences need explanation, not blind restoration because an
   unplugged device disappeared. GUI reconnect is part of success.
6. On failure, restore the previous compatible executable AND data schema when
   recovery is valid. Report rollback success only after checking it. Irreversible
   migrations block automatic upgrade until a supported recovery path exists.
   Define crash recovery at every transition; copying a new binary is not an
   atomic system-wide transaction.
7. Preserve job status when the GUI closes. Allow cancellation before activation;
   during activation, finish safely or recover rather than killing the helper
   midway. Uninstall preserves user data by default; removing data is separate.
