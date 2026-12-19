// SPDX-License-Identifier: Apache-2.0

package openvsp_test

import (
	"encoding/json"
	"sync"
	"testing"

	"oblikovati.org/api/wire"
	"oblikovati.org/openvsp/openvsp"
)

type fakeHostCaller struct {
	mu      sync.Mutex
	methods []string
}

func (f *fakeHostCaller) Call(method string, _ []byte) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.methods = append(f.methods, method)
	return []byte(`{}`), nil
}

func TestEngineLifecycleAndPing(t *testing.T) {
	caller := &fakeHostCaller{}
	eng := openvsp.NewEngine(caller)

	if err := eng.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	raw, err := eng.Automation("openvsp.ping", nil)
	if err != nil {
		t.Fatalf("Automation ping failed: %v", err)
	}
	var got map[string]string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal ping reply: %v", err)
	}
	if got["addin"] != "org.oblikovati.openvsp" {
		t.Fatalf("got addin %q, expected org.oblikovati.openvsp", got["addin"])
	}

	if _, err := eng.Automation("openvsp.unknown", nil); err == nil {
		t.Fatal("expected error for unknown automation method")
	}

	ev, _ := json.Marshal(wire.CommandStartedEvent{Type: wire.EventCommandStarted, Command: "openvsp.ping"})
	eng.Notify(ev)
	eng.Notify([]byte("{not-json"))
	eng.Shutdown()

	// Post-shutdown Start and Notify must be safe no-ops.
	if err := eng.Start(); err != nil {
		t.Fatalf("post-shutdown Start failed: %v", err)
	}
	eng.Notify(ev)
}
