// SPDX-License-Identifier: Apache-2.0

// Package openvsp coordinates the Oblikovati OpenVSP Aerospace Workbench add-in
// lifecycle, off-thread host RPC dispatch, and automation endpoints.
package openvsp

import (
	"encoding/json"
	"fmt"
	"sync"

	"oblikovati.org/api/client"
)

type eventHeader struct {
	Type string `json:"type"`
}

// Engine owns the active add-in session, host client, and WaitGroup-tracked
// background workers so session-goroutine callbacks never deadlock the host.
type Engine struct {
	client *client.Client
	mu     sync.Mutex
	closed bool
	wg     sync.WaitGroup
}

// NewEngine constructs an Engine bound to the given host RPC caller.
//
//	eng := openvsp.NewEngine(caller)
func NewEngine(caller client.Caller) *Engine {
	return &Engine{
		client: client.New(caller),
	}
}

// Start registers the Aerospace workbench environment with the host.
// Callers must invoke Start off the host session goroutine.
//
//	go func() { _ = eng.Start() }()
func (e *Engine) Start() error {
	if !e.enterWorker() {
		return nil
	}
	defer e.wg.Done()
	return e.registerWorkbench()
}

// Shutdown marks the engine closed and waits for all active workers to exit.
//
//	eng.Shutdown()
func (e *Engine) Shutdown() {
	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	e.wg.Wait()
}

// Notify parses a host event envelope and dispatches handling off-thread.
//
//	eng.Notify(rawEventJSON)
func (e *Engine) Notify(raw []byte) {
	var hdr eventHeader
	if err := json.Unmarshal(raw, &hdr); err != nil || hdr.Type == "" {
		return
	}
	payload := append([]byte(nil), raw...)
	if !e.enterWorker() {
		return
	}
	go func() {
		defer e.wg.Done()
		e.handleEvent(hdr.Type, payload)
	}()
}

// Automation handles cross-add-in RPC calls without blocking on host RPCs.
//
//	resp, err := eng.Automation("openvsp.ping", nil)
func (e *Engine) Automation(method string, _ []byte) ([]byte, error) {
	switch method {
	case "openvsp.ping":
		return json.Marshal(map[string]string{"status": "ok", "addin": "org.oblikovati.openvsp"})
	default:
		return nil, fmt.Errorf("openvsp: unknown automation method %q, expected openvsp.*", method)
	}
}

func (e *Engine) enterWorker() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return false
	}
	e.wg.Add(1)
	return true
}

func (e *Engine) registerWorkbench() error {
	// Workbench UI registration is expanded in the UI wiring milestone.
	return nil
}

func (e *Engine) handleEvent(_ string, _ []byte) {
	// Event routing is expanded as Vehicle and UI modules land.
}
