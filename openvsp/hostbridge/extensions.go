// SPDX-License-Identifier: Apache-2.0

package hostbridge

import (
	"oblikovati.org/api/client"
	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
	"oblikovati.org/api/wire/featureargs"
	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/model"
)

// BuildBaseFeatureArgs constructs an associative NonParametricBaseFeature
// payload carrying OpenVSP lineage and driving parameter metadata (v0.171.0).
//
//	args := hostbridge.BuildBaseFeatureArgs(bc, bodyHandle, []string{"WingSpan"})
func BuildBaseFeatureArgs(bc *geom.BuiltComponent, bodyHandle uint64, driving []string) featureargs.NonParametricBaseFeature {
	return featureargs.NonParametricBaseFeature{
		BodyHandle:        bodyHandle,
		OutputType:        "solid",
		Name:              bc.Name,
		ClientID:          "org.oblikovati.openvsp",
		ClientFeatureID:   bc.AssociativeID,
		DrivingParameters: driving,
	}
}

// StitchTransientBodies sews transient B-Rep handles into a single solid or
// sheet quilt using the v0.171.0 brep.stitch contract.
func StitchTransientBodies(c *client.Client, handles []int, tolCm float64, asSurface bool) (wire.BrepHandleResult, error) {
	refs := make([]wire.BrepBodyRef, 0, len(handles))
	for _, h := range handles {
		refs = append(refs, wire.BrepBodyRef{Handle: h})
	}
	return c.TransientBRep().Stitch(wire.BrepStitchArgs{
		Sources:           refs,
		Tolerance:         tolCm,
		MaintainAsSurface: asSurface,
	})
}

// SplitSubSurfaceZones imprints OpenVSP Sub-Surface Zone UV loops onto a
// specific face of a transient B-Rep body while preserving AssociativeIDs (v0.171.0).
func SplitSubSurfaceZones(c *client.Client, handle int, faceKey string, zones []geom.SubSurfaceZone) (wire.BrepSplitFacesResult, error) {
	curves := make([]wire.BrepUVCurve2D, 0, len(zones))
	for _, z := range zones {
		curves = append(curves, wire.BrepUVCurve2D{
			AssociativeID: z.ID,
			Points: [][2]float64{
				{z.UMin, z.WMin}, {z.UMax, z.WMin},
				{z.UMax, z.WMax}, {z.UMin, z.WMax},
				{z.UMin, z.WMin},
			},
		})
	}
	return c.TransientBRep().SplitFaces(wire.BrepSplitFacesArgs{
		Target:                 wire.BrepBodyRef{Handle: handle},
		FaceKeys:               []string{faceKey},
		UVCurves:               curves,
		PreserveAssociativeIDs: true,
	})
}

// BeginViewportUVPick starts an async 3D surface-UV or point-cloud picking
// session (v0.171.0).
func BeginViewportUVPick(c *client.Client, pickID, prompt string) (wire.OKResult, error) {
	return c.Interaction().BeginPick(wire.BeginPickArgs{
		PickID:  pickID,
		Prompt:  prompt,
		Accepts: []string{"face", "pointCloud", "clientGraphics"},
	})
}

// SetViewportClipPlanes updates live viewport clipping planes in cm units.
func SetViewportClipPlanes(c *client.Client, planes []types.SectionPlane, capVisible bool) (wire.ClippingPlanesView, error) {
	return c.View().SetClippingPlanes(wire.SetClippingPlanesArgs{
		Planes:     planes,
		CapVisible: capVisible,
	})
}

// QueryAssemblyMassProperties requests an assembly/thin-shell mass rollup.
func QueryAssemblyMassProperties(c *client.Client, shellThickCm float64, overrides []wire.MassOverride) (wire.MassPropertiesResult, error) {
	return c.Analysis().MassProperties(wire.MassPropertiesArgs{
		IncludeAssembly:  true,
		ShellThicknessCm: shellThickCm,
		Overrides:        overrides,
	})
}

// ExportScopedIGES exports specific bodies to IGES 5.3 via documents.export.
func ExportScopedIGES(c *client.Client, path string, docID uint64, bodyKeys []string, unit model.VehicleUnit) (wire.ExportResponse, error) {
	return c.Documents().Export(wire.ExportRequest{
		Path:     path,
		Format:   string(types.FormatIGES),
		Document: docID,
		BodyKeys: bodyKeys,
		Options:  map[string]string{"unit": unit.String()},
	})
}
