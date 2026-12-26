# Epic E06: Unified Parameter DAG, Equations, Linking, Model States, Collections, and Attributes

**Sources:** Ground School Chapters [21](../../reference/ground-school/chapters/21-openvsp-component-sets.md)–[25](../../reference/ground-school/chapters/25-openvsp-attributes.md), [27](../../reference/ground-school/chapters/27-openvsp-linear-links.md); OpenVSP Help `SetEdit.md`, `AdvLink.md`, `AttributeExplorer.md`; `Oblikovati.API` (`parameters`, `modelStates`, `collections`, `partDesignViews`, `designReps`, `positionalReps`, `attributes`, `transactions`); MCAD-Scenarios Design System (`01`, `02`).

---

## F06.1 — Bidirectional OpenVSP `Parm` ↔ Oblikovati Document `Parameters` Engine

### User Stories
- **US-06.01:** As a parametric CAD engineer, I want key OpenVSP `Parm`s and all `User Parms` (`User_0..15` + custom groups) synchronized bidirectionally with native Oblikovati **Document `Parameters` and `ParameterGroups`** (`c.Parameters()`, unit-bearing `JetBrains Mono` expressions, `Rename` dependency rewriting, `SetExpressionList` discrete lists, and Assembly-to-Part **`DerivedParameterTables`**), so that native MCAD sketches, fillets, holes, and OpenVSP aerospace lofts share a single unified equation DAG.
- **US-06.02:** As a designer, I want every parameter control in `DockRight` to render as a Design System `40% / 60%` `PanelValueEditor` / `PanelSlider` supporting inline math/parameter expressions (`Span * 0.25`, `180 / 6 deg`), live inline error validation (`status.error.default` + `OKDisabled`), lock/link badges on `DriverGroup`-computed outputs, one-click `Parm Inspector` (`ModalDialogSpec` / popover showing bounds, incoming/outgoing links, `Parameters.DrivenBy`/`Dependents`, and Attributes), and atomic `Transactions` undo/redo (`Ctrl+Z`).

### Functional Requirements and Acceptance Criteria
- Preserves all **8 OpenVSP `Parm` classes** (`Parm`, `IntParm`, `BoolParm`, `FractionParm`, `LimIntParm`, `PowIntParm`, `ListIntParm`, `NotEqParm`), fixed-length `.vsp3` object IDs (`5`..`11` chars + `"User_0"`..`"User_15"`), and `SwapIDs` identity preservation across in-place `XSecCurve` type switches.
- Never uses numeric `"0/1"` `PanelValueEditor`s for booleans (`PanelCheckBox`) or integer sliders for discrete enums (`PanelSegmented` for `2–4` options, `PanelDropdown` for `4+` options).
- On `EventParameterChanged`, edits made in Oblikovati's native Parameters table propagate into bound OpenVSP `Parm`s, recompute lofts, and update promoted B-Rep features in place within the active transaction.

---

## F06.2 — Linear Parameter Links, Native CAD Formulas, and Parametric Cloning (`Link`)

### User Stories
- **US-06.03:** As a designer, I want directed 1-to-1 `Linear Links` $B = \text{clamp}(A \cdot s + o, L_{\min}, L_{\max})$ (initializing with `Offset = B - A, Scale = 1.0` to preserve live geometry) plus `Link All Group` and `Link All Comp` bulk cloning managed in a sortable Design System `PanelTable`—automatically publishing unclamped linear links as native Oblikovati `Parameter` expressions (`A * s + o`) so dependency graphs remain transparent in CAD.

### Functional Requirements and Acceptance Criteria
- Rejects self-links (`A == B`) and duplicate `(A, B)` pairs; auto-prunes links referencing deleted parameters; detects circular link chains in one non-iterative pass (`VSP_LINK_LOOP_DETECTED`) and surfaces an inline `PanelCallout` (`CalloutWarning`).

---

## F06.3 — Scripted Many-to-Many Advanced Parameter Links (`Adv Link`)

### User Stories
- **US-06.04:** As a multidisciplinary sizing engineer, I want many-to-many scripted `Adv Links` (`ModalDialogSpec` with `ModalNavSidebar` link list, `PanelTable` input/output alias bindings, variable rename with code search-and-replace, and external `.vspcode` file I/O) executing embedded AngelScript equations over both OpenVSP `Parm`s and published Oblikovati `Parameters`, so that nonlinear wing-loading, Breguet range, and multi-hinge scheduling laws execute inside the CAD document.

### Functional Requirements and Acceptance Criteria
- Enforces single-use `ParmID` per `AdvLink`, `-1.0e15` unassigned-output sentinel (`VSP_LINK_OUTPUT_NOT_ASSIGNED`), single-pass cycle halting, and structured compile/line-error diagnostics in a `CalloutError` banner.

---

## F06.4 — Design Variables (`.des`, `.xddm`), Variable Presets, Sets, Modes, and Native `ModelStates` / `Collections` Sync

### User Stories
- **US-06.05:** As an MDAO engineer, I want a `Design Variables` manager (`PanelTable` + `Adjust` sliders) defining optimizer `Min`/`Max` bounds and `Var`/`Const` roles, exporting and batch-applying `.des` and Cart3D `.xddm` files while exposing nominated variables as `IsKey: true` Oblikovati `Parameters`.
- **US-06.06:** As a configuration designer, I want OpenVSP **`Component Sets`** (`All`, `Shown`, `Not_Shown`, plus up to 997 named sets) synchronized with Oblikovati **`Collections`** (`c.Collections()`) and **`PartDesignViews`**, and OpenVSP **`Variable Presets`** (`Group`/`Setting`) + **`Modes`** (`NormalSet` + `DegenSet` + 1 Setting per Group) synchronized with native Oblikovati **`ModelStates`**, **`DesignReps`**, and **`PositionalReps`**, so that switching between *Cruise*, *Takeoff High-Lift*, *Gear Down*, and *Shipboard Folded* updates OpenVSP solvers, promoted 3D B-Rep assemblies, and multi-state 2D Drawing views simultaneously!

### Functional Requirements and Acceptance Criteria
- `Mode` enforces at most one `Setting` per `SettingGroup`; active preset/mode rows in `PanelTable` render with `status.success.subtle` wash + leading `✓`.
- Activating an Oblikovati `ModelState` (`EventModelStateActivated`) applies its bound OpenVSP `Mode` settings and visibility sets automatically.

---

## F06.5 — Typed Metadata Attributes, Spreadsheet Matrices, and Persistent B-Rep Topology Stamping

### User Stories
- **US-06.07:** As a systems or PLM engineer, I want OpenVSP's 9-type hierarchical `Attributes` (`Bool`, `Int`, `Double`, `String`, `Vec3d`, `Int Matrix`, `Double Matrix`, `Attribute Group`, and live `Parm Reference`) editable in a Design System `Attribute Explorer` (`PanelTree` + tab-delimited copy/paste `PanelTable` spreadsheets with `<name>_row`/`<name>_col` headers) AND stamped directly onto promoted Oblikovati Document, Body, Face, and Edge entities via **`c.Attributes().SetOn`** (surviving B-Rep feature regeneration via topological lineage!), so that surface tags, composite layup schedules, and solver boundary IDs travel directly into CAD, `CalculiX`, and `Elmer`.

### Functional Requirements and Acceptance Criteria
- Replaces legacy dark-magenta text styling with accessible `BadgeText` (`[Attr]`) in Dark/Light/High-Contrast themes; hides empty collections unless active; preserves protected `VSP::VehicleNotes` and `VSP::WatermarkGroup` (`Graphics.AddLabel` HUD watermark).
