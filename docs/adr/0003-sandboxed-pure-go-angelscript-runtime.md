# Sandboxed Pure-Go AngelScript Runtime for Links, Custom Parts, and Scripts

OpenVSP `.vsp3` files embed user-authored AngelScript source code inside `AdvLink` multi-parameter equations and `.vsppart` Custom **Aerospace Components**, while batch workflows rely on `.vspscript` files. Because linking C++ `libangelscript` via cgo would break `wasm` builds and execute unsandboxed native code automatically upon opening untrusted `.vsp3` documents, we implement a deterministic **pure-Go AngelScript interpreter** targeting the OpenVSP language subset (`bool/int/double/string`, `array<T>`, `vec2d/vec3d/Matrix4d`, `**` exponentiation, C-style control flow, math intrinsics, `#include`, `CustomGeom` callbacks, and `vsp` API bindings) and compile the 10 standard `.vsppart` components natively in Go while preserving embedded `.vsppart` source text on `.vsp3` export.

## Considered Options

- **Replace AngelScript with Lua or Go plugins only**: Rejected because existing `.vsp3` models containing `AdvLink` equations or embedded `.vsppart` parts—and all Ground School `.vspscript` examples—would fail to load or evaluate.
- **Link C++ `libangelscript` through cgo**: Rejected because it breaks `GOOS=js GOARCH=wasm`, complicates cross-platform builds, and lacks deterministic instruction-count and filesystem sandboxing on file open.

## Consequences

- Scripts embedded inside `.vsp3` (`AdvLink` and `.vsppart`) execute under a strict instruction-step budget with zero host filesystem, network, or process I/O permissions; file I/O intrinsics are unlocked only for explicit user-invoked `.vspscript` runs.
- `CustomGeom` `AddGui(GDEV_*)` calls translate declaratively into Oblikovati Design System `PanelControlSpec` widgets (`PanelTabs`, `PanelAccordion`, `PanelValueEditor`, `PanelSlider`, `PanelSegmented`).
