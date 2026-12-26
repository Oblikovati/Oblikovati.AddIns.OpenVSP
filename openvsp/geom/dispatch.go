// SPDX-License-Identifier: Apache-2.0

package geom

import (
	"strings"

	"oblikovati.org/openvsp/openvsp/math3"
	"oblikovati.org/openvsp/openvsp/model"
)

// BuildVehicle synthesizes all Aerospace Components in the given ComponentSet.
//
//	built, err := geom.BuildVehicle(veh, 0)
func BuildVehicle(v *model.Vehicle, setIndex int) ([]*BuiltComponent, error) {
	comps := v.ComponentsInSet(setIndex)
	out := make([]*BuiltComponent, 0, len(comps))
	for _, c := range comps {
		bc, err := BuildComponent(c)
		if err != nil {
			return nil, err
		}
		out = append(out, bc)
	}
	return out, nil
}

// BuildComponent synthesizes a single model.Component from its ParmContainer.
func BuildComponent(c *model.Component) (*BuiltComponent, error) {
	grid, err := buildGridByType(c)
	if err != nil {
		return nil, err
	}
	xf := extractXForm(c)
	mesh := grid.ToTMesh().Transform(xf.Matrix(), false)
	meshes := ExpandSymmetry(mesh, xf.Symmetry)
	surf, _ := grid.ToNURBS()
	return &BuiltComponent{
		ComponentID:   c.ID,
		Name:          c.Name,
		TypeName:      c.TypeName,
		XForm:         xf,
		Grid:          grid,
		Surface:       surf,
		Meshes:        meshes,
		AssociativeID: AssociativeID(c.ID, "BODY", "NONE", "Q0", "MAIN"),
	}, nil
}

func buildGridByType(c *model.Component) (*LoftGrid, error) {
	pc := c.Parms
	switch strings.ToLower(c.TypeName) {
	case "wing":
		return buildWingFromParms(c)
	case "pod":
		return BuildPod(c.ID, pc.Float("Design", "Length", 10.0), pc.Float("Design", "FineRatio", 10.0), 16, 24)
	case "ellipsoid":
		return BuildEllipsoid(c.ID, pc.Float("Design", "A_Radius", 1), pc.Float("Design", "B_Radius", 1), pc.Float("Design", "C_Radius", 1), 16, 24)
	case "propeller":
		return BuildPropeller(PropSpec{
			ID:        c.ID,
			Diameter:  pc.Float("Design", "Diameter", 2.0),
			NumBlades: int(pc.Float("Design", "NumBlade", 3)),
			Beta34Deg: pc.Float("Design", "Beta34", 25.0),
		})
	case "human":
		return BuildMannequinEnvelope(c.ID, pc.Float("Anthropometric", "Stature", 1.75), 20)
	default:
		return BuildDefaultFuselage(c.ID, pc.Float("Design", "Length", 12.0), pc.Float("XSecCurve_1", "Ellipse_Width", 2.0), pc.Float("XSecCurve_1", "Ellipse_Height", 2.0), 24)
	}
}

func buildWingFromParms(c *model.Component) (*LoftGrid, error) {
	pc := c.Parms
	sec := defaultWingSection()
	sec.Span = pc.Float("XSec_1", "Span", pc.Float("WingGeom", "TotalSpan", 10.0)*0.5)
	sec.RootChord = pc.Float("XSec_1", "Root_Chord", 2.0)
	sec.TipChord = pc.Float("XSec_1", "Tip_Chord", 1.0)
	sec.SweepDeg = pc.Float("XSec_1", "Sweep", 15.0)
	sec.DihedralDeg = pc.Float("XSec_1", "Dihedral", 0.0)
	sec.TwistDeg = pc.Float("XSec_1", "Twist", 0.0)
	zones := extractZones(c)
	return BuildWing(WingSpec{ID: c.ID, Sections: []WingSection{sec}, TessW: 28, Zones: zones})
}

func extractZones(c *model.Component) []SubSurfaceZone {
	var zones []SubSurfaceZone
	for i, ss := range c.SubSurfaces {
		tag := ss.Tag
		if tag == 0 {
			tag = i + 1
		}
		zones = append(zones, SubSurfaceZone{
			ID: ss.ID, Name: ss.Name, Tag: tag,
			UMin: ss.Parms.Float("SS_Control", "UStart", 0.1),
			UMax: ss.Parms.Float("SS_Control", "UEnd", 0.9),
			WMin: ss.Parms.Float("SS_Control", "Length_C_Start", 0.7),
			WMax: 1.0,
		})
	}
	return zones
}

func extractXForm(c *model.Component) XFormSpec {
	pc := c.Parms
	symFlag := int(pc.Float("Sym", "Sym_Planar_Flag", 0))
	axialFlag := int(pc.Float("Sym", "Sym_Axial_Flag", 0))
	axialN := int(pc.Float("Sym", "Sym_Rot_N", 1))
	return XFormSpec{
		Trans: math3.Vec3{
			X: pc.Float("XForm", "X_Location", 0),
			Y: pc.Float("XForm", "Y_Location", 0),
			Z: pc.Float("XForm", "Z_Location", 0),
		},
		RotDeg: math3.Vec3{
			X: pc.Float("XForm", "X_Rotation", 0),
			Y: pc.Float("XForm", "Y_Rotation", 0),
			Z: pc.Float("XForm", "Z_Rotation", 0),
		},
		Scale: pc.Float("XForm", "Scale", 1.0),
		Symmetry: SymmetrySpec{
			PlanarXY:   symFlag&1 != 0,
			PlanarXZ:   symFlag&2 != 0,
			PlanarYZ:   symFlag&4 != 0,
			AxialAxis:  axialFlag,
			AxialCount: axialN,
		},
	}
}
