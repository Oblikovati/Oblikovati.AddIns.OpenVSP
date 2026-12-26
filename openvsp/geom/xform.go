// SPDX-License-Identifier: Apache-2.0

package geom

import (
	"math"

	"oblikovati.org/openvsp/openvsp/math3"
)

// AttachMode enumerates OpenVSP's six parent-child coordinate attachment modes.
type AttachMode int

const (
	AttachNone AttachMode = iota
	AttachComp
	AttachUW
	AttachRST
	AttachLMN
	AttachEtaMN
)

// SymmetrySpec defines planar mirror and axial radial symmetry for a Component.
type SymmetrySpec struct {
	PlanarXY   bool
	PlanarXZ   bool
	PlanarYZ   bool
	AxialAxis  int // 0=none, 1=X, 2=Y, 3=Z
	AxialCount int
}

// XFormSpec holds rigid placement, scaling, attachment, and symmetry settings.
type XFormSpec struct {
	Trans    math3.Vec3
	RotDeg   math3.Vec3
	Scale    float64
	Attach   AttachMode
	AttachUV math3.Vec2
	Symmetry SymmetrySpec
}

// Matrix builds the 4x4 local-to-parent transform matrix for x.
func (x XFormSpec) Matrix() math3.Mat4 {
	s := x.Scale
	if s == 0 {
		s = 1.0
	}
	t := math3.Translate(x.Trans.X, x.Trans.Y, x.Trans.Z)
	rx := math3.RotateX(math3.DegToRad(x.RotDeg.X))
	ry := math3.RotateY(math3.DegToRad(x.RotDeg.Y))
	rz := math3.RotateZ(math3.DegToRad(x.RotDeg.Z))
	return t.Mul(rz).Mul(ry).Mul(rx).Mul(math3.Scale(s, s, s))
}

// ExpandSymmetry generates all symmetry copies of base according to sym.
//
//	copies := geom.ExpandSymmetry(mesh, sym)
func ExpandSymmetry(base *TMesh, sym SymmetrySpec) []*TMesh {
	out := []*TMesh{base}
	if sym.PlanarXZ {
		out = appendMirrors(out, math3.Scale(1, -1, 1))
	}
	if sym.PlanarXY {
		out = appendMirrors(out, math3.Scale(1, 1, -1))
	}
	if sym.PlanarYZ {
		out = appendMirrors(out, math3.Scale(-1, 1, 1))
	}
	if sym.AxialAxis > 0 && sym.AxialCount > 1 {
		out = expandAxial(out, sym.AxialAxis, sym.AxialCount)
	}
	return out
}

func appendMirrors(src []*TMesh, mirror math3.Mat4) []*TMesh {
	extra := make([]*TMesh, 0, len(src))
	for _, m := range src {
		extra = append(extra, m.Transform(mirror, true))
	}
	return append(src, extra...)
}

func expandAxial(src []*TMesh, axis, count int) []*TMesh {
	out := append([]*TMesh(nil), src...)
	for k := 1; k < count; k++ {
		ang := 2.0 * math.Pi * float64(k) / float64(count)
		rot := axialRotMat(axis, ang)
		for _, m := range src {
			out = append(out, m.Transform(rot, false))
		}
	}
	return out
}

func axialRotMat(axis int, rad float64) math3.Mat4 {
	switch axis {
	case 1:
		return math3.RotateX(rad)
	case 2:
		return math3.RotateY(rad)
	default:
		return math3.RotateZ(rad)
	}
}
