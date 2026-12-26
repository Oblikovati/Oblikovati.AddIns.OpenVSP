# Epic E07: Sub-Surfaces (B-Rep Face Splitting), Snap-To Solver, Fit Model Optimizer, and Automation

**Sources:** Ground School Chapters [26](../../reference/ground-school/chapters/26-openvsp-snap-to.md), [28](../../reference/ground-school/chapters/28-openvsp-subsurfaces.md); OpenVSP Help `SubTab.md`; `Oblikovati.API` (`brep`, `features`, `sketch`, `body`, `interference`, `pointClouds`, `inspect`, `scripts`, `addins`); MCAD-Scenarios Design System (`02`, `04`, `05`).

---

## F07.1 — Parametric `(U, W)` Sub-Surfaces and Exact B-Rep Face Splitting (`Sub` Tab)

### User Stories
- **US-07.01:** As an aerodynamic, structural, or CAD engineer, I want all **8 OpenVSP `SubSurface` types** (`SS_LINE`, `SS_FINITE_LINE`, `SS_RECTANGLE`, `SS_ELLIPSE`/N-gon, `SS_XSEC_CURVE` + associative Oblikovati 2D Sketch profile, `SS_INTERSECT`, `SS_CONTROL`, and FEA `SS_LINE_ARRAY`) defined in `(U, W)` / `Eta` coordinates without altering the base OML loft—AND optionally **imprinted as exact 2D UV `PCurve` (`BSplineCurve2dDef`) face splits** (`TransientBRep.SplitFaces` / `featureargs.Split`) on promoted Oblikovati B-Rep bodies with persistent `AssociativeID`s and `Attributes.SetOn` metadata—so that control surfaces, access doors, windows, solar panels, and composite zones become real pickable CAD faces for `Shell` thickness overrides, `Appearances`, `CalculiX` loads, and `Elmer` BCs!
- **US-07.02:** As a flight-controls engineer, I want `Control_Surf` (`SS_CONTROL` on Wings, Propellers, Clones, and `WING_SURF` Custom geoms) supporting LE/TE placement, `U` or `Eta` span bounds, `Rel`/`Abs` chord depth, angled end cuts, right-handed hinge axes (with symmetric `-1` flap vs. `+1` aileron gain presets), and optional promotion into articulated control-surface B-Rep sub-bodies (`SplitSolid` + `WorkAxis` hingeline + `AssemblyJoints.AddRotational`).

### Functional Requirements and Acceptance Criteria
- `SS_LINE` supports `[0, 1]` fraction and `[0, N]` section-pinned coordinates; closed sub-surfaces crossing $W = 0/1$ wrap cyclically around periodic seams.
- Sub-surface loops render in `1.5px` Crisp Teal/Warm Amber over the base OML and propagate consistently to `CompGeom`, `VSPAERO`, `Parasite Drag`, `Wave Drag`, `Visibility` cutouts, `CFD/FEA Mesh`, and promoted B-Rep face splits.

---

## F07.2 — Hybrid Mesh + Exact B-Rep `Snap-To` Clearance and Collision Solver

### User Stories
- **US-07.03:** As a packaging engineer, I want a non-blocking floating `Snap-To` `TaskPanelSpec` (`Check Clearance`, `Target Min Dist`, `Increase` / `Decrease` root-finder, and interactive collision-guarded slider scrubbing) that solves exact clearance across **both** OpenVSP components **and** native Oblikovati B-Rep solids/surfaces—using fast `TMesh` bounds during live interactive drags and exact B-Rep `Body.MinimumDistance` / `Interference.Analyze` certification on commit—highlighting minimum-clearance witness lines in Crisp Teal and collisions in Coral-Rose (`#F43F5E`).

### Functional Requirements and Acceptance Criteria
- 20-step quadratic bracketing + 5 bisection + 5 non-intersecting secant iterations (`1e-6 * model_size`), with repeated-click pass-through nudging to locate successive contact states and explicit `PanelReadout` / `PanelCallout` reporting when `"Touching No Soln"` or `"Not Touching No Soln"` occurs (reverting the trial parameter cleanly).

---

## F07.3 — Reverse-Engineering `Fit Model` Optimizer with Native Point Clouds & Signed Deviation Flood Plot

### User Stories
- **US-07.04:** As a lofting engineer reverse-engineering scanned hardware or legacy CAD, I want a `Fit Model` `TaskPanelSpec` / split workbench that selects target points from **OpenVSP `.pts/.csv` clouds, native Oblikovati `c.PointClouds()` (`.ply`, `.e57`, `.las`), OR sampled native B-Rep faces** via `interaction.beginPick` (single-click and box-select), binds `(U, W)` as `Free` or `Fix`, nominates OpenVSP/Oblikovati parameters, runs CMinpack Levenberg-Marquardt (`Search UW`, `Refine UW`, `Fit`, `Undo`, `.fit` XML I/O), and renders a live 3D **`obk.coolwarm` signed residual deviation flood plot + `ViewportLegend`** (`Inspect.DeviationMap`), so that clean parametric aerospace surfaces fit scan data with visual tolerance certification.

### Functional Requirements and Acceptance Criteria
- Displays live `DOF` vs. `Conditions` (`3 * N_pts`) readouts, disabling `Fit` (`PrimaryDisabled: true`) with an explanatory `CalloutWarning` when underdetermined ($3 N_{\text{pts}} < \text{DOF}$); enforces the single-point rule when both `U` and `W` are `Fix`; wraps periodic surface coordinates cyclically; and commits accepted fits as a single `Transaction`.

---

## F07.4 — Multi-Language Automation (`.vspscript`, Host Scripts, `ObkAddInAutomation`, and Batch CLI)

### User Stories
- **US-07.05:** As an MDAO or automation engineer, I want full programmatic control over `Oblikovati.AddIns.OpenVSP` via (1) embedded OpenVSP AngelScript (`*.vspscript` for 100% upstream script compatibility), (2) Oblikovati's cross-add-in RPC bus (`ObkAddInAutomation` / `AddIns.CallAutomation("org.oblikovati.openvsp", ...)` and `c.Scripts().Run`), (3) `PlacementHeadless` commands for `Oblikovati.AddIns.MCPBridge` live testing, and (4) headless CLI batch execution (`-des`, `-xddm`, `-script`), logging structured diagnostics to Oblikovati's Message Center (`Messages.BeginSection`/`AddMessage`).

### Functional Requirements and Acceptance Criteria
- All automation entry points preserve OpenVSP's lazy `SetParmVal` → `Update()` / `UpdateGeom()` evaluation contract, run heavy geometry/solver work off the host session goroutine, and report structured errors via `APIErrorMgr` and `Messages`.
