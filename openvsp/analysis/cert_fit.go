// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"fmt"
	"math"

	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/math3"
)

// ClearanceReport holds the result of a Geometry Analysis clearance check.
type ClearanceReport struct {
	RuleName string     `json:"ruleName"`
	Value    float64    `json:"value"`
	Limit    float64    `json:"limit"`
	Passed   bool       `json:"passed"`
	PointA   math3.Vec3 `json:"pointA"`
	PointB   math3.Vec3 `json:"pointB"`
}

// MinMeshDistance computes the minimum vertex-to-vertex clearance between two meshes.
func MinMeshDistance(a, b *geom.TMesh) (float64, math3.Vec3, math3.Vec3) {
	best := math.MaxFloat64
	var pa, pb math3.Vec3
	for _, va := range a.Verts {
		for _, vb := range b.Verts {
			d := va.Dist(vb)
			if d < best {
				best, pa, pb = d, va, vb
			}
		}
	}
	if best == math.MaxFloat64 {
		return 0, pa, pb
	}
	return best, pa, pb
}

// CheckGroundClearance evaluates minimum Z clearance above groundZ.
func CheckGroundClearance(built []*geom.BuiltComponent, groundZ, minRequired float64) ClearanceReport {
	cg := ComputeCompGeom(built)
	clearance := cg.Bounds.Min.Z - groundZ
	return ClearanceReport{
		RuleName: "GroundClearance",
		Value:    clearance,
		Limit:    minRequired,
		Passed:   clearance >= minRequired,
		PointA:   math3.Vec3{X: cg.Bounds.Min.X, Y: 0, Z: cg.Bounds.Min.Z},
		PointB:   math3.Vec3{X: cg.Bounds.Min.X, Y: 0, Z: groundZ},
	}
}

// CheckTipbackAngle evaluates the longitudinal tipback angle (degrees) between
// main landing gear contact point and aircraft Center of Gravity.
func CheckTipbackAngle(cg, mainGear math3.Vec3, minDeg float64) ClearanceReport {
	dx := mainGear.X - cg.X
	dz := cg.Z - mainGear.Z
	angle := math3.RadToDeg(math.Atan2(dx, math.Max(dz, 1e-9)))
	return ClearanceReport{
		RuleName: "TipbackAngle",
		Value:    angle,
		Limit:    minDeg,
		Passed:   angle >= minDeg,
		PointA:   cg,
		PointB:   mainGear,
	}
}

// SnapTo solves for a scalar parameter x in [lo, hi] such that distFn(x)
// reaches targetDist within tol via bounded bisection.
//
//	val, dist, err := analysis.SnapTo(0, 10, 0.05, 1e-4, evalDist)
func SnapTo(lo, hi, targetDist, tol float64, distFn func(float64) float64) (float64, float64, error) {
	if hi <= lo {
		return lo, 0, fmt.Errorf("analysis: SnapTo invalid range [%v, %v]", lo, hi)
	}
	flo := distFn(lo) - targetDist
	for iter := 0; iter < 60; iter++ {
		mid := 0.5 * (lo + hi)
		fmid := distFn(mid) - targetDist
		if math.Abs(fmid) <= tol || (hi-lo) <= tol {
			return mid, fmid + targetDist, nil
		}
		if (flo < 0 && fmid < 0) || (flo > 0 && fmid > 0) {
			lo, flo = mid, fmid
		} else {
			hi = mid
		}
	}
	mid := 0.5 * (lo + hi)
	return mid, distFn(mid), nil
}

// FitResult summarizes a Levenberg-Marquardt Fit Model optimization run.
type FitResult struct {
	Params     []float64 `json:"params"`
	RMS        float64   `json:"rms"`
	Iterations int       `json:"iterations"`
}

// FitModel minimizes sum_i (residualFn(params)[i])^2 using damped
// Levenberg-Marquardt iterations with central-difference Jacobians.
//
//	res, err := analysis.FitModel(initParams, 30, 1e-6, residualFn)
func FitModel(init []float64, maxIter int, tol float64, residualFn func([]float64) []float64) (FitResult, error) {
	p := append([]float64(nil), init...)
	if len(p) == 0 {
		return FitResult{}, fmt.Errorf("analysis: FitModel requires >= 1 parameter")
	}
	lambda := 1e-3
	r := residualFn(p)
	rms := vecRMS(r)
	for iter := 1; iter <= maxIter; iter++ {
		if rms <= tol {
			return FitResult{Params: p, RMS: rms, Iterations: iter - 1}, nil
		}
		step, ok := lmStep(p, r, lambda, residualFn)
		if !ok {
			lambda *= 10
			continue
		}
		cand := addVec(p, step)
		rc := residualFn(cand)
		rmsC := vecRMS(rc)
		if rmsC < rms {
			p, r, rms = cand, rc, rmsC
			lambda = math.Max(lambda*0.3, 1e-9)
		} else {
			lambda *= 5.0
		}
	}
	return FitResult{Params: p, RMS: rms, Iterations: maxIter}, nil
}

func lmStep(p, r []float64, lambda float64, fn func([]float64) []float64) ([]float64, bool) {
	n := len(p)
	m := len(r)
	jac := finiteDiffJacobian(p, m, fn)
	jtj := make([][]float64, n)
	jtr := make([]float64, n)
	for i := 0; i < n; i++ {
		jtj[i] = make([]float64, n)
		for k := 0; k < m; k++ {
			jtr[i] -= jac[k][i] * r[k]
			for j := 0; j < n; j++ {
				jtj[i][j] += jac[k][i] * jac[k][j]
			}
		}
		jtj[i][i] += lambda
	}
	return solveDense(jtj, jtr)
}

func finiteDiffJacobian(p []float64, m int, fn func([]float64) []float64) [][]float64 {
	n := len(p)
	jac := make([][]float64, m)
	for k := range jac {
		jac[k] = make([]float64, n)
	}
	eps := 1e-5
	probe := append([]float64(nil), p...)
	for j := 0; j < n; j++ {
		probe[j] = p[j] + eps
		rp := fn(probe)
		probe[j] = p[j] - eps
		rm := fn(probe)
		probe[j] = p[j]
		for k := 0; k < m; k++ {
			jac[k][j] = (rp[k] - rm[k]) / (2 * eps)
		}
	}
	return jac
}

func solveDense(a [][]float64, b []float64) ([]float64, bool) {
	n := len(b)
	aug := make([][]float64, n)
	for i := 0; i < n; i++ {
		aug[i] = append(append([]float64(nil), a[i]...), b[i])
	}
	for col := 0; col < n; col++ {
		if !eliminateCol(aug, col) {
			return nil, false
		}
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := aug[i][n]
		for j := i + 1; j < n; j++ {
			s -= aug[i][j] * x[j]
		}
		x[i] = s / aug[i][i]
	}
	return x, true
}

func eliminateCol(aug [][]float64, col int) bool {
	n := len(aug)
	piv := col
	for r := col + 1; r < n; r++ {
		if math.Abs(aug[r][col]) > math.Abs(aug[piv][col]) {
			piv = r
		}
	}
	if math.Abs(aug[piv][col]) < 1e-14 {
		return false
	}
	aug[col], aug[piv] = aug[piv], aug[col]
	for r := col + 1; r < n; r++ {
		f := aug[r][col] / aug[col][col]
		for c := col; c <= n; c++ {
			aug[r][c] -= f * aug[col][c]
		}
	}
	return true
}

func vecRMS(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range v {
		s += x * x
	}
	return math.Sqrt(s / float64(len(v)))
}

func addVec(a, b []float64) []float64 {
	out := make([]float64, len(a))
	for i := range a {
		out[i] = a[i] + b[i]
	}
	return out
}
