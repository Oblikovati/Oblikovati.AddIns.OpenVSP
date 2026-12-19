# Epic E10: CFD/POGS Meshing, Native B-Rep Promotion, Internal FEA Structures, and CalculiX/Elmer Multiphysics

**Sources:** OpenVSP Help `CFDMesh.md`, `POGS.md`; `CfdMeshMgr.h`, `SurfaceIntersectionMgr.h`, `StructureMgr.h`, `FeaStructure.h`, `FeaMeshMgr.h`, `AeroStructMgr.h`; `Oblikovati.API` (`brep`, `features`, `materials`, `addins`, `clientGraphics`); Sibling Add-Ins (`Oblikovati.AddIns.CalculiX`, `Oblikovati.AddIns.Elmer`).

---

## F10.1 — Unstructured CFD Surface Meshing, POGS Overset Suite, and Direct `Elmer` CFD Handoff

### User Stories
- **US-10.01:** As a CFD analyst, I want an exact-NURBS surface intersection and isotropic unstructured surface mesher (`Max/Min Edge Len`, `Max Gap`, `Num Circle Segments`, `Num Width Segments`, 2D or rigorous 3D `Growth Ratio`, and 5 `(U, W)` refinement source types `Point`, `Line`, `Box`, `ULine`, `WLine` + `Add Default Sources`) with $Y=0$ `Half Mesh`, `Box`/`Component` `Far Field`, intersected wing `Wakes`, quad conversion, 10 CFD file exports, and the full NASA **POGS** overset structured grid suite (`.i.tri`, `.uvin`, `.cur`, `.topo`, `.gcomp`, `.pogs.i`).
- **US-10.02:** As a multiphysics analyst in Oblikovati, I want 21-reason sizing/quality maps rendered via `obk.categorical`/`obk.viridis` `ClientGraphics` + `ViewportLegend` (with Coral-Rose `#FB7185` highlights on open/non-manifold edges) AND a one-click **"Send to Oblikovati Elmer CFD"** action (`AddIns.CallAutomation("com.oblikovati.elmer", "elmer.importCFDOrThermalStudy", ...)`) transferring the tagged `.msh` domain, symmetry/far-field BCs, and actuator-disk/thermal conditions directly into `Oblikovati.AddIns.Elmer` for 3D Navier–Stokes `FlowSolve` execution.

### Functional Requirements and Acceptance Criteria
- Streaming progress reports to Status Bar `Progress` + `DockBottom` `PanelLogView` with clean cancellation; preserves `CFD_TRANSPARENT` disks while subtracting `Negative Volume` cutters and imprinting `SubSurface` boundaries.

---

## F10.2 — Associative Exact NURBS B-Rep Promotion and Watertight Trimmed CAD (`SurfaceIntersection`)

### User Stories
- **US-10.03:** As an MCAD engineer, I want one-click **Associative Promotion to Native Oblikovati B-Rep** converting OpenVSP exact rational/polynomial `VspSurf` patches (`Untrimmed Quilts`, `Split-and-Stitched Component Solids/Shells`, or `Boolean-Intersected & Trimmed Multi-Component OMLs` with 2D UV `SubSurface` face splits) directly into `TransientBRep.CreateFromDefinition` → `NonParametricBaseFeature`s in the Part/Assembly Feature Tree—updating **in place** via `Features.Edit` with stable `(ComponentID, SurfIdx, PatchUV, SubSurfID)` `AssociativeID`s so all downstream native `Fillet`, `SurfaceFillet`, `Chamfer`, `Shell`, `Hole`, `Combine`, and `DrawingViews` features survive aerospace parameter changes!

### Functional Requirements and Acceptance Criteria
- Converts all coordinates to Oblikovati `cm` database units, validates manifold/tolerance health via `Body.Validate`, stamps persistent component/subsurface metadata via `Attributes.SetOn`, wraps commits in a single `Transactions` step, and retains standalone Trimmed `STEP` (`STEP_SHELL`/`STEP_BREP`) and `IGES` file export.

---

## F10.3 — Parametric Internal Structural Modeling (`FeaStructure`) and Structural B-Rep Promotion

### User Stories
- **US-10.04:** As a structural designer, I want multiple parametric `FeaStructure` definitions per component (`SI`, `CGS`, `MPA`, `BFT`, `BIN` units) supporting all **10 `FEA_PART_TYPE`s** (`Skin`, `Slice`, `Slice Array`, `Rib`, `Rib Array`, `Spar`, `PolySpar`, `Dome`, `FixPoint` / lumped mass, and multi-plane `Trim`) and **8 FEA `SubSurface`s** (`Line_Array` stringers, `XSec_Curve`/2D-Sketch cutouts, `Individualize` expansion)—with one-click **Promotion of Internal Ribs, Spars, Bulkheads, Domes, and Skins into Native Oblikovati B-Rep Bodies** ready for `Thicken`, `Shell`, lightning `Hole` patterns, manufacturing `Fillet`s, `SheetMetal` unwraps, and `Oblikovati.AddIns.CAM` CNC toolpaths!
- **US-10.05:** As a composites & structures analyst, I want Isotropic, Engineering Orthotropic, and Transversely Isotropic materials **synchronized directly with Oblikovati's Physical Material library** (`c.Materials()` `AnisotropicElastic`), plus Classical-Laminate-Theory multi-ply Composite `Laminate` layups (`PanelTable`), `Shell` and **6-shape `Beam` properties** (`General`, `Rod`, `Pipe`, `I-Beam`, `Rect`, `Hollow Box` with `PanelCanvas2D` section schematic), 13 material orientations, and spatially clipped 6-DOF `Boundary Conditions`.

### Functional Requirements and Acceptance Criteria
- Every structural surface/subsurface independently toggles `Shell Elements` (`Keep` vs. `Delete` for cutouts/open webs) and `Create Beam Elements` (caps/stiffeners).

---

## F10.4 — FEA Meshing, Multi-Structure Assemblies (`FeaAssembly`), and Direct `CalculiX` / `Elmer` Handoff

### User Stories
- **US-10.06:** As a FEM analyst, I want to mesh individual `FeaStructure`s or whole-aircraft `FeaAssembly` models into linear or quadratic shells (`Tri3/Tri6/Quad4/Quad8`), 3-node `B32`/`CBAR` beams, point masses, and 6-DOF `FeaConnection` multipoint constraints (`RBE2` / `*EQUATION`), exporting **NASTRAN (`.bdf/.dat/.nkey`)**, **CalculiX (`.inp`)**, **Gmsh (`.msh`)**, **STL**, element mass reports, and **Trimmed Structural STEP/IGES**—AND transferring the complete shell/beam/composite/MPC study in one click to **`Oblikovati.AddIns.CalculiX`** (`"calculix.importDeck"`) or **`Oblikovati.AddIns.Elmer`** (`"elmer.importMesh"`).

### Functional Requirements and Acceptance Criteria
- Assigns non-overlapping node/element ID offsets automatically across assembly structures and highlights `Num_Free_Edges` connectivity gaps in Coral-Rose.

---

## F10.5 — In-Workspace Coupled Static & Iterative Aeroelasticity (`AeroStruct` ↔ `CalculiX`)

### User Stories
- **US-10.07:** As an aeroelasticity engineer, I want `AeroStruct` to chain `VSPAERO` (`*.adb`), `FeaStructure`/`FeaAssembly` meshing, conservative aerodynamic-to-structural load interpolation at dynamic pressure $q_\infty$ (`vspaero_eloads`), and **`Oblikovati.AddIns.CalculiX` (`ccx`)** structural solving directly inside Oblikovati—rendering deformed 3D structural displacements and Von Mises stresses via `obk.viridis` `ClientGraphics` + `ViewportLegend` (and optional aero-structural deflection feedback onto the wing loft) without launching external `cgx` or `vspviewer` windows.

### Functional Requirements and Acceptance Criteria
- Streams all pipeline stages to `DockBottom` `PanelLogView` + `Progress`, supports cancellation between stages, and retains `.static.inp` / `.static.frd` export compatibility.
