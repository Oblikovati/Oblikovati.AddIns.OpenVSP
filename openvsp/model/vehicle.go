// SPDX-License-Identifier: Apache-2.0

package model

import (
	"fmt"
	"math"
)

// AttributeKind enumerates the nine OpenVSP attribute value types.
type AttributeKind int

const (
	AttrBool AttributeKind = iota
	AttrInt
	AttrDouble
	AttrString
	AttrIntVec
	AttrDoubleVec
	AttrStringVec
	AttrDoubleMat
	AttrParmID
)

// Attribute attaches typed engineering metadata to a Vehicle, Component, Set,
// or Parameter.
type Attribute struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Kind      AttributeKind `json:"kind"`
	BoolVal   bool          `json:"boolVal,omitempty"`
	IntVal    int           `json:"intVal,omitempty"`
	DoubleVal float64       `json:"doubleVal,omitempty"`
	StringVal string        `json:"stringVal,omitempty"`
	IntVec    []int         `json:"intVec,omitempty"`
	DoubleVec []float64     `json:"doubleVec,omitempty"`
	StringVec []string      `json:"stringVec,omitempty"`
	DoubleMat [][]float64   `json:"doubleMat,omitempty"`
	ParmIDVal string        `json:"parmIdVal,omitempty"`
}

// SubSurfaceSpec records a parametric Sub-Surface Zone attached to a Component.
type SubSurfaceSpec struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	TypeName string         `json:"typeName"`
	Tag      int            `json:"tag"`
	Parms    *ParmContainer `json:"parms"`
}

// Component is an Aerospace Component node in the Vehicle hierarchy.
type Component struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	TypeName       string            `json:"typeName"`
	ParentID       string            `json:"parentId,omitempty"`
	Parms          *ParmContainer    `json:"parms"`
	SubSurfaces    []*SubSurfaceSpec `json:"subSurfaces,omitempty"`
	SetFlags       []bool            `json:"setFlags,omitempty"`
	MaterialName   string            `json:"materialName,omitempty"`
	MassDensity    float64           `json:"massDensity,omitempty"`
	MassPriority   int               `json:"massPriority,omitempty"`
	ShellEnabled   bool              `json:"shellEnabled,omitempty"`
	ShellThickness float64           `json:"shellThickness,omitempty"`
	NegativeVolume bool              `json:"negativeVolume,omitempty"`
	ExternalBody   string            `json:"externalBody,omitempty"`
	ExtraXML       []byte            `json:"extraXml,omitempty"`
}

// ComponentSet is a named membership group of Aerospace Components and
// External CAD Participants.
type ComponentSet struct {
	Index        int      `json:"index"`
	Name         string   `json:"name"`
	ComponentIDs []string `json:"componentIds,omitempty"`
	ExternalKeys []string `json:"externalKeys,omitempty"`
}

// VehicleMode binds one normal ComponentSet, one degenerate ComponentSet, and
// a consistent snapshot of AerospaceParameter values.
type VehicleMode struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	NormalSet    int                `json:"normalSet"`
	DegenSet     int                `json:"degenSet"`
	PresetGroup  string             `json:"presetGroup,omitempty"`
	PresetName   string             `json:"presetName,omitempty"`
	ParmSnapshot map[string]float64 `json:"parmSnapshot,omitempty"`
}

// LinearLink defines a one-way affine parameter link B = Offset + Scale * A.
type LinearLink struct {
	ID         string  `json:"id"`
	SourceID   string  `json:"sourceId"`
	TargetID   string  `json:"targetId"`
	OffsetFlag bool    `json:"offsetFlag"`
	Offset     float64 `json:"offset"`
	ScaleFlag  bool    `json:"scaleFlag"`
	Scale      float64 `json:"scale"`
	LowerFlag  bool    `json:"lowerFlag"`
	LowerLimit float64 `json:"lowerLimit"`
	UpperFlag  bool    `json:"upperFlag"`
	UpperLimit float64 `json:"upperLimit"`
}

// AdvLink defines a script-driven multi-input/multi-output parameter link.
type AdvLink struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Inputs  map[string]string `json:"inputs"`  // script var -> parmID
	Outputs map[string]string `json:"outputs"` // script var -> parmID
	Code    string            `json:"code"`
}

// VariablePreset stores a named parameter snapshot under a group.
type VariablePreset struct {
	Group  string             `json:"group"`
	Name   string             `json:"name"`
	Values map[string]float64 `json:"values"`
}

// Vehicle is the complete aerospace system configuration.
type Vehicle struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Version    int               `json:"version"`
	Unit       VehicleUnit       `json:"unit"`
	Parms      *ParmContainer    `json:"parms"`
	Components []*Component      `json:"components"`
	Sets       []*ComponentSet   `json:"sets"`
	Modes      []*VehicleMode    `json:"modes,omitempty"`
	Links      []*LinearLink     `json:"links,omitempty"`
	AdvLinks   []*AdvLink        `json:"advLinks,omitempty"`
	Presets    []*VariablePreset `json:"presets,omitempty"`
	Attributes []*Attribute      `json:"attributes,omitempty"`
	ExtraXML   []byte            `json:"extraXml,omitempty"`
}

// NewVehicle constructs a default Vehicle with standard All/Shown/NotShown sets.
//
//	v := model.NewVehicle("V1", "ConceptJet", model.UnitM)
func NewVehicle(id, name string, unit VehicleUnit) *Vehicle {
	return &Vehicle{
		ID:      id,
		Name:    name,
		Version: 5,
		Unit:    unit,
		Parms:   NewParmContainer(id, "Vehicle"),
		Sets: []*ComponentSet{
			{Index: 0, Name: "All"},
			{Index: 1, Name: "Shown"},
			{Index: 2, Name: "NotShown"},
		},
	}
}

// AddComponent appends an Aerospace Component to the Vehicle.
func (v *Vehicle) AddComponent(c *Component) {
	if c.Parms == nil {
		c.Parms = NewParmContainer(c.ID, c.Name)
	}
	v.Components = append(v.Components, c)
}

// ComponentByID finds a Component by its immutable ID.
func (v *Vehicle) ComponentByID(id string) (*Component, bool) {
	for _, c := range v.Components {
		if c.ID == id {
			return c, true
		}
	}
	return nil, false
}

// FindParm searches the Vehicle container and every Component container by ID.
func (v *Vehicle) FindParm(id string) (*AerospaceParameter, bool) {
	if v.Parms != nil {
		if p, ok := v.Parms.ByID[id]; ok {
			return p, true
		}
	}
	for _, c := range v.Components {
		if p, ok := findInComponent(c, id); ok {
			return p, true
		}
	}
	return nil, false
}

func findInComponent(c *Component, id string) (*AerospaceParameter, bool) {
	if c.Parms != nil {
		if p, ok := c.Parms.ByID[id]; ok {
			return p, true
		}
	}
	for _, ss := range c.SubSurfaces {
		if ss.Parms == nil {
			continue
		}
		if p, ok := ss.Parms.ByID[id]; ok {
			return p, true
		}
	}
	return nil, false
}

// EvaluateLinks propagates all LinearLinks in topological order and rejects cycles.
func (v *Vehicle) EvaluateLinks() error {
	ordered, err := topoSortLinks(v.Links)
	if err != nil {
		return err
	}
	for _, link := range ordered {
		if err := v.applyLinearLink(link); err != nil {
			return err
		}
	}
	return nil
}

func (v *Vehicle) applyLinearLink(link *LinearLink) error {
	src, ok := v.FindParm(link.SourceID)
	if !ok {
		return fmt.Errorf("model: link %q source parm %q not found", link.ID, link.SourceID)
	}
	dst, ok := v.FindParm(link.TargetID)
	if !ok {
		return fmt.Errorf("model: link %q target parm %q not found", link.ID, link.TargetID)
	}
	val := src.Value
	if link.ScaleFlag {
		val *= link.Scale
	}
	if link.OffsetFlag {
		val += link.Offset
	}
	if link.LowerFlag {
		val = math.Max(val, link.LowerLimit)
	}
	if link.UpperFlag {
		val = math.Min(val, link.UpperLimit)
	}
	return dst.Set(val)
}

func topoSortLinks(links []*LinearLink) ([]*LinearLink, error) {
	inDeg, adj, err := buildLinkGraph(links)
	if err != nil {
		return nil, err
	}
	queue := zeroDegreeNodes(inDeg)
	var out []*LinearLink
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, l := range adj[curr] {
			out = append(out, l)
			inDeg[l.TargetID]--
			if inDeg[l.TargetID] == 0 {
				queue = append(queue, l.TargetID)
			}
		}
	}
	if len(out) != len(links) {
		return nil, fmt.Errorf("model: cyclic linear link graph (%d links unresolved)", len(links)-len(out))
	}
	return out, nil
}

func buildLinkGraph(links []*LinearLink) (map[string]int, map[string][]*LinearLink, error) {
	inDeg := make(map[string]int, len(links))
	adj := make(map[string][]*LinearLink, len(links))
	for _, l := range links {
		if l.SourceID == l.TargetID {
			return nil, nil, fmt.Errorf("model: self-referential linear link on parm %q", l.SourceID)
		}
		adj[l.SourceID] = append(adj[l.SourceID], l)
		inDeg[l.TargetID]++
		if _, ok := inDeg[l.SourceID]; !ok {
			inDeg[l.SourceID] = 0
		}
	}
	return inDeg, adj, nil
}

func zeroDegreeNodes(inDeg map[string]int) []string {
	var q []string
	for id, deg := range inDeg {
		if deg == 0 {
			q = append(q, id)
		}
	}
	return q
}

// ApplyMode restores a VehicleMode's parameter snapshot and evaluates links.
func (v *Vehicle) ApplyMode(modeID string) error {
	for _, m := range v.Modes {
		if m.ID != modeID {
			continue
		}
		for pid, val := range m.ParmSnapshot {
			p, ok := v.FindParm(pid)
			if !ok {
				continue
			}
			if err := p.Set(val); err != nil {
				return err
			}
		}
		return v.EvaluateLinks()
	}
	return fmt.Errorf("model: VehicleMode %q not found", modeID)
}

// ApplyPreset restores a named VariablePreset and evaluates links.
func (v *Vehicle) ApplyPreset(group, name string) error {
	for _, pr := range v.Presets {
		if pr.Group != group || pr.Name != name {
			continue
		}
		for pid, val := range pr.Values {
			p, ok := v.FindParm(pid)
			if !ok {
				continue
			}
			if err := p.Set(val); err != nil {
				return err
			}
		}
		return v.EvaluateLinks()
	}
	return fmt.Errorf("model: VariablePreset %s/%s not found", group, name)
}

// ComponentsInSet returns all Aerospace Components belonging to setIndex.
func (v *Vehicle) ComponentsInSet(setIndex int) []*Component {
	if setIndex == 0 {
		return append([]*Component(nil), v.Components...)
	}
	var out []*Component
	for _, c := range v.Components {
		if setIndex < len(c.SetFlags) && c.SetFlags[setIndex] {
			out = append(out, c)
		}
	}
	return out
}
