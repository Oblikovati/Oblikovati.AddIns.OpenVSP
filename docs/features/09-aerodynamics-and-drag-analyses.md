# Epic E09: VSPAERO Aerodynamics, Native Vulkan `ClientGraphics` Post-Processing, Parasite Drag, and Wave Drag

**Sources:** Ground School Chapters [33](../../reference/ground-school/chapters/33-openvsp-vspaero-basics.md), [34](../../reference/ground-school/chapters/34-openvsp-parasite-drag-tool.md); OpenVSP Help `VSPAEROResults.md`, `WaveDrag.md`; `Oblikovati.API` (`clientGraphics`, `dockableWindows`, `progress`, `body`); MCAD-Scenarios Design System (`02`, `04`, `05`).

---

## F09.1 — VSPAERO Potential-Flow Solver (VLM, 3D Panel, and Hybrid Thick+Thin over OpenVSP & Native CAD Bodies)

### User Stories
- **US-09.01:** As an aerodynamicist, I want to run `VSPAERO` in pure Vortex Lattice (`ThinGeomSet`), pure 3D Panel (`GeomSet`), or Hybrid Thick-Body + Thin-Wing (`*.vspgeom`) mode across **both** OpenVSP parametric components **and** participating native Oblikovati B-Rep bodies—linking reference quantities ($S_{\text{ref}}, b_{\text{ref}}, c_{\text{ref}}$) to any `Wing` and moment reference `(Xcg, Ycg, Zcg)` directly to `MassProp` / `Analysis.MassProperties`—streaming solver stdout asynchronously into `DockBottom` `PanelLogView` (`AppendLog`) + Status Bar `Progress` with `×` cancel.
- **US-09.02:** As an aerodynamicist, I want 4D batch sweeps ($\alpha \times \beta \times M \times Re$), OpenMP thread control, $XZ$ symmetry, free/implicit/fixed wake relaxation, fast-multipole & GMRES preconditioners, 2D $C_{L,\max}$ stall estimation, ground-effect height, grouped `Control Surface` deflections ($\pm$ symmetric/antisymmetric gains), and all **6 `VSPAERO_STABILITY_TYPE` modes** (steady 6-DOF FD, unsteady $p/q/r$ forced oscillation, pitch, and adjoint `*.stab`).

### Functional Requirements and Acceptance Criteria
- Surfaces an inline `CalloutWarning` (`VSP_GEOM_IN_BOTH_SETS`) if any component belongs to both Thick and Thin sets.
- `Preview VSPAERO` generates the `NGonMeshGeom` (`CullFrac`, `MergeDegenTriRegions`, `CleanIntersections`, `NRef` multigrid levels, `FindBodyWakes`) with non-manifold edge diagnostics before launching the solver worker.

---

## F09.2 — Actuator Disks, Unsteady Rotors, PSU-WOPWOP Noise, `CpSlicer`, and Native Vulkan 3D Flood Plots

### User Stories
- **US-09.03:** As a propulsion or eVTOL analyst, I want `Actuator Disks` driven by any valid 3-of-9 rotor tuple (`RPM, CT, CP, CQ, T, P, Q, J, eta` with driver-lock readouts) AND time-accurate `Unsteady Rotating Blade` groups (`*.groups`) with auto/manual revolution time-stepping and PSU-WOPWOP (`Flyby`, `Footprint`, `Steady`) aeroacoustic noise coupling.
- **US-09.04:** As an aerodynamicist, I want surface pressures, wakes, cut planes (`CpSlicer`), and unsteady rotor motion rendered **directly inside Oblikovati's Vulkan 3D viewport** via `ClientGraphics` + a 2D HUD `ViewportLegend` (`LegendLowerRight`)—eliminating standalone `vspviewer` window switching—paired with a 6-tab `DockBottom` `PanelPlot` / `PanelTable` results suite (`Convergence`, `Load Dist.`, `Sweep`, `Cp Slice`, `Unsteady`, `Runs` + CSV/SVG export).

### Functional Requirements and Acceptance Criteria
- **Design System Colormap & Overlay Mapping (`04 §4.4`):**
  - Surface $C_p$ and $\Delta C_p$: Zero-centered perceptual **`obk.coolwarm`** (`ColormapCoolWarm`) + `ViewportLegend` (`ShowPeak: true`).
  - Velocity magnitude / wake circulation: **`obk.viridis`** (`ColormapViridis`).
  - PSU-WOPWOP acoustic `OASPL [dB]`: **`obk.plasma`** (`ColormapPlasma`).
  - Trailing wake filaments: Sky Cyan (`#38BDF8` / `#0284C7`, `1.25px`); aerodynamic force vectors: Coral-Rose (`OverlayRoleLoad` `#F43F5E`); actuator disks: Warm Amber (`OverlayRoleDomain` `rgba(245,158,11,0.16)`).
  - Unsteady time-step playback updates via `clientGraphics.updateScalars` and `graphicsNode.setNodeTransform` without resending mesh topology.

---

## F09.3 — Component-Buildup Parasite Drag Tool (`ParasiteDrag`)

### User Stories
- **US-09.05:** As a performance engineer, I want an interactive `Parasite Drag` buildup table (`PanelTable` with right-aligned `JetBrains Mono` `tnum` columns + breakdown `PanelPlot`) deriving wetted areas from `CompGeom`/B-Rep faces and $L_{\text{ref}}, l/d, t/c, \Lambda$ from `DegenGeom`, supporting **6 atmosphere modes** (`US Standard 1976`, `Herrington 1966`, manual `P-ρ`, `P-T`, `ρ-T`, direct `Re/L & Mach`), live unit-aware `PanelValueEditor`s, Blasius laminar + **12 turbulent/roughness $C_f$ correlations**, **10 body & 14 wing form-factor equations**, hierarchical component grouping, per-subsurface laminar/roughness/zero-drag overrides, and **5 excrescence drag modes** (`Counts`, `CD`, `% Geom CD`, `% Total Margin`, fixed `Drag Area f`), exporting `*_DragBuild.csv` and publishing `Total_CD0` as an Oblikovati `Reference Parameter`.

### Functional Requirements and Acceptance Criteria
- Preserves full numerical parity across all 12 turbulent correlations (default `Schlichting Compressible` + 2 `Schlichting Roughness` $h, T_e/T_w, T_{aw}/T_w$ variants) and all 24 form-factor formulas + interference factor `Q`.

---

## F09.4 — Supersonic Area-Rule Wave Drag (`WaveDrag` and `EmintonLord`)

### User Stories
- **US-09.06:** As a supersonic designer, I want `Wave Drag` slicing CSG/B-Rep geometry with inclined Mach-cone planes ($M \in [1.0, 5.0]$ across $N$ roll angles $\theta$), subtracting flow-through inlet/outlet subsurface stream tubes, integrating $C_{D,w}$ via the closed-form **Eminton-Lord** spline fit, plotting `Total`, priority-credited `Parts`, and `Buildup` area curves against dashed `Sears-Haack`, `Von Karman`, or `Lighthill` ideal `ReferenceLines` in `PanelPlot`, and jumping to the maximum-drag station (`X` / `X, Rot`) with a live 3D Warm Amber Mach-plane `ClientGraphics` cut preview.

### Functional Requirements and Acceptance Criteria
- Supports $XZ$-symmetric $\theta \in [0^\circ, 180^\circ]$ trapezoidal averaging (`SymmFlag`) and full $360^\circ$ roll, flags wrapped ambiguous flow-through subsurfaces via `CalloutWarning`, exposes standalone `"EmintonLord"` evaluation, and writes `*WaveDrag_M<Mach>_<Set>.txt`.
