// SPDX-License-Identifier: Apache-2.0

// Package openvsp coordinates the Oblikovati OpenVSP Aerospace Workbench add-in
// lifecycle, off-thread host RPC dispatch, Vehicle state, and automation RPCs.
package openvsp

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"oblikovati.org/api/client"
	"oblikovati.org/api/wire"
	"oblikovati.org/openvsp/openvsp/aero"
	"oblikovati.org/openvsp/openvsp/analysis"
	"oblikovati.org/openvsp/openvsp/geom"
	"oblikovati.org/openvsp/openvsp/hostbridge"
	"oblikovati.org/openvsp/openvsp/mesh"
	"oblikovati.org/openvsp/openvsp/model"
	"oblikovati.org/openvsp/openvsp/ui"
)

type eventHeader struct {
	Type string `json:"type"`
}

// Engine owns the active add-in session, Vehicle configuration, host client,
// and WaitGroup-tracked background workers.
type Engine struct {
	client   *client.Client
	mu       sync.Mutex
	eventMu  sync.Mutex
	closed   bool
	wg       sync.WaitGroup
	vehicle  *model.Vehicle
	selected string
	nextSeq  int
}

// NewEngine constructs an Engine bound to the given host RPC caller.
//
//	eng := openvsp.NewEngine(caller)
func NewEngine(caller client.Caller) *Engine {
	return &Engine{
		client:  client.New(caller),
		vehicle: model.NewVehicle("VEH_1", "ConceptVehicle", model.UnitM),
	}
}

// Start registers the Aerospace workbench environment with the host.
// Callers must invoke Start off the host session goroutine.
func (e *Engine) Start() error {
	if !e.enterWorker() {
		return nil
	}
	defer e.wg.Done()
	if err := ui.RegisterWorkbench(e.client); err != nil {
		return err
	}
	e.mu.Lock()
	veh := e.vehicle
	e.mu.Unlock()
	return ui.RefreshVehicleBrowser(e.client, veh)
}

// Shutdown marks the engine closed and waits for all active workers to exit.
func (e *Engine) Shutdown() {
	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	e.wg.Wait()
}

// Notify parses a host event envelope and dispatches handling off-thread.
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

func (e *Engine) enterWorker() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return false
	}
	e.wg.Add(1)
	return true
}

func (e *Engine) handleEvent(evType string, raw []byte) {
	e.eventMu.Lock()
	defer e.eventMu.Unlock()
	switch evType {
	case wire.EventCommandStarted:
		var ev wire.CommandStartedEvent
		if json.Unmarshal(raw, &ev) == nil {
			e.handleCommand(ev.Command)
		}
	case wire.EventPanelValueChanged:
		var ev wire.PanelValueChangedEvent
		if json.Unmarshal(raw, &ev) == nil {
			e.handlePanelValue(ev)
		}
	case wire.EventBrowserNode:
		var ev wire.BrowserNodeEvent
		if json.Unmarshal(raw, &ev) == nil {
			e.handleBrowserSelect(ev.Node)
		}
	}
}

func (e *Engine) handleCommand(cmdID string) {
	switch cmdID {
	case ui.CmdAddWing:
		e.addAndRender("Wing")
	case ui.CmdAddFuselage:
		e.addAndRender("Fuselage")
	case ui.CmdAddPod:
		e.addAndRender("Pod")
	case ui.CmdAddPropeller:
		e.addAndRender("Propeller")
	case ui.CmdRunCompGeom:
		e.runCompGeomToUI()
	case ui.CmdRunVSPAERO:
		e.runVSPAEROToUI()
	case ui.CmdHandoffCCX:
		e.handoffCalculiX()
	case ui.CmdHandoffElmer:
		e.handoffElmer()
	}
}

func (e *Engine) addAndRender(typeName string) {
	comp := e.addDefaultComponent(typeName)
	e.rebuildAndRefresh(comp)
}

func (e *Engine) scheduleRefresh(comp *model.Component) {
	if !e.enterWorker() {
		return
	}
	go func() {
		defer e.wg.Done()
		e.eventMu.Lock()
		defer e.eventMu.Unlock()
		e.rebuildAndRefresh(comp)
	}()
}

func (e *Engine) addDefaultComponent(typeName string) *model.Component {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.nextSeq++
	id := fmt.Sprintf("%s_%d", strings.ToUpper(typeName), e.nextSeq)
	name := fmt.Sprintf("%s %d", typeName, e.nextSeq)
	comp := &model.Component{ID: id, Name: name, TypeName: typeName, Parms: model.NewParmContainer(id, name)}
	seedDefaultParms(comp)
	e.vehicle.AddComponent(comp)
	e.selected = id
	return comp
}

func seedDefaultParms(c *model.Component) {
	switch c.TypeName {
	case "Wing":
		seedWingParms(c)
	case "Pod":
		seedPodParms(c)
	case "Propeller":
		seedPropParms(c)
	default:
		c.Parms.Add(model.NewDoubleParm(c.ID+"_LEN", c.ID, "Design", "Length", 12.0, 0.2, 200))
	}
}

func seedWingParms(c *model.Component) {
	c.Parms.Add(model.NewDoubleParm(c.ID+"_SPAN", c.ID, "XSec_1", "Span", 6.0, 0.1, 200))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_RC", c.ID, "XSec_1", "Root_Chord", 2.0, 0.05, 50))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_TC", c.ID, "XSec_1", "Tip_Chord", 1.0, 0.05, 50))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_SWP", c.ID, "XSec_1", "Sweep", 15.0, -45, 75))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_DIH", c.ID, "XSec_1", "Dihedral", 3.0, -30, 45))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_XLOC", c.ID, "XForm", "X_Location", 3.6, -100, 100))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_SYM", c.ID, "Sym", "Sym_Planar_Flag", 2, 0, 7))
}

func seedPodParms(c *model.Component) {
	c.Parms.Add(model.NewDoubleParm(c.ID+"_LEN", c.ID, "Design", "Length", 3.2, 0.1, 200))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_FR", c.ID, "Design", "FineRatio", 6.0, 1.0, 40))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_XLOC", c.ID, "XForm", "X_Location", 3.2, -100, 100))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_YLOC", c.ID, "XForm", "Y_Location", 2.4, -100, 100))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_ZLOC", c.ID, "XForm", "Z_Location", -0.45, -100, 100))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_SYM", c.ID, "Sym", "Sym_Planar_Flag", 2, 0, 7))
}

func seedPropParms(c *model.Component) {
	c.Parms.Add(model.NewDoubleParm(c.ID+"_DIA", c.ID, "Design", "Diameter", 1.8, 0.1, 20))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_B34", c.ID, "Design", "Beta34", 25.0, 0, 75))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_XLOC", c.ID, "XForm", "X_Location", 3.0, -100, 100))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_YLOC", c.ID, "XForm", "Y_Location", 2.4, -100, 100))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_ZLOC", c.ID, "XForm", "Z_Location", -0.45, -100, 100))
	c.Parms.Add(model.NewDoubleParm(c.ID+"_SYM", c.ID, "Sym", "Sym_Planar_Flag", 2, 0, 7))
}

func (e *Engine) handlePanelValue(ev wire.PanelValueChangedEvent) {
	if !strings.HasPrefix(ev.ControlId, "parm:") {
		return
	}
	val, err := strconv.ParseFloat(strings.TrimSpace(ev.Value), 64)
	if err != nil {
		return
	}
	pid := strings.TrimPrefix(ev.ControlId, "parm:")
	e.mu.Lock()
	p, ok := e.vehicle.FindParm(pid)
	if ok {
		_ = p.Set(val)
		_ = e.vehicle.EvaluateLinks()
	}
	comp, _ := e.vehicle.ComponentByID(e.selected)
	e.mu.Unlock()
	if ok {
		e.rebuildAndRefresh(comp)
	}
}

func (e *Engine) handleBrowserSelect(nodeID string) {
	if !strings.HasPrefix(nodeID, "comp:") {
		return
	}
	cid := strings.TrimPrefix(nodeID, "comp:")
	e.mu.Lock()
	e.selected = cid
	comp, ok := e.vehicle.ComponentByID(cid)
	unit := e.vehicle.Unit
	e.mu.Unlock()
	if ok {
		_ = ui.RefreshInspector(e.client, comp, unit)
	}
}

func (e *Engine) rebuildAndRefresh(comp *model.Component) {
	e.mu.Lock()
	built, err := geom.BuildVehicle(e.vehicle, 0)
	unit := e.vehicle.Unit
	vehCopy := *e.vehicle
	vehCopy.Components = append([]*model.Component(nil), e.vehicle.Components...)
	e.mu.Unlock()
	if err != nil {
		return
	}
	_ = hostbridge.RenderVehiclePreview(e.client, built, unit)
	_ = ui.RefreshVehicleBrowser(e.client, &vehCopy)
	if comp != nil {
		_ = ui.RefreshInspector(e.client, comp, unit)
	}
}

func (e *Engine) runCompGeomToUI() {
	e.mu.Lock()
	built, err := geom.BuildVehicle(e.vehicle, 0)
	unit := e.vehicle.Unit
	e.mu.Unlock()
	if err != nil {
		return
	}
	res := analysis.ComputeCompGeom(built)
	_ = ui.ShowCompGeomResults(e.client, res, unit)
}

func (e *Engine) runVSPAEROToUI() {
	e.mu.Lock()
	built, err := geom.BuildVehicle(e.vehicle, 0)
	unit := e.vehicle.Unit
	e.mu.Unlock()
	if err != nil {
		return
	}
	plates := analysis.BuildDegenGeom(built)
	cond := aero.FlowCondition{AlphaDeg: 4.0, Mach: 0.2, Vinf: 50.0, Rho: 1.225, SRef: 12.0, BRef: 12.0, CRef: 1.5}
	res, err := (&aero.NativeGoSolver{}).Solve(plates, cond)
	if err != nil {
		return
	}
	_ = hostbridge.RenderAeroCpOverlay(e.client, plates, res.PanelDeltaCp, unit)
}

func (e *Engine) handoffCalculiX() {
	e.mu.Lock()
	built, err := geom.BuildVehicle(e.vehicle, 0)
	name := e.vehicle.Name
	e.mu.Unlock()
	if err != nil || len(built) == 0 || len(built[0].Meshes) == 0 {
		return
	}
	_, _ = hostbridge.HandoffCalculiX(e.client, mesh.StructuralLayout{Name: name}, built[0].Meshes[0], nil)
}

func (e *Engine) handoffElmer() {
	e.mu.Lock()
	built, err := geom.BuildVehicle(e.vehicle, 0)
	name := e.vehicle.Name
	e.mu.Unlock()
	if err != nil || len(built) == 0 || len(built[0].Meshes) == 0 {
		return
	}
	_, _ = hostbridge.HandoffElmer(e.client, name, built[0].Meshes[0])
}
