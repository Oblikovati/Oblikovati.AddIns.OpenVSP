// SPDX-License-Identifier: Apache-2.0

package geom

import (
	"math"

	"oblikovati.org/openvsp/openvsp/math3"
	"oblikovati.org/openvsp/openvsp/xsec"
)

// BodyStation places a 2D body XSecCurve at longitudinal station X with Z offset.
type BodyStation struct {
	X    float64
	Z    float64
	Spec xsec.Spec
}

// BuildBodyLoft synthesizes a Fuselage, Stack, BOR, or Cobra body LoftGrid.
//
//	grid, err := geom.BuildBodyLoft("FUSE1", stations, 32)
func BuildBodyLoft(id string, stations []BodyStation, tessW int) (*LoftGrid, error) {
	if tessW < 8 {
		tessW = 32
	}
	rings := make([][]math3.Vec3, len(stations))
	exact := len(stations) > 0
	for i, st := range stations {
		if !st.Spec.IsExactConic() && st.Spec.Kind != xsec.KindPoint {
			exact = false
		}
		pts, err := st.Spec.Sample(tessW)
		if err != nil {
			return nil, err
		}
		ring := make([]math3.Vec3, len(pts))
		for j, p := range pts {
			ring[j] = math3.Vec3{X: st.X, Y: p.X, Z: st.Z + p.Y}
		}
		rings[i] = ring
	}
	return &LoftGrid{
		ComponentID: id,
		Rings:       rings,
		CapStart:    true,
		CapEnd:      true,
		ExactConic:  exact,
	}, nil
}

// BuildPod synthesizes an axisymmetric aerodynamic Pod from Length and
// FineRatio (length / max diameter).
func BuildPod(id string, length, fineRatio float64, tessU, tessW int) (*LoftGrid, error) {
	if length <= 0 {
		length = 10.0
	}
	if fineRatio <= 0 {
		fineRatio = 10.0
	}
	if tessU < 6 {
		tessU = 16
	}
	maxDia := length / fineRatio
	stations := make([]BodyStation, tessU+1)
	for i := 0; i <= tessU; i++ {
		u := float64(i) / float64(tessU)
		x := u * length
		// Smooth ellipsoidal radius distribution matching OpenVSP Pod profile.
		t := 2*u - 1
		dia := maxDia * math.Sqrt(math.Max(0, 1.0-t*t))
		stations[i] = BodyStation{
			X:    x,
			Spec: xsec.Spec{Kind: xsec.KindCircle, Width: dia},
		}
	}
	return BuildBodyLoft(id, stations, tessW)
}

// BuildEllipsoid synthesizes an exact-conic triaxial Ellipsoid with semi-axes
// (a, b, c) centered at the origin.
func BuildEllipsoid(id string, a, b, c float64, tessU, tessW int) (*LoftGrid, error) {
	if a <= 0 {
		a = 1
	}
	if b <= 0 {
		b = 1
	}
	if c <= 0 {
		c = 1
	}
	if tessU < 8 {
		tessU = 20
	}
	stations := make([]BodyStation, tessU+1)
	for i := 0; i <= tessU; i++ {
		th := math.Pi * float64(i) / float64(tessU)
		x := -a * math.Cos(th)
		s := math.Sin(th)
		stations[i] = BodyStation{
			X:    x,
			Spec: xsec.Spec{Kind: xsec.KindEllipse, Width: 2 * b * s, Height: 2 * c * s},
		}
	}
	return BuildBodyLoft(id, stations, tessW)
}

// BuildDefaultFuselage synthesizes a standard 5-station parametric Fuselage.
func BuildDefaultFuselage(id string, length, width, height float64, tessW int) (*LoftGrid, error) {
	if length <= 0 {
		length = 20.0
	}
	if width <= 0 {
		width = 2.4
	}
	if height <= 0 {
		height = 2.6
	}
	stations := []BodyStation{
		{X: 0, Spec: xsec.Spec{Kind: xsec.KindPoint}},
		{X: 0.15 * length, Spec: xsec.Spec{Kind: xsec.KindEllipse, Width: 0.85 * width, Height: 0.85 * height}},
		{X: 0.50 * length, Spec: xsec.Spec{Kind: xsec.KindEllipse, Width: width, Height: height}},
		{X: 0.85 * length, Spec: xsec.Spec{Kind: xsec.KindEllipse, Width: 0.65 * width, Height: 0.70 * height}},
		{X: length, Spec: xsec.Spec{Kind: xsec.KindPoint}},
	}
	return BuildBodyLoft(id, stations, tessW)
}

// BuildMannequinEnvelope synthesizes a clean-room Apache-2.0 parametric Human
// seated/standing anthropometric envelope (ADR-0001).
func BuildMannequinEnvelope(id string, stature float64, tessW int) (*LoftGrid, error) {
	if stature <= 0 {
		stature = 1.75
	}
	stations := []BodyStation{
		{X: 0, Spec: xsec.Spec{Kind: xsec.KindPoint}},
		{X: 0.12 * stature, Spec: xsec.Spec{Kind: xsec.KindEllipse, Width: 0.16 * stature, Height: 0.18 * stature}},
		{X: 0.40 * stature, Spec: xsec.Spec{Kind: xsec.KindEllipse, Width: 0.26 * stature, Height: 0.15 * stature}},
		{X: 0.70 * stature, Spec: xsec.Spec{Kind: xsec.KindEllipse, Width: 0.22 * stature, Height: 0.14 * stature}},
		{X: stature, Spec: xsec.Spec{Kind: xsec.KindPoint}},
	}
	return BuildBodyLoft(id, stations, tessW)
}
