// SPDX-License-Identifier: Apache-2.0

package analysis_test

import (
	"math"
	"testing"

	"oblikovati.org/openvsp/openvsp/analysis"
	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/math3"
)

func TestCompGeomMassPropsAndProjectedArea(t *testing.T) {
	grid, err := geom.BuildEllipsoid("S1", 2.0, 2.0, 2.0, 24, 36)
	if err != nil {
		t.Fatalf("BuildEllipsoid: %v", err)
	}
	bc := &geom.BuiltComponent{
		ComponentID: "S1", Name: "Sphere", TypeName: "Ellipsoid",
		Grid: grid, Meshes: []*geom.TMesh{grid.ToTMesh()},
	}
	built := []*geom.BuiltComponent{bc}

	cg := analysis.ComputeCompGeom(built)
	wantArea := 4.0 * math.Pi * 4.0
	if math.Abs(cg.TotalArea-wantArea)/wantArea > 0.03 {
		t.Fatalf("sphere area = %.3f, want ~%.3f", cg.TotalArea, wantArea)
	}

	proj := analysis.ComputeProjectedArea(built, 2, 64)
	wantProj := math.Pi * 4.0
	if math.Abs(proj-wantProj)/wantProj > 0.05 {
		t.Fatalf("projected area = %.3f, want ~%.3f", proj, wantProj)
	}

	mp := analysis.ComputeMassProps([]analysis.MassInput{{Component: bc, Density: 2.0}})
	if mp.CoG.Len() > 1e-6 {
		t.Fatalf("symmetric sphere CoG = %+v, want (0,0,0)", mp.CoG)
	}
	if mp.Mass <= 0 || mp.Ixx <= 0 {
		t.Fatalf("invalid mass props: %+v", mp)
	}

	slices := analysis.ComputePlanarSlice(built, 9)
	if len(slices) != 9 || slices[4].Area <= 0 {
		t.Fatalf("unexpected planar slices: %+v", slices)
	}
	plates := analysis.BuildDegenGeom(built)
	if len(plates) != 1 || len(plates[0].Quads) == 0 {
		t.Fatalf("expected degenerate plate quads")
	}
}

func TestClearanceSnapToAndFitModel(t *testing.T) {
	rep := analysis.CheckTipbackAngle(math3.Vec3{X: 5, Z: 2}, math3.Vec3{X: 6, Z: 0}, 15.0)
	if !rep.Passed {
		t.Fatalf("expected tipback pass, got %+v", rep)
	}

	x, dist, err := analysis.SnapTo(0, 10, 0.5, 1e-4, func(v float64) float64 { return v - 2.0 })
	if err != nil || math.Abs(x-2.5) > 1e-3 || math.Abs(dist-0.5) > 1e-3 {
		t.Fatalf("SnapTo = (%v, %v, %v), want (2.5, 0.5)", x, dist, err)
	}

	// Recover target parameters [3.0, -2.0] via Levenberg-Marquardt FitModel.
	target := []float64{3.0, -2.0}
	res, err := analysis.FitModel([]float64{0.5, 0.5}, 40, 1e-6, func(p []float64) []float64 {
		return []float64{
			p[0] - target[0],
			p[1] - target[1],
			(p[0] + p[1]) - (target[0] + target[1]),
		}
	})
	if err != nil || res.RMS > 1e-5 {
		t.Fatalf("FitModel = %+v, err=%v", res, err)
	}
}
