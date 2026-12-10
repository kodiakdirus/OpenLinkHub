# Completion roadmap — GitHub navigation

The active roadmap is [OpenLinkHub #14](https://github.com/kodiakdirus/OpenLinkHub/issues/14).
Its child issues own scope, dependencies, next actions, acceptance and status.
The former local gate schedule was reconciled there; this file retains its
existing path for links from issues and older documentation.

This is a navigation index, not a second backlog or status report.

| Workstream | Owning issue | Technical reference / recorded evidence |
| --- | --- | --- |
| Inventory and common requirements (G0) | [#14](https://github.com/kodiakdirus/OpenLinkHub/issues/14) | [Control inventory](G0_CONTROL_INVENTORY.md), [integration reference](BACKEND_INTEGRATION_PLAN.md) |
| RGB Cluster (G1) | [#11](https://github.com/kodiakdirus/OpenLinkHub/issues/11) | [Scene contract and acceptance procedure](CLUSTER_SCENE.md), [dated validation](G0_G1_VALIDATION.md) |
| Lighting editing (G2) | [#12](https://github.com/kodiakdirus/OpenLinkHub/issues/12) | [Assignment design](LIGHTING_COMMAND_DESIGN.md), [ownership contract](LIGHTING_OWNERSHIP_DESIGN.md) |
| Cooling (G3) | [#8](https://github.com/kodiakdirus/OpenLinkHub/issues/8) | [Existing fan-curve behavior](COOLING_CURVES.md) |
| Input (G4) | [#10](https://github.com/kodiakdirus/OpenLinkHub/issues/10) | [Route inventory](BACKEND_ROUTE_INVENTORY.md) |
| Audio and displays (G5) | [#4](https://github.com/kodiakdirus/OpenLinkHub/issues/4) | [Route inventory](BACKEND_ROUTE_INVENTORY.md) |
| Profiles and automation (G6) | [#7](https://github.com/kodiakdirus/OpenLinkHub/issues/7) | [Composition design](BACKEND_INTEGRATION_PLAN.md#global-profile-contract) |
| Integrations and administration (G7) | [#3](https://github.com/kodiakdirus/OpenLinkHub/issues/3) | [Sensor bridge design](BACKEND_INTEGRATION_PLAN.md#plasma-system-monitor-sensors) |
| Backend installer (I0–I3) | [#5](https://github.com/kodiakdirus/OpenLinkHub/issues/5) | [Packaging and installer constraints](PACKAGING.md) |
| Community alpha release | [#9](https://github.com/kodiakdirus/OpenLinkHub/issues/9) | [Testing guide](PUBLIC_TESTING.md), [draft release notes](ALPHA_RELEASE_NOTES.md) |
| Backend hardening | [#13](https://github.com/kodiakdirus/OpenLinkHub/issues/13) | [Source audit](BACKEND_ORGANIZATION_AUDIT.md) |
| VOID ELITE 0a54/0a55 support | [#6](https://github.com/kodiakdirus/OpenLinkHub/issues/6) | [Observed support gap](BACKEND_INTEGRATION_PLAN.md#void-elite-wireless-revision-support) |
| Runtime recovery / hardware-memory mode | [#1](https://github.com/kodiakdirus/OpenLinkHub/issues/1) | [Runtime contract and limitations](LIGHTING_RUNTIME.md) |

Repository documents retain contracts, design rationale, operating procedures and
dated evidence. A recorded test pass does not imply deployed or physically
accepted behavior. Service replacement, disruptive hardware acceptance and
publication use the reviewed execution scope recorded in their owning issues.
