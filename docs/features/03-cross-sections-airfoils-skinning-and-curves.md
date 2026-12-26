# Epic E03: Cross-Sections, Airfoils, Native Sketch Bridge, Modifications, Skinning, and Curve Editor

**Sources:** Ground School Chapters [16](../../reference/ground-school/chapters/16-openvsp-cross-sections.md), [17](../../reference/ground-school/chapters/17-openvsp-skinning.md), [19](../../reference/ground-school/chapters/19-openvsp-airfoil-modification.md), [38](../../reference/ground-school/chapters/38-openvsp-curve-editor.md); OpenVSP Help `XSecCurves.md`, `Airfoils.md`, `XSecSkinning.md`, `Chevron.md`; `Oblikovati.API` (`sketch`, `sketch3d`, `workPlanes`, `dockableWindows`, `manipulators`, `analysis`); MCAD-Scenarios Design System (`02`, `04`).

---

## F03.1 — Cross-Section Management, Live Dual-Theme SVG Schematic, Sizing Drivers, and Native 2D Sketch Bridge

### User Stories
- **US-03.01:** As a designer, I want to insert, split, cut, copy/paste sections, copy/paste curves across component types, alias stations, and view the active section inside `DockRight` via a live dual-theme Pure SVG 1.1 **`PanelCanvas2D` (`Canvas2DSchematicSVG`)** with interactive `CanvasCalloutHotspot` dimension highlighting and a linked background tracing image, so that focusing any `Width`, `Chord`, `Camber`, or `Radius` input highlights that exact geometric feature in real time.
- **US-03.02:** As a fuselage/duct designer, I want to drive body cross-sections by any 2 of `{Width, Height, Area, H/W Ratio}` (or `Diameter` / `Area` on Circles) with clear driver-lock badges on the 2 computed `PanelReadout` outputs, plus all **9 OpenVSP Body `XSecCurve` types**, so that area-ruled fuselages and chined bodies require zero manual iteration.
- **US-03.03:** As an MCAD engineer, I want a **Bidirectional Oblikovati 2D Sketch Bridge** (`XS_OBLIKOVATI_SKETCH` / `Project XSec to Sketch`) allowing me to (a) drive any OpenVSP cross-section associatively from a fully constrained (`DOF = 0`) native Oblikovati 2D `Sketch` profile (`c.Sketch()`), and (b) project any OpenVSP cross-section or airfoil station onto a `WorkPlane` as an editable native `Sketch` (`AddFixedSpline` / `AddArc` / `AddLine` + driving `Parameters`), so that arbitrary mechanical rib/bulkhead interfaces blend directly into aerospace lofts.

### Functional Requirements and Acceptance Criteria
- Body sections parameterize $W \in [0, 1]$ clockwise looking forward (`0.0` Right $+Y$, `0.25` Bottom $-Z$, `0.50` Left $-Y$, `0.75` Top $+Z$, `1.0` Right); `Spin` shifts the $W=0$ seam; minimum section counts (`≥ 1` Fuselage/Stack, `≥ 2` Wing/Propeller) are enforced.
- **All 9 Built-In Body `XSecCurve` Types + Native Sketch Profile:**
  1. `POINT` (`XS_POINT`), 2. `CIRCLE` (`XS_CIRCLE`: `Diameter` or `Area`; promotes to exact rational NURBS circle on B-Rep promotion in addition to OpenVSP's 4-segment cubic Bezier parity mode), 3. `ELLIPSE` (`XS_ELLIPSE`), 4. `SUPER_ELLIPSE` (`XS_SUPER_ELLIPSE`: `M, N` $\in [0.2, 20]$, optional independent bottom exponents, `MaxWidthLoc`), 5. `ROUNDED_RECTANGLE` (`XS_ROUNDED_RECTANGLE`: dimensional `TR/TL/BL/BR` radii in model units, `Skew`, `VSkew`, `Keystone`, `Key Corner`; displays `PanelCallout` VLM warning if assigned to a VLM cruciform-plate body), 6. `GENERAL_FUSE` (`XS_GENERAL_FUSE`), 7. `FUSE_FILE` (`XS_FILE_FUSE`: clockwise `.fxs` with repeated-point sharp corners), 8. `EDIT_CURVE` (`XS_EDIT_CURVE`), 9. `AC25_773` (`XS_AC25_773`), plus **Associative Oblikovati 2D Sketch Profile** (`PanelReferenceList` accepting `"sketch"`/`"profile"`, sampled/converted directly from exact `Sketch` NURBS/analytic entities on `EventModelChanged`).

---

## F03.2 — All 11 Airfoil Generators, `Fit CST`, and Exact Bezier/NURBS Evaluation

### User Stories
- **US-03.04:** As an aerodynamicist, I want all **11 OpenVSP Airfoil `XSecCurve` families** with `Invert`, live camber/thickness/leading-edge-radius readouts in `PanelCanvas2D`, and one-click degree-selectable `Fit CST` polynomial fitting, so that subsonic NACA, transonic supercritical/CST, supersonic biconvex/wedge, conformal Karman-Trefftz, and Selig/Lednicer `.dat`/`.af` airfoils generate exact smooth NURBS curves.

### Functional Requirements and Acceptance Criteria
- Airfoils run $W = 0.0$ (`TE`) → $0.25$ (`Lower`) → $0.50$ (`LE`) → $0.75$ (`Upper`) → $1.0$ (`TE`).
- **All 11 Airfoil Types:** `FOUR_SERIES`, `FOUR_DIGIT_MOD` (`T/CLoc`, `LERadIndx`), `FIVE_DIGIT`, `FIVE_DIGIT_MOD`, `16_SERIES`, `SIX_SERIES` (`63–67`, `63A–65A` locking `a = 0.8`), `BICONVEX` (parabolic/circular-arc + tangent nose `LE Rad/C` `Keep Crest`/`Keep Angle`), `WEDGE` (4/6-sided supersonic + `U Fwd`/`dU Flat` + `LE Rad/C`), `AF_FILE` (auto-detecting Selig `.dat`, Lednicer `.dat`, OpenVSP `.af` with `Base T/C` readout, `T/C` scaling, and duplicate-point sharp cove corners), `CST_AIRFOIL` (Bernstein degrees $[2, 30]$, `ContLERad` locking `Al_0 = -Au_0`, exact `Promote` & least-squares `Demote`), and `KARMAN_TREFFTZ` (`Epsilon`, `Kappa`, `Tau`, plus analytic potential-flow $C_p$ plot in `PanelPlot`).

---

## F03.3 — 8-Stage Airfoil `Modify` Pipeline and Acoustic Nozzle `Chevrons`

### User Stories
- **US-03.05:** As a manufacturing and aerodynamic engineer, I want the immutable 8-stage airfoil `Modify` pipeline (`Abs` model units or `Rel` chord-fraction `PanelSegmented` toggles) so that trailing edges meet minimum gage thickness for milling/composites and solver watertightness without distorting primary planform parameters.
- **US-03.06:** As a propulsion engineer, I want parametric serrated `Chevrons` on Fuselage and Stack cross-sections (`Partial` or `Full`, tooth count, `% On`/`% Off` flat duty cycles, dimensional `Peak`/`Valley` corner fillets, `W` snap extents, and Top/Bottom/Left/Right axial `Amplitude`, radial `Angle`, and `Slew`), so that acoustic mixer nozzles loft as clean NURBS surfaces.

### Functional Requirements and Acceptance Criteria
- **8-Stage Modify Execution Order:** (1) `TE Closure` (`None`, `Skew Lower/Upper/Both`, `Extrapolate`), (2) `TE Trim` (`None`, `X`, `Thick`), (3) `TE Plain Flap` (`X`, `Y/T`, `Deflection`), (4) `LE Closure`, (5) `LE Trim`, (6) `TE Cap` (`Flat`, `Round`, `Edge`, `Sharp`), (7) `LE Cap`, (8) `Rotate (Theta) & Scale about LE, Delta X/C, Delta Y/C, and parametric Shift LE`.

---

## F03.4 — Multi-Station Loft Skinning (`Sides` + `Spines`), 3D Tangent Manipulators, and Continuity Check

### User Stories
- **US-03.07:** As a lofting engineer, I want per-section `C0`, `C1`, and `C2` continuity plus independent before/after `Angle`, `Slew`, `Strength`, and `Curvature` controls at the 4 cardinal `Sides` and arbitrary component-wide `Spines`—augmented by **interactive 3D Warm Amber `ManipulatorHandleSpec` tangent handles** in the Oblikovati viewport and `Analysis.Continuity` (G0–G3) / Zebra-stripe verification—so that I can sculpt smooth bodies and rolled nacelle lips visually and mathematically.

### Functional Requirements and Acceptance Criteria
- Span polynomial degree equals $1 + (\text{\# enforced boundary derivatives})$ (`1` linear through `5` quintic); unset (`Set` off) controls display live natural-loft `PanelReadout` values and capture them when toggled ON.
- `Spines` within $\Delta W < 0.00025$ of an existing station defer to the 4 cardinal `Sides`; `Angle Basis From Curve` measures tilt normal to the local curve; inline validation blocks `Strength = 0` while `Set` is ON (`status.error.default`).

---

## F03.5 — 2D/3D Curve Editor (`DockViewportSplit`) and 3D Sketch Integration

### User Stories
- **US-03.08:** As a designer, I want to edit `XS_EDIT_CURVE` sections (`Cubic Bezier`, `Linear`, `PCHIP Spline`) in a split-viewport 2D/3D Curve Editor (`DockViewportSplit` + `PanelTable` + 3D `ManipulatorHandleSpec` handles) with `R-L Symmetry`, `G1` collinear tangents, `G0` tied sharp corners, dimensional corner fillets `R`, out-of-plane 3D `Z`/`Depth` (`Front/Top/Left` projections), `Fix U` arc-length reparameterization, and zoom-locked linked blueprint overlays—or import/export curves directly to an Oblikovati 2D/3D `Sketch`—so that custom fairings combine OpenVSP loft parameterization with full MCAD sketch precision.

### Functional Requirements and Acceptance Criteria
- Converting `Linear`/`PCHIP` → `Cubic Bezier` reproduces exact curve geometry; topology-changing edits (`Convert CEDIT`, `Split`, `Delete`, `Init Shape`) warn via `prompts.show` if active Parameter Links or Design Variables reference control-point `ParmID`s.
- Tracing images link relative to the document by default and support `Copy Settings to All XSecs`.
