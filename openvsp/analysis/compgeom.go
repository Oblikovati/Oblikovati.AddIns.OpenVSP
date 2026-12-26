// SPDX-License-Identifier: Apache-2.0

// Package analysis implements OpenVSP geometric and clearance analyses:
// CompGeom, PlanarSlice, MassProp, ProjectedArea, DegenGeom, certification
// checks, Snap-To, and Fit Model (Levenberg-Marquardt).
package analysis

import (
	"math"
	"strings"

	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/math3"
)

// CompGeomRow summarizes wetted area and enclosed volume for one component.
type CompGeomRow struct {
	ComponentID string  `json:"componentId"`
	Name        string  `json:"name"`
	TheoArea    float64 `json:"theoArea"`
	WetArea     float64 `json:"wetArea"`
	TheoVol     float64 `json:"theoVol"`
	WetVol      float64 `json:"wetVol"`
}

// CompGeomResult aggregates per-component and total geometric quantities.
type CompGeomResult struct {
	Rows      []CompGeomRow `json:"rows"`
	TotalArea float64       `json:"totalArea"`
	TotalVol  float64       `json:"totalVol"`
	Bounds    math3.BBox    `json:"bounds"`
}

// ComputeCompGeom computes surface area, enclosed volume, and bounding box
// across all built components.
//
//	res := analysis.ComputeCompGeom(built)
func ComputeCompGeom(built []*geom.BuiltComponent) CompGeomResult {
	var res CompGeomResult
	for _, bc := range built {
		area, vol := 0.0, 0.0
		for _, m := range bc.Meshes {
			area += m.Area()
			vol += m.SignedVolume()
			bb := m.BBox()
			if bb.Valid {
				res.Bounds.Expand(bb.Min)
				res.Bounds.Expand(bb.Max)
			}
		}
		res.Rows = append(res.Rows, CompGeomRow{
			ComponentID: bc.ComponentID,
			Name:        bc.Name,
			TheoArea:    area,
			WetArea:     area,
			TheoVol:     vol,
			WetVol:      vol,
		})
		res.TotalArea += area
		res.TotalVol += vol
	}
	return res
}

// SliceStation stores the cross-sectional area at longitudinal coordinate Pos.
type SliceStation struct {
	Pos  float64 `json:"pos"`
	Area float64 `json:"area"`
}

// ComputePlanarSlice samples cross-sectional areas at numSlices planes along X.
func ComputePlanarSlice(built []*geom.BuiltComponent, numSlices int) []SliceStation {
	if numSlices < 2 {
		numSlices = 10
	}
	cg := ComputeCompGeom(built)
	if !cg.Bounds.Valid {
		return nil
	}
	xMin, xMax := cg.Bounds.Min.X, cg.Bounds.Max.X
	out := make([]SliceStation, numSlices)
	for i := 0; i < numSlices; i++ {
		f := float64(i) / float64(numSlices-1)
		x := xMin + f*(xMax-xMin)
		out[i] = SliceStation{Pos: x, Area: sliceAreaAtX(built, x)}
	}
	return out
}

func sliceAreaAtX(built []*geom.BuiltComponent, x float64) float64 {
	total := 0.0
	for _, bc := range built {
		for _, m := range bc.Meshes {
			total += meshSliceAreaX(m, x)
		}
	}
	return math.Abs(total)
}

func meshSliceAreaX(m *geom.TMesh, x float64) float64 {
	area := 0.0
	for _, t := range m.Tris {
		p0, p1, ok := triIntersectPlaneX(m.Verts[t.A], m.Verts[t.B], m.Verts[t.C], x)
		if !ok {
			continue
		}
		area += 0.5 * (p0.Y*p1.Z - p1.Y*p0.Z)
	}
	return area
}

func triIntersectPlaneX(a, b, c math3.Vec3, x float64) (math3.Vec3, math3.Vec3, bool) {
	pts := make([]math3.Vec3, 0, 2)
	edges := [3][2]math3.Vec3{{a, b}, {b, c}, {c, a}}
	for _, e := range edges {
		d0, d1 := e[0].X-x, e[1].X-x
		if (d0 <= 0 && d1 > 0) || (d1 <= 0 && d0 > 0) {
			t := d0 / (d0 - d1)
			pts = append(pts, e[0].Lerp(e[1], t))
		}
	}
	if len(pts) < 2 {
		return math3.Vec3{}, math3.Vec3{}, false
	}
	return pts[0], pts[1], true
}

// ComputeProjectedArea estimates the projected silhouette area of all meshes
// onto the XY (dir=Z), XZ (dir=Y), or YZ (dir=X) plane via grid union.
func ComputeProjectedArea(built []*geom.BuiltComponent, axis int, gridN int) float64 {
	if gridN < 16 {
		gridN = 64
	}
	uMin, uMax, vMin, vMax, ok := projectedBounds(built, axis)
	if !ok || uMax <= uMin || vMax <= vMin {
		return 0
	}
	du := (uMax - uMin) / float64(gridN)
	dv := (vMax - vMin) / float64(gridN)
	cells := make([]bool, gridN*gridN)
	for _, bc := range built {
		for _, m := range bc.Meshes {
			rasterizeMesh2D(m, axis, uMin, vMin, du, dv, gridN, cells)
		}
	}
	hits := 0
	for _, c := range cells {
		if c {
			hits++
		}
	}
	return float64(hits) * du * dv
}

func projectedBounds(built []*geom.BuiltComponent, axis int) (float64, float64, float64, float64, bool) {
	cg := ComputeCompGeom(built)
	if !cg.Bounds.Valid {
		return 0, 0, 0, 0, false
	}
	p0 := projectPoint(cg.Bounds.Min, axis)
	p1 := projectPoint(cg.Bounds.Max, axis)
	return p0.X, p1.X, p0.Y, p1.Y, true
}

func projectPoint(p math3.Vec3, axis int) math3.Vec2 {
	switch axis {
	case 0: // YZ plane (along X)
		return math3.Vec2{X: p.Y, Y: p.Z}
	case 1: // XZ plane (along Y)
		return math3.Vec2{X: p.X, Y: p.Z}
	default: // XY plane (along Z)
		return math3.Vec2{X: p.X, Y: p.Y}
	}
}

func rasterizeMesh2D(m *geom.TMesh, axis int, u0, v0, du, dv float64, n int, cells []bool) {
	for _, t := range m.Tris {
		a := projectPoint(m.Verts[t.A], axis)
		b := projectPoint(m.Verts[t.B], axis)
		c := projectPoint(m.Verts[t.C], axis)
		rasterizeTri2D(a, b, c, u0, v0, du, dv, n, cells)
	}
}

func rasterizeTri2D(a, b, c math3.Vec2, u0, v0, du, dv float64, n int, cells []bool) {
	iMin := clampNonNeg(int(math.Floor((min3(a.X, b.X, c.X)-u0)/du)), n-1)
	iMax := clampNonNeg(int(math.Floor((max3(a.X, b.X, c.X)-u0)/du)), n-1)
	jMin := clampNonNeg(int(math.Floor((min3(a.Y, b.Y, c.Y)-v0)/dv)), n-1)
	jMax := clampNonNeg(int(math.Floor((max3(a.Y, b.Y, c.Y)-v0)/dv)), n-1)
	for j := jMin; j <= jMax; j++ {
		py := v0 + (float64(j)+0.5)*dv
		for i := iMin; i <= iMax; i++ {
			px := u0 + (float64(i)+0.5)*du
			if pointInTri2D(math3.Vec2{X: px, Y: py}, a, b, c) {
				cells[j*n+i] = true
			}
		}
	}
}

func pointInTri2D(p, a, b, c math3.Vec2) bool {
	d1 := cross2(p, a, b)
	d2 := cross2(p, b, c)
	d3 := cross2(p, c, a)
	hasNeg := d1 < 0 || d2 < 0 || d3 < 0
	hasPos := d1 > 0 || d2 > 0 || d3 > 0
	return !hasNeg || !hasPos
}

func cross2(p1, p2, p3 math3.Vec2) float64 {
	return (p1.X-p3.X)*(p2.Y-p3.Y) - (p2.X-p3.X)*(p1.Y-p3.Y)
}

// DegenPlate represents a degenerate camber-surface lifting plate for VSPAERO.
type DegenPlate struct {
	ComponentID string
	Quads       [][4]math3.Vec3
	Normals     []math3.Vec3
}

// BuildDegenGeom extracts transformed, symmetric degenerate camber plates from
// built lifting components (preferring Wing components for VLM stability).
func BuildDegenGeom(built []*geom.BuiltComponent) []DegenPlate {
	targets := selectLiftingComponents(built)
	var plates []DegenPlate
	for _, bc := range targets {
		if bc.Grid == nil || len(bc.Grid.Rings) < 2 {
			continue
		}
		plate := extractCamberPlate(bc)
		if len(plate.Quads) > 0 {
			plates = append(plates, plate)
		}
	}
	return plates
}

func selectLiftingComponents(built []*geom.BuiltComponent) []*geom.BuiltComponent {
	var wings []*geom.BuiltComponent
	for _, bc := range built {
		if strings.EqualFold(bc.TypeName, "wing") {
			wings = append(wings, bc)
		}
	}
	if len(wings) > 0 {
		return wings
	}
	return built
}

func extractCamberPlate(bc *geom.BuiltComponent) DegenPlate {
	g := bc.Grid
	nu := len(g.Rings)
	xf := bc.XForm.Matrix()
	plate := DegenPlate{ComponentID: bc.ComponentID}
	const nSpan, nChord = 8, 4
	for i := 0; i < nu-1; i++ {
		le0, te0 := ringLETE(g.Rings[i], xf)
		le1, te1 := ringLETE(g.Rings[i+1], xf)
		appendSubdividedQuads(&plate, le0, te0, le1, te1, nSpan, nChord)
		if bc.XForm.Symmetry.PlanarXZ {
			appendSubdividedQuads(&plate, mirrorY(le1), mirrorY(te1), mirrorY(le0), mirrorY(te0), nSpan, nChord)
		}
	}
	return plate
}

func ringLETE(ring []math3.Vec3, xf math3.Mat4) (math3.Vec3, math3.Vec3) {
	le, te := ring[0], ring[0]
	for _, p := range ring[1:] {
		if p.X < le.X {
			le = p
		}
		if p.X > te.X {
			te = p
		}
	}
	return xf.Apply(le), xf.Apply(te)
}

func mirrorY(p math3.Vec3) math3.Vec3 {
	return math3.Vec3{X: p.X, Y: -p.Y, Z: p.Z}
}

func appendSubdividedQuads(plate *DegenPlate, le0, te0, le1, te1 math3.Vec3, nSpan, nChord int) {
	for s := 0; s < nSpan; s++ {
		s0, s1 := float64(s)/float64(nSpan), float64(s+1)/float64(nSpan)
		aLE, aTE := le0.Lerp(le1, s0), te0.Lerp(te1, s0)
		bLE, bTE := le0.Lerp(le1, s1), te0.Lerp(te1, s1)
		for c := 0; c < nChord; c++ {
			c0, c1 := float64(c)/float64(nChord), float64(c+1)/float64(nChord)
			q := [4]math3.Vec3{aLE.Lerp(aTE, c0), aLE.Lerp(aTE, c1), bLE.Lerp(bTE, c1), bLE.Lerp(bTE, c0)}
			n := q[1].Sub(q[0]).Cross(q[3].Sub(q[0])).Norm()
			plate.Quads = append(plate.Quads, q)
			plate.Normals = append(plate.Normals, n)
		}
	}
}

func min3(a, b, c float64) float64 { return math.Min(a, math.Min(b, c)) }
func max3(a, b, c float64) float64 { return math.Max(a, math.Max(b, c)) }
func clampNonNeg(v, hi int) int {
	if v < 0 {
		return 0
	}
	if v > hi {
		return hi
	}
	return v
}
