// SPDX-License-Identifier: Apache-2.0

package xsec

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"oblikovati.org/openvsp/openvsp/math3"
)

func (s Spec) sampleAirfoil(n int) ([]math3.Vec2, error) {
	chord := s.Chord
	if chord <= 0 {
		chord = 1.0
	}
	tc := s.ThickChord
	if tc <= 0 {
		tc = 0.12
	}
	half := n / 2
	pts := make([]math3.Vec2, 0, 2*half+1)
	for i := 0; i <= half; i++ {
		xc := 0.5 * (1.0 + math.Cos(math.Pi*float64(i)/float64(half)))
		x, y := s.evalAirfoilPoint(xc, tc, true)
		pts = append(pts, math3.Vec2{X: x * chord, Y: y * chord})
	}
	for i := 1; i <= half; i++ {
		xc := 0.5 * (1.0 - math.Cos(math.Pi*float64(i)/float64(half)))
		x, y := s.evalAirfoilPoint(xc, tc, false)
		pts = append(pts, math3.Vec2{X: x * chord, Y: y * chord})
	}
	return pts, nil
}

func (s Spec) evalAirfoilPoint(xc, tc float64, upper bool) (float64, float64) {
	switch s.Kind {
	case KindBiconvex:
		yt := 2.0 * tc * xc * (1.0 - xc)
		return airfoilSurface(xc, yt, 0, 0, upper)
	case KindWedge:
		yt := evalWedgeHalfThick(xc, tc, s.CamberLoc)
		return airfoilSurface(xc, yt, 0, 0, upper)
	case KindCST:
		return evalCSTPoint(xc, s.CSTUpper, s.CSTLower, upper)
	default:
		yt := evalNACA4Thickness(xc, tc, s.SharpTE)
		yc, dyc := evalNACA4Camber(xc, s.Camber, s.CamberLoc)
		return airfoilSurface(xc, yt, yc, dyc, upper)
	}
}

func airfoilSurface(xc, yt, yc, dyc float64, upper bool) (float64, float64) {
	th := math.Atan(dyc)
	if upper {
		return xc - yt*math.Sin(th), yc + yt*math.Cos(th)
	}
	return xc + yt*math.Sin(th), yc - yt*math.Cos(th)
}

// evalNACA4Thickness computes the classic NACA 4-digit half-thickness y_t(x/c).
func evalNACA4Thickness(xc, tc float64, sharpTE bool) float64 {
	a4 := -0.1015
	if sharpTE {
		a4 = -0.1036
	}
	x2 := xc * xc
	x3 := x2 * xc
	x4 := x3 * xc
	return 5.0 * tc * (0.2969*math.Sqrt(math.Max(0, xc)) - 0.1260*xc - 0.3516*x2 + 0.2843*x3 + a4*x4)
}

func evalNACA4Camber(xc, m, p float64) (float64, float64) {
	if m == 0 || p <= 0 || p >= 1 {
		return 0, 0
	}
	if xc < p {
		yc := (m / (p * p)) * (2*p*xc - xc*xc)
		dyc := (2 * m / (p * p)) * (p - xc)
		return yc, dyc
	}
	om := 1.0 - p
	yc := (m / (om * om)) * ((1 - 2*p) + 2*p*xc - xc*xc)
	dyc := (2 * m / (om * om)) * (p - xc)
	return yc, dyc
}

func evalWedgeHalfThick(xc, tc, peak float64) float64 {
	if peak <= 0 || peak >= 1 {
		peak = 0.5
	}
	if xc <= peak {
		return (0.5 * tc) * (xc / peak)
	}
	return (0.5 * tc) * ((1.0 - xc) / (1.0 - peak))
}

// EvalCST evaluates a Kulfan Class-Shape Transformation curve at x in [0, 1].
func EvalCST(x float64, weights []float64) float64 {
	if len(weights) == 0 {
		return 0
	}
	classVal := math.Sqrt(math.Max(0, x)) * (1.0 - x)
	n := len(weights) - 1
	shape := 0.0
	for i, w := range weights {
		shape += w * bernstein(n, i, x)
	}
	return classVal * shape
}

func evalCSTPoint(xc float64, upperW, lowerW []float64, upper bool) (float64, float64) {
	if upper {
		return xc, EvalCST(xc, upperW)
	}
	return xc, EvalCST(xc, lowerW)
}

// FitCST fits Kulfan CST Bernstein weights of degree deg to (x, y) coordinates
// using normal-equation least squares.
//
//	weights, err := xsec.FitCST(xs, ys, 4)
func FitCST(xs, ys []float64, deg int) ([]float64, error) {
	m := deg + 1
	if len(xs) != len(ys) || len(xs) < m {
		return nil, fmt.Errorf("xsec: FitCST needs >= %d points, got %d", m, len(xs))
	}
	ata := make([][]float64, m)
	atb := make([]float64, m)
	for i := range ata {
		ata[i] = make([]float64, m)
	}
	for k := range xs {
		row := cstDesignRow(xs[k], deg)
		for i := 0; i < m; i++ {
			atb[i] += row[i] * ys[k]
			for j := 0; j < m; j++ {
				ata[i][j] += row[i] * row[j]
			}
		}
	}
	return solveLinearSystem(ata, atb)
}

func cstDesignRow(x float64, deg int) []float64 {
	c := math.Sqrt(math.Max(0, x)) * (1.0 - x)
	row := make([]float64, deg+1)
	for i := 0; i <= deg; i++ {
		row[i] = c * bernstein(deg, i, x)
	}
	return row
}

func bernstein(n, i int, x float64) float64 {
	return binomial(n, i) * math.Pow(x, float64(i)) * math.Pow(1-x, float64(n-i))
}

func binomial(n, k int) float64 {
	if k < 0 || k > n {
		return 0
	}
	res := 1.0
	for i := 1; i <= k; i++ {
		res = res * float64(n-k+i) / float64(i)
	}
	return res
}

func solveLinearSystem(a [][]float64, b []float64) ([]float64, error) {
	n := len(b)
	aug := make([][]float64, n)
	for i := 0; i < n; i++ {
		aug[i] = append(append([]float64(nil), a[i]...), b[i])
	}
	for col := 0; col < n; col++ {
		if err := pivotAndEliminate(aug, col); err != nil {
			return nil, err
		}
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := aug[i][n]
		for j := i + 1; j < n; j++ {
			sum -= aug[i][j] * x[j]
		}
		x[i] = sum / aug[i][i]
	}
	return x, nil
}

func pivotAndEliminate(aug [][]float64, col int) error {
	n := len(aug)
	piv := col
	for r := col + 1; r < n; r++ {
		if math.Abs(aug[r][col]) > math.Abs(aug[piv][col]) {
			piv = r
		}
	}
	if math.Abs(aug[piv][col]) < 1e-14 {
		return fmt.Errorf("xsec: singular matrix at column %d", col)
	}
	aug[col], aug[piv] = aug[piv], aug[col]
	for r := col + 1; r < n; r++ {
		f := aug[r][col] / aug[col][col]
		for c := col; c <= n; c++ {
			aug[r][c] -= f * aug[col][c]
		}
	}
	return nil
}

// ParseAirfoilFile parses Selig .dat or Lednicer airfoil coordinate files.
func ParseAirfoilFile(r io.Reader) (string, []math3.Vec2, error) {
	sc := bufio.NewScanner(r)
	name := ""
	var pts []math3.Vec2
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if name == "" {
			name = line
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		x, err1 := strconv.ParseFloat(fields[0], 64)
		y, err2 := strconv.ParseFloat(fields[1], 64)
		if err1 == nil && err2 == nil {
			pts = append(pts, math3.Vec2{X: x, Y: y})
		}
	}
	if len(pts) < 3 {
		return name, nil, fmt.Errorf("xsec: airfoil file %q has %d valid points, need >= 3", name, len(pts))
	}
	return name, pts, sc.Err()
}
