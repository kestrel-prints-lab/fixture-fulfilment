# fixture-fulfilment

Print fulfilment services (Go, chi). A **test fixture** for an internal, read-only
architecture-inventory tool (Phase A). It contains ordinary business code, no vulnerable code, and is not meant to be run against.

Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Edit the topology, not these files.

| Folder | Framework | Build |
|---|---|---|
| `services/print-queue/` | chi | label vcs.path (build.yml calls build-go.yml with a literal `service` input) |
| `services/warehouse/` | chi | label vcs.path (build.yml calls build-go.yml with a literal `service` input) |
| `services/label-render/` | chi | label vcs.path (build.yml calls build-go.yml with a literal `service` input) |
| `services/shipping/` | chi | label vcs.path (build.yml calls build-go.yml with a literal `service` input) |
| `services/carriers/` | chi | label vcs.path (build.yml calls build-go.yml with a literal `service` input) |
| `services/tracking/` | chi | label vcs.path (build.yml calls build-go.yml with a literal `service` input) |
| `services/returns/` | chi | label vcs.path (build.yml calls build-go.yml with a literal `service` input) |
| `services/packaging/` | chi | label vcs.path (build.yml calls build-go.yml with a literal `service` input) |
| `services/partner-gw/` | chi | label vcs.path (build.yml calls build-go.yml with a literal `service` input) |

Licence: MIT.
