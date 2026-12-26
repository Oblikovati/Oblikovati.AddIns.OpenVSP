// SPDX-License-Identifier: Apache-2.0

package model

import "fmt"

// HostParmRecord represents a host CAD parameter value during synchronization.
type HostParmRecord struct {
	Name       string
	Value      float64
	Expression string
	ReadOnly   bool
}

// PublishedSyncPlan describes the unidirectional updates needed to keep
// Published Parameters synchronized under single-writer precedence (ADR-0007).
type PublishedSyncPlan struct {
	PushToHost   []HostParmRecord
	PullFromHost map[string]float64
}

// PlanPublishedSync computes updates between a Vehicle's Published Parameters
// and the host CAD parameter table without cyclic feedback loops.
//
//	plan, err := model.PlanPublishedSync(vehicle, hostRecords)
func PlanPublishedSync(v *Vehicle, host map[string]HostParmRecord) (PublishedSyncPlan, error) {
	plan := PublishedSyncPlan{
		PullFromHost: make(map[string]float64),
	}
	for _, p := range v.PublishedParameters() {
		if p.HostName == "" {
			return plan, fmt.Errorf("model: published parm %q has empty HostName", p.ID)
		}
		if p.Owner == OwnerHostCAD {
			if rec, ok := host[p.HostName]; ok {
				plan.PullFromHost[p.ID] = rec.Value
			}
			continue
		}
		plan.PushToHost = append(plan.PushToHost, HostParmRecord{
			Name:     p.HostName,
			Value:    p.Value,
			ReadOnly: p.ReadOnly,
		})
	}
	return plan, nil
}

// PublishedParameters returns all AerospaceParameters marked Published.
func (v *Vehicle) PublishedParameters() []*AerospaceParameter {
	var out []*AerospaceParameter
	collectPublished(v.Parms, &out)
	for _, c := range v.Components {
		collectPublished(c.Parms, &out)
	}
	return out
}

func collectPublished(c *ParmContainer, dst *[]*AerospaceParameter) {
	if c == nil {
		return
	}
	for _, id := range c.Order {
		p := c.ByID[id]
		if p != nil && p.Published {
			*dst = append(*dst, p)
		}
	}
}
