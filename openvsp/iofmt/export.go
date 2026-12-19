// SPDX-License-Identifier: Apache-2.0

// Package iofmt implements pure-Go import and export translators for STL, OBJ,
// Cart3D TRI, VTK, 2D SVG/DXF drawings, Selig airfoils, and Point Clouds.
package iofmt

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/math3"
)

// WriteSTL writes an ASCII STL triangle mesh.
//
//	err := iofmt.WriteSTL(&buf, "Wing", mesh)
func WriteSTL(w io.Writer, name string, m *geom.TMesh) error {
	if _, err := fmt.Fprintf(w, "solid %s\n", name); err != nil {
		return err
	}
	for _, t := range m.Tris {
		a, b, c := m.Verts[t.A], m.Verts[t.B], m.Verts[t.C]
		n := b.Sub(a).Cross(c.Sub(a)).Norm()
		if _, err := fmt.Fprintf(w, "  facet normal %g %g %g\n    outer loop\n      vertex %g %g %g\n      vertex %g %g %g\n      vertex %g %g %g\n    endloop\n  endfacet\n",
			n.X, n.Y, n.Z, a.X, a.Y, a.Z, b.X, b.Y, b.Z, c.X, c.Y, c.Z); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "endsolid %s\n", name)
	return err
}

// WriteOBJ writes a Wavefront OBJ triangle mesh.
func WriteOBJ(w io.Writer, name string, m *geom.TMesh) error {
	if _, err := fmt.Fprintf(w, "o %s\n", name); err != nil {
		return err
	}
	for _, v := range m.Verts {
		if _, err := fmt.Fprintf(w, "v %.6f %.6f %.6f\n", v.X, v.Y, v.Z); err != nil {
			return err
		}
	}
	for _, t := range m.Tris {
		if _, err := fmt.Fprintf(w, "f %d %d %d\n", t.A+1, t.B+1, t.C+1); err != nil {
			return err
		}
	}
	return nil
}

// WriteCart3DTRI writes a Cart3D .tri tagged surface mesh.
func WriteCart3DTRI(w io.Writer, m *geom.TMesh) error {
	if _, err := fmt.Fprintf(w, "%d %d\n", len(m.Verts), len(m.Tris)); err != nil {
		return err
	}
	for _, v := range m.Verts {
		if _, err := fmt.Fprintf(w, "%.6f %.6f %.6f\n", v.X, v.Y, v.Z); err != nil {
			return err
		}
	}
	for _, t := range m.Tris {
		if _, err := fmt.Fprintf(w, "%d %d %d\n", t.A+1, t.B+1, t.C+1); err != nil {
			return err
		}
	}
	for _, t := range m.Tris {
		if _, err := fmt.Fprintf(w, "%d\n", t.Tag+1); err != nil {
			return err
		}
	}
	return nil
}

// WriteVTK writes a legacy ASCII VTK POLYDATA file with optional per-cell scalar Cp.
func WriteVTK(w io.Writer, title string, m *geom.TMesh, cellScalars []float64) error {
	if _, err := fmt.Fprintf(w, "# vtk DataFile Version 3.0\n%s\nASCII\nDATASET POLYDATA\nPOINTS %d float\n", title, len(m.Verts)); err != nil {
		return err
	}
	for _, v := range m.Verts {
		if _, err := fmt.Fprintf(w, "%g %g %g\n", v.X, v.Y, v.Z); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "POLYGONS %d %d\n", len(m.Tris), len(m.Tris)*4); err != nil {
		return err
	}
	for _, t := range m.Tris {
		if _, err := fmt.Fprintf(w, "3 %d %d %d\n", t.A, t.B, t.C); err != nil {
			return err
		}
	}
	return writeVTKScalars(w, cellScalars)
}

func writeVTKScalars(w io.Writer, vals []float64) error {
	if len(vals) == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(w, "CELL_DATA %d\nSCALARS DeltaCp float 1\nLOOKUP_TABLE default\n", len(vals)); err != nil {
		return err
	}
	for _, s := range vals {
		if _, err := fmt.Fprintf(w, "%g\n", s); err != nil {
			return err
		}
	}
	return nil
}

// WriteSVGProjection writes a clean 2D top-view SVG orthographic projection.
func WriteSVGProjection(w io.Writer, m *geom.TMesh) error {
	bb := m.BBox()
	if !bb.Valid {
		_, err := fmt.Fprintln(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"/>`)
		return err
	}
	sz := bb.Size()
	if _, err := fmt.Fprintf(w, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"%.3f %.3f %.3f %.3f\">\n",
		bb.Min.X, bb.Min.Y, sz.X+0.1, sz.Y+0.1); err != nil {
		return err
	}
	for _, t := range m.Tris {
		a, b, c := m.Verts[t.A], m.Verts[t.B], m.Verts[t.C]
		if _, err := fmt.Fprintf(w, `  <polygon points="%.3f,%.3f %.3f,%.3f %.3f,%.3f" fill="none" stroke="#181B22" stroke-width="0.05"/>`+"\n",
			a.X, a.Y, b.X, b.Y, c.X, c.Y); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, "</svg>")
	return err
}

// ReadPointCloudPTS parses an ASCII .pts/.xyz 3D point cloud for Fit Model.
func ReadPointCloudPTS(r io.Reader) ([]math3.Vec3, error) {
	sc := bufio.NewScanner(r)
	var pts []math3.Vec3
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		x, err1 := strconv.ParseFloat(fields[0], 64)
		y, err2 := strconv.ParseFloat(fields[1], 64)
		z, err3 := strconv.ParseFloat(fields[2], 64)
		if err1 == nil && err2 == nil && err3 == nil {
			pts = append(pts, math3.Vec3{X: x, Y: y, Z: z})
		}
	}
	if len(pts) == 0 {
		return nil, fmt.Errorf("iofmt: point cloud contained 0 valid XYZ points")
	}
	return pts, sc.Err()
}
