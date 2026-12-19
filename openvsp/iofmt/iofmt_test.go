// SPDX-License-Identifier: Apache-2.0

package iofmt_test

import (
	"bytes"
	"strings"
	"testing"

	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/iofmt"
)

func TestExportFormatsAndPointCloud(t *testing.T) {
	grid, err := geom.BuildEllipsoid("E1", 2, 1, 1, 8, 12)
	if err != nil {
		t.Fatalf("BuildEllipsoid: %v", err)
	}
	m := grid.ToTMesh()

	var stl, obj, tri, vtk, svg bytes.Buffer
	if err := iofmt.WriteSTL(&stl, "E1", m); err != nil || !strings.Contains(stl.String(), "endsolid E1") {
		t.Fatalf("WriteSTL failed: %v", err)
	}
	if err := iofmt.WriteOBJ(&obj, "E1", m); err != nil || !strings.Contains(obj.String(), "v ") {
		t.Fatalf("WriteOBJ failed: %v", err)
	}
	if err := iofmt.WriteCart3DTRI(&tri, m); err != nil || tri.Len() == 0 {
		t.Fatalf("WriteCart3DTRI failed: %v", err)
	}
	if err := iofmt.WriteVTK(&vtk, "Aero", m, make([]float64, len(m.Tris))); err != nil || !strings.Contains(vtk.String(), "DeltaCp") {
		t.Fatalf("WriteVTK failed: %v", err)
	}
	if err := iofmt.WriteSVGProjection(&svg, m); err != nil || !strings.Contains(svg.String(), "<svg") {
		t.Fatalf("WriteSVGProjection failed: %v", err)
	}

	pts, err := iofmt.ReadPointCloudPTS(strings.NewReader("3\n0 0 0\n1 2 3\n4 5 6\n"))
	if err != nil || len(pts) != 3 || pts[1].Y != 2 {
		t.Fatalf("ReadPointCloudPTS: %+v, %v", pts, err)
	}
}
