// SPDX-License-Identifier: Apache-2.0

package math3_test

import (
	"math"
	"testing"

	"oblikovati.org/openvsp/openvsp/math3"
)

func TestExactRationalCirclePrecision(t *testing.T) {
	// ADR-0005: exact rational NURBS circle must maintain constant radius to <1e-12
	// (no 0.02% cubic Bezier radial wobble).
	r := 2.0
	c := math3.ExactRationalEllipse(r, r)
	for i := 0; i <= 100; i++ {
		u := float64(i) / 100.0
		pt := c.Eval(u)
		gotR := math.Hypot(pt.Y, pt.Z)
		if math.Abs(gotR-r) > 1e-12 {
			t.Fatalf("u=%.2f radius=%.15f, want %.15f", u, gotR, r)
		}
	}
}

func TestMat4TransformsAndLoftSurface(t *testing.T) {
	m := math3.Translate(1, 2, 3).Mul(math3.RotateZ(math.Pi / 2))
	got := m.Apply(math3.Vec3{X: 1, Y: 0, Z: 0})
	if math.Abs(got.X-1) > 1e-9 || math.Abs(got.Y-3) > 1e-9 || math.Abs(got.Z-3) > 1e-9 {
		t.Fatalf("transform = %+v, want (1,3,3)", got)
	}

	rings := [][]math3.Vec3{
		{{0, 0, 0}, {0, 1, 0}, {0, 1, 1}},
		{{2, 0, 0}, {2, 1, 0}, {2, 1, 1}},
	}
	surf, err := math3.LoftSurface(rings, 3, 2)
	if err != nil {
		t.Fatalf("LoftSurface: %v", err)
	}
	mid := surf.Eval(0.5, 0.5)
	if math.Abs(mid.X-1.0) > 1e-9 {
		t.Fatalf("loft mid X = %v, want 1.0", mid.X)
	}
}

func TestVec2Vec3BBoxHermiteAndRotations(t *testing.T) {
	v2 := math3.Vec2{X: 3, Y: 4}.Add(math3.Vec2{X: 0, Y: 0}).Sub(math3.Vec2{}).Scale(1)
	if math.Abs(v2.Len()-5) > 1e-9 {
		t.Fatalf("Vec2.Len = %v", v2.Len())
	}
	a := math3.Vec3{X: 1, Y: 0, Z: 0}
	b := math3.Vec3{X: 0, Y: 1, Z: 0}
	if a.Cross(b).Norm().Z != 1 || a.Dist(b) <= 1 || a.Lerp(b, 0.5).X != 0.5 {
		t.Fatal("Vec3 algebra mismatch")
	}
	var bb math3.BBox
	bb.Expand(a)
	bb.Expand(b)
	if bb.Size().X != 1 {
		t.Fatalf("BBox size = %+v", bb.Size())
	}
	rx := math3.RotateX(math3.DegToRad(90))
	ry := math3.RotateY(math3.DegToRad(90))
	if rx.ApplyVec(math3.Vec3{Y: 1}).Z < 0.99 || ry.ApplyVec(math3.Vec3{Z: 1}).X < 0.99 {
		t.Fatal("RotateX/RotateY mismatch")
	}
	if math.Abs(math3.RadToDeg(math.Pi)-180) > 1e-9 {
		t.Fatal("RadToDeg mismatch")
	}
	h := math3.EvalCubicHermite(math3.Vec3{}, math3.Vec3{X: 2}, math3.Vec3{X: 1}, math3.Vec3{X: 1}, 0.5)
	if math.Abs(h.X-1) > 1e-9 {
		t.Fatalf("Hermite midpoint = %+v", h)
	}
	if _, err := math3.UniformClampedKnots(2, 3); err == nil {
		t.Fatal("expected knot error")
	}
	if _, err := math3.LoftSurface(nil, 3, 3); err == nil {
		t.Fatal("expected LoftSurface error")
	}
}
