// SPDX-License-Identifier: Apache-2.0

package ui_test

import (
	"testing"

	"oblikovati.org/api/client"
	"oblikovati.org/api/wire"
	"oblikovati.org/openvsp/openvsp/analysis"
	"oblikovati.org/openvsp/openvsp/model"
	"oblikovati.org/openvsp/openvsp/ui"
)

type fakeUICaller struct {
	methods []string
}

func (f *fakeUICaller) Call(method string, _ []byte) ([]byte, error) {
	f.methods = append(f.methods, method)
	return []byte(`{"ok":true}`), nil
}

func TestWorkbenchRegistrationAndPanels(t *testing.T) {
	fake := &fakeUICaller{}
	cli := client.New(fake)

	if err := ui.RegisterWorkbench(cli); err != nil {
		t.Fatalf("RegisterWorkbench: %v", err)
	}
	veh := model.NewVehicle("V1", "Trainer", model.UnitM)
	wing := &model.Component{ID: "W1", Name: "MainWing", TypeName: "Wing", Parms: model.NewParmContainer("W1", "MainWing")}
	wing.Parms.Add(model.NewDoubleParm("P1", "W1", "XSec_1", "Span", 10, 0.1, 100))
	wing.Parms.Add(model.NewDoubleParm("P2", "W1", "XSec_1", "Sweep", 15, -45, 75))
	wing.Parms.Add(model.NewDoubleParm("P3", "W1", "Sym", "Sym_Planar_Flag", 2, 0, 7))
	veh.AddComponent(wing)

	if err := ui.RefreshVehicleBrowser(cli, veh); err != nil {
		t.Fatalf("RefreshVehicleBrowser: %v", err)
	}
	if err := ui.RefreshInspector(cli, wing, veh.Unit); err != nil {
		t.Fatalf("RefreshInspector: %v", err)
	}
	if err := ui.ShowCompGeomResults(cli, analysis.CompGeomResult{TotalArea: 25, TotalVol: 4}, veh.Unit); err != nil {
		t.Fatalf("ShowCompGeomResults: %v", err)
	}

	seen := make(map[string]int)
	for _, m := range fake.methods {
		seen[m]++
	}
	if seen[wire.MethodUIRegisterParallelEnvironment] != 1 {
		t.Fatal("expected 1 RegisterParallelEnvironment call")
	}
	if seen[wire.MethodCommandsCreate] < 8 {
		t.Fatalf("expected >=8 ribbon commands, got %d", seen[wire.MethodCommandsCreate])
	}
	if seen[wire.MethodBrowserSetPane] != 1 {
		t.Fatal("expected 1 Browser.SetPane call")
	}
	if seen[wire.MethodDockableWindowsSet] != 2 {
		t.Fatalf("expected 2 DockableWindows.Set calls, got %d", seen[wire.MethodDockableWindowsSet])
	}
}
