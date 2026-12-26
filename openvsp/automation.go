// SPDX-License-Identifier: Apache-2.0

package openvsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"oblikovati.org/api/wire"
	"oblikovati.org/openvsp/openvsp/aero"
	"oblikovati.org/openvsp/openvsp/analysis"
	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/model"
	"oblikovati.org/openvsp/openvsp/vsp3"
)

type vehicleSummaryReply struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Unit       string   `json:"unit"`
	Components []string `json:"components"`
}

// Automation handles cross-add-in ObkAddInAutomation RPC calls purely on
// mutex-guarded in-memory state (never calling ObkHostCall synchronously).
//
//	resp, err := eng.Automation("openvsp.ping", nil)
func (e *Engine) Automation(method string, req []byte) ([]byte, error) {
	switch method {
	case wire.AutomationDescribe:
		return json.Marshal(DescribeAutomation())
	case "openvsp.ping":
		return json.Marshal(map[string]string{"status": "ok", "addin": "org.oblikovati.openvsp"})
	case "openvsp.vehicle.summary":
		return e.autoVehicleSummary()
	case "openvsp.component.add":
		return e.autoAddComponent(req)
	case "openvsp.analysis.compgeom":
		return e.autoCompGeom()
	case "openvsp.analysis.vspaero":
		return e.autoVSPAERO(req)
	case "openvsp.vsp3.export":
		return e.autoExportVSP3()
	case "openvsp.vsp3.import":
		return e.autoImportVSP3(req)
	default:
		return nil, fmt.Errorf("openvsp: unknown automation method %q, expected openvsp.* or %s", method, wire.AutomationDescribe)
	}
}

func (e *Engine) autoVehicleSummary() ([]byte, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	names := make([]string, 0, len(e.vehicle.Components))
	for _, c := range e.vehicle.Components {
		names = append(names, c.Name)
	}
	return json.Marshal(vehicleSummaryReply{
		ID:         e.vehicle.ID,
		Name:       e.vehicle.Name,
		Unit:       e.vehicle.Unit.String(),
		Components: names,
	})
}

func (e *Engine) autoAddComponent(req []byte) ([]byte, error) {
	var args struct {
		TypeName string `json:"typeName"`
	}
	if len(req) > 0 {
		if err := json.Unmarshal(req, &args); err != nil {
			return nil, fmt.Errorf("openvsp: decode component.add: %w", err)
		}
	}
	if args.TypeName == "" {
		args.TypeName = "Wing"
	}
	comp := e.addDefaultComponent(args.TypeName)
	e.scheduleRefresh(comp)
	return json.Marshal(map[string]string{"id": comp.ID, "name": comp.Name, "typeName": comp.TypeName})
}

func (e *Engine) autoCompGeom() ([]byte, error) {
	e.mu.Lock()
	built, err := geom.BuildVehicle(e.vehicle, 0)
	e.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return json.Marshal(analysis.ComputeCompGeom(built))
}

func (e *Engine) autoVSPAERO(req []byte) ([]byte, error) {
	cond := aero.FlowCondition{AlphaDeg: 4.0, Mach: 0.2, Vinf: 50.0, Rho: 1.225, SRef: 12.0, BRef: 12.0, CRef: 1.5}
	if len(req) > 0 {
		if err := json.Unmarshal(req, &cond); err != nil {
			return nil, fmt.Errorf("openvsp: decode vspaero flow: %w", err)
		}
	}
	e.mu.Lock()
	built, err := geom.BuildVehicle(e.vehicle, 0)
	e.mu.Unlock()
	if err != nil {
		return nil, err
	}
	res, err := (&aero.NativeGoSolver{}).Solve(analysis.BuildDegenGeom(built), cond)
	if err != nil {
		return nil, err
	}
	return json.Marshal(res)
}

func (e *Engine) autoExportVSP3() ([]byte, error) {
	e.mu.Lock()
	var buf bytes.Buffer
	err := vsp3.WriteVSP3(&buf, e.vehicle)
	e.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]string{"xml": buf.String()})
}

func (e *Engine) autoImportVSP3(req []byte) ([]byte, error) {
	var args struct {
		XML string `json:"xml"`
	}
	if err := json.Unmarshal(req, &args); err != nil {
		return nil, fmt.Errorf("openvsp: decode vsp3.import: %w", err)
	}
	veh, err := vsp3.ReadVSP3(strings.NewReader(args.XML))
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	e.vehicle = veh
	var first *model.Component
	if len(veh.Components) > 0 {
		first = veh.Components[0]
		e.selected = first.ID
	}
	e.mu.Unlock()
	e.scheduleRefresh(first)
	return json.Marshal(map[string]int{"components": len(veh.Components)})
}
