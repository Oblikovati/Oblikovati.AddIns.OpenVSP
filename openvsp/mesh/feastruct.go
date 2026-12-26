// SPDX-License-Identifier: Apache-2.0

package mesh

import (
	"fmt"
	"io"
	"math"

	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/math3"
)

// StructuralPartKind enumerates OpenVSP FeaStructure internal part families.
type StructuralPartKind string

const (
	PartSkin     StructuralPartKind = "Skin"
	PartRib      StructuralPartKind = "Rib"
	PartSpar     StructuralPartKind = "Spar"
	PartSlice    StructuralPartKind = "Slice"
	PartDome     StructuralPartKind = "Dome"
	PartPolySpar StructuralPartKind = "PolySpar"
	PartFixPoint StructuralPartKind = "FixPoint"
)

// Ply defines one orthotropic composite lamina in a Classical Laminate Theory stack.
type Ply struct {
	MaterialName string  `json:"materialName"`
	Thickness    float64 `json:"thickness"`
	AngleDeg     float64 `json:"angleDeg"`
	E1           float64 `json:"e1"`
	E2           float64 `json:"e2"`
	G12          float64 `json:"g12"`
	Nu12         float64 `json:"nu12"`
}

// Laminate computes membrane (A11) and bending (D11) stiffness via CLT.
type Laminate struct {
	Name  string `json:"name"`
	Plies []Ply  `json:"plies"`
}

// TotalThickness returns the sum of all ply thicknesses.
func (l Laminate) TotalThickness() float64 {
	h := 0.0
	for _, p := range l.Plies {
		h += p.Thickness
	}
	return h
}

// EffectiveEx computes the membrane effective longitudinal modulus A11 / h.
func (l Laminate) EffectiveEx() float64 {
	h := l.TotalThickness()
	if h <= 0 {
		return 0
	}
	a11 := 0.0
	for _, p := range l.Plies {
		th := math3.DegToRad(p.AngleDeg)
		c, s := math.Cos(th), math.Sin(th)
		nu21 := p.Nu12 * (p.E2 / math.Max(p.E1, 1e-9))
		denom := math.Max(1.0-p.Nu12*nu21, 1e-9)
		q11 := p.E1 / denom
		q22 := p.E2 / denom
		q12 := p.Nu12 * p.E2 / denom
		qBar11 := q11*c*c*c*c + 2*(q12+2*p.G12)*s*s*c*c + q22*s*s*s*s
		a11 += qBar11 * p.Thickness
	}
	return a11 / h
}

// StructuralLayout defines an internal load-bearing FeaStructure layout.
type StructuralLayout struct {
	Name      string
	Laminate  Laminate
	PartKinds []StructuralPartKind
}

// WriteCalculiXDeck writes a CalculiX .inp shell/composite/AeroStruct deck
// ready for handoff to Oblikovati.AddIns.CalculiX (ADR-0010).
//
//	err := mesh.WriteCalculiXDeck(&buf, layout, tmesh, nodalForces)
func WriteCalculiXDeck(w io.Writer, layout StructuralLayout, m *geom.TMesh, loads map[int]math3.Vec3) error {
	if _, err := fmt.Fprintf(w, "** Oblikovati.AddIns.OpenVSP CalculiX Deck: %s\n", layout.Name); err != nil {
		return err
	}
	if err := writeCalculiXNodes(w, m); err != nil {
		return err
	}
	if err := writeCalculiXElements(w, m); err != nil {
		return err
	}
	if err := writeCalculiXSection(w, layout); err != nil {
		return err
	}
	return writeCalculiXStep(w, loads)
}

func writeCalculiXNodes(w io.Writer, m *geom.TMesh) error {
	if _, err := fmt.Fprintln(w, "*NODE, NSET=NALL"); err != nil {
		return err
	}
	for i, v := range m.Verts {
		if _, err := fmt.Fprintf(w, "%d, %.6f, %.6f, %.6f\n", i+1, v.X, v.Y, v.Z); err != nil {
			return err
		}
	}
	return nil
}

func writeCalculiXElements(w io.Writer, m *geom.TMesh) error {
	if _, err := fmt.Fprintln(w, "*ELEMENT, TYPE=S3, ELSET=EALL"); err != nil {
		return err
	}
	for i, t := range m.Tris {
		if _, err := fmt.Fprintf(w, "%d, %d, %d, %d\n", i+1, t.A+1, t.B+1, t.C+1); err != nil {
			return err
		}
	}
	return nil
}

func writeCalculiXSection(w io.Writer, layout StructuralLayout) error {
	if len(layout.Laminate.Plies) == 0 {
		_, err := fmt.Fprintln(w, "*SHELL SECTION, ELSET=EALL, MATERIAL=ALUMINUM\n0.002")
		return err
	}
	if _, err := fmt.Fprintln(w, "*SHELL SECTION, ELSET=EALL, COMPOSITE"); err != nil {
		return err
	}
	for _, p := range layout.Laminate.Plies {
		if _, err := fmt.Fprintf(w, "%.6f, , %s, %.2f\n", p.Thickness, p.MaterialName, p.AngleDeg); err != nil {
			return err
		}
	}
	return nil
}

func writeCalculiXStep(w io.Writer, loads map[int]math3.Vec3) error {
	if _, err := fmt.Fprintln(w, "*STEP\n*STATIC"); err != nil {
		return err
	}
	if len(loads) > 0 {
		if _, err := fmt.Fprintln(w, "*CLOAD"); err != nil {
			return err
		}
		for idx, f := range loads {
			if _, err := fmt.Fprintf(w, "%d, 1, %.6f\n%d, 2, %.6f\n%d, 3, %.6f\n", idx+1, f.X, idx+1, f.Y, idx+1, f.Z); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintln(w, "*NODE FILE\nU\n*EL FILE\nS\n*END STEP")
	return err
}

// WriteGmshMSH writes a Gmsh v2.2 ASCII surface mesh with Sub-Surface Zone
// physical tags for Elmer CFD/thermal handoff (ADR-0010).
func WriteGmshMSH(w io.Writer, m *geom.TMesh) error {
	if _, err := fmt.Fprintf(w, "$MeshFormat\n2.2 0 8\n$EndMeshFormat\n$Nodes\n%d\n", len(m.Verts)); err != nil {
		return err
	}
	for i, v := range m.Verts {
		if _, err := fmt.Fprintf(w, "%d %.6f %.6f %.6f\n", i+1, v.X, v.Y, v.Z); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "$EndNodes\n$Elements\n%d\n", len(m.Tris)); err != nil {
		return err
	}
	for i, t := range m.Tris {
		tag := t.Tag + 1
		if _, err := fmt.Fprintf(w, "%d 2 2 %d %d %d %d %d\n", i+1, tag, tag, t.A+1, t.B+1, t.C+1); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, "$EndElements")
	return err
}
