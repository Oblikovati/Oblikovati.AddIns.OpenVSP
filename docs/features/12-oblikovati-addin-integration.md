# Epic E12: Oblikovati Host Add-In Architecture, Parametric B-Rep Lineage, and `Oblikovati.API` Contracts

**Sources:** `/git/oblikovati-workspace/AGENTS.md` (`ADR-0016`, `ADR-0018`, `ADR-0042`..`0056`), `/git/oblikovati-workspace/Oblikovati.API` (`v0.170.0`), `/mnt/.vininas/projects/MCAD-Scenarios/Design/`, and sibling add-ins (`PartDesigner`, `MotorDesigner`, `CalculiX`, `Elmer`, `Traceon`).

---

## F12.1 — C-ABI / WASM Isolation, License Purity, Non-Blocking Concurrency, and Oracle Parity

### User Stories
- **US-12.01:** As an Oblikovati maintainer, I want `Oblikovati.AddIns.OpenVSP` built as an isolated Go module (`-buildmode=c-shared` + `GOOS=js GOARCH=wasm` via `wasmaddin.Serve`) importing **only** `oblikovati.org/api` (Apache-2.0) with zero GPL host imports (`gplpurity`), zero external GUI toolkits, and 100% worker-goroutine dispatch off `ObkAddInActivate`, `ObkAddInNotify`, and `ObkAddInAutomation`, so that session-goroutine deadlocks and license violations are impossible.
- **US-12.02:** As a quality engineer, I want `>80%` unit coverage, `<3%` duplication, files `<500` lines, functions `4–20` lines, live foreground `Oblikovati.AddIns.MCPBridge` visual screenshot tests, and automated numerical parity assertions against **OpenVSP 3.57.1** across all **159 Ground School tutorial `.vsp3`/`.af`/`.fxs` files** (per-surface NURBS control points, wetted areas, mass tensors, VLM/Panel polars, parasite/wave drag, and FEA/CFD mesh invariants).

### Functional Requirements and Acceptance Criteria
- Every `.go` file carries `SPDX-License-Identifier`, uses `oblikovati.org/api/client` exclusively (zero raw JSON or duplicated wire strings), and passes `golangci-lint`, `gplpurity`, `docs-lint`, and `make gate`.

---

## F12.2 — Dual Conceptual Multi-Body Part Mode and Master-Parameter Assembly Mode

### User Stories
- **US-12.03:** As an aircraft architect, I want to work seamlessly in **either** (a) **Single-Part Multi-Body Mode** (each promoted OpenVSP component creates an associative `NonParametricBaseFeature` body grouped in `Collections` with live `Symmetry`, ideal for rapid conceptual OML synthesis and wing-body `SurfaceFillet` fairings) **or** (b) **Multi-Part Parametric Assembly Mode** (a master Vehicle Assembly owns top-level sizing `Parameters`, links child Wing/Fuselage/Gear/Propeller Parts via `DerivedParameterTables`, places `Clone`s/arrays via `PlaceByDefinitionBatch`, binds `Hinge`/`Gear`/`Control_Surf` axes as live `AssemblyJoints` & `PositionalReps`, and maps `Modes` to `ModelStates`).

### Functional Requirements and Acceptance Criteria
- Promoted NURBS patches assign deterministic procedural `AssociativeID`s derived from `(ComponentID, SurfIndex, PatchU, PatchV, SubSurfID)` (`ADR-0043` — never from build counters or geometric proximity) and verify round-trip topological resolution so downstream MCAD picks survive loft edits, cross-section splits, and `XSecCurve` `SwapIDs` swaps.

---

## F12.3 — Mandatory ADR-0018 `Oblikovati.API` Contract Prerequisites (`Contract First`)

### User Stories
- **US-12.04:** As a platform architect following `AGENTS.md` (*Contract first in `/Oblikovati.API/`, then `/Oblikovati` host implementation*), I want 6 thin, general-purpose `Oblikovati.API` extensions landed and tested before add-in work depends on them, so that in-place procedural B-Rep regeneration, NURBS sewing/face-splitting, 3D surface-UV/point-cloud picking, live clipping, assembly/thin-shell mass rollup, and IGES/scoped export operate through clean public contracts.

### Functional Requirements and Acceptance Criteria
Each extension follows `types` → `contract` → `wire` → `client` → `make generate` (Rust parity) → host router:
1. **In-Place `NonParametricBaseFeature` Edit & Parameter Footprint:** Add `ClientID`, `ClientFeatureID`, and `DrivingParameters []string` to `featureargs.NonParametricBaseFeature`, and support `features.edit` (`EditFeatureArgs.Args`) replacing a `NonParametricBaseFeature`'s `BrepBodyDefinition` **in place** while preserving `FeatureID` and `AssociativeID`-derived `ReferenceKey`s for downstream native feature replay.
2. **Transient B-Rep Sewing & UV Face Splitting + Scoped `Stitch`:** Add `TransientBRep.Stitch` (`brep.stitch`) and `TransientBRep.SplitFaces` (`brep.splitFaces` by 2D UV `PCurves` or 3D tool surfaces preserving split `AssociativeID`s), and add `TargetBodyKeys []string` to `featureargs.Stitch`.
3. **Async Viewport 3D Surface-UV & Point-Cloud Picking:** Add `interaction.beginPick` / `interaction.cancelPick` + push event `EventViewportPicked` (`Point`, `Normal`, `BodyKey`, `FaceKey`, `UV`, `ClientGraphicsID/NodeID`, `PointCloud`, `PointIndices`).
4. **Live Viewport Clipping Planes:** Add `view.getClippingPlanes` / `view.setClippingPlanes` (up to 6 active `types.SectionPlane`s with `CapVisible`).
5. **Assembly, Thin-Shell & Virtual Point-Mass Rollup:** Extend `Analysis.MassProperties` to active Assemblies (transforming non-excluded occurrences + virtual occurrence `MassOverride{MassG, CentroidMm, InertiaGmm2}`) and add `ShellThicknessCm` on open surface `Body.PhysicalProperties`.
6. **IGES & Scoped Export Options:** Add `types.FormatIGES = "iges"` and extend `wire.ExportRequest` with `Document`, `BodyKeys []string`, and `Options map[string]string`.

---

## F12.4 — Cross-Add-In Multiphysics Automation Protocol (`OpenVSP` ↔ `CalculiX` & `Elmer`)

### User Stories
- **US-12.05:** As a CAE integrator, I want `OpenVSP`, `CalculiX`, and `Elmer` to expose typed `ObkAddInAutomation` (`addins.callAutomation`) endpoints so that OpenVSP `FeaStructure`/`FeaAssembly` shell-beam-composite-MPC decks, `AeroStruct` interpolated `VSPAERO` loads ($q_\infty$), and `CFDMesh` tagged domains execute directly in `Oblikovati.AddIns.CalculiX` and `Oblikovati.AddIns.Elmer` with zero manual file juggling.

### Functional Requirements and Acceptance Criteria
- **`com.oblikovati.calculix`:** `"calculix.importDeck"` and `"calculix.importAeroStructStudy"` (accepting `S3/S6/S4/S8R` shells, `B32` beams, `*MASS`, `*EQUATION` MPCs, orthotropic/CLT `*SHELL SECTION, COMPOSITE` cards, and nodal aero loads).
- **`com.oblikovati.elmer`:** `"elmer.importMesh"` and `"elmer.importCFDOrThermalStudy"` (accepting tagged Gmsh `.msh` surface/volume domains and aerodynamic/thermal BCs).
- **`org.oblikovati.openvsp`:** `"openvsp.*"` automation methods for MDAO drivers, `MCPBridge`, and iterative aero-structural coupling loops.
