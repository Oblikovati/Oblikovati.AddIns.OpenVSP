# Dual Multi-Body Part Realization and Single-Master Assembly Realization

In `oblikovati.org/api`, cross-body NURBS surfacing and boolean operations (`Combine`, `SurfaceFillet` G2/G3 wing-body fairings, `Stitch`) operate on bodies inside a **Part** document, whereas kinematic mechanisms (`AssemblyJoints`, `PositionalReps`, `AssemblyDrive` clash sweeps, `PlaceByDefinitionBatch`, and `AddVirtual` point-mass BOM entries) exist only inside an **Assembly** document. We therefore support two realization topologies while guaranteeing a **single Master Vehicle Document** owner: default B-Rep promotion inside a **Part** document materializes **Aerospace Components** as named multi-bodies grouped in `Collections` for zero-clutter OML synthesis and wing-body fairings, while **Assembly Realization** elevates ownership of the **Vehicle** definition to the Master Assembly document, keeps rigidly fused OML bodies together in a shared airframe child Part (preserving cross-body fillets), and extracts kinematic or cloned subtrees (`Hinge` mechanisms, `Control_Surf` bodies, `Gear` linkages, `Propeller` blades, `Clone` instances) into child `.opd` Parts driven via `DerivedParameterTables`.

## Considered Options

- **Always generate separate `.opd` Part files inside a Master Assembly**: Rejected because early 15-component conceptual OML trade studies would spray dozens of files onto disk and block direct cross-body `SurfaceFillet` / `Combine` modeling.
- **Duplicate the Vehicle definition inside every extracted child `.opd` Part**: Rejected because opening and editing any child Part independently causes immediate split-brain divergence from the Master Assembly.

## Consequences

- Extracted child Parts store only their **Promoted Base Feature**, a `DerivedParameterTable` link from the **Master Vehicle Document**, and a `masterVehicleDoc` back-pointer attribute that routes `"Edit Aerospace Component"` actions back to the Master Assembly.
