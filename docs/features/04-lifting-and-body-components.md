# Epic E04: Parametric Lifting Surfaces, Bodies, Propulsion Lofts, and Native Feature Interop

**Sources:** Ground School Chapters [05](../../reference/ground-school/chapters/05-openvsp-wings.md)–[11](../../reference/ground-school/chapters/11-openvsp-propellers.md), [18](../../reference/ground-school/chapters/18-openvsp-wing-blending.md); OpenVSP Help `Wing.md`, `FuselageStack.md`, `StackPresets.md`, `EngineModel.md`, `Pod.md`, `Ellipsoid.md`, `BOR.md`, `Cobra.md`, `Propeller.md`; `Oblikovati.API` (`brep`, `features`, `sketch3d`, `manipulators`); MCAD-Scenarios Design System (`02`, `04`).

---

## F04.1 — Multi-Section Wing, Closed-Form Driver Solver, and Wing Blending (`WING`)

### User Stories
- **US-04.01:** As an aerodynamicist, I want to size multi-section wings via global `Plan` controls (`Span`, `Proj Span`, `Chord`, `Area`, root `Incidence`) with live `PanelReadout` integrals (`MAC`, `Curved Area`, `Aspect Ratio`) and drive each wing section (`Sect` tab) by any of the **39 valid 3-of-8 closed-form driver tuples** (`AR`, `Span`, `Area`, `Taper`, `Ave C`, `Root C`, `Tip C`, `Sec SW`) plus `Sweep`, `Twist`, and `Dihedral` (`Abs`/`Rel` `PanelSegmented`), with lock badges on the 5 computed outputs and inline `PanelCallout` prevention of the 17 singular driver combinations, so that planform sizing is exact and self-documenting.
- **US-04.02:** As a wing designer, I want dihedral airfoil bisector rotation (with $1/\cos$ thickness correction), 9 root/tip cap types (including `Round Ext LE/TE/Both`), spanwise/chordwise clustering, and 8-mode LE/TE `Wing Blending` (with interactive 3D Warm Amber tangent `ManipulatorHandleSpec` handles), promoted cleanly into exact NURBS B-Rep wing solids ready for downstream Oblikovati `SurfaceFillet` (G2/G3 wing-body fairings), `Shell`, and fastener `Hole` features, so that conceptual lifting surfaces transition directly into detailed structural CAD.

### Functional Requirements and Acceptance Criteria
- Global `Plan` scaling scales all section spans and/or chords proportionally (`Area` scales both by $\sqrt{A_{\text{new}}/A_{\text{old}}}`); active planar symmetry doubles `Span`, `Proj Span`, and `Area`; `Aspect Ratio` $= \text{Proj Span}^2 / \text{Area}$.
- **Shared-Chord Neighbor Rule:** Editing a section's outboard chord updates the adjacent outboard section's root chord, solving that neighbor as `(Span, Root C, Tip C)` while preserving its span and tip chord. `NotEqParm` prevents `Sweep Loc == Sec SW Loc`.
- **9 Wing Cap Types:** `None`, `Flat`, `Round`, `Edge`, `Sharp`, `Round Ext None/LE/TE/Both`.
- **8 Wing Blending Match Modes (`LE/TE × Inboard/Outboard`):** `FREE`, `ANGLES` (`Sweep`, `Dihedral`, `Strength`), `IN_LE_TRAP`, `IN_TE_TRAP`, `OUT_LE_TRAP`, `OUT_TE_TRAP`, `IN_ANGLES`, `LE_ANGLES` (inline validation forbids `Strength = 0`).

---

## F04.2 — Fuselage, Stack, 3D Guide-Spine Bridge, Extended End Caps, and Engine Model

### User Stories
- **US-04.03:** As an airframe designer, I want a `Fuselage` (`% Length` positioning under `Monotonic`, `Free`, or `Loop` policies, plus ID-preserving `Convert to Stack`) and a `Stack` (`Rel`/`Abs` `Delta X/Y/Z` steps, path-redirecting `Rot X/Y/Z` turns, `V/H Align`, and **17 one-click `Stack Presets`**)—enhanced with an optional **Associative Oblikovati `Sketch3D` Centerline Spine** binding—so that S-ducts, nacelles, and fuselages can either use rapid OpenVSP delta chaining or follow a constrained 3D MCAD spline path.
- **US-04.04:** As a high-speed or propulsion designer, I want all **12 analytical body nose/tail end caps** (`None`, `Flat`, `Round`, `Edge`, `Sharp`, `Point`, `Cone`, `Ogive`, `Ogive Surf`, `Power Law`, `Von Karman / Haack`, `Sears-Haack` with blunting/truncation `Radius`, `Shear`, `Scaled Rows`, `Nose at Origin`) AND the 4-station **`Engine Model`** (`Inlet Lip`, `Inlet Face`, `Outlet Face`, `Outlet Lip` across 7 positive, negative-cutter, and CFD-extended representations), materialized as exact multi-body/boolean B-Reps in Oblikovati, so that buried engine ducts cut clean CAD internal flowpaths automatically.

### Functional Requirements and Acceptance Criteria
- `Engine Model` modes (`FLOWTHROUGH`, `FLOWTHROUGH NEGATIVE`, `FLOWTHROUGH NEGATIVE ONLY`, `TO LIP`, `TO FACE`, `TO FACE NEGATIVE`, `TO FACE NEGATIVE ONLY`, `EXTEND` with `Auto` Set-extent and `Align X`) color-code the 4 station rings in 3D `ClientGraphics` and drive both `CompGeom`/`CFDMesh` and promoted B-Rep `TransientBRep.DoBoolean` duct subtractions.

---

## F04.3 — Pod, Ellipsoid, Body of Revolution (`BOR`), and Hypersonic `Cobra`

### User Stories
- **US-04.05:** As a conceptual designer, I want `Pod` (`Length`, `Fine Ratio` $= L/R_{\max}$, with simultaneous $L/D$ readout to prevent 2× entry mistakes), `Ellipsoid` (`A, B, C` nose-at-origin semi-axes, promoting to exact rational NURBS ellipsoids/spheres), `Body of Revolution` (`Flowthrough`, `Upper`, `Lower` with live `A0`, `Amin`, `Ae` area `PanelReadout`s and exact `Revolve`/NURBS B-Rep promotion), and NASA `Cobra` (split upper/lower super-ellipse hypersonic forebody/aftbody), so that axisymmetric ducts, tanks, radomes, and re-entry vehicles loft with full analytic precision.

### Functional Requirements and Acceptance Criteria
- `BOR` warns via `PanelCallout` (`CalloutInfo`) when placed in a `VSPAERO` VLM or `DegenGeom` thin set that `BOR` evaluates as a looped annular `WING_SURF` even in `Upper`/`Lower` closed modes.

---

## F04.4 — Propeller, Helicopter Rotor, 9 Radial `PCurve`s, 4-Hinge Kinematics, and Actuator Disk (`PROP`)

### User Stories
- **US-04.06:** As a propulsion or rotorcraft engineer, I want a `Propeller` component (`Propeller` & `Helicopter Rotor` presets; `Blades`, `Disk`, `Both` modes; `Cylindrical` vs. planar foils; `Reverse` rotation; integrated `Activity Factor`, `CLi`, mean chords, and solidities; and **9 radial `PCurve` editors** rendered in `PanelPlot`/`PanelCanvas2D` with one-click `Approximate All` Cubic Bezier fitting after `.bem` import), so that blade aerodynamics and smooth 3D CAD rotor solids stay unified.
- **US-04.07:** As a rotorcraft mechanisms engineer, I want the 4 hub-to-tip articulated blade hinges (`Flap` with $\delta_3$, `Lag` with $\alpha_1$, `Feather`, and collective/individual `Folding`) in `Collective`, `Individual`, or 20-harmonic CAMRAD II Fourier modes (`Uniform`, `Free`, or auto-`Balanced` blade spacing) to drive **both** live 3D `ClientGraphics` rotor animation **and** promoted Oblikovati Assembly blade occurrences (`AssemblyJoints` / `PositionalReps` for Stowed/Folded vs. Flight Tip-Path states), so that blade-strike and shipboard stowage clearances verify directly in the MCAD assembly.

### Functional Requirements and Acceptance Criteria
- Thrust points along $-X$; symmetric counter-rotating L/R rotors automatically offer a helper action applying `Rev = true` + `PsiRef += 180°`; `Motion` cyclic/individual feather controls unlock when `Feather` (rather than `Beta 3/4`) is selected as the pitch driver.
- Hinges sort dynamically hub-to-tip by `Radial/R` (tie-break: `Flap → Lag → Fold → Feather`) and render color-coded axis vectors in 3D (`OverlayColorRole`).
