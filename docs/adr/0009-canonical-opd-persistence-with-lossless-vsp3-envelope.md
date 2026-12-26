# Versioned `.opd` Document Snapshot Paired with a Lossless `.vsp3` Passthrough Envelope

An Oblikovati **Master Vehicle Document** (`.opd`) must persist MCAD bindings that do not exist in `.vsp3` XML—**Vehicle Unit**, **Promoted Base Feature** `FeatureID`s, associative `Sketch` cross-section/spine `ReferenceKey`s, **External CAD Participant** `BodyKey`s, and **Published Parameter** mappings—while still round-tripping 11-character OpenVSP `ParmID`s (required by `.des` and `.xddm` scripts) and any unrecognized XML tags from imported `.vsp3` files. We therefore persist a strictly versioned add-in snapshot (`openvsp.vehicle.v1`) in document `Attributes`/`Attachments` alongside a passthrough `.vsp3` XML extension envelope, synthesizing clean standard `.vsp3` XML on `Export .vsp3` without leaking internal CAD reference keys.

## Considered Options

- **Persist raw `.vsp3` XML alone and encode MCAD links inside `VSP::*` user attributes**: Rejected because exported `.vsp3` files would carry brittle internal Oblikovati `FeatureID`/`BodyKey` attributes that break or confuse desktop OpenVSP users upon external edits.
- **Discard `.vsp3` `ParmID`s and unmapped XML nodes after import**: Rejected because external MDAO `.des` and `.xddm` files key parameters strictly by their 11-character `ParmID`.
