// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"math"

	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/math3"
)

// MassInput specifies density and thin-shell settings for one built component.
type MassInput struct {
	Component      *geom.BuiltComponent
	Density        float64
	ShellEnabled   bool
	ShellThickness float64
}

// MassProperties reports total volume, mass, Center of Gravity, and inertia tensor.
type MassProperties struct {
	Volume float64    `json:"volume"`
	Mass   float64    `json:"mass"`
	CoG    math3.Vec3 `json:"cog"`
	Ixx    float64    `json:"ixx"`
	Iyy    float64    `json:"iyy"`
	Izz    float64    `json:"izz"`
	Ixy    float64    `json:"ixy"`
	Ixz    float64    `json:"ixz"`
	Iyz    float64    `json:"iyz"`
}

// ComputeMassProps computes exact polyhedral volume, mass, CoG, and inertia
// tensor around the Center of Gravity across all inputs.
//
//	mp := analysis.ComputeMassProps(inputs)
func ComputeMassProps(inputs []MassInput) MassProperties {
	var total MassProperties
	var weightedCG math3.Vec3
	for _, in := range inputs {
		accumulateMassInput(&total, &weightedCG, in)
	}
	if total.Mass > 1e-15 {
		total.CoG = weightedCG.Scale(1.0 / total.Mass)
		shiftInertiaToCoG(&total)
	}
	return total
}

func accumulateMassInput(total *MassProperties, weightedCG *math3.Vec3, in MassInput) {
	if in.Component == nil {
		return
	}
	rho := in.Density
	if rho <= 0 {
		rho = 1.0
	}
	for _, m := range in.Component.Meshes {
		mp := meshMassProps(m, rho, in.ShellEnabled, in.ShellThickness)
		total.Volume += mp.Volume
		total.Mass += mp.Mass
		*weightedCG = weightedCG.Add(mp.CoG.Scale(mp.Mass))
		total.Ixx += mp.Ixx
		total.Iyy += mp.Iyy
		total.Izz += mp.Izz
		total.Ixy += mp.Ixy
		total.Ixz += mp.Ixz
		total.Iyz += mp.Iyz
	}
}

func meshMassProps(m *geom.TMesh, rho float64, shell bool, thick float64) MassProperties {
	if shell {
		return shellMassProps(m, rho, thick)
	}
	var mp MassProperties
	var cgSum math3.Vec3
	for _, t := range m.Tris {
		a, b, c := m.Verts[t.A], m.Verts[t.B], m.Verts[t.C]
		vol := a.Dot(b.Cross(c)) / 6.0
		dm := vol * rho
		tetCG := a.Add(b).Add(c).Scale(0.25)
		mp.Volume += vol
		mp.Mass += dm
		cgSum = cgSum.Add(tetCG.Scale(dm))
		addPointInertia(&mp, tetCG, dm)
	}
	mp.Volume = math.Abs(mp.Volume)
	mp.Mass = math.Abs(mp.Mass)
	if mp.Mass > 1e-15 {
		mp.CoG = cgSum.Scale(1.0 / mp.Mass)
	}
	return mp
}

func shellMassProps(m *geom.TMesh, rho, thick float64) MassProperties {
	if thick <= 0 {
		thick = 0.01
	}
	var mp MassProperties
	var cgSum math3.Vec3
	for _, t := range m.Tris {
		a, b, c := m.Verts[t.A], m.Verts[t.B], m.Verts[t.C]
		area := 0.5 * b.Sub(a).Cross(c.Sub(a)).Len()
		vol := area * thick
		dm := vol * rho
		triCG := a.Add(b).Add(c).Scale(1.0 / 3.0)
		mp.Volume += vol
		mp.Mass += dm
		cgSum = cgSum.Add(triCG.Scale(dm))
		addPointInertia(&mp, triCG, dm)
	}
	if mp.Mass > 1e-15 {
		mp.CoG = cgSum.Scale(1.0 / mp.Mass)
	}
	return mp
}

func addPointInertia(mp *MassProperties, p math3.Vec3, dm float64) {
	mp.Ixx += dm * (p.Y*p.Y + p.Z*p.Z)
	mp.Iyy += dm * (p.X*p.X + p.Z*p.Z)
	mp.Izz += dm * (p.X*p.X + p.Y*p.Y)
	mp.Ixy -= dm * p.X * p.Y
	mp.Ixz -= dm * p.X * p.Z
	mp.Iyz -= dm * p.Y * p.Z
}

func shiftInertiaToCoG(mp *MassProperties) {
	c := mp.CoG
	m := mp.Mass
	mp.Ixx = math.Abs(mp.Ixx - m*(c.Y*c.Y+c.Z*c.Z))
	mp.Iyy = math.Abs(mp.Iyy - m*(c.X*c.X+c.Z*c.Z))
	mp.Izz = math.Abs(mp.Izz - m*(c.X*c.X+c.Y*c.Y))
	mp.Ixy += m * c.X * c.Y
	mp.Ixz += m * c.X * c.Z
	mp.Iyz += m * c.Y * c.Z
}
