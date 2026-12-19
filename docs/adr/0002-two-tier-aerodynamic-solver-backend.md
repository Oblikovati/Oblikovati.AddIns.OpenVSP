# Two-Tier Aerodynamic Solver Backend with Explicit Capability Declines

Upstream `VSPAERO` (`104.6k` LOC C++/OpenMP) spans both foundational potential-flow aerodynamics (steady VLM, 3D Panel, Hybrid `.vspgeom`, wake relaxation, 4D sweeps, Actuator Disks, Control Surface Groups, 2D stall, ground effect, finite-difference stability derivatives, `Aero_Center`, `CpSlicer`) and heavy specialized extensions (Fast Multipole GMRES acceleration, time-accurate unsteady rotating-blade groups, PSU-WOPWOP aeroacoustic coupling, and reverse-mode Adjoint derivatives). We isolate aerodynamic execution behind a pure-Go `SolverBackend` interface with two implementations: a built-in pure-Go `NativeGoSolver` (always available in `c-shared` and `wasm` with zero external binaries) covering all core steady VLM/Panel/sweep/disk/control/stability/slicing workflows, and an optional `ExternalProcessSolver` that invokes an out-of-process `vspaero` executable over `.vspgeom`/`.vspaero`/`.adb` file IPC (preserving the `Apache-2.0` license boundary) for FMM, unsteady rotor, WOPWOP, and Adjoint runs until those modes land in `NativeGoSolver`.

## Considered Options

- **Require an external `vspaero` binary for all aerodynamic runs**: Rejected because it disables `VSPAERO` and `Aero_Center` in `wasm` builds and violates the self-contained add-in experience on machines without companion C++ binaries.
- **Block all `VSPAERO` functionality until FMM, Unsteady, and Adjoint are ported to Go**: Rejected because steady VLM/Panel sweeps, Actuator Disks, Control Surface Groups, and finite-difference stability derivatives cover the primary conceptual-design loop and can ship cleanly in pure Go first.

## Consequences

- Every `SolverBackend` advertises a typed `SolverCapabilities` bitmask; requesting an unsupported combination (such as `STABILITY_ADJOINT` when only `NativeGoSolver` is active) is refused upfront at classification with a named `PanelCallout` diagnostic rather than degrading silently or panicking mid-run.
