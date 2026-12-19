// SPDX-License-Identifier: Apache-2.0

// Package xsec implements OpenVSP body and airfoil cross-section curves,
// Kulfan CST fitting, the 8-stage Modify pipeline, nozzle Chevrons, and
// C0/C1/C2 longitudinal Skinning.
package xsec

import (
	"fmt"
	"math"

	"oblikovati.org/openvsp/openvsp/math3"
)

// CurveKind identifies every OpenVSP body and airfoil XSecCurve family.
type CurveKind string

const (
	KindPoint       CurveKind = "Point"
	KindCircle      CurveKind = "Circle"
	KindEllipse     CurveKind = "Ellipse"
	KindSuperEll    CurveKind = "SuperEllipse"
	KindRoundRect   CurveKind = "RoundedRectangle"
	KindGeneralFuse CurveKind = "GeneralFuse"
	KindFourDigit   CurveKind = "FourSeries"
	KindFourMod     CurveKind = "FourDigitMod"
	KindFiveDigit   CurveKind = "FiveDigit"
	KindSixSeries   CurveKind = "SixSeries"
	KindBiconvex    CurveKind = "Biconvex"
	KindWedge       CurveKind = "Wedge"
	KindCST         CurveKind = "CSTAirfoil"
	KindAFFile      CurveKind = "AFFile"
	KindEditCurve   CurveKind = "EditCurve"
)

// Spec holds the parametric definition of an OpenVSP cross-section curve.
type Spec struct {
	Kind       CurveKind
	Width      float64
	Height     float64
	Chord      float64
	ThickChord float64
	Camber     float64
	CamberLoc  float64
	SharpTE    bool
	SuperM     float64
	SuperN     float64
	Radius     float64
	MaxWLoc    float64
	TopStr     float64
	BotStr     float64
	CSTUpper   []float64
	CSTLower   []float64
	FilePoints []math3.Vec2
	Modify     ModifySpec
}

// Sample evaluates the cross-section into n+1 closed 2D loop points (in YZ for
// body sections or XZ for airfoil sections) and applies the Modify pipeline.
//
//	pts, err := spec.Sample(64)
func (s Spec) Sample(n int) ([]math3.Vec2, error) {
	if n < 4 {
		return nil, fmt.Errorf("xsec: sample count %d < 4", n)
	}
	pts, err := s.sampleRaw(n)
	if err != nil {
		return nil, err
	}
	return ApplyModify(pts, s.Modify), nil
}

// IsExactConic reports whether this cross-section has analytic circle/ellipse
// intent suitable for exact rational NURBS promotion (ADR-0005).
func (s Spec) IsExactConic() bool {
	return s.Kind == KindCircle || s.Kind == KindEllipse
}

// ExactNURBS returns a degree-2 exact rational NURBS curve for Circle/Ellipse.
func (s Spec) ExactNURBS() (*math3.NURBSCurve, bool) {
	if s.Kind == KindCircle {
		r := s.Width * 0.5
		if r <= 0 {
			r = s.Height * 0.5
		}
		return math3.ExactRationalEllipse(r, r), true
	}
	if s.Kind == KindEllipse {
		return math3.ExactRationalEllipse(s.Width*0.5, s.Height*0.5), true
	}
	return nil, false
}

func (s Spec) sampleRaw(n int) ([]math3.Vec2, error) {
	switch s.Kind {
	case KindPoint:
		return samplePoint(n), nil
	case KindCircle:
		r := s.Width * 0.5
		return sampleEllipse(r, r, n), nil
	case KindEllipse:
		return sampleEllipse(s.Width*0.5, s.Height*0.5, n), nil
	case KindSuperEll:
		return sampleSuperEllipse(s.Width*0.5, s.Height*0.5, s.SuperM, s.SuperN, n), nil
	case KindRoundRect:
		return sampleRoundedRect(s.Width, s.Height, s.Radius, n), nil
	case KindGeneralFuse:
		return sampleGeneralFuse(s.Width, s.Height, s.MaxWLoc, n), nil
	case KindAFFile, KindEditCurve:
		return resamplePolyline(s.FilePoints, n)
	default:
		return s.sampleAirfoil(n)
	}
}

func samplePoint(n int) []math3.Vec2 {
	return make([]math3.Vec2, n+1)
}

func sampleEllipse(ry, rz float64, n int) []math3.Vec2 {
	pts := make([]math3.Vec2, n+1)
	for i := 0; i <= n; i++ {
		th := 2.0 * math.Pi * float64(i) / float64(n)
		pts[i] = math3.Vec2{X: ry * math.Cos(th), Y: rz * math.Sin(th)}
	}
	return pts
}

func sampleSuperEllipse(ry, rz, m, nn float64, count int) []math3.Vec2 {
	if m <= 0 {
		m = 2
	}
	if nn <= 0 {
		nn = m
	}
	pts := make([]math3.Vec2, count+1)
	for i := 0; i <= count; i++ {
		th := 2.0 * math.Pi * float64(i) / float64(count)
		ct, st := math.Cos(th), math.Sin(th)
		x := ry * signedPow(ct, 2.0/m)
		y := rz * signedPow(st, 2.0/nn)
		pts[i] = math3.Vec2{X: x, Y: y}
	}
	return pts
}

func signedPow(v, exp float64) float64 {
	if v < 0 {
		return -math.Pow(-v, exp)
	}
	return math.Pow(v, exp)
}

func sampleRoundedRect(w, h, r float64, count int) []math3.Vec2 {
	hw, hh := w*0.5, h*0.5
	r = math.Max(0, math.Min(r, math.Min(hw, hh)))
	ix, iy := hw-r, hh-r
	pts := make([]math3.Vec2, count+1)
	for i := 0; i <= count; i++ {
		th := 2.0 * math.Pi * float64(i) / float64(count)
		sx, sy := sign(math.Cos(th)), sign(math.Sin(th))
		pts[i] = math3.Vec2{
			X: sx*ix + r*math.Cos(th),
			Y: sy*iy + r*math.Sin(th),
		}
	}
	return pts
}

func sampleGeneralFuse(w, h, maxWLoc float64, count int) []math3.Vec2 {
	ry, rz := w*0.5, h*0.5
	pts := make([]math3.Vec2, count+1)
	for i := 0; i <= count; i++ {
		th := 2.0 * math.Pi * float64(i) / float64(count)
		x := ry * math.Cos(th)
		y := rz*math.Sin(th) + maxWLoc*rz*(1-math.Abs(math.Sin(th)))
		pts[i] = math3.Vec2{X: x, Y: y}
	}
	return pts
}

func resamplePolyline(src []math3.Vec2, n int) ([]math3.Vec2, error) {
	if len(src) < 2 {
		return nil, fmt.Errorf("xsec: polyline has %d points, need >= 2", len(src))
	}
	pts := make([]math3.Vec2, n+1)
	last := float64(len(src) - 1)
	for i := 0; i <= n; i++ {
		pos := last * float64(i) / float64(n)
		idx := int(math.Floor(pos))
		if idx >= len(src)-1 {
			pts[i] = src[len(src)-1]
			continue
		}
		f := pos - float64(idx)
		pts[i] = src[idx].Scale(1 - f).Add(src[idx+1].Scale(f))
	}
	return pts, nil
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}
