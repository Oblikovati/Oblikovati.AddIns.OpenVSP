# Epic E01: Parallel Environment Workbench, Vehicle Browser, Viewport HUD, and Measurement

**Sources:** Ground School Chapters [01](../../reference/ground-school/chapters/01-core-openvsp-concepts.md), [02](../../reference/ground-school/chapters/02-openvsp-interface.md), [04](../../reference/ground-school/chapters/04-openvsp-modeling-introduction.md); OpenVSP Help `index.md`, `MouseKeyboard.md`; `Oblikovati.API` (`ui`, `browser`, `dockableWindows`, `taskPanel`, `documents`, `views`, `clientGraphics`, `inspect`, `transactions`); MCAD-Scenarios Design System (`01`–`05`, `tokens/`).

> **Host Delegation Rule (Design System `05 §5`):** `Oblikovati.AddIns.OpenVSP` MUST NOT build standalone window chrome, duplicate `File` menus, custom mouse-navigation schemes, custom Phong lighting/material dialogs, or custom framebuffer screenshot windows. The Oblikovati host owns document tabs, `Ctrl+S` / dirty `*`, `Transactions` undo/redo, Dark/Light/High-Contrast tokens, ViewCube, Navigation Bar, keymaps, OpenPBR appearances, physical materials, and viewport capture.

---

## F01.1 — Tier 4 Parallel Environment (`Aerospace`) and Native Document Persistence

### User Stories
- **US-01.01:** As an aircraft designer in Oblikovati, I want to enter an **Aerospace (OpenVSP)** Tier 4 Parallel Environment (`ui.registerParallelEnvironment`, `"uiTier": "workbench"`) from the `Environments` gallery or `Tools` launcher without cold-startup popups, activating a contextual Ribbon (`2px` Crisp Teal `accent.selection.default` top bar + rightmost Emerald `Finish Aerospace` exit button) and a `1 + 1 + 1` dock layout across Part and Assembly documents, so that aerospace synthesis feels native to Oblikovati.
- **US-01.02:** As an aircraft designer, I want the entire OpenVSP parametric vehicle definition, links, presets, modes, and notes persisted natively inside the Oblikovati `.opd` Part or Assembly document (`Documents.AddInterest`, `Attributes.Set`, `Documents.AddAttachment`) and integrated with host `Ctrl+S` and `Transactions` (`Ctrl+Z`/`Ctrl+Y`), while retaining lossless `.vsp3` `Import`, `Export`, `Insert`, and `Save Component Set` commands via `dialogs.showFileDialog`, so that aircraft data lives seamlessly inside standard MCAD documents and round-trips with upstream OpenVSP 3.57.1.
- **US-01.03:** As an engineer, I want `Vehicle Notes` stored in both the OpenVSP `VSP::VehicleNotes` attribute and Oblikovati `Documents.SetProperty` summary metadata—displayed on demand in a non-blocking `DockableWindow` / `ModalDialogSpec` tab rather than an intrusive cold-open popup—so that design assumptions and revision logs travel with both `.opd` and `.vsp3` files.

### Functional Requirements and Acceptance Criteria
- **Ribbon Architecture (`Commands.Create`):** Single command IDs bound across `[ZeroDocRibbon, PartRibbon, AssemblyRibbon]` with `InheritTabs: ["View", "Tools"]` and explicit `Placement` (`PlacementRibbon`, `PlacementPopupItem` for flyouts so sub-items never spill onto `Tools`, `PlacementPanelAction`, `PlacementHeadless`). Left-to-right causal panel order: `VEHICLE & SETS` → `ADD COMPONENT` → `TRANSFORM & ATTACH` → `DESIGN INTENT` → `ANALYSIS` → `MESH & STRUCTURES` → `CAD B-REP & EXPORT` → `EXIT`.
- **1 + 1 + 1 Dock Surface Budget:** `DockLeft` (`260px` `Vehicle` `BrowserPaneSpec` tabbed beside `Model`), `DockRight` (`300px` Component & Analysis `DockableWindowSpec` with clickable `Breadcrumbs` + `PanelTabs` + `PanelAccordion`s), and on-demand `DockBottom` (`180px` Solver Monitor `PanelLogView` + Results `PanelPlot`/`PanelTable`), plus optional `DockViewportSplit` for full-size 2D curve/slice editing. All docks remain recoverable via `View ▸ Windows ▸ Add-In Panels`.
- **Pure SVG 1.1 Dual-Theme Iconography (`03`):** Dedicated `16×16`, `24×24`, `32×32`, and repo-root `64×64` `icon.svg` 3-layer 2.5D isometric masters (`#layer-body`, `#layer-accent`, `#layer-badge` with `1.25px .f-icon-cutout` halo), concrete dark hex attributes + `.f-*`/`.s-*` token classes, zero `<text>` tags, and zero `#00ff00` backplates.
- **Destructive Confirmations (`prompts.show`):** Asynchronous DL1 verb-labeled confirmation prompts (`status.error.fill` on destructive CTA, `Escape` = `Cancel`, **always shown without `"Don't ask again"` suppression**) guard irreversible operations (`Delete` component, `Clone` deletion choices, clearing solved analyses, discarding unsaved `.vsp3` import state).

---

## F01.2 — Vehicle Browser Tree and Bidirectional CAD Selection Sync

### User Stories
- **US-01.04:** As an aircraft designer, I want a hierarchical `Vehicle` `BrowserPaneSpec` in `DockLeft` showing the parent-child assembly tree, promoted B-Rep linkage status, attachment/hinge/clone badges, and inline `👁` visibility toggles with 3D Crisp Teal hover pre-highlighting (`HighlightRefs`), so that I can navigate and restructure complex vehicles alongside the native MCAD `Model` feature tree.
- **US-01.05:** As an aircraft designer, I want right-click declarative context menus (`Menu`) and commands to reorder siblings, promote/demote parenting (`Move Top/Up/Down/Bottom`, `Up/Down Parent`), cut/copy/paste/clone subtrees, switch per-component display representations (`Normal OML`, `Promoted B-Rep`, `Surface Degen`, `Plate Degen`, `Camber Degen`) and draw styles (`Shade`, `Hidden`, `Wire`, `Feature/Sub Lines`), and handle `Clone` deletion safely, so that conceptual and CAD representations stay synchronized.

### Functional Requirements and Acceptance Criteria
- **Design System Row Anatomy (`24px` height, `16px` indent):** Dual-theme `16×16` component `IconSVG`, `Inter 12px` label (italic for auto-named `Clone`s), accessible `JetBrains Mono 11px` `BadgeText` (`[UW]`, `[RST]`, `[ηMN]`, `[Hinge]`, `[B-Rep]`, `[Attr]` — replacing legacy FLTK dark-magenta text to guarantee WCAG AA ≥4.5:1 contrast in Dark and Light modes), standardized `BrowserNodeStatus` badges (`valid` Emerald `✓`, `stale` Gold `⟳` when promoted B-Rep or analysis needs update, `warning` Gold `▲!` on orphaned attachment, `error` Rose `●!`, `suppressed` strikethrough), and trailing `👁` toggle.
- Selecting a node (`Gesture: "select"`) cross-highlights its 3D `ClientGraphics` and/or promoted B-Rep body/occurrence in Crisp Teal (`#14B8A6` / `#0D9488`, `2.0px` silhouette edge) and populates the `DockRight` inspector; double-clicking (`Gesture: "double"`) activates its primary design tab.
- **Clone Deletion Prompt:** Deleting or cutting an original component referenced by `Clone`s prompts via `prompts.show`: `["Convert Clones to Independent", "Delete Clones Too", "Leave Clones Empty", "Cancel"]`.

---

## F01.3 — Host Multi-View Cameras, Aerospace Camera Presets, and Surface Diagnostic Shading

### User Stories
- **US-01.06:** As an engineer, I want OpenVSP multi-view layouts and navigation delegated directly to Oblikovati's viewport tiling (`Views.SetLayout`: `LayoutSingle`, `LayoutTwoH`, `LayoutTwoV`, `LayoutFour`), ViewCube, and user `Keymap`, augmented by aerospace-specific **`Set Rotation Center`**, **`View Normal To`** `(Geom, Surf, U, W)`, **`View Front Of`** component frame, and linkable **`Adjust View`** camera presets (`Views.CaptureNamed` / `View.SetCamera`), so that navigation never fights my CAD settings while supporting repeatable report views.
- **US-01.07:** As a Class-A lofting engineer, I want one-click access to Oblikovati's native diagnostic surface shaders (`Inspect.SetDiagnosticShading`: **Zebra Stripes**, **Curvature Combs**, **Gaussian/Mean Curvature**, and **Draft** maps) and live 6-plane/section cutaways (`View.SetClippingPlanes` / `DesignReps.AddSection`), so that I can spot skinning inflections, pinched normals, and internal packaging clearances at higher fidelity than standalone OpenVSP Phong shading.

### Functional Requirements and Acceptance Criteria
- Never intercepts raw viewport mouse events or overrides host camera schemes.
- `View Normal To` and `Set Rotation Center` use non-blocking `interaction.beginPick` (`EventViewportPicked`) to align `View.SetCamera` or pivot target to any picked B-Rep face or OpenVSP `(U, W)` surface station.

---

## F01.4 — Calibrated 3D Reference Background Planes, Appearances, Decals, and Drawing/Image Capture

### User Stories
- **US-01.08:** As an aircraft designer lofting from three-view blueprints, I want world-anchored **3D Reference Background** planes (`Graphics.AddImage`) calibrated by datum pixels/edges, 6 scale drivers (`Width 1:1`, `Height 1:1`, `Width & Height`, `Width & AR`, `Height & AR`, `Resolution px/unit`), `Before/After/Free` depth, and `When Aligned` angular auto-fade—linked relative to the document by default with an embed-as-attachment option—so that top, front, and side drawings register 1:1 in 3D space.
- **US-01.09:** As a designer, I want component materials, colors, translucency, and `(U, W)` decals mapped directly to Oblikovati **Physical Materials** (`Materials.Assign`), **OpenPBR v1.1.1 Appearances** (`Appearances.Assign`), and UV-mapped `ClientGraphics` textures, and figure outputs delegated to host `View.Capture` (PNG) and associative **Oblikovati 2D Drawing Sheets** (`c.Drawing*`), so that rendering, mass properties, and publication drawings share one source of truth.

### Functional Requirements and Acceptance Criteria
- Reference image paths default to **linked paths relative to the active document** (`Documents.FileReferences`), with an explicit toggle to embed inside the `.opd` container via `Documents.AddAttachment`.
- Active 3D Reference Background planes frame in Warm Amber (`1.25px #F59E0B` / `#D97706`, `2.0px` Teal when selected) with upright outer-corner labels that auto-fade when viewed edge-on (`|dot(n, view)| < 0.15`).

---

## F01.5 — Associative Aerospace `(U, W)` / `(R, S, T)` Measurement Tools and Capsule HUD

### User Stories
- **US-01.10:** As an engineer, I want parametric surface-to-surface `Rulers`, `Surface Probes` (3D coordinates, unit normal $\hat{n}$, principal/mean/Gaussian curvatures $k_1, k_2, k_m, k_g$), volumetric `RST / LMN Probes`, and 3-point `Protractors` anchored either to OpenVSP `(Geom, Surf, U, W)` coordinates or to native Oblikovati B-Rep `FaceKey`/`EdgeKey`/`VertexKey` entities (`Body.FaceEvaluate`, `Analysis.Measure`), rendered in high-contrast HUD capsules and published as linkable read-only Oblikovati `Reference Parameters`, so that live clearances and curvatures can drive downstream CAD formulas.

### Functional Requirements and Acceptance Criteria
- Interactive multi-stage picking runs via floating `TaskPanelSpec` (`280px`, anchored `(left+14px, top+14px)` outside ViewCube and XYZ Triad HUD Safe Zones) + `interaction.beginPick`, with secondary set colors cycling `Teal (#14B8A6) → Indigo (#8172FA) → Sky (#38BDF8)`.
- All 3D world-space measurement callouts render inside `92%` `bg.surfaceElevated` contrast capsules (`LabelCapsule: true`, `1px border.default`, `radius.xs`, `JetBrains Mono 11px` with space-separated unit symbols, offset `>= 6px` from witness lines) — never raw floating colored text.
