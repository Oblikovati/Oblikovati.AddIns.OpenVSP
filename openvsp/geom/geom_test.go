// SPDX-License-Identifier: Apache-2.0

package geom_test

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/model"
	"oblikovati.org/openvsp/openvsp/vsp3"
)

func TestEllipsoidAnalyticalVolumeAndExactConic(t *testing.T) {
	a, b, c := 3.0, 2.0, 1.5
	grid, err := geom.BuildEllipsoid("E1", a, b, c, 32, 48)
	if err != nil {
		t.Fatalf("BuildEllipsoid: %v", err)
	}
	if !grid.ExactConic {
		t.Fatal("Ellipsoid must set ExactConic=true for rational NURBS promotion")
	}
	mesh := grid.ToTMesh()
	gotVol := mesh.SignedVolume()
	wantVol := (4.0 / 3.0) * math.Pi * a * b * c
	if math.Abs(gotVol-wantVol)/wantVol > 0.02 {
		t.Fatalf("ellipsoid volume = %.4f, want %.4f", gotVol, wantVol)
	}
}

func TestWingSymmetrySubSurfaceAndLineage(t *testing.T) {
	veh := model.NewVehicle("V1", "WingTest", model.UnitM)
	w := &model.Component{ID: "W1", Name: "MainWing", TypeName: "Wing"}
	w.Parms = model.NewParmContainer("W1", "MainWing")
	w.Parms.Add(model.NewDoubleParm("P1", "W1", "XSec_1", "Span", 6.0, 0.1, 100))
	w.Parms.Add(model.NewDoubleParm("P2", "W1", "XSec_1", "Root_Chord", 2.0, 0.1, 100))
	w.Parms.Add(model.NewDoubleParm("P3", "W1", "XSec_1", "Tip_Chord", 1.0, 0.1, 100))
	w.Parms.Add(model.NewDoubleParm("P4", "W1", "Sym", "Sym_Planar_Flag", 2, 0, 7))
	w.SubSurfaces = []*model.SubSurfaceSpec{{
		ID: "SS1", Name: "Aileron", Tag: 1,
		Parms: model.NewParmContainer("SS1", "Aileron"),
	}}
	veh.AddComponent(w)

	built, err := geom.BuildVehicle(veh, 0)
	if err != nil || len(built) != 1 {
		t.Fatalf("BuildVehicle: %v, len=%d", err, len(built))
	}
	if len(built[0].Meshes) != 2 {
		t.Fatalf("expected 2 symmetric wing halves, got %d", len(built[0].Meshes))
	}
	id1 := geom.AssociativeID("W1", "SEC0", "NONE", "Q0", "SS1")
	id2 := geom.AssociativeID("W1", "SEC0", "NONE", "Q0", "SS1")
	if id1 != id2 {
		t.Fatalf("AssociativeID not deterministic: %s != %s", id1, id2)
	}
}

func TestBuildPodplaneOracleModel(t *testing.T) {
	p := filepath.Join("..", "..", "reference", "ground-school", "assets", "tutorial-models",
		"VSPU Tutorial Models", "Chapter 3 - Model Analysis", "VSPAERO Basics", "podplane.vsp3")
	f, err := os.Open(p)
	if os.IsNotExist(err) {
		t.Skip("local Ground School oracle archive not present")
	}
	if err != nil {
		t.Fatalf("open podplane.vsp3: %v", err)
	}
	defer func() { _ = f.Close() }()

	veh, err := vsp3.ReadVSP3(f)
	if err != nil {
		t.Fatalf("ReadVSP3: %v", err)
	}
	built, err := geom.BuildVehicle(veh, 0)
	if err != nil {
		t.Fatalf("BuildVehicle(podplane): %v", err)
	}
	if len(built) != 4 {
		t.Fatalf("podplane has %d components, want 4", len(built))
	}
}

func TestPropellerHumanFuselageAxialSymmetryAndEvalUV(t *testing.T) {
	veh := model.NewVehicle("V2", "Multi", model.UnitM)
	for _, tn := range []string{"Propeller", "Human", "Fuselage", "Pod", "Ellipsoid"} {
		c := &model.Component{ID: "C_" + tn, Name: tn, TypeName: tn, Parms: model.NewParmContainer("C_"+tn, tn)}
		if tn == "Propeller" {
			c.Parms.Add(model.NewDoubleParm("AX", c.ID, "Sym", "Sym_Axial_Flag", 1, 0, 3))
			c.Parms.Add(model.NewDoubleParm("RN", c.ID, "Sym", "Sym_Rot_N", 3, 1, 12))
		}
		veh.AddComponent(c)
	}
	built, err := geom.BuildVehicle(veh, 0)
	if err != nil || len(built) != 5 {
		t.Fatalf("BuildVehicle multi: %v, len=%d", err, len(built))
	}
	if len(built[0].Meshes) != 3 {
		t.Fatalf("expected 3 axial propeller blades, got %d", len(built[0].Meshes))
	}
	pt := built[2].Grid.EvalUV(0.5, 0.25)
	if pt.Len() == 0 {
		t.Fatal("EvalUV returned zero on fuselage midpoint")
	}
	sym := geom.SymmetrySpec{PlanarXY: true, PlanarXZ: true, PlanarYZ: true, AxialAxis: 2, AxialCount: 2}
	if len(geom.ExpandSymmetry(built[2].Meshes[0], sym)) < 8 {
		t.Fatal("expected full planar+axial symmetry expansion")
	}
}
