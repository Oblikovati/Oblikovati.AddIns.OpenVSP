// SPDX-License-Identifier: Apache-2.0

// Package ui builds the Oblikovati Design System v1.1 Tier 4 Parallel
// Environment chrome, 1+1+1 dock panels, Vehicle BrowserPane, and Results
// Viewer for Oblikovati.AddIns.OpenVSP.
package ui

import (
	"fmt"

	"oblikovati.org/api/client"
	"oblikovati.org/api/types"
	"oblikovati.org/api/wire"
	"oblikovati.org/openvsp/openvsp/analysis"
	"oblikovati.org/openvsp/openvsp/model"
)

const (
	// EnvironmentID identifies the Aerospace Tier 4 Parallel Environment.
	EnvironmentID = "org.oblikovati.openvsp.env"
	// BrowserPaneID identifies the Left-dock Vehicle hierarchy tree.
	BrowserPaneID = "openvsp.vehicle.browser"
	// InspectorDockID identifies the Right-dock Component Inspector.
	InspectorDockID = "openvsp.component.inspector"
	// ResultsDockID identifies the Bottom-dock Analysis Results Viewer.
	ResultsDockID = "openvsp.results.viewer"

	CmdAddWing      = "openvsp.addWing"
	CmdAddFuselage  = "openvsp.addFuselage"
	CmdAddPod       = "openvsp.addPod"
	CmdAddPropeller = "openvsp.addPropeller"
	CmdRunCompGeom  = "openvsp.runCompGeom"
	CmdRunVSPAERO   = "openvsp.runVSPAERO"
	CmdRunParasite  = "openvsp.runParasiteDrag"
	CmdHandoffCCX   = "openvsp.handoffCalculiX"
	CmdHandoffElmer = "openvsp.handoffElmer"
	CmdDeleteComp   = "openvsp.deleteComponent"
)

type commandDef struct {
	id, label, cat, tip string
}

var ribbonCommands = []commandDef{
	{CmdAddWing, "Add Wing", "Geometry", "Insert a parametric lifting Wing component"},
	{CmdAddFuselage, "Add Fuselage", "Geometry", "Insert a parametric Fuselage body"},
	{CmdAddPod, "Add Pod", "Geometry", "Insert an axisymmetric aerodynamic Pod"},
	{CmdAddPropeller, "Add Propeller", "Geometry", "Insert a multi-blade Propeller"},
	{CmdRunCompGeom, "CompGeom", "Analysis", "Compute wetted area, volume, and bounds"},
	{CmdRunVSPAERO, "VSPAERO", "Aerodynamics", "Run pure-Go VLM lift, drag, and Delta-Cp"},
	{CmdRunParasite, "Parasite Drag", "Aerodynamics", "Compute flat-plate CD0 drag buildup"},
	{CmdHandoffCCX, "CalculiX FEA", "Multiphysics", "Hand off FeaStructure deck to CalculiX"},
	{CmdHandoffElmer, "Elmer CFD", "Multiphysics", "Hand off tagged surface mesh to Elmer"},
	{CmdDeleteComp, "Delete Component", "Geometry", "Remove selected component after confirmation"},
}

// RegisterWorkbench registers the Aerospace Parallel Environment and all
// ribbon commands with the Oblikovati host.
//
//	err := ui.RegisterWorkbench(cli)
func RegisterWorkbench(c *client.Client) error {
	spec := wire.EnvironmentSpec{
		ID:          EnvironmentID,
		DisplayName: "Aerospace (OpenVSP)",
	}
	if _, err := c.UI().RegisterParallelEnvironment(spec); err != nil {
		return fmt.Errorf("ui: register parallel environment: %w", err)
	}
	for _, cmd := range ribbonCommands {
		args := wire.CreateCommandArgs{
			ID:            cmd.id,
			DisplayName:   cmd.label,
			Tab:           "Aerospace",
			Category:      cmd.cat,
			Tooltip:       cmd.tip,
			EnvironmentID: EnvironmentID,
		}
		if _, err := c.Commands().Create(args); err != nil {
			return fmt.Errorf("ui: create command %q: %w", cmd.id, err)
		}
	}
	return nil
}

// RefreshVehicleBrowser updates the Left-dock Vehicle BrowserPane tree.
func RefreshVehicleBrowser(c *client.Client, v *model.Vehicle) error {
	var compNodes []wire.BrowserNodeSpec
	for _, comp := range v.Components {
		compNodes = append(compNodes, wire.BrowserNodeSpec{
			ID:    "comp:" + comp.ID,
			Label: fmt.Sprintf("%s (%s)", comp.Name, comp.TypeName),
		})
	}
	pane := wire.BrowserPaneSpec{
		ID:    BrowserPaneID,
		Title: "Vehicle",
		Nodes: []wire.BrowserNodeSpec{{
			ID:       "vehicle:" + v.ID,
			Label:    fmt.Sprintf("%s [%s]", v.Name, v.Unit.String()),
			Expanded: true,
			Children: compNodes,
		}},
	}
	_, err := c.Browser().SetPane(pane)
	return err
}

// RefreshInspector updates the Right-dock Component Inspector using Design
// System v1.1 40%/60% rows with unit badges.
func RefreshInspector(c *client.Client, comp *model.Component, unit model.VehicleUnit) error {
	if comp == nil {
		return nil
	}
	controls := buildInspectorControls(comp, unit)
	win := wire.DockableWindowSpec{
		ID:       InspectorDockID,
		Title:    fmt.Sprintf("Inspector — %s", comp.Name),
		Dock:     types.DockRight,
		Visible:  true,
		Controls: controls,
	}
	_, err := c.DockableWindows().Set(win)
	return err
}

func buildInspectorControls(comp *model.Component, unit model.VehicleUnit) []wire.PanelControlSpec {
	var rows []wire.PanelControlSpec
	if comp.Parms != nil {
		for _, id := range comp.Parms.Order {
			p := comp.Parms.ByID[id]
			if p == nil || len(rows) >= 12 {
				continue
			}
			rows = append(rows, wire.PanelControlSpec{
				Kind:  types.PanelValueEditor,
				ID:    "parm:" + p.ID,
				Text:  p.Name,
				Value: fmt.Sprintf("%.4g", p.Value),
				Min:   p.Lower,
				Max:   p.Upper,
				Unit:  parmUnitLabel(p.Name, unit),
			})
		}
	}
	rows = append(rows, wire.PanelControlSpec{
		Kind:      types.PanelButton,
		ID:        "btn:run_vspaero",
		Text:      "Run VSPAERO",
		CommandID: CmdRunVSPAERO,
	})
	return rows
}

func parmUnitLabel(name string, unit model.VehicleUnit) string {
	switch name {
	case "Sweep", "Dihedral", "Twist", "Beta34", "X_Rotation", "Y_Rotation", "Z_Rotation":
		return "deg"
	case "FineRatio", "Sym_Planar_Flag", "Sym_Axial_Flag", "Sym_Rot_N", "NumBlade", "Scale":
		return ""
	default:
		return unit.String()
	}
}

// ShowCompGeomResults populates the Bottom-dock Results Viewer table.
func ShowCompGeomResults(c *client.Client, res analysis.CompGeomResult, unit model.VehicleUnit) error {
	rows := make([]wire.TableRow, 0, len(res.Rows)+1)
	for _, r := range res.Rows {
		rows = append(rows, wire.TableRow{
			Key:   r.ComponentID,
			Cells: []string{r.Name, fmt.Sprintf("%.3f", r.WetArea), fmt.Sprintf("%.3f", r.WetVol)},
		})
	}
	rows = append(rows, wire.TableRow{
		Key:   "TOTAL",
		Cells: []string{"Total", fmt.Sprintf("%.3f", res.TotalArea), fmt.Sprintf("%.3f", res.TotalVol)},
	})
	u := unit.String()
	win := wire.DockableWindowSpec{
		ID:      ResultsDockID,
		Title:   "Aerospace Results",
		Dock:    types.DockBottom,
		Visible: true,
		Controls: []wire.PanelControlSpec{{
			Kind:         types.PanelTable,
			ID:           "table:compgeom",
			TableColumns: []string{"Component", "Wetted Area (" + u + "^2)", "Volume (" + u + "^3)"},
			TableRows:    rows,
		}},
	}
	_, err := c.DockableWindows().Set(win)
	return err
}
