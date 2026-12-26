// SPDX-License-Identifier: Apache-2.0

package openvsp_test

import (
	"encoding/json"
	"sync"
	"testing"

	"oblikovati.org/api/wire"
	"oblikovati.org/openvsp/openvsp"
	"oblikovati.org/openvsp/openvsp/ui"
)

type fakeHostCaller struct {
	mu      sync.Mutex
	methods []string
}

func (f *fakeHostCaller) Call(method string, _ []byte) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.methods = append(f.methods, method)
	return []byte(`{"ok":true,"result":{}}`), nil
}

func TestEngineFullWorkflowAndAutomation(t *testing.T) {
	caller := &fakeHostCaller{}
	eng := openvsp.NewEngine(caller)

	if err := eng.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	rawDesc, err := eng.Automation(wire.AutomationDescribe, nil)
	if err != nil {
		t.Fatalf("automation.describe failed: %v", err)
	}
	var desc wire.AutomationDescription
	if err := json.Unmarshal(rawDesc, &desc); err != nil {
		t.Fatalf("unmarshal automation.describe: %v", err)
	}
	if err := desc.Validate(); err != nil {
		t.Fatalf("automation.describe invalid: %v", err)
	}
	if len(desc.Methods) != 7 {
		t.Fatalf("expected 7 described automation methods, got %d", len(desc.Methods))
	}

	if _, err := eng.Automation("openvsp.ping", nil); err != nil {
		t.Fatalf("ping failed: %v", err)
	}
	if _, err := eng.Automation("openvsp.component.add", []byte(`{"typeName":"Wing"}`)); err != nil {
		t.Fatalf("component.add Wing failed: %v", err)
	}
	if _, err := eng.Automation("openvsp.component.add", []byte(`{"typeName":"Pod"}`)); err != nil {
		t.Fatalf("component.add Pod failed: %v", err)
	}
	if _, err := eng.Automation("openvsp.vehicle.summary", nil); err != nil {
		t.Fatalf("vehicle.summary failed: %v", err)
	}
	if _, err := eng.Automation("openvsp.analysis.compgeom", nil); err != nil {
		t.Fatalf("analysis.compgeom failed: %v", err)
	}
	if _, err := eng.Automation("openvsp.analysis.vspaero", []byte(`{"alphaDeg":5.0,"vinf":50}`)); err != nil {
		t.Fatalf("analysis.vspaero failed: %v", err)
	}
	exported, err := eng.Automation("openvsp.vsp3.export", nil)
	if err != nil {
		t.Fatalf("vsp3.export failed: %v", err)
	}
	if _, err := eng.Automation("openvsp.vsp3.import", exported); err != nil {
		t.Fatalf("vsp3.import failed: %v", err)
	}
	if _, err := eng.Automation("openvsp.unknown", nil); err == nil {
		t.Fatal("expected error for unknown method")
	}

	// Drive UI events off-thread and drain cleanly in Shutdown.
	for _, cmd := range []string{
		ui.CmdAddWing, ui.CmdAddFuselage, ui.CmdAddPod, ui.CmdAddPropeller,
		ui.CmdRunCompGeom, ui.CmdRunVSPAERO, ui.CmdHandoffCCX, ui.CmdHandoffElmer,
	} {
		ev, _ := json.Marshal(wire.CommandStartedEvent{Type: wire.EventCommandStarted, Command: cmd})
		eng.Notify(ev)
	}
	evPanel, _ := json.Marshal(wire.PanelValueChangedEvent{
		Type: wire.EventPanelValueChanged, ControlId: "parm:WING_1_SPAN", Value: "14.5",
	})
	evBrowser, _ := json.Marshal(wire.BrowserNodeEvent{
		Type: wire.EventBrowserNode, Node: "comp:WING_1", Gesture: "select",
	})
	eng.Notify(evPanel)
	eng.Notify(evBrowser)
	eng.Shutdown()
}
