// SPDX-License-Identifier: Apache-2.0

// Package mesh implements the pure-Go Apache-2.0 surface remesher (CFDMesh /
// FeaMesh, ADR-0008), internal Structural Layout & Classical Laminate Theory
// (FeaStructure), and CalculiX/Elmer deck generators (ADR-0010).
package mesh

import (
	"math"

	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/math3"
)

// SizingSource defines a local point/sphere refinement source for CFDMesh/FeaMesh.
type SizingSource struct {
	Center    math3.Vec3
	Radius    float64
	TargetLen float64
}

// SizingField controls target edge lengths during pure-Go surface remeshing.
type SizingField struct {
	MinEdgeLen float64
	MaxEdgeLen float64
	Sources    []SizingSource
}

// TargetLength evaluates the desired mesh edge length at 3D point p.
func (f SizingField) TargetLength(p math3.Vec3) float64 {
	target := f.MaxEdgeLen
	if target <= 0 {
		target = 1.0
	}
	for _, s := range f.Sources {
		if s.TargetLen <= 0 || s.Radius <= 0 {
			continue
		}
		d := p.Dist(s.Center)
		if d < s.Radius {
			target = math.Min(target, s.TargetLen)
		}
	}
	if f.MinEdgeLen > 0 {
		target = math.Max(target, f.MinEdgeLen)
	}
	return target
}

// RemeshSurface refines long triangles via midpoint subdivision and applies
// tangential Laplacian smoothing so edges satisfy SizingField (ADR-0008).
//
//	out := mesh.RemeshSurface(in, field, 2)
func RemeshSurface(in *geom.TMesh, field SizingField, passes int) *geom.TMesh {
	if in == nil || len(in.Tris) == 0 {
		return &geom.TMesh{}
	}
	curr := cloneTMesh(in)
	if passes < 1 {
		passes = 1
	}
	for p := 0; p < passes; p++ {
		curr = splitLongTriangles(curr, field)
		smoothVertices(curr, 0.2)
	}
	return curr
}

func cloneTMesh(in *geom.TMesh) *geom.TMesh {
	return &geom.TMesh{
		ComponentID: in.ComponentID,
		Verts:       append([]math3.Vec3(nil), in.Verts...),
		Tris:        append([]geom.Tri(nil), in.Tris...),
	}
}

func splitLongTriangles(m *geom.TMesh, field SizingField) *geom.TMesh {
	out := &geom.TMesh{
		ComponentID: m.ComponentID,
		Verts:       append([]math3.Vec3(nil), m.Verts...),
	}
	midCache := make(map[[2]int]int)
	for _, t := range m.Tris {
		if !triNeedsSplit(out.Verts, t, field) {
			out.Tris = append(out.Tris, t)
			continue
		}
		ab := midpointIndex(out, midCache, t.A, t.B)
		bc := midpointIndex(out, midCache, t.B, t.C)
		ca := midpointIndex(out, midCache, t.C, t.A)
		out.Tris = append(out.Tris,
			geom.Tri{A: t.A, B: ab, C: ca, Tag: t.Tag},
			geom.Tri{A: ab, B: t.B, C: bc, Tag: t.Tag},
			geom.Tri{A: ca, B: bc, C: t.C, Tag: t.Tag},
			geom.Tri{A: ab, B: bc, C: ca, Tag: t.Tag},
		)
	}
	return out
}

func triNeedsSplit(verts []math3.Vec3, t geom.Tri, field SizingField) bool {
	a, b, c := verts[t.A], verts[t.B], verts[t.C]
	cent := a.Add(b).Add(c).Scale(1.0 / 3.0)
	maxL := field.TargetLength(cent) * 1.35
	return a.Dist(b) > maxL || b.Dist(c) > maxL || c.Dist(a) > maxL
}

func midpointIndex(m *geom.TMesh, cache map[[2]int]int, i, j int) int {
	key := [2]int{i, j}
	if i > j {
		key = [2]int{j, i}
	}
	if idx, ok := cache[key]; ok {
		return idx
	}
	idx := len(m.Verts)
	m.Verts = append(m.Verts, m.Verts[i].Lerp(m.Verts[j], 0.5))
	cache[key] = idx
	return idx
}

func smoothVertices(m *geom.TMesh, weight float64) {
	n := len(m.Verts)
	sums := make([]math3.Vec3, n)
	counts := make([]int, n)
	for _, t := range m.Tris {
		addNeighbor(sums, counts, t.A, m.Verts[t.B], m.Verts[t.C])
		addNeighbor(sums, counts, t.B, m.Verts[t.C], m.Verts[t.A])
		addNeighbor(sums, counts, t.C, m.Verts[t.A], m.Verts[t.B])
	}
	for i := range m.Verts {
		if counts[i] == 0 {
			continue
		}
		avg := sums[i].Scale(1.0 / float64(counts[i]))
		m.Verts[i] = m.Verts[i].Lerp(avg, weight)
	}
}

func addNeighbor(sums []math3.Vec3, counts []int, idx int, p1, p2 math3.Vec3) {
	sums[idx] = sums[idx].Add(p1).Add(p2)
	counts[idx] += 2
}
