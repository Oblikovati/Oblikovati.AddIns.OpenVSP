// SPDX-License-Identifier: Apache-2.0

package geom

import (
	"math"

	"oblikovati.org/openvsp/openvsp/math3"
	"oblikovati.org/openvsp/openvsp/xsec"
)

// WingSection defines one trapezoidal wing panel between root and tip stations.
type WingSection struct {
	Span        float64
	RootChord   float64
	TipChord    float64
	SweepDeg    float64
	SweepLoc    float64
	DihedralDeg float64
	TwistDeg    float64
	RootAirfoil xsec.Spec
	TipAirfoil  xsec.Spec
}

// WingSpec defines a multi-section parametric Wing component.
type WingSpec struct {
	ID       string
	Sections []WingSection
	TessW    int
	Zones    []SubSurfaceZone
}

// BuildWing synthesizes a multi-section Wing LoftGrid with root and tip caps.
//
//	grid, err := geom.BuildWing(spec)
func BuildWing(spec WingSpec) (*LoftGrid, error) {
	tessW := maxInt(spec.TessW, 32)
	sections := spec.Sections
	if len(sections) == 0 {
		sections = []WingSection{defaultWingSection()}
	}
	rings, err := buildWingRings(sections, tessW)
	if err != nil {
		return nil, err
	}
	return &LoftGrid{
		ComponentID: spec.ID,
		Rings:       rings,
		CapStart:    true,
		CapEnd:      true,
		Zones:       spec.Zones,
	}, nil
}

func buildWingRings(sections []WingSection, tessW int) ([][]math3.Vec3, error) {
	var rings [][]math3.Vec3
	origin := math3.Vec3{}
	for idx, sec := range sections {
		if idx == 0 {
			rRing, err := sampleAirfoilRing(sec.RootAirfoil, sec.RootChord, origin, 0, tessW)
			if err != nil {
				return nil, err
			}
			rings = append(rings, rRing)
		}
		origin = advanceWingStation(origin, sec)
		tRing, err := sampleAirfoilRing(sec.TipAirfoil, sec.TipChord, origin, sec.TwistDeg, tessW)
		if err != nil {
			return nil, err
		}
		rings = append(rings, tRing)
	}
	return rings, nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func defaultWingSection() WingSection {
	af := xsec.Spec{Kind: xsec.KindFourDigit, ThickChord: 0.12}
	return WingSection{
		Span:        5.0,
		RootChord:   2.0,
		TipChord:    1.0,
		SweepDeg:    15.0,
		SweepLoc:    0.25,
		DihedralDeg: 3.0,
		RootAirfoil: af,
		TipAirfoil:  af,
	}
}

func advanceWingStation(orig math3.Vec3, sec WingSection) math3.Vec3 {
	dy := sec.Span * math.Cos(math3.DegToRad(sec.DihedralDeg))
	dz := sec.Span * math.Sin(math3.DegToRad(sec.DihedralDeg))
	dxSweep := sec.Span * math.Tan(math3.DegToRad(sec.SweepDeg))
	dxChord := sec.SweepLoc * (sec.RootChord - sec.TipChord)
	return math3.Vec3{
		X: orig.X + dxSweep + dxChord,
		Y: orig.Y + dy,
		Z: orig.Z + dz,
	}
}

func sampleAirfoilRing(af xsec.Spec, chord float64, orig math3.Vec3, twistDeg float64, tessW int) ([]math3.Vec3, error) {
	af.Chord = chord
	if af.Kind == "" {
		af.Kind = xsec.KindFourDigit
	}
	pts, err := af.Sample(tessW)
	if err != nil {
		return nil, err
	}
	rad := math3.DegToRad(-twistDeg)
	ct, st := math.Cos(rad), math.Sin(rad)
	ring := make([]math3.Vec3, len(pts))
	for i, p := range pts {
		rx := p.X*ct - p.Y*st
		rz := p.X*st + p.Y*ct
		ring[i] = math3.Vec3{X: orig.X + rx, Y: orig.Y, Z: orig.Z + rz}
	}
	return ring, nil
}

// PropSpec defines a parametric Propeller blade loft with N-blade symmetry.
type PropSpec struct {
	ID        string
	Diameter  float64
	NumBlades int
	RootFrac  float64
	ChordFrac float64
	Beta34Deg float64
	TessU     int
	TessW     int
}

// BuildPropeller synthesizes a twisted propeller blade LoftGrid.
func BuildPropeller(spec PropSpec) (*LoftGrid, error) {
	spec = normalizePropSpec(spec)
	radius := spec.Diameter * 0.5
	af := xsec.Spec{Kind: xsec.KindFourDigit, ThickChord: 0.12, Camber: 0.02, CamberLoc: 0.4}
	rings := make([][]math3.Vec3, spec.TessU+1)
	for i := 0; i <= spec.TessU; i++ {
		f := float64(i) / float64(spec.TessU)
		rFrac := spec.RootFrac + f*(1.0-spec.RootFrac)
		t := 2*f - 1
		chord := radius * spec.ChordFrac * (1.0 - 0.35*t*t)
		pitchDeg := spec.Beta34Deg * (0.75 / rFrac)
		ring, err := sampleAirfoilRing(af, chord, math3.Vec3{Y: rFrac * radius}, pitchDeg, spec.TessW)
		if err != nil {
			return nil, err
		}
		rings[i] = ring
	}
	return &LoftGrid{ComponentID: spec.ID, Rings: rings, CapStart: true, CapEnd: true}, nil
}

func normalizePropSpec(s PropSpec) PropSpec {
	if s.Diameter <= 0 {
		s.Diameter = 2.0
	}
	if s.RootFrac <= 0 {
		s.RootFrac = 0.15
	}
	if s.ChordFrac <= 0 {
		s.ChordFrac = 0.12
	}
	s.TessU = maxInt(s.TessU, 8)
	s.TessW = maxInt(s.TessW, 24)
	return s
}
