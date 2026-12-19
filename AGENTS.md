# AGENTS.md — `Oblikovati.AddIns.OpenVSP`

 Communicate with the user in **ASD-STE100 Simplified Technical English** at all times.

## Architectural Invariants

- **Clean-room Apache-2.0 Go**: Write every package under `openvsp/` in pure Go (`CGO_ENABLED=0`, portable to `GOOS=js GOARCH=wasm`) with `SPDX-License-Identifier: Apache-2.0`. Link **only** `oblikovati.org/api` (`types`, `wire`, `client`, `wasmaddin`); keep cgo confined to the thin C-ABI trampoline (`export.go`, `hostcaller.go`). Use `reference/OpenVSP/` strictly as a mathematical specification and black-box numerical **oracle**.
- **Off-thread session safety**: `ObkAddInActivate`, `ObkAddInNotify`, and `ObkAddInAutomation` execute on the host session goroutine. Update local mutex-guarded state and return immediately; dispatch every `client` RPC, loft evaluation, mesh build, B-Rep promotion, and solver run onto a `WaitGroup`-tracked worker goroutine, draining all workers in `ObkAddInDeactivate`.
- **Contract-first host boundaries**: When a feature requires a new host capability, land it first in `../Oblikovati.API` (`types` → `contract` → `wire` → `client` → `make generate`), then implement and route it in `../Oblikovati` before calling `api/client` here. Import every wire constant and DTO from `oblikovati.org/api/wire`.
- **Lineage-preserving B-Rep promotion**: Keep the **Vehicle** as the upstream declarative recipe. Preview interactive drags and run iterative solvers (`Fit Model`, `Snap-To`, `Aero_Center`) in memory + `ClientGraphics`; commit one atomic `Transaction` updating affected per-component **Promoted Base Features** (`NonParametricBaseFeature`) in place via `Features.Edit` with `AssociativeID`s hashed from immutable station, cap, quadrant, and **Sub-Surface Zone** IDs.
- **Host-native Design System chrome**: Build all UI through `oblikovati.org/api` Tier 4 Parallel Environment contracts (`ui.registerParallelEnvironment`, `1 + 1 + 1` docks, `TaskPanelSpec`, `ModalDialogSpec`, `dialogs.showFileDialog`, Pure SVG 1.1 dual-theme 3-layer icons, and perceptual `ClientGraphics` colormaps + `ViewportLegend`). Show an async DL1 confirmation (`prompts.show`, without `"Don't show again"`) before any destructive action; link reference images relative to the document by default; create independent copies on copy/`Individualize` actions.

## Implementation Loop

Execute every feature slice (`US-*`) through these four steps in order. Advance only when the step's **Gate** holds:

1. **Ground in Domain, ADRs, and Oracle**
   Read `GLOSSARY.md`, the governing ADRs, the target Epic (`docs/features/`), and the matching Ground School chapter + `reference/OpenVSP` formulas. If an `Oblikovati.API` prerequisite (`E12.3`) is unsettled, complete the `contract-first` change in `../Oblikovati.API` and `../Oblikovati` first.
   - **Gate**: Exact domain types match `GLOSSARY.md`, all required `api/client` methods exist in `../Oblikovati.API`, and concrete numerical `.vsp3` **oracle** inputs/expected outputs are recorded.

2. **Build Pure-Go Engine Slice (`openvsp/*`)**
   Implement the math, domain state, or solver logic with constructor-injected interfaces, explicit types, functions of **4–20 lines**, files **under 500 lines**, max **2 indentation levels** (early returns), and error messages naming the offending value and expected shape. Pair every function with unit tests using named fake host/solver structs (F.I.R.S.T.) and `.vsp3` **oracle** assertions.
   - **Gate**: `CGO_ENABLED=0 go test ./...` and `GOOS=js GOARCH=wasm go build .` succeed; changed packages achieve **>80% test coverage** and **<3% code duplication**; numerical results match the OpenVSP 3.57.1 **oracle** within documented tolerance.

3. **Wire Host B-Rep, Parameters, and Workbench UI**
   Connect the engine slice to `api/client`: synchronize curated **Published Parameters** under single-writer precedence, promote exact rational/NURBS B-Reps (`cm` database scaling from **Vehicle Unit**), and wire Design System v1.1 panels/icons/overlays.
   - **Gate**: Every promoted body passes `Body.Validate`; an in-place parameter edit preserves `FeatureID` and downstream native `Fillet`/`Hole` **lineage**; `Ctrl+Z` reverts the commit in one step; all UI surfaces obey the `1 + 1 + 1` dock budget, `40% / 60%` rows, `JetBrains Mono` unit formatting, and HUD safe zones.

4. **Run Full Gate and Foreground Live Test**
   Build the native `c-shared` add-in, install into the host, and drive the new workflow end-to-end in the foreground via `Oblikovati.AddIns.MCPBridge`, inspecting rendered viewport screenshots for visual or layout defects. Commit one logical PBI per commit (focusing commit messages on *what* and *why*, keeping granular commit history without squashing).
   - **Gate**: `make build`, `make build-wasm`, `make test`, `gplpurity`, `golangci-lint run`, SPDX header check, markdownlint, and the `MCPBridge` live test + screenshot check all pass with zero warnings.

## Context Pointers

Load only the documents triggered by your active task:

- **Naming types, packages, commands, or fields** → [`GLOSSARY.md`](GLOSSARY.md)
- **Licensing, clean-room rules, or `Human` rig assets** → [`docs/adr/0001-apache2-pure-go-core-and-clean-room-boundary.md`](docs/adr/0001-apache2-pure-go-core-and-clean-room-boundary.md)
- **`VSPAERO`, `SolverBackend`, `NativeGoSolver`, or `ExternalProcessSolver` IPC** → [`docs/adr/0002-two-tier-aerodynamic-solver-backend.md`](docs/adr/0002-two-tier-aerodynamic-solver-backend.md) and [`docs/features/09-aerodynamics-and-drag-analyses.md`](docs/features/09-aerodynamics-and-drag-analyses.md)
- **`AdvLink`, `.vsppart` custom components, or `.vspscript` execution** → [`docs/adr/0003-sandboxed-pure-go-angelscript-runtime.md`](docs/adr/0003-sandboxed-pure-go-angelscript-runtime.md)
- **B-Rep promotion, `AssociativeID` lineage, drag previews, or `Fit Model`/`Snap-To` commits** → [`docs/adr/0004-declarative-vehicle-authority-and-transactional-brep-promotion.md`](docs/adr/0004-declarative-vehicle-authority-and-transactional-brep-promotion.md) and [`docs/adr/0005-exact-rational-conics-on-brep-promotion.md`](docs/adr/0005-exact-rational-conics-on-brep-promotion.md)
- **Part multi-body vs. Master-Assembly realization, `DerivedParameterTables`, or `AssemblyJoints`** → [`docs/adr/0006-dual-part-multibody-and-master-assembly-realization.md`](docs/adr/0006-dual-part-multibody-and-master-assembly-realization.md)
- **`Vehicle Unit` scaling, `.vsp3` unit import, or `Published Parameter` sync** → [`docs/adr/0007-vehicle-unit-authority-and-curated-published-parameters.md`](docs/adr/0007-vehicle-unit-authority-and-curated-published-parameters.md) and [`docs/features/06-parameters-linking-presets-sets-and-attributes.md`](docs/features/06-parameters-linking-presets-sets-and-attributes.md)
- **Host kernel `Oblikovati.API` extensions (`E12.3`), `CFDMesh`, `FeaMesh`, or `POGS`** → [`docs/adr/0008-host-kernel-brep-delegation-and-pure-go-surface-mesher.md`](docs/adr/0008-host-kernel-brep-delegation-and-pure-go-surface-mesher.md) and [`docs/features/12-oblikovati-addin-integration.md`](docs/features/12-oblikovati-addin-integration.md)
- **`.opd` document persistence or `.vsp3` XML import/export round-tripping** → [`docs/adr/0009-canonical-opd-persistence-with-lossless-vsp3-envelope.md`](docs/adr/0009-canonical-opd-persistence-with-lossless-vsp3-envelope.md) and [`docs/features/11-file-import-and-export.md`](docs/features/11-file-import-and-export.md)
- **`FeaStructure`, `AeroStruct`, or `CalculiX`/`Elmer` `ObkAddInAutomation` handoff** → [`docs/adr/0010-cross-addin-multiphysics-handoff-via-automation-rpc.md`](docs/adr/0010-cross-addin-multiphysics-handoff-via-automation-rpc.md) and [`docs/features/10-cfd-trim-cad-structures-and-aeroelasticity.md`](docs/features/10-cfd-trim-cad-structures-and-aeroelasticity.md)
- **User stories & acceptance criteria by functional domain (`E01`–`E12`)** → [`docs/features/INDEX.md`](docs/features/INDEX.md)
- **UI tokens, Ribbon/Dock/Modal/TaskPanel anatomy, Pure SVG 1.1 icons, or Viewport `ClientGraphics`** → `/mnt/.vininas/projects/MCAD-Scenarios/Design/05-ADDIN-UI-EXTENSION-GUIDELINES.md`, `02-UI-COMPONENT-GUIDELINES.md`, `03-ICONOGRAPHY-GUIDELINES.md`, `04-VIEWPORT-AND-GEOMETRY.md`, and `tokens/design-tokens.json`
- **Aerospace formulas, Ground School tutorials, `.vsp3` oracle fixtures, or upstream C++ mapping** → [`reference/PORT-OVERVIEW.md`](reference/PORT-OVERVIEW.md) and [`reference/ground-school/INDEX.md`](reference/ground-school/INDEX.md)

## Code style

- Functions: 4-20 lines. Split if longer.
- Files: under 500 lines. Split by responsibility.
- One thing per function, one responsibility per module (SRP).
- Names: specific and unique. Avoid `data`, `handler`, `Manager`.
  Prefer names that return <5 grep hits in the codebase.
- Types: explicit. No `any`, no `Dict`, no untyped functions.
- No code duplication. Extract shared logic into a function/module.
- Early returns over nested ifs. Max 2 levels of indentation.
- Exception messages must include the offending value and expected shape.

## Comments

- Keep your own comments. Don't strip them on refactor — they carry
  intent and provenance.
- Write WHY, not WHAT. Skip `// increment counter` above `i++`.
- Docstrings on public functions: intent + one usage example.
- Reference issue numbers / commit SHAs when a line exists because
  of a specific bug or upstream constraint.

## Tests

- Tests run with a single command: `eg: go test`.
- Every new function gets a test. Bug fixes get a regression test.
- Mock external I/O (API, DB, filesystem) with named fake classes,
  not inline stubs.
- Tests must be F.I.R.S.T: fast, independent, repeatable,
  self-validating, timely.

## Dependencies

- Inject dependencies through constructor/parameter, not global/import.
- Wrap third-party libs behind a thin interface owned by this project.

## Structure

- Follow the framework's, sdk's language's convention.
- Prefer small focused modules over god files.
- Predictable paths: controller/model/view, src/lib/test, etc.

## Formatting

- Use the language default formatter (`cargo fmt`, `golangci-lint`, `prettier`,
  `black`, `rubocop -A`). Don't discuss style beyond that.

## Logging

- Structured JSON when logging for debugging / observability.
- Plain text only for user-facing CLI output.