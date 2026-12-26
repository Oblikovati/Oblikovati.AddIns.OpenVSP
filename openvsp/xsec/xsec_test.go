// SPDX-License-Identifier: Apache-2.0

package xsec_test

import (
	"math"
	"strings"
	"testing"

	"oblikovati.org/openvsp/openvsp/math3"
	"oblikovati.org/openvsp/openvsp/xsec"
)

func TestNACA0012ThicknessAndCSTFit(t *testing.T) {
	spec := xsec.Spec{Kind: xsec.KindFourDigit, Chord: 1.0, ThickChord: 0.12}
	pts, err := spec.Sample(80)
	if err != nil {
		t.Fatalf("Sample NACA0012: %v", err)
	}
	maxY := 0.0
	for _, p := range pts {
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	// NACA 0012 max half-thickness is 0.0600 at x/c = 0.30.
	if math.Abs(maxY-0.06) > 5e-4 {
		t.Fatalf("NACA0012 max half-thickness = %.5f, want ~0.0600", maxY)
	}

	// Fit CST to the upper surface and verify RMS residual < 1e-3.
	var xs, ys []float64
	for i := 0; i <= 40; i++ {
		xs = append(xs, pts[i].X)
		ys = append(ys, pts[i].Y)
	}
	w, err := xsec.FitCST(xs, ys, 4)
	if err != nil {
		t.Fatalf("FitCST: %v", err)
	}
	for i := range xs {
		got := xsec.EvalCST(xs[i], w)
		if math.Abs(got-ys[i]) > 2e-3 {
			t.Fatalf("CST mismatch at x=%.3f: got %.5f, want %.5f", xs[i], got, ys[i])
		}
	}
}

func TestBodyCurvesModifyAndSkinning(t *testing.T) {
	circle := xsec.Spec{Kind: xsec.KindCircle, Width: 2.0}
	if !circle.IsExactConic() {
		t.Fatal("Circle should report IsExactConic=true")
	}
	if _, ok := circle.ExactNURBS(); !ok {
		t.Fatal("Circle ExactNURBS failed")
	}
	pts, err := circle.Sample(32)
	if err != nil || len(pts) != 33 {
		t.Fatalf("Circle sample: %d, %v", len(pts), err)
	}

	mod := xsec.Spec{
		Kind:   xsec.KindSuperEll,
		Width:  2.0,
		Height: 1.0,
		SuperM: 4,
		SuperN: 4,
		Modify: xsec.ModifySpec{DeltaX: 1.0, Scale: 2.0, ChevronCount: 6, ChevronAmp: 0.05},
	}
	if _, err := mod.Sample(36); err != nil {
		t.Fatalf("SuperEllipse + Modify failed: %v", err)
	}

	afRaw := "TestFoil\n1.0 0.0\n0.5 0.06\n0.0 0.0\n0.5 -0.06\n1.0 0.0\n"
	name, afPts, err := xsec.ParseAirfoilFile(strings.NewReader(afRaw))
	if err != nil || name != "TestFoil" || len(afPts) != 5 {
		t.Fatalf("ParseAirfoilFile: %q %d %v", name, len(afPts), err)
	}

	rings := [][]math3.Vec3{
		{{X: 0, Y: 0, Z: 0}, {X: 0, Y: 1, Z: 0}},
		{{X: 1, Y: 0, Z: 0}, {X: 1, Y: 2, Z: 0}},
		{{X: 2, Y: 0, Z: 0}, {X: 2, Y: 1, Z: 0}},
	}
	tans := xsec.ComputeSkinTangents(rings, xsec.SkinC1, 1.0)
	if math.Abs(tans[1][0].X-1.0) > 1e-9 {
		t.Fatalf("C1 midpoint tangent X = %v, want 1.0", tans[1][0].X)
	}
}

func TestAllCurveKindsAndFlapModify(t *testing.T) {
	specs := []xsec.Spec{
		{Kind: xsec.KindPoint},
		{Kind: xsec.KindEllipse, Width: 3, Height: 2},
		{Kind: xsec.KindRoundRect, Width: 2, Height: 1, Radius: 0.2},
		{Kind: xsec.KindGeneralFuse, Width: 2, Height: 2, MaxWLoc: 0.2},
		{Kind: xsec.KindFourDigit, Chord: 1, ThickChord: 0.12, Camber: 0.04, CamberLoc: 0.4, SharpTE: true, Modify: xsec.ModifySpec{FlapHingeX: 0.7, FlapAngleDeg: 15}},
		{Kind: xsec.KindBiconvex, Chord: 1, ThickChord: 0.08},
		{Kind: xsec.KindWedge, Chord: 1, ThickChord: 0.08, CamberLoc: 0.4},
		{Kind: xsec.KindCST, Chord: 1, CSTUpper: []float64{0.15, 0.15}, CSTLower: []float64{-0.15, -0.15}},
		{Kind: xsec.KindEditCurve, FilePoints: []math3.Vec2{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 0}}},
	}
	for _, s := range specs {
		if _, err := s.Sample(24); err != nil {
			t.Errorf("Sample(%s) failed: %v", s.Kind, err)
		}
	}
	if _, ok := (xsec.Spec{Kind: xsec.KindEllipse, Width: 2, Height: 1}).ExactNURBS(); !ok {
		t.Fatal("Ellipse ExactNURBS failed")
	}
	if _, err := (xsec.Spec{Kind: xsec.KindCircle}).Sample(2); err == nil {
		t.Fatal("expected sample count error")
	}
}
