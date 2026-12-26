# Exact Rational Conics on B-Rep Promotion with Polynomial Bezier Solver Parity

Upstream OpenVSP represents *every* curve and surface—including `XS_CIRCLE`, `XS_ELLIPSE`, `Ellipsoid`, `BOR`, corner fillets `R`, and conical/spherical end caps—as non-rational polynomial cubic Beziers (`0.02%` radial error on a circle, producing a `0.8 mm` radial wobble on a `4 m` fuselage barrel that prevents MCAD kernels from recognizing cylinders, coaxial `Insert` mates, `RevolvedFace` axes, and `Ø` diameter drawing dimensions). When synthesizing a **Promoted Base Feature**, we upgrade analytic-intent shapes (coaxial circular/elliptical spans, `Ellipsoid`, `BOR`, circular corner fillets `R`, and conical/spherical caps) to **exact rational NURBS / analytic B-Rep definitions** (`0.0` radial deviation), while retaining OpenVSP's polynomial Bezier surface evaluator inside the `.vsp3` aerodynamic and mesh parity path.

## Considered Options

- **Emit OpenVSP's non-rational polynomial Bezier patches directly into CAD B-Reps**: Rejected because spline wobble breaks coaxial assembly constraints, axis recognition, and `Ø` engineering drawing dimensions.
- **Replace the polynomial Bezier evaluator everywhere, including `.vsp3` oracle mode**: Rejected because upstream `.vsp3` `CompGeom`, `DegenGeom`, and Bezier `.bz` regression tests expect exact polynomial Bezier parity against OpenVSP 3.57.1.

## Consequences

- Promoted cylindrical barrels, nacelles, tires, pins, and axisymmetric ducts behave as true analytic/rational CAD geometry in Oblikovati Assemblies and Drawings, with the intentional `≤ 0.04%` deviation from OpenVSP's legacy polynomial STEP exporter documented and covered by separate CAD-exactness vs. `.vsp3`-parity test assertions.
