// SPDX-License-Identifier: Apache-2.0

package model

import (
	"fmt"
	"math"
)

// ParameterKind enumerates the eight OpenVSP AerospaceParameter storage kinds.
type ParameterKind int

const (
	ParmDouble ParameterKind = iota
	ParmInt
	ParmBool
	ParmFraction
	ParmLimitedInt
	ParmNotEq
	ParmString
	ParmCounter
)

// ParameterOwner defines single-writer authority for a PublishedParameter (ADR-0007).
type ParameterOwner int

const (
	OwnerOpenVSP ParameterOwner = iota
	OwnerHostCAD
)

// AerospaceParameter is a bounded numeric, integer, boolean, fractional, or
// string quantity that drives or reports an aspect of a Vehicle or Component.
type AerospaceParameter struct {
	ID          string         `json:"id"`
	ContainerID string         `json:"containerId"`
	Group       string         `json:"group"`
	Name        string         `json:"name"`
	Kind        ParameterKind  `json:"kind"`
	Value       float64        `json:"value"`
	StringValue string         `json:"stringValue,omitempty"`
	Lower       float64        `json:"lower"`
	Upper       float64        `json:"upper"`
	NotEqValue  float64        `json:"notEqValue,omitempty"`
	ReadOnly    bool           `json:"readOnly,omitempty"`
	Published   bool           `json:"published,omitempty"`
	Owner       ParameterOwner `json:"owner,omitempty"`
	HostName    string         `json:"hostName,omitempty"`
}

// NewDoubleParm constructs a bounded floating-point AerospaceParameter.
//
//	p := model.NewDoubleParm("P1", "G1", "XSec", "Span", 10.0, 0.01, 1e6)
func NewDoubleParm(id, containerID, group, name string, val, lo, hi float64) *AerospaceParameter {
	p := &AerospaceParameter{
		ID:          id,
		ContainerID: containerID,
		Group:       group,
		Name:        name,
		Kind:        ParmDouble,
		Lower:       lo,
		Upper:       hi,
	}
	_ = p.Set(val)
	return p
}

// NewIntParm constructs a bounded integer AerospaceParameter.
func NewIntParm(id, containerID, group, name string, val, lo, hi int) *AerospaceParameter {
	p := &AerospaceParameter{
		ID:          id,
		ContainerID: containerID,
		Group:       group,
		Name:        name,
		Kind:        ParmInt,
		Lower:       float64(lo),
		Upper:       float64(hi),
	}
	_ = p.Set(float64(val))
	return p
}

// NewBoolParm constructs a boolean AerospaceParameter stored as 0.0 or 1.0.
func NewBoolParm(id, containerID, group, name string, val bool) *AerospaceParameter {
	v := 0.0
	if val {
		v = 1.0
	}
	return &AerospaceParameter{
		ID:          id,
		ContainerID: containerID,
		Group:       group,
		Name:        name,
		Kind:        ParmBool,
		Value:       v,
		Lower:       0,
		Upper:       1,
	}
}

// NewFractionParm constructs a [0, 1] fractional AerospaceParameter.
func NewFractionParm(id, containerID, group, name string, val float64) *AerospaceParameter {
	p := &AerospaceParameter{
		ID:          id,
		ContainerID: containerID,
		Group:       group,
		Name:        name,
		Kind:        ParmFraction,
		Lower:       0,
		Upper:       1,
	}
	_ = p.Set(val)
	return p
}

// Set clamps and assigns a new numeric value according to the parameter's Kind.
func (p *AerospaceParameter) Set(v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("model: parameter %q received non-finite value %v", p.Name, v)
	}
	clamped := p.clamp(v)
	p.Value = clamped
	return nil
}

// BoolValue returns true when the parameter's numeric value is non-zero.
func (p *AerospaceParameter) BoolValue() bool {
	return math.Abs(p.Value) > 0.5
}

// IntValue returns the rounded integer value of the parameter.
func (p *AerospaceParameter) IntValue() int {
	return int(math.Round(p.Value))
}

func (p *AerospaceParameter) clamp(v float64) float64 {
	if p.Kind == ParmBool {
		if v >= 0.5 {
			return 1
		}
		return 0
	}
	if p.Kind == ParmInt || p.Kind == ParmLimitedInt || p.Kind == ParmCounter {
		v = math.Round(v)
	}
	if p.Upper > p.Lower {
		v = math.Max(p.Lower, math.Min(p.Upper, v))
	}
	if p.Kind == ParmNotEq && math.Abs(v-p.NotEqValue) < 1e-12 {
		return p.NotEqValue + 1e-6
	}
	return v
}

// ParmContainer stores a keyed collection of AerospaceParameters for a Vehicle
// or Aerospace Component.
type ParmContainer struct {
	ID    string                         `json:"id"`
	Name  string                         `json:"name"`
	ByID  map[string]*AerospaceParameter `json:"byId"`
	ByKey map[string]*AerospaceParameter `json:"-"`
	Order []string                       `json:"order"`
}

// NewParmContainer creates an empty ParmContainer.
func NewParmContainer(id, name string) *ParmContainer {
	return &ParmContainer{
		ID:    id,
		Name:  name,
		ByID:  make(map[string]*AerospaceParameter),
		ByKey: make(map[string]*AerospaceParameter),
	}
}

// Add registers a parameter in the container, replacing any existing entry with
// the same ID.
func (c *ParmContainer) Add(p *AerospaceParameter) {
	if c.ByID == nil {
		c.ByID = make(map[string]*AerospaceParameter)
	}
	if c.ByKey == nil {
		c.ByKey = make(map[string]*AerospaceParameter)
	}
	if _, exists := c.ByID[p.ID]; !exists {
		c.Order = append(c.Order, p.ID)
	}
	p.ContainerID = c.ID
	c.ByID[p.ID] = p
	c.ByKey[parmKey(p.Group, p.Name)] = p
}

// Get retrieves a parameter by group and name.
func (c *ParmContainer) Get(group, name string) (*AerospaceParameter, bool) {
	p, ok := c.ByKey[parmKey(group, name)]
	return p, ok
}

// Float returns the value of group/name or fallback if absent.
func (c *ParmContainer) Float(group, name string, fallback float64) float64 {
	p, ok := c.Get(group, name)
	if !ok {
		return fallback
	}
	return p.Value
}

func parmKey(group, name string) string {
	return group + ":" + name
}
