// SPDX-License-Identifier: Apache-2.0

package aero

import (
	"math"

	"oblikovati.org/openvsp/openvsp/analysis"
)

// ParasiteComponent specifies one wetted component in a Parasite Drag buildup.
type ParasiteComponent struct {
	Name          string  `json:"name"`
	Swet          float64 `json:"swet"`
	RefLength     float64 `json:"refLength"`
	ThickOrFine   float64 `json:"thickOrFine"` // t/c for wings, FR for bodies
	IsBody        bool    `json:"isBody"`
	PercLaminar   float64 `json:"percLaminar"` // 0..1
	QInterference float64 `json:"qInterference"`
}

// ParasiteDragResult summarizes component and total zero-lift parasite drag.
type ParasiteDragResult struct {
	TotalF   float64   `json:"totalF"`
	TotalCD0 float64   `json:"totalCd0"`
	CompCD0  []float64 `json:"compCd0"`
}

// ComputeParasiteDrag computes flat-plate skin friction Cf, form factor FF,
// interference Q, and total CD0 referenced to sRef.
//
//	res := aero.ComputeParasiteDrag(comps, sRef, vinf, nu, mach)
func ComputeParasiteDrag(comps []ParasiteComponent, sRef, vinf, nu, mach float64) ParasiteDragResult {
	if sRef <= 0 {
		sRef = 1.0
	}
	if nu <= 0 {
		nu = 1.46e-5
	}
	var res ParasiteDragResult
	for _, c := range comps {
		re := math.Max(1e3, vinf*math.Max(c.RefLength, 1e-3)/nu)
		cf := blendedCf(re, mach, c.PercLaminar)
		ff := formFactor(c.ThickOrFine, c.IsBody)
		q := c.QInterference
		if q <= 0 {
			q = 1.0
		}
		f := cf * ff * q * c.Swet
		res.TotalF += f
		res.CompCD0 = append(res.CompCD0, f/sRef)
	}
	res.TotalCD0 = res.TotalF / sRef
	return res
}

func blendedCf(re, mach, percLam float64) float64 {
	cfLam := 1.328 / math.Sqrt(re)
	logRe := math.Log10(re)
	cfTurb := 0.455 / (math.Pow(logRe, 2.58) * math.Pow(1.0+0.144*mach*mach, 0.65))
	lam := math.Max(0, math.Min(1, percLam))
	return lam*cfLam + (1.0-lam)*cfTurb
}

func formFactor(param float64, isBody bool) float64 {
	if isBody {
		fr := math.Max(param, 1.5)
		return 1.0 + 60.0/(fr*fr*fr) + fr/400.0
	}
	tc := math.Max(param, 0.01)
	return 1.0 + 2.0*tc + 100.0*tc*tc*tc*tc
}

// WaveDragResult holds the supersonic Eminton-Lord wave drag estimate.
type WaveDragResult struct {
	CDWave     float64 `json:"cdWave"`
	DoverQ     float64 `json:"dOverQ"`
	MaxArea    float64 `json:"maxArea"`
	BodyLength float64 `json:"bodyLength"`
}

// ComputeWaveDrag evaluates supersonic wave drag D/q and CD_wave from an
// axial cross-sectional area distribution S(x) via discrete Eminton-Lord /
// von Karman slender-body integration.
//
//	wd := aero.ComputeWaveDrag(slices, sRef)
func ComputeWaveDrag(slices []analysis.SliceStation, sRef float64) WaveDragResult {
	n := len(slices)
	if n < 3 || sRef <= 0 {
		return WaveDragResult{}
	}
	length := slices[n-1].Pos - slices[0].Pos
	if length <= 1e-9 {
		return WaveDragResult{}
	}
	maxA := 0.0
	sp := make([]float64, n)
	for i := 0; i < n; i++ {
		if slices[i].Area > maxA {
			maxA = slices[i].Area
		}
		sp[i] = areaDerivative(slices, i)
	}
	dq := integrateWaveDrag(slices, sp)
	return WaveDragResult{
		CDWave:     dq / sRef,
		DoverQ:     dq,
		MaxArea:    maxA,
		BodyLength: length,
	}
}

func areaDerivative(s []analysis.SliceStation, i int) float64 {
	n := len(s)
	if i == 0 {
		return (s[1].Area - s[0].Area) / math.Max(s[1].Pos-s[0].Pos, 1e-9)
	}
	if i == n-1 {
		return (s[n-1].Area - s[n-2].Area) / math.Max(s[n-1].Pos-s[n-2].Pos, 1e-9)
	}
	return (s[i+1].Area - s[i-1].Area) / math.Max(s[i+1].Pos-s[i-1].Pos, 1e-9)
}

func integrateWaveDrag(s []analysis.SliceStation, sp []float64) float64 {
	n := len(s)
	sum := 0.0
	for i := 1; i < n-1; i++ {
		dxi := 0.5 * (s[i+1].Pos - s[i-1].Pos)
		sppI := (sp[i+1] - sp[i-1]) / math.Max(s[i+1].Pos-s[i-1].Pos, 1e-9)
		for j := 1; j < n-1; j++ {
			if i == j {
				continue
			}
			dxj := 0.5 * (s[j+1].Pos - s[j-1].Pos)
			sppJ := (sp[j+1] - sp[j-1]) / math.Max(s[j+1].Pos-s[j-1].Pos, 1e-9)
			dist := math.Abs(s[i].Pos - s[j].Pos)
			if dist > 1e-9 {
				sum -= sppI * sppJ * math.Log(dist) * dxi * dxj
			}
		}
	}
	return math.Max(0, sum/(2.0*math.Pi))
}
