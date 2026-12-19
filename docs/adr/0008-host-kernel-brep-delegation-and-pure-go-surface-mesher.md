# Host B-Rep Kernel Delegation and Pure-Go Riemannian Surface Mesher

Upstream OpenVSP bundles its own NURBS intersector (`SurfaceIntersectionMgr`), `STEPCode`, `libIGES`, and a `cfd_mesh` surface triangulator built on Shewchuk's non-commercial `Triangle` and `OpenABF`, while sibling CAE add-ins vendor `GPL-2.0+` `Gmsh`. To eliminate duplicate CAD kernels and keep `Oblikovati.AddIns.OpenVSP` `Apache-2.0` and `wasm`-portable, we delegate all exact NURBS sewing (`brep.stitch`), 2D UV **Sub-Surface Zone** face-splitting (`brep.splitFaces`), solid booleans (`TransientBRep.DoBoolean`), in-place base-feature updates (`features.edit`), and `STEP`/`IGES` CAD export to Oblikovati's host B-Rep kernel via six thin `ADR-0018` `Oblikovati.API` contract extensions, and pair those exact trimmed host B-Rep faces with a **pure-Go UV constrained-Delaunay and 3D Riemannian edge split-collapse-swap-smooth surface remesher** for `CFDMesh`, `FeaMesh`, and `POGS`.

## Considered Options

- **Port OpenVSP's `SurfaceIntersectionMgr`, `STEPCode`, and `libIGES` into the add-in**: Rejected because it duplicates ~150k+ LOC of NURBS SSI and CAD translators that Oblikovati's Parasolid-bar kernel already owns.
- **Vendor or shell out to `Gmsh` for `CFDMesh` and `FeaMesh`**: Rejected because `Gmsh` is `GPL-2.0+` (incompatible with an `Apache-2.0` add-in), unavailable in `wasm`, and unable to report OpenVSP's 21-reason `MESH_REASON` sizing attribution or `POGS` `.uvin` `iblank` structured grids.

## Consequences

- The six thin `Oblikovati.API` extensions (`NonParametricBaseFeature` in-place `features.edit` + `DrivingParameters`, `brep.stitch` & `brep.splitFaces` + scoped `featureargs.Stitch`, async `interaction.beginPick`, `view.setClippingPlanes`, Assembly/thin-shell/virtual `MassProperties`, and `FormatIGES`/scoped `ExportRequest`) land contract-first in `Oblikovati.API` before dependent add-in milestones.
- Fast triangle-level `TMesh` CSG remains inside the add-in solely for conceptual `CompGeom`, `Snap-To` live slider guards, and `VSPAERO` `NGon` panel generation on unpromoted lofts.
