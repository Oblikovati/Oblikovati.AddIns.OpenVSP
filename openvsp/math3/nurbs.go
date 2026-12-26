// SPDX-License-Identifier: Apache-2.0

package math3

import (
	"fmt"
	"math"
)

// ControlPoint is a homogeneous rational NURBS control point (P, W).
type ControlPoint struct {
	P Vec3
	W float64
}

// NURBSCurve is a rational B-spline curve of degree Degree.
type NURBSCurve struct {
	Degree int
	Knots  []float64
	Poles  []ControlPoint
}

// NURBSSurface is a tensor-product rational B-spline surface.
type NURBSSurface struct {
	DegreeU int
	DegreeV int
	KnotsU  []float64
	KnotsV  []float64
	Poles   [][]ControlPoint // [uIdx][vIdx]
}

// ExactRationalEllipse builds a degree-2, 9-pole exact rational NURBS ellipse
// in the YZ plane centered at origin with semi-axes (ry, rz) (ADR-0005).
//
//	c := math3.ExactRationalEllipse(1.0, 0.5)
func ExactRationalEllipse(ry, rz float64) *NURBSCurve {
	w := math.Sqrt2 / 2.0
	poles := []ControlPoint{
		{P: Vec3{0, ry, 0}, W: 1},
		{P: Vec3{0, ry, rz}, W: w},
		{P: Vec3{0, 0, rz}, W: 1},
		{P: Vec3{0, -ry, rz}, W: w},
		{P: Vec3{0, -ry, 0}, W: 1},
		{P: Vec3{0, -ry, -rz}, W: w},
		{P: Vec3{0, 0, -rz}, W: 1},
		{P: Vec3{0, ry, -rz}, W: w},
		{P: Vec3{0, ry, 0}, W: 1},
	}
	knots := []float64{0, 0, 0, 0.25, 0.25, 0.5, 0.5, 0.75, 0.75, 1, 1, 1}
	return &NURBSCurve{Degree: 2, Knots: knots, Poles: poles}
}

// Eval evaluates the rational NURBS curve at parameter u in [Knots[0], Knots[last]].
func (c *NURBSCurve) Eval(u float64) Vec3 {
	n := len(c.Poles) - 1
	if n < 0 {
		return Vec3{}
	}
	span := findKnotSpan(n, c.Degree, u, c.Knots)
	basis := evalBasisFuncs(span, u, c.Degree, c.Knots)
	var num Vec3
	den := 0.0
	for i := 0; i <= c.Degree; i++ {
		cp := c.Poles[span-c.Degree+i]
		bw := basis[i] * cp.W
		num = num.Add(cp.P.Scale(bw))
		den += bw
	}
	if math.Abs(den) < 1e-15 {
		return num
	}
	return num.Scale(1.0 / den)
}

// Eval evaluates the tensor-product rational NURBS surface at (u, v).
func (s *NURBSSurface) Eval(u, v float64) Vec3 {
	nu := len(s.Poles) - 1
	if nu < 0 || len(s.Poles[0]) == 0 {
		return Vec3{}
	}
	nv := len(s.Poles[0]) - 1
	spanU := findKnotSpan(nu, s.DegreeU, u, s.KnotsU)
	spanV := findKnotSpan(nv, s.DegreeV, v, s.KnotsV)
	bu := evalBasisFuncs(spanU, u, s.DegreeU, s.KnotsU)
	bv := evalBasisFuncs(spanV, v, s.DegreeV, s.KnotsV)
	return evalRationalPatch(s.Poles, spanU-s.DegreeU, spanV-s.DegreeV, bu, bv)
}

func evalRationalPatch(poles [][]ControlPoint, u0, v0 int, bu, bv []float64) Vec3 {
	var num Vec3
	den := 0.0
	for i, ui := range bu {
		for j, vj := range bv {
			cp := poles[u0+i][v0+j]
			bw := ui * vj * cp.W
			num = num.Add(cp.P.Scale(bw))
			den += bw
		}
	}
	if math.Abs(den) < 1e-15 {
		return num
	}
	return num.Scale(1.0 / den)
}

// UniformClampedKnots builds a clamped uniform knot vector in [0, 1].
func UniformClampedKnots(numPoles, degree int) ([]float64, error) {
	if numPoles <= degree {
		return nil, fmt.Errorf("math3: numPoles %d must exceed degree %d", numPoles, degree)
	}
	m := numPoles + degree + 1
	knots := make([]float64, m)
	internal := numPoles - degree
	for i := degree + 1; i < numPoles; i++ {
		knots[i] = float64(i-degree) / float64(internal)
	}
	for i := numPoles; i < m; i++ {
		knots[i] = 1.0
	}
	return knots, nil
}

// LoftSurface constructs a clamped B-spline surface lofting across ordered
// section point rings of identical length.
//
//	surf, err := math3.LoftSurface(rings, 3, 3)
func LoftSurface(rings [][]Vec3, maxDegU, maxDegV int) (*NURBSSurface, error) {
	if len(rings) < 2 || len(rings[0]) < 2 {
		return nil, fmt.Errorf("math3: LoftSurface requires >=2 rings with >=2 points each")
	}
	degU := minInt(maxDegU, len(rings)-1)
	degV := minInt(maxDegV, len(rings[0])-1)
	knotsU, err := UniformClampedKnots(len(rings), degU)
	if err != nil {
		return nil, err
	}
	knotsV, err := UniformClampedKnots(len(rings[0]), degV)
	if err != nil {
		return nil, err
	}
	poles := make([][]ControlPoint, len(rings))
	for i, ring := range rings {
		row := make([]ControlPoint, len(ring))
		for j, pt := range ring {
			row[j] = ControlPoint{P: pt, W: 1.0}
		}
		poles[i] = row
	}
	return &NURBSSurface{
		DegreeU: degU, DegreeV: degV,
		KnotsU: knotsU, KnotsV: knotsV,
		Poles: poles,
	}, nil
}

// EvalCubicHermite evaluates a cubic Hermite segment between p0 and p1 with
// end tangents t0 and t1 at parameter u in [0, 1].
func EvalCubicHermite(p0, p1, t0, t1 Vec3, u float64) Vec3 {
	u2 := u * u
	u3 := u2 * u
	h00 := 2*u3 - 3*u2 + 1
	h10 := u3 - 2*u2 + u
	h01 := -2*u3 + 3*u2
	h11 := u3 - u2
	return p0.Scale(h00).Add(t0.Scale(h10)).Add(p1.Scale(h01)).Add(t1.Scale(h11))
}

func findKnotSpan(n, p int, u float64, knots []float64) int {
	if u >= knots[n+1] {
		return n
	}
	if u <= knots[p] {
		return p
	}
	low, high := p, n+1
	mid := (low + high) / 2
	for u < knots[mid] || u >= knots[mid+1] {
		if u < knots[mid] {
			high = mid
		} else {
			low = mid
		}
		mid = (low + high) / 2
	}
	return mid
}

func evalBasisFuncs(span int, u float64, p int, knots []float64) []float64 {
	basis := make([]float64, p+1)
	left := make([]float64, p+1)
	right := make([]float64, p+1)
	basis[0] = 1.0
	for j := 1; j <= p; j++ {
		left[j] = u - knots[span+1-j]
		right[j] = knots[span+j] - u
		saved := 0.0
		for r := 0; r < j; r++ {
			denom := right[r+1] + left[j-r]
			temp := 0.0
			if math.Abs(denom) > 1e-15 {
				temp = basis[r] / denom
			}
			basis[r] = saved + right[r+1]*temp
			saved = left[j-r] * temp
		}
		basis[j] = saved
	}
	return basis
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
