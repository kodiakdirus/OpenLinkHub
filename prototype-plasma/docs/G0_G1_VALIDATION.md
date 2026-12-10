# G0/G1 source validation — 2026-09-17

Historical candidate evidence for [G1 / #11](https://github.com/kodiakdirus/OpenLinkHub/issues/11).
Use that issue for current review/deployment status; this record describes the
candidate tested before the subsequent planning-document cleanup.

G0 inventory and G1 implementation are ready for review. G1's physical gate
remains pending. No active-service deployment, restart or lighting change was
performed during this implementation pass.

| Check | Result |
| --- | --- |
| Python/QML suite | 87 tests passed, including Cluster controls under Basic and KDE Breeze |
| Full Go suite, working source | Passed in the isolated Go 1.25 builder |
| Full Go suite, candidate + K100 patch | Passed |
| Race tests, candidate | Passed: application/lighting, cluster, server, k100airW, k100airWU |
| Candidate backend build | Passed; host dynamic dependencies resolve |
| Installed GUI wheel outside checkout | Passed; all 11 workspaces, 7 device shells and 37 tabs instantiate without QML warnings |
| Breeze rendering | Inspected; dialog sizing/insets and draft controls verified |
| Control and route coverage | 35 QML sources, 154 literal Demo definitions, 174 registered API routes |
| Real service restart / physical lighting | Pending, not replaced by fixture reload tests |
| New Flatpak build and installed sandbox walkthrough | Not run in this pass; remains release/I0 evidence |
| In-app installer | I0–I3 remain unimplemented |

Local review artifacts are stored in the ignored directory
`prototype-plasma/dist/g1-review/`. `manifest.json` records the base commit,
exact patched-source archive, K100 patch, builder image, binary and GUI package
SHA-256 identities. `SHA256SUMS` covers the bundle. Test logs and a rendered
fixture screenshot are included. The screenshot is a controlled test, not a
capture of the user's physical hardware state.

The build identifies itself as `0.8.9-g1-review-k100-5bf095c1`. It includes
uncommitted G1 source changes plus the preserved local K100 toggle patch; the
base commit alone does not identify the candidate. The GUI package retains
the existing development version `0.1.0a2`; this review wheel is not a new
published release and its hash distinguishes it from earlier alpha wheels.

Review [the Cluster acceptance procedure](CLUSTER_SCENE.md) and the bundle's
`DEPLOYMENT_REVIEW.md` before activating the candidate. Its staged drop-in is
not installed. It replaces the executable only for that reviewed activation and
binds the matching candidate Web assets over the service's old paths, preserving
the K100 Web changes alongside the new upstream assets.
