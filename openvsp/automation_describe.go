// SPDX-License-Identifier: Apache-2.0

package openvsp

import (
	"encoding/json"

	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
)

const (
	emptyObjectSchema = `{"type":"object","properties":{}}`
	addCompSchema     = `{"type":"object","properties":{"typeName":{"type":"string","enum":["Wing","Fuselage","Pod","Propeller"]}}}`
	vspaeroSchema     = `{"type":"object","properties":{"alphaDeg":{"type":"number"},"betaDeg":{"type":"number"},"mach":{"type":"number"},"vinf":{"type":"number"},"rho":{"type":"number"},"sRef":{"type":"number"},"bRef":{"type":"number"},"cRef":{"type":"number"}}}`
	importVSP3Schema  = `{"type":"object","properties":{"xml":{"type":"string"}},"required":["xml"]}`
)

// DescribeAutomation returns the self-description of all OpenVSP automation
// methods for wire.AutomationDescribe (Oblikovati.API v0.172.0).
//
//	desc := openvsp.DescribeAutomation()
func DescribeAutomation() wire.AutomationDescription {
	return wire.AutomationDescription{
		Methods: append(describeReadMethods(), describeWriteMethods()...),
	}
}

func autoMethod(name, summary, schema string, effect types.AutomationEffect) wire.AutomationMethodInfo {
	return wire.AutomationMethodInfo{
		Name:    name,
		Summary: summary,
		Schema:  json.RawMessage(schema),
		Effect:  effect,
	}
}

func describeReadMethods() []wire.AutomationMethodInfo {
	return []wire.AutomationMethodInfo{
		autoMethod("openvsp.ping", "Checks that the OpenVSP add-in is active and returns status and add-in ID.", emptyObjectSchema, types.AutomationReadOnly),
		autoMethod("openvsp.vehicle.summary", "Returns the active Vehicle ID, name, length unit, and component names.", emptyObjectSchema, types.AutomationReadOnly),
		autoMethod("openvsp.analysis.compgeom", "Computes per-component and total wetted area (unit^2) and volume (unit^3) in the active Vehicle unit.", emptyObjectSchema, types.AutomationReadOnly),
		autoMethod("openvsp.analysis.vspaero", "Runs the pure-Go VLM aerodynamic solver (angles in deg, speed in m/s, density in kg/m^3, references in Vehicle unit) and returns CL, CDi, CM, and per-panel Delta-Cp.", vspaeroSchema, types.AutomationReadOnly),
		autoMethod("openvsp.vsp3.export", "Serializes the active Vehicle to OpenVSP .vsp3 XML and returns it in the xml field.", emptyObjectSchema, types.AutomationReadOnly),
	}
}

func describeWriteMethods() []wire.AutomationMethodInfo {
	return []wire.AutomationMethodInfo{
		autoMethod("openvsp.component.add", "Adds a parametric Wing, Fuselage, Pod, or Propeller with default dimensions in the active Vehicle unit and queues a viewport refresh.", addCompSchema, types.AutomationAdditive),
		autoMethod("openvsp.vsp3.import", "Replaces the active Vehicle by parsing an OpenVSP .vsp3 XML document and queues a viewport refresh.", importVSP3Schema, types.AutomationDestructive),
	}
}
