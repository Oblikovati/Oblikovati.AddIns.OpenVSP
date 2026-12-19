# Oblikovati OpenVSP Aerospace Workbench

Parametric conceptual-to-detailed aircraft geometry synthesis, design-intent linking, and multi-fidelity aerospace analysis integrated into Oblikovati MCAD.

## Language

### Vehicle Configuration

**Vehicle**:
The complete aerospace system configuration, composed of a hierarchy of **Aerospace Components**, parameter links, **Component Sets**, and **Vehicle Modes**.
_Avoid_: Model, aircraft file, project

**Vehicle Unit**:
The physical length unit attached to a **Vehicle** that gives dimensional meaning to all **Aerospace Parameters**.
_Avoid_: Model scale, raw unit

**Component Set**:
A named membership group of **Aerospace Components** and **External CAD Participants** selected together for visibility, export, or engineering analysis.
_Avoid_: Layer, selection set, group

**Vehicle Mode**:
An atomic **Vehicle** state that binds one normal **Component Set**, one degenerate **Component Set**, and a consistent snapshot of **Aerospace Parameter** values.
_Avoid_: Preset, configuration, state

### Geometry and MCAD Boundary

**Aerospace Component**:
A parametric node in the **Vehicle** hierarchy defined by **Aerospace Parameters**, attachment rules, and cross-sectional or kinematic laws.
_Avoid_: Geom, part, feature

**Aerospace Parameter**:
A bounded numeric, integer, boolean, or fractional quantity that drives or reports an aspect of a **Vehicle** or **Aerospace Component**.
_Avoid_: Variable, knob, property

**Published Parameter**:
An **Aerospace Parameter** synchronized with the host CAD parameter table so CAD formulas, sketches, and downstream features can drive or read it under single-writer ownership.
_Avoid_: Mirrored parm, global variable

**Sub-Surface Zone**:
A parametric 2D curve or closed region on the surface of an **Aerospace Component** that demarcates control surfaces, structural cutouts, mesh lines, or distinct CAD faces.
_Avoid_: Patch, decal, trim loop

**Structural Layout**:
An internal load-bearing arrangement of skins, ribs, spars, bulkheads, domes, beams, and composite laminates defined inside the mold line of an **Aerospace Component**.
_Avoid_: FEA geom, internal mesh

**Promoted Base Feature**:
The associative CAD solid or surface feature materialized from an **Aerospace Component** or **Structural Layout** onto which downstream mechanical CAD features are built.
_Avoid_: Exported solid, baked body, static stamp

**Master Vehicle Document**:
The single CAD Part or Assembly document that owns the authoritative **Vehicle** definition and drives any extracted child component parts.
_Avoid_: Root file, parent project

**External CAD Participant**:
A native mechanical CAD body or assembly component referenced inside a **Component Set** so it participates in aerospace analyses alongside **Aerospace Components**.
_Avoid_: Imported body, dummy geom
