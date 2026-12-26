// SPDX-License-Identifier: Apache-2.0

// Package hostbridge adapts pure-Go OpenVSP geometry, parameters, persistence,
// aerodynamic overlays, and multiphysics handoffs to oblikovati.org/api/client.
package hostbridge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"oblikovati.org/api/client"
	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
	"oblikovati.org/openvsp/openvsp/analysis"
	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/math3"
	"oblikovati.org/openvsp/openvsp/mesh"
	"oblikovati.org/openvsp/openvsp/model"
	"oblikovati.org/openvsp/openvsp/vsp3"
)

const (
	// GraphicsPrefix namespaces persistent ClientGraphics overlays owned by OpenVSP.
	GraphicsPrefix = "openvsp.geom."
	// AeroOverlayID is the ClientGraphics group ID for VSPAERO Delta-Cp flood plots.
	AeroOverlayID = "openvsp.aero.cp"
	// AeroLegendID is the ViewportLegend HUD card ID for VSPAERO Delta-Cp plots.
	AeroLegendID = "openvsp.aero.cp.legend"
)

// RenderVehiclePreview pushes tessellated meshes of all built components to the
// host viewport in centimeter database units (ADR-0004, ADR-0007), removing any
// stale OpenVSP geometry groups left over from earlier vehicles or deletions.
//
//	err := hostbridge.RenderVehiclePreview(cli, built, veh.Unit)
func RenderVehiclePreview(c *client.Client, built []*geom.BuiltComponent, unit model.VehicleUnit) error {
	scale := unit.CentimetersPerUnit()
	color := []float32{0.68, 0.76, 0.86, 0.92}
	active := make(map[string]bool, len(built))
	for _, bc := range built {
		coords, indices := flattenBuiltMeshes(bc.Meshes, scale)
		if len(indices) == 0 {
			continue
		}
		cid := GraphicsPrefix + bc.ComponentID
		active[cid] = true
		if _, err := c.Graphics().AddMesh(cid, coords, indices, color); err != nil {
			return fmt.Errorf("hostbridge: render component %q: %w", bc.ComponentID, err)
		}
	}
	pruneStaleGeomGroups(c, active)
	return nil
}

func pruneStaleGeomGroups(c *client.Client, active map[string]bool) {
	list, err := c.Graphics().List()
	if err != nil {
		return
	}
	for _, g := range list.Groups {
		if strings.HasPrefix(g.ClientId, GraphicsPrefix) && !active[g.ClientId] {
			_ = c.Graphics().Delete(g.ClientId)
		}
	}
}

func flattenBuiltMeshes(meshes []*geom.TMesh, scale float64) ([]float64, []int) {
	var coords []float64
	var indices []int
	base := 0
	for _, m := range meshes {
		for _, v := range m.Verts {
			coords = append(coords, v.X*scale, v.Y*scale, v.Z*scale)
		}
		for _, t := range m.Tris {
			indices = append(indices, base+t.A, base+t.B, base+t.C)
		}
		base += len(m.Verts)
	}
	return coords, indices
}

// RenderAeroCpOverlay renders per-panel VSPAERO Delta-Cp values onto the 3D
// viewport using the perceptual obk.coolwarm diverging colormap.
func RenderAeroCpOverlay(c *client.Client, plates []analysis.DegenPlate, deltaCp []float64, unit model.VehicleUnit) error {
	scale := unit.CentimetersPerUnit()
	lo, hi := minMaxSlice(deltaCp)
	coords, colors, indices := buildCpTriBuffers(plates, deltaCp, scale, lo, hi)
	if len(indices) == 0 {
		return nil
	}
	vis := true
	args := wire.SetClientGraphicsArgs{
		ClientId: AeroOverlayID,
		Visible:  &vis,
		Nodes: []wire.GraphicsNode{{
			Id: "cp_surface",
			Primitives: []wire.GraphicsPrimitive{{
				Kind:         string(types.GraphicsTriangles),
				Coordinates:  coords,
				Colors:       colors,
				Indices:      indices,
				ColorBinding: string(types.GraphicsColorPerVertex),
			}},
		}},
	}
	if _, err := c.Graphics().Set(args); err != nil {
		return err
	}
	return setAeroCpLegend(c, lo, hi)
}

func setAeroCpLegend(c *client.Client, lo, hi float64) error {
	vis := true
	spec := wire.ViewportLegendSpec{
		ID:         AeroLegendID,
		ClientID:   AeroOverlayID,
		Title:      "Delta Cp",
		Unit:       "-",
		MapperName: types.ColormapCoolWarm,
		Min:        lo,
		Max:        hi,
		TickCount:  5,
		ShowPeak:   true,
		PeakValue:  &hi,
		MinValue:   &lo,
		Placement:  types.LegendLowerRight,
		Visible:    &vis,
	}
	_, err := c.Graphics().SetLegend(spec)
	return err
}

func buildCpTriBuffers(plates []analysis.DegenPlate, cp []float64, scale, lo, hi float64) ([]float64, []float32, []int) {
	var coords []float64
	var colors []float32
	var indices []int
	idx := 0
	for _, pl := range plates {
		for _, q := range pl.Quads {
			val := 0.0
			if idx < len(cp) {
				val = cp[idx]
			}
			r, g, b := CoolwarmRGB(normalizeScalar(val, lo, hi))
			base := len(coords) / 3
			liftZ := 0.25 * math.Max(q[1].Dist(q[0]), 0.1)
			for _, p := range q {
				coords = append(coords, p.X*scale, p.Y*scale, (p.Z+liftZ)*scale)
				colors = append(colors, r, g, b, 0.95)
			}
			indices = append(indices, base, base+1, base+2, base, base+2, base+3)
			idx++
		}
	}
	return coords, colors, indices
}

// CoolwarmRGB maps t in [0, 1] onto the perceptual blue-white-red diverging ramp.
func CoolwarmRGB(t float64) (float32, float32, float32) {
	t = math.Max(0, math.Min(1, t))
	if t < 0.5 {
		f := t * 2.0
		return float32(0.23 + 0.64*f), float32(0.30 + 0.57*f), float32(0.75 + 0.12*f)
	}
	f := (t - 0.5) * 2.0
	return float32(0.87 - 0.16*f), float32(0.87 - 0.72*f), float32(0.87 - 0.69*f)
}

func minMaxSlice(vals []float64) (float64, float64) {
	if len(vals) == 0 {
		return -1, 1
	}
	lo, hi := vals[0], vals[0]
	for _, v := range vals[1:] {
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}
	if hi-lo < 1e-9 {
		return lo - 1, hi + 1
	}
	return lo, hi
}

func normalizeScalar(v, lo, hi float64) float64 {
	return (v - lo) / math.Max(hi-lo, 1e-9)
}

// SyncPublishedParameters pushes OpenVSP-owned Published Parameters to the host
// CAD parameter table under single-writer precedence (ADR-0007).
func SyncPublishedParameters(c *client.Client, v *model.Vehicle) error {
	plan, err := model.PlanPublishedSync(v, nil)
	if err != nil {
		return err
	}
	for _, rec := range plan.PushToHost {
		expr := fmt.Sprintf("%g %s", rec.Value, v.Unit.String())
		args := wire.ParameterSetArgs{Name: rec.Name, Expression: expr}
		if _, err := c.Parameters().Set(args); err != nil {
			if _, addErr := c.Parameters().Add(args); addErr != nil {
				return fmt.Errorf("hostbridge: sync parameter %q: %w", rec.Name, addErr)
			}
		}
	}
	return nil
}

// PersistVehicleEnvelope stores the canonical openvsp.vehicle.v1 JSON payload
// as a host document attribute inside the active .opd document (ADR-0009).
func PersistVehicleEnvelope(c *client.Client, docID uint64, v *model.Vehicle) error {
	raw, err := vsp3.EncodeEnvelope(v)
	if err != nil {
		return err
	}
	_, err = c.Attributes().Set(docID, "openvsp", vsp3.EnvelopeAttributeKey, types.StringVariant(string(raw)))
	return err
}

// HandoffCalculiX sends a generated CalculiX shell/composite/AeroStruct deck
// to Oblikovati.AddIns.CalculiX over ObkAddInAutomation (ADR-0010).
func HandoffCalculiX(c *client.Client, layout mesh.StructuralLayout, m *geom.TMesh, loads map[int]math3.Vec3) (json.RawMessage, error) {
	var buf bytes.Buffer
	if err := mesh.WriteCalculiXDeck(&buf, layout, m, loads); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]string{
		"name": layout.Name,
		"deck": buf.String(),
	})
	if err != nil {
		return nil, err
	}
	return c.AddIns().CallAutomation("com.oblikovati.calculix", "calculix.importDeck", payload)
}

// HandoffElmer sends a tagged surface mesh to Oblikovati.AddIns.Elmer over
// ObkAddInAutomation (ADR-0010).
func HandoffElmer(c *client.Client, name string, m *geom.TMesh) (json.RawMessage, error) {
	var buf bytes.Buffer
	if err := mesh.WriteGmshMSH(&buf, m); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]string{
		"name": name,
		"msh":  buf.String(),
	})
	if err != nil {
		return nil, err
	}
	return c.AddIns().CallAutomation("com.oblikovati.elmer", "elmer.importMesh", payload)
}
