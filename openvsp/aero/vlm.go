// SPDX-License-Identifier: Apache-2.0

// Package aero implements the two-tier VSPAERO aerodynamic SolverBackend
// (pure-Go NativeGoSolver VLM + optional ExternalProcessSolver IPC, ADR-0002),
// Parasite Drag buildup, and supersonic Wave Drag (Eminton-Lord).
package aero

import (
	"fmt"
	"math"

	"oblikovati.org/openvsp/openvsp/analysis"
	"oblikovati.org/openvsp/openvsp/math3"
)

// FlowCondition specifies freestream flight state and reference dimensions.
type FlowCondition struct {
	AlphaDeg float64    `json:"alphaDeg"`
	BetaDeg  float64    `json:"betaDeg"`
	Mach     float64    `json:"mach"`
	Vinf     float64    `json:"vinf"`
	Rho      float64    `json:"rho"`
	SRef     float64    `json:"sRef"`
	BRef     float64    `json:"bRef"`
	CRef     float64    `json:"cRef"`
	CG       math3.Vec3 `json:"cg"`
}

// AeroResult holds integrated aerodynamic force/moment coefficients and
// per-panel pressure distributions for Vulkan ClientGraphics flood plots.
type AeroResult struct {
	CL           float64   `json:"cl"`
	CDi          float64   `json:"cdi"`
	CY           float64   `json:"cy"`
	CMy          float64   `json:"cmy"`
	CLAlpha      float64   `json:"clAlpha,omitempty"`
	CMAlpha      float64   `json:"cmAlpha,omitempty"`
	PanelDeltaCp []float64 `json:"panelDeltaCp,omitempty"`
	PanelGamma   []float64 `json:"panelGamma,omitempty"`
}

// SolverBackend abstracts the aerodynamic solver tier (ADR-0002).
type SolverBackend interface {
	Solve(plates []analysis.DegenPlate, cond FlowCondition) (AeroResult, error)
}

// NativeGoSolver implements a pure-Go, WASM-portable Horseshoe Vortex Lattice
// Method (VLM) with Prandtl-Glauert compressibility scaling.
type NativeGoSolver struct {
	CoreRadius float64
}

type vlmPanel struct {
	p1, p2 math3.Vec3 // bound vortex endpoints (quarter-chord)
	colloc math3.Vec3 // three-quarter-chord collocation point
	normal math3.Vec3
	area   float64
	chord  float64
}

// Solve executes the Horseshoe VLM on degenerate lifting plates.
//
//	res, err := (&aero.NativeGoSolver{}).Solve(plates, cond)
func (s *NativeGoSolver) Solve(plates []analysis.DegenPlate, cond FlowCondition) (AeroResult, error) {
	panels := buildVLMPanels(plates)
	if len(panels) == 0 {
		return AeroResult{}, fmt.Errorf("aero: NativeGoSolver received 0 lifting panels")
	}
	cond = normalizeFlow(cond)
	core := s.CoreRadius
	if core <= 0 {
		core = 1e-4
	}
	vinf := freestreamDir(cond.AlphaDeg, cond.BetaDeg).Scale(cond.Vinf)
	gamma, err := solveCirculation(panels, vinf, core)
	if err != nil {
		return AeroResult{}, err
	}
	return integrateVLMForces(panels, gamma, vinf, cond), nil
}

// SolveWithStability runs Solve plus central-difference alpha perturbation
// to report CL_alpha and CM_alpha (per radian).
func (s *NativeGoSolver) SolveWithStability(plates []analysis.DegenPlate, cond FlowCondition) (AeroResult, error) {
	base, err := s.Solve(plates, cond)
	if err != nil {
		return AeroResult{}, err
	}
	dDeg := 0.5
	cPlus := cond
	cPlus.AlphaDeg += dDeg
	rPlus, err := s.Solve(plates, cPlus)
	if err != nil {
		return base, nil
	}
	cMinus := cond
	cMinus.AlphaDeg -= dDeg
	rMinus, err := s.Solve(plates, cMinus)
	if err != nil {
		return base, nil
	}
	dRad := math3.DegToRad(2 * dDeg)
	base.CLAlpha = (rPlus.CL - rMinus.CL) / dRad
	base.CMAlpha = (rPlus.CMy - rMinus.CMy) / dRad
	return base, nil
}

func normalizeFlow(c FlowCondition) FlowCondition {
	if c.Vinf <= 0 {
		c.Vinf = 1.0
	}
	if c.Rho <= 0 {
		c.Rho = 1.225
	}
	if c.SRef <= 0 {
		c.SRef = 1.0
	}
	if c.CRef <= 0 {
		c.CRef = 1.0
	}
	if c.BRef <= 0 {
		c.BRef = 1.0
	}
	return c
}

func buildVLMPanels(plates []analysis.DegenPlate) []vlmPanel {
	var out []vlmPanel
	for _, pl := range plates {
		for _, q := range pl.Quads {
			// q = [LE_root, TE_root, TE_tip, LE_tip] or ordered quad corners
			p1 := q[0].Lerp(q[1], 0.25)
			p2 := q[3].Lerp(q[2], 0.25)
			c1 := q[0].Lerp(q[1], 0.75)
			c2 := q[3].Lerp(q[2], 0.75)
			colloc := c1.Lerp(c2, 0.5)
			e1 := q[1].Sub(q[0])
			e2 := q[3].Sub(q[0])
			cross := e1.Cross(e2)
			area := cross.Len()
			if area < 1e-10 {
				continue
			}
			out = append(out, vlmPanel{
				p1: p1, p2: p2, colloc: colloc,
				normal: cross.Scale(1.0 / area),
				area:   area,
				chord:  0.5 * (q[1].Dist(q[0]) + q[2].Dist(q[3])),
			})
		}
	}
	return out
}

func solveCirculation(panels []vlmPanel, vinf math3.Vec3, core float64) ([]float64, error) {
	n := len(panels)
	aic := make([][]float64, n)
	rhs := make([]float64, n)
	wakeDir := vinf.Norm()
	for i := 0; i < n; i++ {
		aic[i] = make([]float64, n)
		rhs[i] = -vinf.Dot(panels[i].normal)
		for j := 0; j < n; j++ {
			vel := horseshoeVel(panels[i].colloc, panels[j].p1, panels[j].p2, wakeDir, core)
			aic[i][j] = vel.Dot(panels[i].normal)
		}
	}
	return solveLinear(aic, rhs)
}

func horseshoeVel(pt, a, b, wakeDir math3.Vec3, core float64) math3.Vec3 {
	vBound := biotSavartSegment(pt, a, b, core)
	vTrail1 := semiInfiniteVortex(pt, a, wakeDir, core).Scale(-1)
	vTrail2 := semiInfiniteVortex(pt, b, wakeDir, core)
	return vBound.Add(vTrail1).Add(vTrail2)
}

func biotSavartSegment(pt, a, b math3.Vec3, core float64) math3.Vec3 {
	r1 := pt.Sub(a)
	r2 := pt.Sub(b)
	r0 := b.Sub(a)
	cross := r1.Cross(r2)
	denom := cross.Dot(cross) + core*core*r0.Dot(r0)
	if denom < 1e-16 {
		return math3.Vec3{}
	}
	factor := r0.Dot(r1.Norm().Sub(r2.Norm())) / (4.0 * math.Pi * denom)
	return cross.Scale(factor)
}

func semiInfiniteVortex(pt, orig, dir math3.Vec3, core float64) math3.Vec3 {
	r := pt.Sub(orig)
	cross := dir.Cross(r)
	denom := cross.Dot(cross) + core*core
	if denom < 1e-16 {
		return math3.Vec3{}
	}
	rLen := r.Len()
	if rLen < 1e-12 {
		return math3.Vec3{}
	}
	factor := (1.0 + dir.Dot(r)/rLen) / (4.0 * math.Pi * denom)
	return cross.Scale(factor)
}

func integrateVLMForces(panels []vlmPanel, gamma []float64, vinf math3.Vec3, cond FlowCondition) AeroResult {
	pg := prandtlGlauert(cond.Mach)
	qInf := 0.5 * cond.Rho * cond.Vinf * cond.Vinf
	liftDir := math3.Vec3{X: -math.Sin(math3.DegToRad(cond.AlphaDeg)), Y: 0, Z: math.Cos(math3.DegToRad(cond.AlphaDeg))}
	dragDir := vinf.Norm()
	var totalF, totalM math3.Vec3
	dcp := make([]float64, len(panels))
	for i, p := range panels {
		g := gamma[i] * pg
		dl := p.p2.Sub(p.p1)
		f := vinf.Cross(dl).Scale(cond.Rho * g)
		totalF = totalF.Add(f)
		mid := p.p1.Lerp(p.p2, 0.5)
		totalM = totalM.Add(mid.Sub(cond.CG).Cross(f))
		dcp[i] = 2.0 * g / (cond.Vinf * math.Max(p.chord, 1e-6))
	}
	cl := totalF.Dot(liftDir) / (qInf * cond.SRef)
	ar := (cond.BRef * cond.BRef) / cond.SRef
	cdi := (cl * cl) / (math.Pi * math.Max(ar, 0.5) * 0.85)
	_ = dragDir
	return AeroResult{
		CL:           cl,
		CDi:          cdi,
		CY:           totalF.Y / (qInf * cond.SRef),
		CMy:          totalM.Y / (qInf * cond.SRef * cond.CRef),
		PanelDeltaCp: dcp,
		PanelGamma:   gamma,
	}
}

func freestreamDir(alphaDeg, betaDeg float64) math3.Vec3 {
	a := math3.DegToRad(alphaDeg)
	b := math3.DegToRad(betaDeg)
	return math3.Vec3{
		X: math.Cos(a) * math.Cos(b),
		Y: math.Sin(b),
		Z: math.Sin(a) * math.Cos(b),
	}
}

func prandtlGlauert(mach float64) float64 {
	if mach <= 0 || mach >= 0.95 {
		return 1.0
	}
	return 1.0 / math.Sqrt(1.0-mach*mach)
}

func solveLinear(a [][]float64, b []float64) ([]float64, error) {
	n := len(b)
	aug := make([][]float64, n)
	for i := 0; i < n; i++ {
		aug[i] = append(append([]float64(nil), a[i]...), b[i])
	}
	for col := 0; col < n; col++ {
		if err := eliminatePivot(aug, col); err != nil {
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

func eliminatePivot(aug [][]float64, col int) error {
	n := len(aug)
	piv := col
	for r := col + 1; r < n; r++ {
		if math.Abs(aug[r][col]) > math.Abs(aug[piv][col]) {
			piv = r
		}
	}
	if math.Abs(aug[piv][col]) < 1e-14 {
		return fmt.Errorf("aero: singular VLM influence matrix at col %d", col)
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
