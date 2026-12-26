// SPDX-License-Identifier: Apache-2.0

// Package geom synthesizes parametric Aerospace Components (Wing, Fuselage,
// Stack, Pod, Ellipsoid, BOR, Cobra, Propeller, Gear, Human, systems, and
// Sub-Surface Zones) into tessellated TMesh and exact NURBS surfaces with
// deterministic AssociativeID lineage (ADR-0004, ADR-0005).
package geom

import (
	"fmt"
	"hash/fnv"
	"math"

	"oblikovati.org/openvsp/openvsp/math3"
)

// Tri is an indexed triangle in a TMesh.
type Tri struct {
	A, B, C int
	Tag     int
}

// TMesh is a triangulated surface representation for conceptual preview,
// CompGeom, Snap-To, and aerodynamic panel generation.
type TMesh struct {
	ComponentID string
	Verts       []math3.Vec3
	Tris        []Tri
}

// Area computes the total surface area of the mesh.
func (m *TMesh) Area() float64 {
	total := 0.0
	for _, t := range m.Tris {
		e1 := m.Verts[t.B].Sub(m.Verts[t.A])
		e2 := m.Verts[t.C].Sub(m.Verts[t.A])
		total += 0.5 * e1.Cross(e2).Len()
	}
	return total
}

// SignedVolume computes the enclosed signed volume via the divergence theorem.
func (m *TMesh) SignedVolume() float64 {
	total := 0.0
	for _, t := range m.Tris {
		a, b, c := m.Verts[t.A], m.Verts[t.B], m.Verts[t.C]
		total += a.Dot(b.Cross(c)) / 6.0
	}
	return math.Abs(total)
}

// BBox computes the axis-aligned bounding box of all vertices.
func (m *TMesh) BBox() math3.BBox {
	var bb math3.BBox
	for _, v := range m.Verts {
		bb.Expand(v)
	}
	return bb
}

// Transform returns a transformed copy of m using matrix xform.
func (m *TMesh) Transform(xform math3.Mat4, flipWinding bool) *TMesh {
	out := &TMesh{
		ComponentID: m.ComponentID,
		Verts:       make([]math3.Vec3, len(m.Verts)),
		Tris:        make([]Tri, len(m.Tris)),
	}
	for i, v := range m.Verts {
		out.Verts[i] = xform.Apply(v)
	}
	for i, t := range m.Tris {
		if flipWinding {
			out.Tris[i] = Tri{A: t.A, B: t.C, C: t.B, Tag: t.Tag}
		} else {
			out.Tris[i] = t
		}
	}
	return out
}

// SubSurfaceZone defines a parametric UV region on a LoftGrid.
type SubSurfaceZone struct {
	ID         string
	Name       string
	Tag        int
	UMin, UMax float64
	WMin, WMax float64
}

// Contains reports whether (u, w) lies inside the Sub-Surface Zone.
func (z SubSurfaceZone) Contains(u, w float64) bool {
	return u >= z.UMin && u <= z.UMax && w >= z.WMin && w <= z.WMax
}

// LoftGrid is a structured (u, w) surface grid of station point rings.
type LoftGrid struct {
	ComponentID string
	Rings       [][]math3.Vec3
	CapStart    bool
	CapEnd      bool
	ExactConic  bool
	Zones       []SubSurfaceZone
}

// EvalUV bilinearly evaluates a surface point at normalized (u, w) in [0, 1]^2.
func (g *LoftGrid) EvalUV(u, w float64) math3.Vec3 {
	nu := len(g.Rings)
	if nu == 0 || len(g.Rings[0]) == 0 {
		return math3.Vec3{}
	}
	nv := len(g.Rings[0])
	u = clamp01(u) * float64(nu-1)
	w = clamp01(w) * float64(nv-1)
	i0 := minIdx(int(math.Floor(u)), nu-2)
	j0 := minIdx(int(math.Floor(w)), nv-2)
	fu := u - float64(i0)
	fw := w - float64(j0)
	p00 := g.Rings[i0][j0].Lerp(g.Rings[i0][j0+1], fw)
	p10 := g.Rings[i0+1][j0].Lerp(g.Rings[i0+1][j0+1], fw)
	return p00.Lerp(p10, fu)
}

// ToTMesh triangulates the LoftGrid with optional end caps and SubSurface tags.
func (g *LoftGrid) ToTMesh() *TMesh {
	m := &TMesh{ComponentID: g.ComponentID}
	nu := len(g.Rings)
	if nu < 2 || len(g.Rings[0]) < 2 {
		return m
	}
	nv := len(g.Rings[0])
	for _, ring := range g.Rings {
		m.Verts = append(m.Verts, ring...)
	}
	g.emitQuads(m, nu, nv)
	if g.CapStart {
		appendCap(m, 0, nv, true)
	}
	if g.CapEnd {
		appendCap(m, (nu-1)*nv, nv, false)
	}
	return m
}

func (g *LoftGrid) emitQuads(m *TMesh, nu, nv int) {
	for i := 0; i < nu-1; i++ {
		uMid := (float64(i) + 0.5) / float64(nu-1)
		for j := 0; j < nv-1; j++ {
			wMid := (float64(j) + 0.5) / float64(nv-1)
			tag := g.zoneTag(uMid, wMid)
			v00 := i*nv + j
			v10 := (i+1)*nv + j
			v11 := v10 + 1
			v01 := v00 + 1
			m.Tris = append(m.Tris,
				Tri{A: v00, B: v10, C: v11, Tag: tag},
				Tri{A: v00, B: v11, C: v01, Tag: tag},
			)
		}
	}
}

func (g *LoftGrid) zoneTag(u, w float64) int {
	for _, z := range g.Zones {
		if z.Contains(u, w) {
			return z.Tag
		}
	}
	return 0
}

func appendCap(m *TMesh, base, nv int, reverse bool) {
	var center math3.Vec3
	for j := 0; j < nv-1; j++ {
		center = center.Add(m.Verts[base+j])
	}
	center = center.Scale(1.0 / float64(nv-1))
	cIdx := len(m.Verts)
	m.Verts = append(m.Verts, center)
	for j := 0; j < nv-1; j++ {
		if reverse {
			m.Tris = append(m.Tris, Tri{A: cIdx, B: base + j + 1, C: base + j})
		} else {
			m.Tris = append(m.Tris, Tri{A: cIdx, B: base + j, C: base + j + 1})
		}
	}
}

// ToNURBS converts the LoftGrid into a clamped NURBS surface.
func (g *LoftGrid) ToNURBS() (*math3.NURBSSurface, error) {
	return math3.LoftSurface(g.Rings, 3, 3)
}

// AssociativeID computes a deterministic 64-bit lineage token from immutable
// OpenVSP component, station, cap, quadrant, and Sub-Surface Zone IDs (ADR-0004).
//
//	id := geom.AssociativeID("W1", "SEC0", "NONE", "Q0", "FLAP1")
func AssociativeID(componentID, stationID, capID, quadrantID, zoneID string) string {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%s|%s|%s|%s|%s", componentID, stationID, capID, quadrantID, zoneID)
	return fmt.Sprintf("vsp_%016x", h.Sum64())
}

// BuiltComponent bundles the synthesized geometry outputs of one Component.
type BuiltComponent struct {
	ComponentID   string
	Name          string
	TypeName      string
	XForm         XFormSpec
	Grid          *LoftGrid
	Surface       *math3.NURBSSurface
	Meshes        []*TMesh
	AssociativeID string
}

func clamp01(v float64) float64 {
	return math.Max(0, math.Min(1, v))
}

func minIdx(a, b int) int {
	if a < 0 {
		return 0
	}
	if a > b {
		return b
	}
	return a
}
