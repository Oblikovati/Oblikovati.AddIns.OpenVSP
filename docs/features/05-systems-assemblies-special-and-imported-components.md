# Epic E05: Gear, Human, Kinematic Joints, Special, Scripted, DATCOM, and Hybrid CAD/Mesh Components

**Sources:** Ground School Chapters [12](../../reference/ground-school/chapters/12-openvsp-blanks.md)–[15](../../reference/ground-school/chapters/15-openvsp-human-mesh.md), [20](../../reference/ground-school/chapters/20-openvsp-meshes-and-point-clouds.md); OpenVSP Help `Gear.md`, `Human.md`, `Blank.md`, `Hinge.md`, `Conformal.md`, `Routing.md`, `Clone.md`, `Auxiliary.md`, `Custom.md`, `Mdc*.md`, `Mesh.md`, `NGonMesh.md`, `PtCloud.md`, `Wire.md`; `Oblikovati.API` (`assembly`, `assemblyJoints`, `assemblyConstraints`, `assemblyDrive`, `positionalReps`, `sketch3d`, `pointClouds`, `features`); MCAD-Scenarios Design System (`02`, `04`).

---

## F05.1 — Landing Gear, Tires, and Kinematic Assembly Retraction (`GEAR`)

### User Stories
- **US-05.01:** As a configuration designer, I want a `Gear` component managing multiple bogies (FAA designations, suspension travel, pitch limits, steering angles), a nominal $Z=0$ ground plane, a 3D CG envelope box (`Min ≤ Nominal ≤ Max`), and **6 TRA & Balloon tire modes** (with `SLR` deflection and TRA grown/clearance envelopes bridged from catalog inches via `Model Units`), so that landing-gear sizing and ground-handling inputs live in one unified assembly.
- **US-05.02:** As a mechanisms engineer, I want bidirectionally synchronized `Stowed Position` and 3-joint `Trunnion → Knee → Wrist` `Gear Mechanism` retraction (attachable to *any* OpenVSP or native MCAD component) to materialize on Assembly promotion as native Oblikovati **`AssemblyJoints`**, **`PositionalReps`** (`Down`, `Stowed`, `Intermediate`), and **`AssemblyDrive.Preview(CollisionDetection: true)`** clash sweeps, so that gear retraction against detailed CAD wheel-well ribs, spars, and doors verifies with exact B-Rep collision detection.

### Functional Requirements and Acceptance Criteria
- **6 Tire Modes:** `Full TRA`, `TRA w/ Faired Flange`, `TRA w/ Faired Wheel`, and 3 `Balloon Tire` modes; TRA grown tires expand $4\%$ laterally and $1.115 - 0.075(H/W)$ radially.
- Switching between `Stowed Position` and `Gear Mechanism` preserves the exact retracted pose; intermediate $k \in [0, 1]$ scales trunnion, knee, wrist, and strut extension linearly.

---

## F05.2 — Anthropometric Poseable Crew/Passenger (`HUMAN`)

### User Stories
- **US-05.03:** As a cockpit or cabin designer, I want an anthropometric `Human` component driven by `Male`/`Female` NHANES/UMTRI population percentiles (`% Stature`, `% BMI`, `Age`, `Sitting H/H`) with `Auto Density`, **17 posture presets**, **31 skeletal joint DOFs** (`FAST` vs. volume-preserving `ARAP`), a head-tracking `Design Eye` work point, and promotion of its **20-patch `Surface` representation** into native Oblikovati B-Rep bodies, so that crew reach, seat clearances, and FAA AC 25.773 visibility verify directly inside the MCAD cockpit assembly.

### Functional Requirements and Acceptance Criteria
- Origin stays fixed at the waist joint facing $-X$; physical `Length Unit` and `Mass Unit` govern size (`XForm Scale` disabled); `Auto Density` updates `Mass / Volume` dynamically after joint flexion.

---

## F05.3 — Datum/Virtual Frames (`BLANK`) and Native Assembly Joints (`HINGE`)

### User Stories
- **US-05.04:** As an assembly architect, I want `Blank` coordinate triads carrying optional concentrated mass/CG/inertia to map on promotion to Oblikovati **`WorkPlanes`/`WorkAxes`/`WorkPoints`** plus virtual BOM occurrences (`Assembly.AddVirtual` with `MassOverride`), so that subsystem CG placeholders and chained Euler reference frames participate natively in MCAD assemblies and BOMs.
- **US-05.05:** As a mechanisms designer, I want 1-axis `Hinge` joints (revolute, prismatic, cylindrical) oriented by Euler rotations or **6 geometric vector modes** (`VECTOR3D`, `POINT3D`, `SURFPT`, `UDIR`, `WDIR`, `NDIR`) with `Min`/`Max` travel limits to materialize as native Oblikovati **`AssemblyJoints`** (`AddRotational`, `AddSlider`, `AddCylindrical` + `SetLimits`), **`PositionalReps`**, and `AssemblyDrive` motion envelopes, so that folding wings, cargo ramps, and translating stores articulate as true kinematic CAD assemblies.

### Functional Requirements and Acceptance Criteria
- Direct children of a `Hinge` lock their `Attach To Parent` controls and ride rigidly in the joint frame; paired symmetric mechanisms use `Hinge` + `Clone` (with independent `Joint Deflection`) or `AssemblyConstraints.AddRotateRotate` ratio coupling.

---

## F05.4 — Special Components (`CONFORMAL`, `ROUTING`, `CLONE`, `AUXILIARY`) Enhanced with MCAD Solids & 3D Sketches

### User Stories
- **US-05.06:** As a fuel-system or structural designer, I want `Conformal` normal-offset volumes trimmed in `U/L/Eta` and `V/Side/Chord` (with optional `Detach` onto a `Hinge`) to work on **both** OpenVSP parent components **and** native Oblikovati B-Rep parent solids/surfaces (`TransientBRep.OffsetFaces` / `SplitSolid`), promoting to exact B-Rep tank/bay solids ready for downstream `Shell` and baffle features.
- **US-05.07:** As a systems integrator, I want `Routing` filleted 3D paths (`Comp/UW/RST/LMN/ηMN` + offsets + bend radii + `Mass/Len`) to anchor across **both** OpenVSP components **and** native Oblikovati B-Rep faces/work points via `TaskPanelSpec` picking, and promote on demand into an associative Oblikovati **`Sketch3D` path + `Sweep` solid** tube/harness.
- **US-05.08:** As a configuration designer, I want `Clone` live instances (with all **11 selective override toggles** for transform, attachment, symmetry/flip, sets, appearance, negative volume, mass, drag, subsurfaces, hinge deflection, and rotor phase, plus `Replace` conversion) to map in Assembly mode to shared-definition `Assembly.PlaceByDefinitionBatch` occurrences (with `PositionalReps` per-instance joint/rotor angles).
- **US-05.09:** As a certification engineer, I want `Auxiliary` components generating all **12 regulatory, ground, tire-spray, rotor-burst, `.cce`, and AC 25.773 `Super Cone` vision envelopes** rendered in Design System `OverlayRoleDomain` translucent Warm Amber (`rgba(245,158,11,0.16)` + `1.25px #F59E0B`) and optionally promoted as Construction Surface B-Reps for 2D certification drawings.

### Functional Requirements and Acceptance Criteria
- `Conformal` enforces `UTrimMax - UTrimMin >= 0.001` and measures Wing `Chord Min/Max` forward from the root TE.
- `Clone` forbids cyclic ancestry and warns via `PanelCallout` if moving a symmetric original's Clone onto $Y=0$ without disabling `Copy Symmetry and Flip`.

---

## F05.5 — Declarative Custom Components (`.vsppart`) and Missile DATCOM Components (`MDC_*`)

### User Stories
- **US-05.10:** As a tool author, I want `.vsppart` AngelScript `Custom` components (`Init`, `InitGui`, `UpdateGui`, `UpdateSurf`, `Scale`, `ComputeCenter`) and all **10 shipped parts** (`Box`, `BoxGroup`, `Cone`, `Disk`, `Duct`, `OnOffExample`, `PodMan`, `Seat`, `SeatGroup`, `TransportFuse`) to translate their `AddGui(GDEV_*)` widget trees automatically into native Oblikovati Design System `PanelTabs`, `PanelAccordion`, `PanelValueEditor`, `PanelSlider`, and `PanelSegmented` controls while embedding source portably inside `.opd` and `.vsp3` files.
- **US-05.11:** As a missile designer, I want `MDC_BOD`, `MDC_PROTUB`, `MDC_INLET`, and `MDC_FIN` (with parent mold-line tracking, `Bury Root`, fin camber reflection, auto `FLAP_k` control subsurfaces, `Convert to Stack`, and `Convert to Wing`) promoting directly to exact NURBS B-Reps.

### Functional Requirements and Acceptance Criteria
- Zero legacy GUI toolkit dependency: all `GDEV_*` descriptors map 1:1 to `oblikovati.org/api/wire` `PanelControlSpec` widgets adhering to the `40% / 60%` row grid.

---

## F05.6 — Native CAD Body Participation, Point Clouds (`.ply/.e57/.las/.pts`), Meshes, NGon Meshes, and Wireframes

### User Stories
- **US-05.12:** As an MCAD engineer, I want **any native Oblikovati B-Rep Solid or Surface Body** in the active Part or Assembly to be selectable as a first-class member of OpenVSP `Component Sets` and `Modes`, so that detailed CAD engines, payloads, landing-gear bays, and canopies participate directly in `CompGeom`, `Mass Properties`, `Snap-To`, `Geometry Analysis`, `CFDMesh`, and `VSPAERO` alongside parametric OpenVSP lofts.
- **US-05.13:** As an analyst or reverse-engineering engineer, I want `Mesh` (slice toggles, `Convert to Point Cloud`/`NGon`), `NGon Mesh` (`OverlayColorRole` non-manifold edge diagnostics, multigrid levels, `.vspgeom` export), `Point Cloud` (**unified with native Oblikovati `c.PointClouds()` `.ply/.e57/.las` + `.pts/.csv`**, axis surface projection, `FitPlane`, crops, and `Convex Hull`), and non-destructive `Wireframe` ($I \times J$ `.hrm`/`.p3d` 7-step grid healing & 5 sequential edge patches).

### Functional Requirements and Acceptance Criteria
- Non-manifold `NGon Mesh` diagnostics render using high-contrast Design System strokes (1-face open boundary Sky/Blue, $\ge 3$-face non-manifold Coral-Rose `#FB7185`, self-folding markers) paired with an inline `PanelCallout` summary.
