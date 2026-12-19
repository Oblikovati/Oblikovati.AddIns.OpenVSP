# Explicit Vehicle Unit Authority and Curated Published Parameters

OpenVSP's `.vsp3` schema and parameter math are dimensionally unitless (storing bare numbers while embedding local unit tags only in `Gear`, `Human`, `ParasiteDrag`, `FeaStructure`, and `STEP`), whereas `oblikovati.org/api` enforces a `cm` B-Rep database and unit-typed `Parameters`, and a typical 15-component **Vehicle** contains `3,000–8,000` low-level **Aerospace Parameters** (skinning tangents, Bezier handles, rotor harmonics). Every **Vehicle** therefore binds an explicit **Vehicle Unit** (`mm | cm | m | in | ft | yd`, defaulting to active Document Units on creation and inferred/confirmed during `.vsp3` import), evaluates aerospace loft math in **Vehicle Unit** for exact `.vsp3` parity while scaling by `k_to_cm` at the B-Rep/viewport boundary, and synchronizes **only curated Published Parameters** into Oblikovati's `Parameters` table under strict single-writer precedence.

## Considered Options

- **Treat bare `.vsp3` coordinates directly as Oblikovati database `cm`**: Rejected because importing a `ft`-authored aircraft into a metric document shrinks the geometry by `30.48×` and corrupts `Gear` inch-catalog tire ratios and `ParasiteDrag` Reynolds numbers.
- **Mirror all `3,000–8,000` Aerospace Parameters into Oblikovati `Parameters` unconditionally**: Rejected because it floods the CAD Parameters dialog with low-level skinning/harmonic noise and multiplies RPC traffic by two orders of magnitude.

## Consequences

- **Published Parameters** comprise `User Parms` (`User_0..15` + custom groups), nominated `Design Variables`, `Variable Preset` / **Vehicle Mode** parameters, `Linear Link` / `AdvLink` boundary parameters, analysis/measurement `Reference` outputs, and any individual **Aerospace Parameter** pinned by the user or referenced in a CAD formula.
- Single-writer ownership is enforced: an **Aerospace Parameter** driven by an Oblikovati formula locks its OpenVSP slider as formula-driven, whereas an **Aerospace Parameter** computed by an OpenVSP `DriverGroup` or `AdvLink` publishes to Oblikovati as a read-only driven value.
