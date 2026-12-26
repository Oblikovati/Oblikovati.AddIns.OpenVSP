// SPDX-License-Identifier: Apache-2.0

package hostbridge_test

import (
	"testing"

	"oblikovati.org/api/client"
	"oblikovati.org/api/wire"
	"oblikovati.org/openvsp/openvsp/analysis"
	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/hostbridge"
	"oblikovati.org/openvsp/openvsp/mesh"
	"oblikovati.org/openvsp/openvsp/model"
)

type fakeBridgeCaller struct {
	methods []string
}

func (f *fakeBridgeCaller) Call(method string, _ []byte) ([]byte, error) {
	f.methods = append(f.methods, method)
	if method == wire.MethodClientGraphicsList {
		return []byte(`{"groups":[{"clientId":"openvsp.geom.STALE_1"}]}`), nil
	}
	return []byte(`{"ok":true,"result":{}}`), nil
}

func TestHostBridgeRenderSyncPersistAndHandoff(t *testing.T) {
	fake := &fakeBridgeCaller{}
	cli := client.New(fake)

	veh := model.NewVehicle("V1", "DemoJet", model.UnitM)
	wing := &model.Component{ID: "W1", Name: "Wing", TypeName: "Wing", Parms: model.NewParmContainer("W1", "Wing")}
	p := model.NewDoubleParm("P1", "W1", "XSec_1", "Span", 10.0, 0.1, 100)
	p.Published = true
	p.HostName = "WingSpan"
	wing.Parms.Add(p)
	veh.AddComponent(wing)

	built, err := geom.BuildVehicle(veh, 0)
	if err != nil {
		t.Fatalf("BuildVehicle: %v", err)
	}
	if err := hostbridge.RenderVehiclePreview(cli, built, veh.Unit); err != nil {
		t.Fatalf("RenderVehiclePreview: %v", err)
	}
	plates := analysis.BuildDegenGeom(built)
	if err := hostbridge.RenderAeroCpOverlay(cli, plates, []float64{-0.5, 0.2, 0.8}, veh.Unit); err != nil {
		t.Fatalf("RenderAeroCpOverlay: %v", err)
	}
	if err := hostbridge.SyncPublishedParameters(cli, veh); err != nil {
		t.Fatalf("SyncPublishedParameters: %v", err)
	}
	if err := hostbridge.PersistVehicleEnvelope(cli, 1, veh); err != nil {
		t.Fatalf("PersistVehicleEnvelope: %v", err)
	}
	if _, err := hostbridge.HandoffCalculiX(cli, mesh.StructuralLayout{Name: "WingBox"}, built[0].Meshes[0], nil); err != nil {
		t.Fatalf("HandoffCalculiX: %v", err)
	}
	if _, err := hostbridge.HandoffElmer(cli, "WingCFD", built[0].Meshes[0]); err != nil {
		t.Fatalf("HandoffElmer: %v", err)
	}

	want := map[string]bool{
		wire.MethodClientGraphicsSet:       false,
		wire.MethodClientGraphicsDelete:    false,
		wire.MethodClientGraphicsSetLegend: false,
		wire.MethodParametersSet:           false,
		wire.MethodAttributesSet:           false,
		wire.MethodAddInsCallAutomation:    false,
	}
	for _, m := range fake.methods {
		want[m] = true
	}
	for m, seen := range want {
		if !seen {
			t.Errorf("expected host RPC %q was never called", m)
		}
	}
}

func TestV0171APIExtensionWrappers(t *testing.T) {
	fake := &fakeBridgeCaller{}
	cli := client.New(fake)

	bc := &geom.BuiltComponent{ComponentID: "W1", Name: "Wing", AssociativeID: "vsp_w1"}
	base := hostbridge.BuildBaseFeatureArgs(bc, 5, []string{"WingSpan"})
	if base.ClientID != "org.oblikovati.openvsp" || base.ClientFeatureID != "vsp_w1" {
		t.Fatalf("unexpected base feature args: %+v", base)
	}
	if _, err := hostbridge.StitchTransientBodies(cli, []int{1, 2}, 1e-4, false); err != nil {
		t.Fatalf("StitchTransientBodies: %v", err)
	}
	if _, err := hostbridge.SplitSubSurfaceZones(cli, 5, "face:0", []geom.SubSurfaceZone{{ID: "FLAP", UMin: 0.2, UMax: 0.8, WMin: 0.7, WMax: 1.0}}); err != nil {
		t.Fatalf("SplitSubSurfaceZones: %v", err)
	}
	if _, err := hostbridge.BeginViewportUVPick(cli, "p1", "Pick wing surface"); err != nil {
		t.Fatalf("BeginViewportUVPick: %v", err)
	}
	if _, err := hostbridge.SetViewportClipPlanes(cli, nil, true); err != nil {
		t.Fatalf("SetViewportClipPlanes: %v", err)
	}
	if _, err := hostbridge.QueryAssemblyMassProperties(cli, 0.2, nil); err != nil {
		t.Fatalf("QueryAssemblyMassProperties: %v", err)
	}
	if _, err := hostbridge.ExportScopedIGES(cli, "wing.igs", 1, []string{"B1"}, model.UnitM); err != nil {
		t.Fatalf("ExportScopedIGES: %v", err)
	}
}
