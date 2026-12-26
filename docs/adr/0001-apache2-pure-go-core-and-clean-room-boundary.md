# Apache-2.0 Pure-Go Core and Clean-Room Boundary

Upstream OpenVSP is licensed under `NOSA 1.3` (which the FSF classifies as `GPL-2.0`-incompatible), links Jonathan Shewchuk's non-commercial `Triangle` library inside `cfd_mesh`, and embeds `167k` lines of `NOSA 1.3` C++ anthropometric data arrays in `HumanGeom`. Meanwhile, Oblikovati add-ins communicate exclusively with `oblikovati.org/api` (`Apache-2.0`) over the C ABI and must compile to both native `c-shared` libraries and browser `GOOS=js GOARCH=wasm` modules. We therefore license `Oblikovati.AddIns.OpenVSP` under **Apache-2.0** and implement the entire **Vehicle** modeling, parameterization, cross-section, NURBS lofting, `.vsp3` XML, and core analysis engine in **100% pure Go** from published aerospace equations, NASA OpenVSP Ground School specifications, and `.vsp3` numerical oracle tests—copying zero `NOSA 1.3` C++ source files, zero `Human` `*Data*.h` arrays, and zero `Triangle` code.

## Considered Options

- **Wrap upstream C++ `VSP_Geom_API` via cgo (`NOSA 1.3`)**: Rejected because `NOSA 1.3` conflicts with `GPL-2.0`, Shewchuk's `Triangle` restricts commercial distribution, C++ global singletons (`VehicleMgr`) hinder multi-document concurrency, and cgo breaks pure-Go `wasm` portability.
- **Embed OpenVSP's `167k`-line `Human` C++ header tables directly**: Rejected because literal inclusion imports `NOSA 1.3` Subject Software obligations into the `Apache-2.0` module; instead, the `Human` pure-Go `FAST`/`ARAP` rig ships a clean-room `Apache-2.0`/`CC0` statistical body asset and loads optional external `.obkhuman` dataset packs at runtime.

## Consequences

- Every `.go` file carries `SPDX-License-Identifier: Apache-2.0`, passes `gplpurity`, and compiles without cgo inside the core engine packages (`export.go` provides only the thin C-ABI host trampoline; `export_wasm.go` uses `wasmaddin.Serve`).
- Reference upstream C++ under `reference/OpenVSP` is used strictly as a black-box specification and numerical test oracle, never copied or linked into the binary.
