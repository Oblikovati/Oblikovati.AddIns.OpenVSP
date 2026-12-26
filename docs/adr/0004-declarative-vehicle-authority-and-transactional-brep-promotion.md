# Declarative Vehicle Authority and In-Place Per-Component B-Rep Promotion

The **Vehicle** definition is the single declarative source of truth for aerospace loft geometry; downstream mechanical CAD features (`Fillet`, `SurfaceFillet`, `Shell`, `Hole`, `DrawingViews`) sit *after* each **Aerospace Component**'s **Promoted Base Feature** (`NonParametricBaseFeature`) in the host feature tree and never back-mutate the aerospace recipe (except through linked **Published Parameters** and referenced CAD `Sketches`). Interactive slider scrubbing and iterative internal solvers (`Fit Model` Levenberg-Marquardt, `Snap-To` root-finding, and 2-point `Aero_Center`) evaluate strictly in memory and preview via 60-fps `ClientGraphics`, committing at most **one** atomic host `Transaction` and in-place `Features.Edit` update per affected **Aerospace Component** upon release or convergence.

## Considered Options

- **Rebuild host B-Rep features on every slider tick or optimizer trial step**: Rejected because running NURBS sewing and replaying 20+ downstream CAD fillets on every mouse tick or `lmder1` Jacobian perturbation stalls interaction and trips transient fillet failures on intermediate geometry.
- **Promote the entire Vehicle as one monolithic pre-booleaned `NonParametricBaseFeature`**: Rejected because editing a tailplane would re-intersect the entire aircraft, collapse per-component `Materials` and `Collections`, and prevent native associative `Combine` / `SurfaceFillet` control in the Part tree (merged OML promotion is offered only as an explicit opt-in command).
- **Derive `AssociativeID`s from sequential cross-section array indices (`0, 1, 2`)**: Rejected because splitting Wing Panel 1 would shift Panel 2's index and corrupt downstream CAD picks on Panel 2 and the Tip Cap.

## Consequences

- Every station/panel, end cap (`UMinCap`, `UMaxCap`), patch quadrant (`Upper/Lower` or `Right/Bottom/Left/Top`), and **Sub-Surface Zone** carries a persistent immutable ID; face/edge/vertex `AssociativeID`s hash `(ComponentID, StationOrPanelID, QuadrantRole, SubSurfID)` with split-parent lineage so unaffected regions keep identical `ReferenceKey`s across section splits and `XSecCurve` swaps.
