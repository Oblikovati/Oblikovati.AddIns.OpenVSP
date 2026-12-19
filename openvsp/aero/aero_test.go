// SPDX-License-Identifier: Apache-2.0

package aero_test

import (
	"math"
	"testing"

	"oblikovati.org/openvsp/openvsp/aero"
	"oblikovati.org/openvsp/openvsp/analysis"
	"oblikovati.org/openvsp/openvsp/math3"
)

func makeRectWingPlate(span, chord float64, ny, nx int) analysis.DegenPlate {
	plate := analysis.DegenPlate{ComponentID: "W1"}
	dy := span / float64(ny)
	dx := chord / float64(nx)
	for j := 0; j < ny; j++ {
		y0 := -0.5*span + float64(j)*dy
		y1 := y0 + dy
		for i := 0; i < nx; i++ {
			x0 := float64(i) * dx
			x1 := x0 + dx
			plate.Quads = append(plate.Quads, [4]math3.Vec3{
				{X: x0, Y: y0, Z: 0},
				{X: x1, Y: y0, Z: 0},
				{X: x1, Y: y1, Z: 0},
				{X: x0, Y: y1, Z: 0},
			})
		}
	}
	return plate
}

func TestNativeGoSolverVLMLiftAndStability(t *testing.T) {
	plate := makeRectWingPlate(6.0, 1.0, 8, 2)
	cond := aero.FlowCondition{
		AlphaDeg: 5.0, Mach: 0.2, Vinf: 50.0, Rho: 1.225,
		SRef: 6.0, BRef: 6.0, CRef: 1.0,
	}
	solver := &aero.NativeGoSolver{}
	res, err := solver.SolveWithStability([]analysis.DegenPlate{plate}, cond)
	if err != nil {
		t.Fatalf("SolveWithStability: %v", err)
	}
	// AR=6 rectangular wing: theoretical CL_alpha ~ 4.3-5.0 /rad, CL(5deg) ~ 0.35-0.45.
	if math.Abs(res.CL) < 0.2 || math.Abs(res.CL) > 0.7 {
		t.Fatalf("CL(5 deg) = %.4f, out of expected physical range", res.CL)
	}
	if res.CDi <= 0 {
		t.Fatalf("expected positive CDi, got %.5f", res.CDi)
	}
	if math.Abs(res.CLAlpha) < 3.0 || math.Abs(res.CLAlpha) > 6.5 {
		t.Fatalf("CL_alpha = %.3f /rad, out of expected range", res.CLAlpha)
	}
}

func TestParasiteAndWaveDrag(t *testing.T) {
	comps := []aero.ParasiteComponent{
		{Name: "Wing", Swet: 24.0, RefLength: 2.0, ThickOrFine: 0.12, PercLaminar: 0.1, QInterference: 1.0},
		{Name: "Fuse", Swet: 45.0, RefLength: 12.0, ThickOrFine: 8.0, IsBody: true, QInterference: 1.0},
	}
	pd := aero.ComputeParasiteDrag(comps, 12.0, 70.0, 1.46e-5, 0.2)
	if pd.TotalCD0 <= 0.005 || pd.TotalCD0 > 0.05 {
		t.Fatalf("TotalCD0 = %.5f, out of physical subsonic range", pd.TotalCD0)
	}

	// Sears-Haack area distribution S(x) = Smax * [4*x*(1-x)]^(3/2)
	n := 25
	slices := make([]analysis.SliceStation, n)
	for i := 0; i < n; i++ {
		x := float64(i) / float64(n-1)
		s := math.Pow(math.Max(0, 4*x*(1-x)), 1.5)
		slices[i] = analysis.SliceStation{Pos: x * 10.0, Area: s}
	}
	wd := aero.ComputeWaveDrag(slices, 10.0)
	if wd.DoverQ <= 0 || wd.MaxArea < 0.99 {
		t.Fatalf("unexpected WaveDrag result: %+v", wd)
	}
}
