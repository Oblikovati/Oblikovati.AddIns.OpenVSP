//go:build js && wasm

// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"sync"

	"oblikovati.org/api/client"
	"oblikovati.org/api/wasmaddin"
	"oblikovati.org/openvsp/openvsp"
)

const addInID = "org.oblikovati.openvsp"

type wasmOpenVSP struct {
	mu     sync.Mutex
	engine *openvsp.Engine
}

func (a *wasmOpenVSP) ID() string       { return addInID }
func (a *wasmOpenVSP) Manifest() string { return manifestJSON }

func (a *wasmOpenVSP) Activate(caller client.Caller) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.engine != nil {
		return nil
	}
	eng := openvsp.NewEngine(caller)
	a.engine = eng
	go func() { _ = eng.Start() }()
	return nil
}

func (a *wasmOpenVSP) Deactivate() error {
	a.mu.Lock()
	eng := a.engine
	a.engine = nil
	a.mu.Unlock()
	if eng != nil {
		eng.Shutdown()
	}
	return nil
}

func (a *wasmOpenVSP) Notify(event []byte) {
	a.mu.Lock()
	eng := a.engine
	a.mu.Unlock()
	if eng != nil {
		eng.Notify(event)
	}
}

func (a *wasmOpenVSP) Automation(method string, req []byte) ([]byte, error) {
	a.mu.Lock()
	eng := a.engine
	a.mu.Unlock()
	if eng == nil {
		return nil, errors.New("openvsp: add-in is not active")
	}
	return eng.Automation(method, req)
}

func main() {
	wasmaddin.Serve(&wasmOpenVSP{})
}
