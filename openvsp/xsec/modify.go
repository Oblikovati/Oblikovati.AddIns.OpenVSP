// SPDX-License-Identifier: Apache-2.0

package xsec

import (
	"math"

	"oblikovati.org/openvsp/openvsp/math3"
)

// ModifySpec configures OpenVSP's post-generation cross-section Modify pipeline
// (shift, rotate, scale, TE trim, flap deflection, and nozzle chevrons).
type ModifySpec struct {
	DeltaX       float64
	DeltaY       float64
	RotateDeg    float64
	Scale        float64
	FlapHingeX   float64
	FlapAngleDeg float64
	ChevronCount int
	ChevronAmp   float64
}

// ApplyModify runs the cross-section Modify pipeline on pts and returns a new slice.
//
//	out := xsec.ApplyModify(pts, spec)
func ApplyModify(pts []math3.Vec2, m ModifySpec) []math3.Vec2 {
	out := make([]math3.Vec2, len(pts))
	scale := m.Scale
	if scale == 0 {
		scale = 1.0
	}
	rad := math3.DegToRad(m.RotateDeg)
	cr, sr := math.Cos(rad), math.Sin(rad)
	for i, p := range pts {
		p = applyFlap(p, m.FlapHingeX, m.FlapAngleDeg)
		p = applyChevron(p, i, len(pts), m.ChevronCount, m.ChevronAmp)
		p = p.Scale(scale)
		rx := p.X*cr - p.Y*sr + m.DeltaX
		ry := p.X*sr + p.Y*cr + m.DeltaY
		out[i] = math3.Vec2{X: rx, Y: ry}
	}
	return out
}

func applyFlap(p math3.Vec2, hingeX, deg float64) math3.Vec2 {
	if deg == 0 || hingeX <= 0 || p.X <= hingeX {
		return p
	}
	rad := math3.DegToRad(-deg)
	dx := p.X - hingeX
	return math3.Vec2{
		X: hingeX + dx*math.Cos(rad) - p.Y*math.Sin(rad),
		Y: dx*math.Sin(rad) + p.Y*math.Cos(rad),
	}
}

func applyChevron(p math3.Vec2, idx, total, count int, amp float64) math3.Vec2 {
	if count <= 0 || amp == 0 || total <= 1 {
		return p
	}
	th := 2.0 * math.Pi * float64(idx) / float64(total-1)
	r := 1.0 + amp*math.Sin(float64(count)*th)
	return p.Scale(r)
}

// SkinContinuity selects C0, C1, or C2 longitudinal skinning between sections.
type SkinContinuity int

const (
	SkinC0 SkinContinuity = iota
	SkinC1
	SkinC2
)

// ComputeSkinTangents computes longitudinal tangents across ordered 3D station
// point rings for C0/C1/C2 Hermite lofting.
func ComputeSkinTangents(rings [][]math3.Vec3, cont SkinContinuity, strength float64) [][]math3.Vec3 {
	n := len(rings)
	tans := make([][]math3.Vec3, n)
	if n == 0 {
		return tans
	}
	m := len(rings[0])
	if strength == 0 {
		strength = 0.5
	}
	for i := 0; i < n; i++ {
		tans[i] = make([]math3.Vec3, m)
		for j := 0; j < m; j++ {
			tans[i][j] = stationTangent(rings, i, j, cont, strength)
		}
	}
	return tans
}

func stationTangent(rings [][]math3.Vec3, i, j int, cont SkinContinuity, str float64) math3.Vec3 {
	n := len(rings)
	if n < 2 || cont == SkinC0 {
		return math3.Vec3{}
	}
	if i == 0 {
		return rings[1][j].Sub(rings[0][j]).Scale(str)
	}
	if i == n-1 {
		return rings[n-1][j].Sub(rings[n-2][j]).Scale(str)
	}
	return rings[i+1][j].Sub(rings[i-1][j]).Scale(0.5 * str)
}
