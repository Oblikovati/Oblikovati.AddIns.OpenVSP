# Epic E11: File Interoperability, Native CAD Exchange, and Associative 2D Engineering Drawings

**Sources:** Ground School Chapters [35](../../reference/ground-school/chapters/35-openvsp-file-import.md), [36](../../reference/ground-school/chapters/36-openvsp-model-export.md); `APIDefines.h`, `ImportScreen.h`, `ExportScreen.h`, `*OptionsScreen.h`; `Oblikovati.API` (`documents`, `dialogs`, `drawing`, `drawingViews`, `drawingAnnotations`, `drawingDimensions`, `pointClouds`); MCAD-Scenarios Design System (`02`, `05`).

---

## F11.1 — Unified Aerospace & MCAD File Imports (All 20 OpenVSP Formats + Native Oblikovati Exchange)

### User Stories
- **US-11.01:** As an engineer integrating multi-source data, I want a guided Import Wizard / `dialogs.showFileDialog` workflow loading all **9 OpenVSP geometry formats** (`Cart3D .tri`, `STL`, `NASCART .dat` auto-rotated to aircraft axes, `Hermite .hrm` mesh & wireframe, `Plot3D .p3d` ASCII/Fortran multi-block wireframe, `Point Cloud .pts/.csv`, heritage **OpenVSP v2 `.vsp`** parametric conversion, and **Blade-Element `.bem`** parametric `Propeller` reconstruction) alongside Oblikovati's native **`STEP`, `IGES`, `3MF`, `glTF`, `OBJ`, `PLY/E57/LAS`, and `DXF/DWG/PDF`** importers (`Documents.Import`, `PointClouds.Attach`).
- **US-11.02:** As a designer, I want validated, unit-previewed loaders for `.vsp3` (`Import` & `Insert`), all **3 airfoil coordinate sub-formats** (`Selig .dat`, `Lednicer .dat`, `OpenVSP .af`), fuselage `.fxs`, carrier `.cce`, custom `.vsppart`, batch `.vspscript`, AdvLink `.vspcode`, optimization `.des`/`.xddm`, Fit Model `.fit`, and Results `.vspplot` templates, logging any parsing warnings into Oblikovati's Message Center (`Messages.AddMessage`).

### Functional Requirements and Acceptance Criteria
- All interactive imports invoke `dialogs.showFileDialog` asynchronously and wrap document additions in a single named `Transaction`.

---

## F11.2 — Exact CAD B-Rep Exports (Untrimmed, Split-and-Stitched, Trimmed, and Structural STEP / IGES)

### User Stories
- **US-11.03:** As a CAD interoperability engineer, I want a Design System `ModalDialogSpec` export manager (`dialogs.showFileDialog` — never silent writes to CWD or `/tmp`) offering all **3 exact NURBS topology tiers** for both **STEP (`.stp`, AP203/AP214/AP242)** and **IGES (`.igs`)** across OMLs and `FeaStructure`s—(1) **Untrimmed** patches, (2) **Split-and-Stitched** per-component shells/solids, and (3) **Intersected & Trimmed** multi-component watertight `STEP_SHELL` / `STEP_BREP` solids—leveraging Oblikovati's B-Rep kernel (`Documents.Export`) alongside OpenVSP's surface-naming token system (`ID`, `Name`, `Surf No`, `Split No`, `Airfoil Part`, `Delimiter`), cubic demotion, TE trim, LE/TE merge, and prop-at-origin options.

### Functional Requirements and Acceptance Criteria
- Supports exporting by `Normal Set` + `Degen Set`, `Mode`, or selected promoted B-Rep `BodyKeys` (`FormatSTEP`, `FormatIGES`).

---

## F11.3 — Non-Destructive CAE, Rendering, and Panel-Code Mesh Exports

### User Stories
- **US-11.04:** As a CAE or 3D-printing user, I want to export any `Set` or `Mode` (with optional `SubSurface` splitting) to `STL` (single or `Tagged Multi-Solid`, `Export Props at Origin`), `Cart3D (.tri + .tkey)`, `VSPGeom (.vspgeom + .tkey)`, `NASCART (.dat + .key)`, `Gmsh (.msh)`, `Wavefront (.obj)`, **`3MF`**, **`glTF`**, `Xpatch (.facet)`, `PMARC 12 (.pmin)`, `PLOT3D (.p3d)`, `XSec (.hrm)`, `POV-Ray (.pov)`, and `X3D (.x3d)`—**without** destructively hiding my active vehicle tree or leaving stale export meshes behind unless `"Insert Trimmed Mesh Component"` is explicitly checked!

### Functional Requirements and Acceptance Criteria
- Eliminates standalone OpenVSP's stale-export-mesh footgun by generating export triangulations transiently by default while providing an opt-in checkbox to retain the `MeshGeom` in the tree.

---

## F11.4 — Associative Oblikovati 2D Engineering Drawings (`.odw`) + Batch `DXF`, `SVG`, Airfoil, & Script Exports

### User Stories
- **US-11.05:** As a configuration or manufacturing draftsman, I want a one-click **"Create General Arrangement 2D Drawing"** command (`c.Drawing*`) generating a live associative Oblikovati `.odw` Drawing sheet with `Top`, `Front`, `Side`, and `Isometric` `DrawingViews`, cross-sectional station cuts, an associative **`AddCoGMarker`** driven by `MassProp`, a parametric geometry/ordinate **`AddCustomTable`** ($S_{\text{ref}}, b, \bar{c}, AR, \Lambda$, fuselage station widths/heights), an assembly **`AddPartsList` BOM**, and associative `DrawingDimensions` that update automatically when the aircraft changes—while retaining direct 2D/3D `DXF` and scale-bar `SVG` file exports for headless batch workflows!
- **US-11.06:** As an aerodynamicist or developer, I want to export spanwise `Selig (.dat + .csv)` and exact `Cubic Bezier (.bz + .csv)` airfoil stacks (`WTessFactor`, `Append GeomID`), propeller `Blade Element (.bem)` decks, and embedded `.vsppart` Custom Scripts.

### Functional Requirements and Acceptance Criteria
- Associative `.odw` sheets support Oblikovati's native PDF/DXF/DWG drawing export pipeline as well as multi-`ModelState` (*Cruise* vs. *Landing* / *Folded*) overlay views.
