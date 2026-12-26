# Epic E02: Common Component Controls, Datum Attachments, Symmetry, Mass, and Assembly Mapping

**Sources:** Ground School Chapter [03](../../reference/ground-school/chapters/03-general-openvsp-component-controls.md); OpenVSP Help `GenTab.md`, `XFormTab.md`, `MassTab.md`; `Oblikovati.API` (`collections`, `materials`, `appearances`, `workPlanes`, `workAxes`, `workPoints`, `symmetry`, `assembly`, `analysis`, `triad`); MCAD-Scenarios Design System (`02`, `04`, `05`).

---

## F02.1 — General Properties, Tessellation vs. Exact NURBS Mode, Collections, and Boolean Roles (`Gen` Tab)

### User Stories
- **US-02.01:** As a designer, I want a consistent `Gen` tab (`DockRight` `PanelTabs`) assigning component name, Oblikovati Physical Material (`Materials.Assign`), OpenPBR Appearance (`Appearances.Assign`), `Collections` / Component Set memberships (`Collections.AssignBodies`), and typed `Attributes` using `40% / 60%` label-left rows, so that every aerospace component integrates directly with Oblikovati's browser layers, rendering, and mass rollup.
- **US-02.02:** As an analyst and CAD engineer, I want each component to maintain **both** its exact polynomial/rational NURBS `VspSurf` representation (for exact B-Rep promotion, `CFDMesh`, and `SurfaceIntersection`) **and** controllable `(Num_U, Num_W)` tessellation (`PanelSlider` enforcing $4k + 1$ or $8k + 1$ feature-line snapping for fast `ClientGraphics` preview, `CompGeom`, and `VSPAERO`), so that viewport/VLM discretization never degrades downstream B-Rep exactness (`AGENTS.md`: *Tessellation is downstream*).
- **US-02.03:** As a propulsion or packaging designer, I want to set a component's **Boolean / Volume Role** (`Positive Solid/OML`, `Negative Volume Cutter`, or `Construction / Reference Envelope`), so that negative-volume ducts, wheel wells, and cockpits both preview in Coral-Rose cut styling (`rgba(244,63,94,0.26)` + `1.5px dashed #FB7185`) and execute exact B-Rep boolean `Combine (Cut)` / `TransientBRep.DoBoolean` subtractions as well as `CompGeom`/`CFDMesh` trimming.

### Functional Requirements and Acceptance Criteria
- `Num_W` enforces $4k + 1$ ($8k + 1$ on `Fuselage`, `Stack`, `Propeller`) so tessellation lines always hit cardinal feature points; multi-section components (`Wing`, `Fuselage`, `Stack`) lock global `Num_U` (`Enabled: false` with lock tooltip) in favor of per-section `Num_U` and clustering.
- `Negative Volume` cutters warn via inline `PanelCallout` (`CalloutWarning`) if any cutter face lies coplanar within `geom.Resolution` of a target OML face rather than extending cleanly past it.
- Visibility synchronizes bidirectionally between OpenVSP `Shown`/`Not_Shown` sets, `BrowserNodeSpec.Visible`, and promoted `Body.SetVisible` / `Assembly.SetVisible`.

---

## F02.2 — Spatial Placement, Interactive 3D Triad, and Associative Surface/Volume Attachments (`XForm` Tab)

### User Stories
- **US-02.04:** As a designer, I want to position and orient components via unit-aware `JetBrains Mono` `PanelValueEditor`s (`Abs` global vs. `Rel` attachment frame, `PanelSegmented` toggle) OR interactively in the 3D viewport using Oblikovati's RGB `TriadSpec` (`c.Triad().Show`) pivoted at `Rot Origin(X)`, coalescing each drag or `Apply` into a single `Transactions` undo step, so that spatial placement combines CAD precision with direct manipulation.
- **US-02.05:** As an assembly architect, I want OpenVSP's 6 independent `Translate` and `Rotate` parent-attachment modes (`None`, `Comp`, `UW`, `RST`, `LMN`, `ηMN`) to work across **both** OpenVSP parent components **and** native Oblikovati B-Rep parent faces (`Body.FaceEvaluate`), optionally publishing associative Oblikovati **`WorkPlanes`, `WorkAxes`, and `WorkPoints`** at the attachment station, so that nacelles, pylons, tailplanes, and native CAD brackets ride parametrically on curved aerospace lofts.

### Functional Requirements and Acceptance Criteria
- Extrinsic Euler rotation order `ZRot` → `YRot` → `XRot` (intrinsic `X` → `Y` → `Z`) about `Rot Origin(X)` $\in [0, 1]$.
- Switching attachment modes while `Abs` is active holds the child stationary in world space by recomputing `Rel` offsets; inactive `UW`, `RST`, `LMN`, and `ηMN` coordinates stay continuously synchronized to the active anchor point.
- **6 Attachment Modes:** `None` (world), `Comp` (parent origin/axes), `UW` (surface point + $+\partial/\partial U$ & outward normal $\hat{n}$, `[0, 1]` or `[0, N]` section units), `RST` (per-section interior interpolation), `LMN` (physical centerline/chord distance-fraction interior point), and `ηMN` (Wing spanwise fraction $\eta \in [0, 1]$ excluding root/tip caps).
- Active attachment frames render via host `TriadSpec` / dashed RGB axes (`vp-triad-x/y/z` tokens).

---

## F02.3 — Shape Reflection (`Flip`), Native Work-Plane Symmetry, and Reversible Component Scaling

### User Stories
- **US-02.06:** As a designer, I want local `Flip` (`XY/XZ/YZ` single-part reflection), `Planar` (`XY/XZ/YZ`) + `Axial` (`X/Y/Z × N`) component symmetry (`About` Global, Self, or Ancestor `Attach`/`Object` frame) integrated with Oblikovati's live GPU Work-Plane **`Symmetry`** (`c.Symmetry().Set` with centerline continuity & Zebra check, and `Symmetry.Realize` associative `Mirror` + `Stitch` / `PatternCircular` features on B-Rep promotion), so that mirrored half-aircraft and radial engine/fin arrays convert cleanly into associative MCAD features.
- **US-02.07:** As a designer, I want a reversible component `Scale` factor with explicit `Accept` and `Reset` actions (`PanelButton`s), plus a centerline coincidence check that warns if a vertical tail (`XRot = 90°`) leaves `XZ` planar symmetry enabled, so that duplicate self-overlapping surfaces are caught before meshing or B-Rep stitching.

### Functional Requirements and Acceptance Criteria
- Placement equation: $\mathbf{x}_k = Q S_k Q^{-1} A\, T(\mathbf{t}) T(\mathbf{c}) R_X R_Y R_Z T(-\mathbf{c}) F \mathbf{p}$ (Planar applied first, then Axial).
- Symmetric copies inherit sub-surfaces and specified mass properties; child components set their own symmetry referenced to their ancestor frame.
- Array/copy operations create independent copies by default, whereas `Symmetry` and `Clone` maintain live parametric linkage.

---

## F02.4 — Dual Analytic B-Rep & Buildup Mass Properties (`Mass` Tab) and Group Transformations

### User Stories
- **US-02.08:** As a weights engineer, I want component mass inputs to bind directly to Oblikovati's **Physical Material** density (`Materials.Assign`), augmented by integer overlap `Priority`, exposed-OML thin-shell mass/area (or native B-Rep `Shell` wall thickness), 1D `Routing` linear density, and additive point-mass/CG/inertia overrides (`Blank` / virtual assembly `MassOverride`), so that both fast OpenVSP conceptual mass buildup and exact analytic B-Rep/Assembly `Analysis.MassProperties` agree.
- **US-02.09:** As a designer, I want multi-selecting 2+ components in the `Vehicle` browser or 3D viewport to switch `DockRight` into a **Group Transformation Inspector** (or interactive group `TriadSpec`) supporting delta translate/rotate, proportional `Scale` (`Scale Translations` toggle), bulk `Materials`/`Appearances`, and `Collections` assignment within one atomic `Transaction`, so that sub-assemblies rescale or relocate cleanly.

### Functional Requirements and Acceptance Criteria
- Volume overlap priority assigns shared volume strictly to the highest `Priority` component (ties broken by earlier tree order; winning `Density = 0` voids claim the volume without passing it down).
- Thin-shell mass integrates over exterior exposed wetted area (warning via `PanelCallout` if an internal enclosed component enables thin-shell mass without a promoted B-Rep `Shell` feature or explicit `PointMass`).
- Products of inertia follow positive integral sign convention ($I_{xy} = +\int xy\,dm$ about local component CG) and duplicate across symmetric instances.
