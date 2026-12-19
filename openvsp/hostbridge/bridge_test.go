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
		wire.MethodClientGraphicsSet:    false,
		wire.MethodParametersSet:        false,
		wire.MethodAttributesSet:        false,
		wire.MethodAddInsCallAutomation: false,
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
