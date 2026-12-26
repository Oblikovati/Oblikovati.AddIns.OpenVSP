//go:build cgo

// SPDX-License-Identifier: Apache-2.0

// Command oblikovati-openvsp is built as a c-shared library (.so/.dll/.dylib)
// and loaded by the Oblikovati host at runtime. It implements the C ABI in
// oblikovati_addin.h (vendored from oblikovati.org/api via `make sync-header`).
package main

/*
#cgo CFLAGS: -I${SRCDIR}/include -DOBK_BUILDING_ADDIN
#include <stdlib.h>
#include <stdint.h>
#include "oblikovati_addin.h"
*/
import "C"
import (
	"sync"
	"unsafe"

	"oblikovati.org/api"
	"oblikovati.org/openvsp/openvsp"
)

const addInID = "org.oblikovati.openvsp"

var (
	idC  = C.CString(addInID)
	manC = C.CString(manifestJSON)

	mu       sync.Mutex
	rpcWG    sync.WaitGroup
	hostCall C.ObkHostCall
	hostFree C.ObkHostFree
	engine   *openvsp.Engine
)

//export ObkAddInId
func ObkAddInId() *C.char { return idC }

//export ObkAddInManifest
func ObkAddInManifest() *C.char { return manC }

//export ObkAddInApiMajor
func ObkAddInApiMajor() C.int { return C.int(api.Major()) }

//export ObkAddInApiMinor
func ObkAddInApiMinor() C.int { return C.int(api.Minor()) }

//export ObkAddInActivate
func ObkAddInActivate(call C.ObkHostCall, freeFn C.ObkHostFree) C.int {
	mu.Lock()
	defer mu.Unlock()
	if engine != nil {
		return C.OBK_OK
	}
	hostCall, hostFree = call, freeFn
	eng := openvsp.NewEngine(cgoHostCaller{})
	engine = eng
	// Activate runs on the host session goroutine before the frame loop starts.
	// Dispatch setup onto a worker goroutine to prevent deadlocking the host.
	go func() { _ = eng.Start() }()
	return C.OBK_OK
}

//export ObkAddInDeactivate
func ObkAddInDeactivate() C.int {
	mu.Lock()
	eng := engine
	engine = nil
	mu.Unlock()
	if eng != nil {
		eng.Shutdown()
	}
	mu.Lock()
	hostCall, hostFree = nil, nil
	mu.Unlock()
	rpcWG.Wait()
	return C.OBK_OK
}

//export ObkAddInNotify
func ObkAddInNotify(ev *C.uint8_t, n C.int) C.int {
	mu.Lock()
	eng := engine
	mu.Unlock()
	if eng == nil {
		return C.OBK_OK
	}
	eng.Notify(C.GoBytes(unsafe.Pointer(ev), n))
	return C.OBK_OK
}

//export ObkAddInAutomation
func ObkAddInAutomation(method *C.char, req *C.uint8_t, reqLen C.int, resp **C.uint8_t, respLen *C.int) C.int {
	mu.Lock()
	eng := engine
	mu.Unlock()
	if eng == nil {
		return writeCResp([]byte("openvsp: add-in is not active"), resp, respLen, C.OBK_ERR)
	}
	out, err := eng.Automation(C.GoString(method), C.GoBytes(unsafe.Pointer(req), reqLen))
	if err != nil {
		return writeCResp([]byte(err.Error()), resp, respLen, C.OBK_ERR)
	}
	return writeCResp(out, resp, respLen, C.OBK_OK)
}

func writeCResp(data []byte, resp **C.uint8_t, respLen *C.int, code C.int) C.int {
	if resp == nil || respLen == nil {
		return code
	}
	if len(data) == 0 {
		*resp = nil
		*respLen = 0
		return code
	}
	*resp = (*C.uint8_t)(C.CBytes(data))
	*respLen = C.int(len(data))
	return code
}

//export ObkFree
func ObkFree(p *C.uint8_t) { C.free(unsafe.Pointer(p)) }

func main() {
	// Built with -buildmode=c-shared; host invokes exported C-ABI symbols.
}
