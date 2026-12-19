# Cross-Add-In Multiphysics Handoff to CalculiX and Elmer via Automation RPC

`CalculiX` (`ccx`) and `ElmerSolver` are `GPL-2.0` finite-element and multiphysics solvers already packaged inside `Oblikovati.AddIns.CalculiX` and `Oblikovati.AddIns.Elmer`, whereas `Oblikovati.AddIns.OpenVSP` is `Apache-2.0` (`0001`) and generates conformally meshed aerospace **Structural Layouts** (`S3/S6/S4/S8R` shells, `B32` stiffener beams, `*MASS` point masses, Classical-Laminate-Theory `*SHELL SECTION, COMPOSITE` layups, and `*EQUATION` multipoint connections), `AeroStruct` interpolated `VSPAERO` nodal loads, and tagged `CFDMesh` domains. We keep `Oblikovati.AddIns.OpenVSP` completely free of bundled `GPL-2.0` FEA/CFD binaries and hand off structural, aeroelastic, and Navier–Stokes CFD studies to `Oblikovati.AddIns.CalculiX` and `Oblikovati.AddIns.Elmer` over `oblikovati.org/api`'s `AddIns.CallAutomation` (`ObkAddInAutomation`) RPC bus, falling back cleanly to `.inp`, `.bdf`, and `.msh` deck export when a sibling add-in is not installed.

## Considered Options

- **Vendor `ccx` or `ElmerSolver` directly inside `Oblikovati.AddIns.OpenVSP`**: Rejected because bundling `GPL-2.0` binaries inside the `Apache-2.0` package violates license isolation and duplicates solver lifecycle, logging, and post-processing infrastructure already maintained in the sibling add-ins.

## Consequences

- `Oblikovati.AddIns.CalculiX` and `Oblikovati.AddIns.Elmer` expose typed `ObkAddInAutomation` endpoints (`calculix.importDeck`, `calculix.importAeroStructStudy`, `elmer.importMesh`, `elmer.importCFDOrThermalStudy`) so shell/beam/composite/MPC aerospace structures and tagged CFD meshes solve and visualize directly inside the Oblikovati workspace.
