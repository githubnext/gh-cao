# Topology solver

This Go package resolves CAO deployment requirements offline and generates
review-only Azure deployment bundles, including Container Apps and compact
hosted Go deployments.

The solver derives dependencies from generated **TOSCA Simple Profile 1.3**
node-template requirement assignments and uses a deterministic standard-library
topological sort. No TOSCA or graph Go library is needed; the existing YAML
library handles the generated template. It does not parse arbitrary TOSCA or
cloud archives, and is not an ARM scheduler or source of deployment authority.

For operator instructions and the requirements schema, see the
[deployment bundle guide](../../docs/deployment-topology.md). The
[architecture](../../ARCHITECTURE.md) describes the surrounding CLI and
deployment boundaries.

## CLI usage

```sh
gh cao deploy init --deployment azure-container-apps --out /private/operator/requirements.yaml
# Edit the sample's identities, feature choices and Key Vault references.
gh cao deploy generate --config /private/operator/requirements.yaml \
  --out /private/operator/azure-plan
gh cao deploy check /private/operator/azure-plan
```

The output's parent directory must already exist. Initialization and generation
refuse to overwrite existing destinations. Generated files are owner-only.
Samples contain synthetic identities and documentation-only networks; replace
them before any separately approved deployment.

Generation requires Microsoft's standalone `bicep` executable on `PATH`.
`BicepCLI` compiles every emitted Bicep template with
`bicep build --no-restore --stdout`, surfacing compiler and linter diagnostics.
There is no automatic tool download or module restore. Initialization and
offline bundle checking do not require Bicep, Aspire, Node.js or Azure access.

Container Apps generation also requires the Aspire CLI 17.0.0 and the CAO Go
AppHost (`server/aspire/apphost.go`; the CLI's `--apphost` flag selects it).
`AspireCLI` runs `aspire publish --apphost <apphost.go> -o <stage>/aspire
--non-interactive --nologo` with `CAO_ASPIRE_DEPLOYMENT=azure-container-apps`,
or `full-azure` when the session data lake is selected, and passes
`PLACEHOLDER` for every AppHost parameter so no secret reaches publication.
The published subscription-scoped `aspire/main.bicep` and its modules are
hashed into `manifest.json`; `parameters.json` is an ARM parameter document
keyed by the AppHost's Bicep parameter names, with Key Vault references for
secrets. Generation rejects any parameter the published template does not
declare. Compact profiles keep their embedded Bicep templates.

## Supported profiles

Only the `azure` backend and requirements version `1` are implemented.

| Deployment | Hosting and database | Feature scope |
| --- | --- | --- |
| `single-vm` | Hosted Go and local PostgreSQL on one persistent VM | Public OAuth; co-resident continuous collection |
| `minimal-azure` | Hosted Go VM and private Azure PostgreSQL | Public OAuth; co-resident continuous collection |
| `azure-container-apps` | Container Apps Consumption and private Azure PostgreSQL | Public OAuth; always-on collector app; staged runtime activation; optional separately staged session lake and webhook gateway hosts |

Continuous native collection is the only hosted acquisition path; Actions
snapshot ingestion and `features.acquisition` were removed, and requirements
that still set `features.acquisition` are rejected. `collection.go` validates the
collection App, inventory digest and control repository; every profile requires
the collection App private-key reference.

`full-azure` is an initialization sample selecting `azure-container-apps` with
session lake and webhook gateway hosts, not another `features.deployment` value. Unsupported
combinations fail rather than silently adding services or changing profiles.

## Resolution pipeline and code map

1. **Parse requirements** (`model.go`): `Parse` applies feature defaults and
   rejects unknown fields, invalid types, nulls, aliases, multiple YAML documents
   and input larger than 1 MiB.
2. **Validate the provider contract** (`solve.go`, `compact.go`,
   `container_apps.go`): `Solve` checks feature compatibility,
   parameters, OAuth allowlists, explicit retention and Key Vault references
   against the selected embedded ARM parameter definitions.
3. **Resolve dependencies** (`tosca.go`, `graph.go`): extract nodes and edges
   from TOSCA node-template requirement definitions and assignments, then order
   and verify the exact component, dependency and node-kind contract. The
   resolver supports this generated profile, not arbitrary cloud formats.
4. **Review declared architecture** (`rules.go`): `ReviewRules` produces strict
   errors and advisory warnings. Bundle generation rejects strict errors;
   findings describe declared configuration, not observed readiness.
5. **Build and check the bundle** (`bundle.go`, `bicep.go`, `diagrams.go`):
   render embedded templates and runbooks, publish the Aspire AppHost for
   Container Apps, validate Bicep in a private staging directory, bind outputs with SHA-256 hashes, and check the resulting bundle.

The main package entry points are:

| API | Purpose |
| --- | --- |
| `ExampleFor`, `InitExample` | Read or exclusively write a shipped requirements sample |
| `Parse`, `Solve` | Convert YAML requirements into validated topology, TOSCA and Azure parameters |
| `Generate` | Generate a checked bundle; requires a non-nil `BicepValidator`, and a `Publisher` for Container Apps |
| `Check` | Re-resolve requirements and verify bundle contents, hashes and dependency order; reject drift, orphaned outputs and symlinks |
| `CheckTopology` | Validate a topology projection against its selected feature contract |

Bundles include `requirements.yaml`, `parameters.json`, `topology.yaml`,
`topology.json`, `manifest.json`, architecture diagrams, rule reports, Bicep
templates (embedded for compact profiles, `aspire/` publish output for
Container Apps), operator runbooks and validation/what-if scripts. Optional feature
infrastructure is included only when selected.

## Safety boundaries

Requirements contain non-secret parameters and existing Key Vault secret
**names/references**, never credential values. The package does not acquire
credentials, contact Azure, deploy resources or grant access.

Only the bounded generated TOSCA profile is resolved; arbitrary TOSCA imports,
CSARs, lifecycle operations and user scriptlets are not supported. External
prerequisites remain explicitly unverified: dependency order does not prove
vault access, network connectivity, successful provisioning, runtime activation,
backups or compliance.

YAML bundles are review artifacts, not apply plan files. Use a separately
approved Azure deployment process; generation never deploys or migrates existing
resources.

## Maintenance and validation

Run from the repository root:

```sh
go generate ./internal/topology
go test ./internal/topology
```

Regenerate assets after changing the compact template contract. The generator
compiles the compact ARM parameter contract into
`assets/compact/main.generated.json`. Do not hand-edit this generated snapshot;
regeneration requires the official Bicep CLI on `PATH`. The Container Apps
requirement contract is defined in Go (`parameters.go`); keep
`AppHostParameters` aligned with `server/aspire/publish.go`.

Tests cover engine constraints, dependency contracts, fail-closed requirements,
architecture rules, deterministic bundles, drift/symlink rejection, the Aspire
publish contract and compiler behavior. `TestDeploymentSamples` compiles the
compact samples with the actual Bicep compiler; missing Bicep is a failure, not
passing evidence. Container Apps samples publish the real AppHost and are
skipped when the Aspire CLI is not on `PATH`.
