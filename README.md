# Oblikovati OpenVSP (`Oblikovati.AddIns.OpenVSP`)

An **Apache-2.0** aerospace conceptual-to-detailed design, parameterization, meshing, and aerodynamics add-in for [Oblikovati](https://oblikovati.org). It ports **NASA OpenVSP 3.57.1** (*Open Vehicle Sketch Pad*) into a pure-Go Tier 4 Parallel Environment workbench (`Environments ▸ Aerospace (OpenVSP)`), linking **only** the public `oblikovati.org/api` contract across the C ABI (`ADR-0016`) and WebAssembly ABI (`wasmaddin.Serve`) — never the GPL host application internals.

---

## Why Native MCAD + OpenVSP?

Standalone OpenVSP excels at rapid aerospace parameterization and conceptual multi-disciplinary analysis, while traditional MCAD excels at exact B-Rep solid modeling, assemblies, manufacturing features, and associative 2D drawings. `Oblikovati.AddIns.OpenVSP` unifies both in one parametric graph:

1. **In-Place Associative Exact NURBS B-Rep Promotion ([ADR 0004](docs/adr/0004-declarative-vehicle-authority-and-transactional-brep-promotion.md), [ADR 0005](docs/adr/0005-exact-rational-conics-on-brep-promotion.md)):**
   Promotes **Aerospace Components** (`Wing`, `Fuselage`, `Stack`, `Propeller`, `Gear`, `Conformal`, `Engine Model` ducts, `Negative Volume` cutters), 2D UV **Sub-Surface Zone** face splits, and internal **Structural Layouts** (ribs, spars, skins, bulkheads, domes) into `NonParametricBaseFeature`s with stable procedural `AssociativeID`s and exact rational conics — so downstream Oblikovati `Fillet`, `SurfaceFillet`, `Shell`, `Hole`, `SheetMetal`, coaxial `Assembly` mates, and `.odw` `DrawingViews` rebuild cleanly when aerospace parameters change.
2. **Bidirectional CAD ↔ Aerospace Interop ([ADR 0006](docs/adr/0006-dual-part-multibody-and-master-assembly-realization.md), [ADR 0007](docs/adr/0007-vehicle-unit-authority-and-curated-published-parameters.md)):**
   - Fully constrained (`DOF=0`) Oblikovati 2D/3D `Sketches` can drive or receive cross-sections, `Stack` centerlines, and `Routing` harnesses.
   - Native CAD bodies (**External CAD Participants**) and `.ply/.e57/.las` `PointClouds` participate directly in **Component Sets**, `CompGeom`, `MassProp`, `Snap-To`, `Fit Model`, `Geometry Analysis` (all 20 certification rules), `CFDMesh`, and `VSPAERO`.
   - Curated **Published Parameters**, **Component Sets**, and **Vehicle Modes** synchronize bidirectionally with Oblikovati `Parameters`, `DerivedParameterTables`, `Collections`, `PositionalReps`, and `ModelStates` across both **Single-Part Multi-Body** and **Master-Assembly** realizations.
   - Lossless `.vsp3` import/export/insert round-trips alongside native `.opd` persistence ([ADR 0009](docs/adr/0009-canonical-opd-persistence-with-lossless-vsp3-envelope.md)), including a sandboxed pure-Go AngelScript runtime for `.vsp3`-embedded `AdvLink` equations, `.vsppart` custom parts, and `.vspscript` batch scripts ([ADR 0003](docs/adr/0003-sandboxed-pure-go-angelscript-runtime.md)).
3. **Oblikovati Design System v1.1 Workbench (`1 + 1 + 1` Dock Layout):**
   Zero legacy FLTK or alien window chrome. Consolidates workspace tools into `DockLeft` (`Vehicle` `BrowserPaneSpec`), `DockRight` (`Breadcrumbs` + `PanelTabs` + `40% / 60%` `JetBrains Mono` unit-aware inputs + live dual-theme SVG `PanelCanvas2D` section schematics), and `DockBottom` (`PanelLogView` streaming solver monitor + `PanelPlot` / `PanelTable` Results Viewer), paired with perceptual Vulkan `ClientGraphics` flood plots (`obk.coolwarm`, `obk.viridis`, `obk.plasma`, `obk.categorical` + 2D HUD `ViewportLegend`).
4. **In-Workspace Multiphysics Chain ([ADR 0002](docs/adr/0002-two-tier-aerodynamic-solver-backend.md), [ADR 0008](docs/adr/0008-host-kernel-brep-delegation-and-pure-go-surface-mesher.md), [ADR 0010](docs/adr/0010-cross-addin-multiphysics-handoff-via-automation-rpc.md)):**
   Pairs a two-tier `VSPAERO` `SolverBackend` (`NativeGoSolver` + optional out-of-process `ExternalProcessSolver`) and a pure-Go UV constrained-Delaunay + 3D Riemannian surface remesher (`CFDMesh` / `FeaMesh` / `POGS`) with one-click `ObkAddInAutomation` handoff to [`Oblikovati.AddIns.CalculiX`](../Oblikovati.AddIns.CalculiX) (thin-walled shell/beam/composite-laminate FEA & `AeroStruct` static aeroelasticity), [`Oblikovati.AddIns.Elmer`](../Oblikovati.AddIns.Elmer) (3D Navier–Stokes CFD & aero-thermal multiphysics), and [`Oblikovati.AddIns.CAM`](../Oblikovati.AddIns.CAM).

---

## Documentation, Domain Model, and ADRs

- **Domain Glossary:** [GLOSSARY.md](GLOSSARY.md) — canonical ubiquitous language for the add-in.
- **Features & User Stories (12 Epics · 55 Feature Groups · 90 User Stories):** [docs/features/INDEX.md](docs/features/INDEX.md)
  - [E01 — Workbench, Vehicle Browser, Viewport HUD & Measurement](docs/features/01-workspace-hierarchy-and-views.md)
  - [E02 — Common Controls, Datum Attachments, Symmetry & Mass](docs/features/02-common-component-controls.md)
  - [E03 — Cross-Sections (20 Curve/Airfoil Types), Sketch Bridge, Modify, Skinning & Curve Editor](docs/features/03-cross-sections-airfoils-skinning-and-curves.md)
  - [E04 — Parametric Wings, Fuselages, Stacks, Engine Models, Bodies & Propellers](docs/features/04-lifting-and-body-components.md)
  - [E05 — Gear, Human, Hinges, Conformal, Routing, Clone, Auxiliary, Custom, DATCOM & Hybrid CAD/Meshes](docs/features/05-systems-assemblies-special-and-imported-components.md)
  - [E06 — Unified Parameter DAG, Links, Model States, Collections & Topology Attributes](docs/features/06-parameters-linking-presets-sets-and-attributes.md)
  - [E07 — Sub-Surface B-Rep Face Splitting, Snap-To, Fit Model & Automation](docs/features/07-subsurfaces-snap-to-fit-model-and-scripting.md)
  - [E08 — CompGeom, Planar Slice, Dual Mass Properties, Projected Area, DegenGeom, 20 Certification Analyses & Results Dock](docs/features/08-geometric-and-clearance-analyses.md)
  - [E09 — VSPAERO, Vulkan `ClientGraphics` Flood Plots, Parasite Drag & Supersonic Wave Drag](docs/features/09-aerodynamics-and-drag-analyses.md)
  - [E10 — CFD/POGS Meshing, Associative B-Rep Promotion, FEA Structures & CalculiX/Elmer Aeroelasticity](docs/features/10-cfd-trim-cad-structures-and-aeroelasticity.md)
  - [E11 — File Interoperability (20 Imports, 38+ Exports) & Associative `.odw` 2D Drawings](docs/features/11-file-import-and-export.md)
  - [E12 — Host Add-In Architecture, B-Rep Lineage, `Oblikovati.API` Contracts & Multiphysics RPC](docs/features/12-oblikovati-addin-integration.md)
- **Architecture Decision Records (`docs/adr/`):**
  - [0001 — Apache-2.0 Pure-Go Core and Clean-Room Boundary](docs/adr/0001-apache2-pure-go-core-and-clean-room-boundary.md)
  - [0002 — Two-Tier Aerodynamic Solver Backend](docs/adr/0002-two-tier-aerodynamic-solver-backend.md)
  - [0003 — Sandboxed Pure-Go AngelScript Runtime](docs/adr/0003-sandboxed-pure-go-angelscript-runtime.md)
  - [0004 — Declarative Vehicle Authority and In-Place B-Rep Promotion](docs/adr/0004-declarative-vehicle-authority-and-transactional-brep-promotion.md)
  - [0005 — Exact Rational Conics on B-Rep Promotion](docs/adr/0005-exact-rational-conics-on-brep-promotion.md)
  - [0006 — Dual Multi-Body Part and Single-Master Assembly Realization](docs/adr/0006-dual-part-multibody-and-master-assembly-realization.md)
  - [0007 — Explicit Vehicle Unit Authority and Curated Published Parameters](docs/adr/0007-vehicle-unit-authority-and-curated-published-parameters.md)
  - [0008 — Host B-Rep Kernel Delegation and Pure-Go Surface Mesher](docs/adr/0008-host-kernel-brep-delegation-and-pure-go-surface-mesher.md)
  - [0009 — Versioned `.opd` Snapshot with Lossless `.vsp3` Envelope](docs/adr/0009-canonical-opd-persistence-with-lossless-vsp3-envelope.md)
  - [0010 — Cross-Add-In Multiphysics Handoff via Automation RPC](docs/adr/0010-cross-addin-multiphysics-handoff-via-automation-rpc.md)

---

## Repository Layout

```text
export.go / hostcaller.go / manifest.go   C-ABI c-shared shell (the only cgo in the repo)
export_wasm.go                             Browser WASM shell via oblikovati.org/api/wasmaddin
manifest.json / icon.svg                   Workbench manifest ("uiTier": "workbench") & Pure SVG 1.1 icon
GLOSSARY.md                                Domain ubiquitous language
docs/
  adr/                                     Architecture Decision Records (0001..0010)
  features/                                Epics E01..E12 & User Stories (INDEX.md)
openvsp/                                   Pure-Go cgo-free aerospace engine & workbench packages
  parm/                                    Parameters, DriverGroups, Published Parameter sync, Links
  script/                                  Sandboxed pure-Go AngelScript interpreter (.vspcode/.vsppart/.vspscript)
  curve/                                   20 XSec/Airfoil generators, CST/VKT, Modify, Sketch bridge, NURBS
  loft/                                    Skinning (C0..C2, Sides/Spines), Wing Blending, Rational/Bezier surfaces
  comp/                                    35 built-in & standard custom Aerospace Components
  brep/                                    AssociativeID lineage, TransientBRep & NonParametricBaseFeature promoter
  mesh/                                    TMesh CSG (CompGeom) & pure-Go UV/Riemannian surface remesher (CFD/FEA/POGS)
  analysis/                                MassProp, Slice, Projection, DegenGeom, 20 Geometry Analyses, Drag
  aero/                                    SolverBackend, NativeGoSolver (VLM/Panel), ExternalProcessSolver, CpSlicer
  struct/                                  FeaStructure, CLT Laminates, FeaAssembly, CalculiX/Elmer RPC handoff
  io/                                      openvsp.vehicle.v1 persistence, .vsp3/.des/.xddm/.bem/CAD/Drawing I/O
  ui/                                      Parallel Environment, Vehicle BrowserPane, Inspectors, Plots, ClientGraphics
gplpurity/                                 Compile-time guard enforcing zero GPL host imports
reference/                                 Local untracked upstream OpenVSP 3.57.1 oracle & Ground School harvest
```

---

## Build, Test, and Development Workflow

Local development resolves sibling `../Oblikovati.API` and `../Oblikovati` checkouts via a git-ignored `go.work` file:

```sh
make sync-header   # sync include/oblikovati_addin.h from oblikovati.org/api
make build         # build native c-shared add-in library into build/
make build-wasm    # build GOOS=js GOARCH=wasm add-in module
make install       # build + install library & manifest.json into ../Oblikovati/head/addins
make test          # run cgo-free unit tests, gplpurity guard, and .vsp3 oracle parity tests
```

Optional environment variables for `ExternalProcessSolver` ([ADR 0002](docs/adr/0002-two-tier-aerodynamic-solver-backend.md)):

| Variable | Purpose | Fallback When Unset |
|---|---|---|
| `OBK_VSPAERO_BIN` | Path to external `vspaero` executable for FMM, Unsteady Rotor, WOPWOP, and Adjoint runs | Checks `vspaero` on `$PATH`; otherwise uses built-in pure-Go `NativeGoSolver` with explicit `SolverCapabilities` |
| `OBK_VSPAERO_ELOADS_BIN` | Path to external `vspaero_eloads` executable when paired with `ExternalProcessSolver` | Built-in conservative load transfer / `$PATH` lookup |

---

## License

Licensed under the **Apache License, Version 2.0** — see [LICENSE](LICENSE).
This add-in is a clean-room Go implementation ([ADR 0001](docs/adr/0001-apache2-pure-go-core-and-clean-room-boundary.md)) that links **only** `oblikovati.org/api` (`Apache-2.0`) over the C/WASM ABI.
