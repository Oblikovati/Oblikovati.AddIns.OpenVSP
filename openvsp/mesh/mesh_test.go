// SPDX-License-Identifier: Apache-2.0

package mesh_test

import (
	"bytes"
	"strings"
	"testing"

	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/math3"
	"oblikovati.org/openvsp/openvsp/mesh"
)

func TestRemeshSurfaceAndCalculiXElmerDecks(t *testing.T) {
	grid, err := geom.BuildPod("P1", 6.0, 6.0, 8, 12)
	if err != nil {
		t.Fatalf("BuildPod: %v", err)
	}
	base := grid.ToTMesh()
	refined := mesh.RemeshSurface(base, mesh.SizingField{
		MinEdgeLen: 0.1,
		MaxEdgeLen: 0.4,
		Sources:    []mesh.SizingSource{{Center: math3.Vec3{X: 3}, Radius: 2, TargetLen: 0.2}},
	}, 1)
	if len(refined.Tris) <= len(base.Tris) {
		t.Fatalf("expected remesh to refine triangles: before=%d after=%d", len(base.Tris), len(refined.Tris))
	}

	lam := mesh.Laminate{
		Name: "CFRP_QuasiIso",
		Plies: []mesh.Ply{
			{MaterialName: "T300", Thickness: 0.00025, AngleDeg: 0, E1: 135e9, E2: 10e9, G12: 5e9, Nu12: 0.3},
			{MaterialName: "T300", Thickness: 0.00025, AngleDeg: 90, E1: 135e9, E2: 10e9, G12: 5e9, Nu12: 0.3},
		},
	}
	if lam.EffectiveEx() <= 50e9 {
		t.Fatalf("unexpected CLT EffectiveEx: %g", lam.EffectiveEx())
	}

	layout := mesh.StructuralLayout{Name: "WingBox", Laminate: lam}
	var inp bytes.Buffer
	if err := mesh.WriteCalculiXDeck(&inp, layout, base, map[int]math3.Vec3{0: {Z: 100}}); err != nil {
		t.Fatalf("WriteCalculiXDeck: %v", err)
	}
	if !strings.Contains(inp.String(), "*SHELL SECTION, ELSET=EALL, COMPOSITE") {
		t.Fatal("missing composite shell section in CalculiX deck")
	}

	var msh bytes.Buffer
	if err := mesh.WriteGmshMSH(&msh, base); err != nil {
		t.Fatalf("WriteGmshMSH: %v", err)
	}
	if !strings.Contains(msh.String(), "$MeshFormat") {
		t.Fatal("missing $MeshFormat header in MSH output")
	}
}
