# Epic E08: Geometric, Analytic B-Rep Mass, DegenGeom, and 20-Rule Certification Analyses + Results Dock

**Sources:** Ground School Chapters [29](../../reference/ground-school/chapters/29-openvsp-comp-geom.md)–[32](../../reference/ground-school/chapters/32-openvsp-projected-area.md), [37](../../reference/ground-school/chapters/37-openvsp-degengeom.md); OpenVSP Help `GeometryAnalysis.md`, `ResultsViewer.md`; `Oblikovati.API` (`brep`, `body`, `analysis`, `interference`, `clientGraphics`, `drawingAnnotations`, `progress`); MCAD-Scenarios Design System (`02`, `04`, `05`).

---

## F08.1 — Wetted Area & Volume (`CompGeom`) and Cross-Sectional Area Distribution (`Planar Slice`)

### User Stories
- **US-08.01:** As an aerodynamicist or weights analyst, I want `CompGeom` to compute theoretical and exterior wetted areas and volumes across any `Normal Set` + `Degen Set` or `Mode` (including `Negative Volume` cutters, $Y \ge 0$ `Half Mesh`, `SubSurface` tags, and participating native Oblikovati B-Rep bodies)—offering **both** OpenVSP's fast triangle-CSG engine **and** exact B-Rep boolean `TransientBRep.DoBoolean` + `Body.PhysicalProperties` verification—rendering discrete component/subsurface wetted zones with the `obk.categorical` colormap + `ViewportLegend` without destructively hiding my source CAD tree unless requested.
- **US-08.02:** As an airframe or propulsion designer, I want `Planar Slice` (`NumSlices`, axis or arbitrary normal vector, auto/manual bounds, solid OML vs. internal `MeasureDuct` flowpath area) using exact `TransientBRep.CreateIntersectionWithPlane` on B-Rep bodies and mesh slicing on tessellated geoms, plotting $S(x)$ immediately in `DockBottom` `PanelPlot`.

### Functional Requirements and Acceptance Criteria
- Reports full `"Comp_Geom"` (`*_CompGeom.txt`/`.csv`) and `"Slice"` (`*_Slice.txt`) tables, displays inline status-bar `Progress` (`> 500 ms`) with `×` cancel, and marks browser result nodes `stale` (`⟳` Gold) whenever upstream geometry parameters change.

---

## F08.2 — Dual Slice & Exact Analytic B-Rep Mass Properties (`MassProp`) and Boolean Projected Area (`Projection`)

### User Stories
- **US-08.03:** As a weights & balance engineer, I want `Mass Properties` to support both OpenVSP's progressive slice-fill buildup (`NumMassSlices`, `X/Y/Z` fill table) AND **exact analytic B-Rep / Assembly integration** (`Body.PhysicalProperties` & `Analysis.MassProperties` with priority-ordered `TransientBRep.DoBoolean` overlap subtraction, thin-shell area density, 1D `Routing` mass, and `Blank` virtual `MassOverride`s), rendering a 3D CG triad + inertia ellipsoid in the viewport and publishing `Total_Mass` and `Total_CG` directly to Oblikovati Document Properties and 2D Drawing **`AddCoGMarker`** annotations!
- **US-08.04:** As an aerodynamicist or eVTOL designer, I want `Projected Area` (`Clipper2` 2D boolean silhouettes along `X/Y/Z`, arbitrary vector, or rotor/component normal; optional 3D convex hulls; boundary clipping; and rotor-disk radial-annulus × azimuthal-sector download blockage tables) rendered both as a 3D silhouette overlay and as a 2D `PanelCanvas2D` (`Canvas2DScalarGrid`) blockage map.

### Functional Requirements and Acceptance Criteria
- Per-component inertias report about each component's own CG; total vehicle inertia tensor (`Ixx..Iyz`) and principal axes report about `Total_CG` (`*_MassProps.txt`, `*_ProjArea.csv`).

---

## F08.3 — Multi-Fidelity Degenerate Geometry (`DegenGeom`) and Structured `SurfacePatches`

### User Stories
- **US-08.05:** As a conceptual MDAO analyst, I want `DegenGeom` (`DegenSurface` → `DegenPlate` → `DegenStick` → `DegenPoint` + `Disk`, `SubSurf`, `HingeLine`, `PtMass`) and `SurfacePatches` viewable live in 3D using Design System Warm Amber translucent plates (`rgba(245,158,11,0.24)`) and Sky-Blue stick centerlines (`#38BDF8`), exportable to `*_DegenGeom.csv` and MATLAB `*_DegenGeom.m`, and optionally convertible into Oblikovati `WorkAxes`/`Sketch3D` beam sticks for conceptual structural stick-model FEA.

### Functional Requirements and Acceptance Criteria
- Preserves both mesh-derived (`toc`) and exact Bezier-derived (`toc2`, `Ishell`, `Isolid`) 1D beam section properties per station.

---

## F08.4 — Persistent 20-Rule Certification & Packaging Suite (`Geometry Analysis`)

### User Stories
- **US-08.06:** As a configuration and certification engineer, I want persistent named `Geometry Analysis` check cases shown as status-badged nodes (`valid` Emerald `✓` / `error` Rose `●!` / `stale` Gold `⟳`) in the `Vehicle` browser, executable individually or batch `"ALL"` across **hybrid OpenVSP + native Oblikovati B-Rep assemblies**, publishing each case's scalar `Result` as a live Oblikovati `Reference Parameter` (for design-rule pass/fail tracking) and rendering 3D interference volumes in Coral-Rose (`#F43F5E`) and visibility/clearance envelopes in Warm Amber (`#F59E0B`).

### Functional Requirements and Acceptance Criteria
Implements all **20 `GEOMETRY_ANALYSIS_TYPE` evaluators** (using exact B-Rep `Interference.Analyze` and `Body.MinimumDistance` / `Body.FindUsingRay` when evaluating promoted B-Rep bodies, with full parity against `TMesh` on unpromoted lofts):
1. `COMP_GEOM`, 2. `PLANAR_SLICE`, 3. `PROJ_AREA`, 4. `MASS_PROP`, 5. `EXTERNAL_INTERFERENCE`, 6. `EXTERNAL_SELF_INTERFERENCE`, 7. `PACKAGING_INTERFERENCE` (100% containment check), 8. `PLANE_STATIC_DISTANCE_INTERFERENCE`, 9. `PLANE_2PT_ANGLE_INTERFERENCE` (bogie-then-axle tailstrike/nose-over), 10. `PLANE_1PT_ANGLE_INTERFERENCE` (roll wingtip/nacelle strike), 11. `GEAR_CG_TIPBACK_ANALYSIS` (nominal + 8 CG box corners), 12. `GEAR_TIPOVER_ANALYSIS` (nominal + 8 CG box corners), 13. `GEAR_WEIGHT_DISTRIBUTION_ANALYSIS`, 14. `GEAR_TURN_ANALYSIS` (ground turning COR, wheel tracks, max swept arc), 15. `CCE_INTERFERENCE` (`.cce` carrier/runway envelope), 16. `VISIBLE_FROM_POINT_ANALYSIS` (continuous spherical boolean FOV dome with window cutouts & over-nose angle, or discrete Az/El rays from XYZ / `Human` Design Eye), 17. `VISIBLE_AT_SURF_ANALYSIS` (Fresnel $n_2$ solar effective area), 18. `LINEAR_SWEPT_VOLUME_ANALYSIS` (store/cargo/hinge extraction with 3-axis angular dispersion), 19. `RISK_ANGLE` (FAA AC 20-128A rotor burst & AC 25.905-1 thrown blade), and 20. `AERO_CENTER` (automated 2-point VLM wing $X_{ac}$ and MAC).

---

## F08.5 — Docked `Results Viewer` (`PanelTable` & Multi-Run Comparative `PanelPlot`)

### User Stories
- **US-08.07:** As an analyst, I want all `ResultsMgr` runs accessible in `DockBottom` via virtualized `PanelTable` views (`JetBrains Mono 12px` `tnum` right-aligned numbers, run nicknames, CSV export) and persistent multi-run comparative **`PanelPlot`** charts (`Vectors` within runs or `Across Results` iteration trends, linear/`log10` axes, `.x/.y/.z/|mag|` & matrix slicing, accessible 6-series Dark/Light markers, hover crosshair capsules, `.vspplot` templates, and CSV/SVG export).

### Functional Requirements and Acceptance Criteria
- Strictly renders 2D XY charts inside `PanelPlot` (never as 3D wireframe lines in model space) and records `Analysis_Duration_Sec` on every run.
