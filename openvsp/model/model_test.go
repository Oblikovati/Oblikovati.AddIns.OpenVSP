// SPDX-License-Identifier: Apache-2.0

package model_test

import (
	"math"
	"testing"

	"oblikovati.org/openvsp/openvsp/model"
)

func TestVehicleUnitConversions(t *testing.T) {
	cases := []struct {
		raw   string
		unit  model.VehicleUnit
		cmVal float64
	}{
		{"mm", model.UnitMM, 0.1},
		{"cm", model.UnitCM, 1.0},
		{"m", model.UnitM, 100.0},
		{"in", model.UnitIN, 2.54},
		{"ft", model.UnitFT, 30.48},
		{"yd", model.UnitYD, 91.44},
		{"unitless", model.Unitless, 100.0},
	}
	for _, tc := range cases {
		u, err := model.ParseVehicleUnit(tc.raw)
		if err != nil || u != tc.unit {
			t.Fatalf("ParseVehicleUnit(%q) = %v, %v", tc.raw, u, err)
		}
		if math.Abs(u.ToCentimeters(1.0)-tc.cmVal) > 1e-9 {
			t.Fatalf("%s ToCentimeters(1) = %v, want %v", u, u.ToCentimeters(1), tc.cmVal)
		}
		if math.Abs(u.FromCentimeters(tc.cmVal)-1.0) > 1e-9 {
			t.Fatalf("%s FromCentimeters(%v) != 1", u, tc.cmVal)
		}
	}
	if math.Abs(model.UnitFT.ScaleTo(model.UnitIN)-12.0) > 1e-9 {
		t.Fatalf("ft->in scale = %v, want 12", model.UnitFT.ScaleTo(model.UnitIN))
	}
	if _, err := model.ParseVehicleUnit("parsec"); err == nil {
		t.Fatal("expected error for invalid unit")
	}
}

func TestAerospaceParameterKindsAndClamping(t *testing.T) {
	d := model.NewDoubleParm("D1", "C1", "Wing", "Span", 25.0, 1.0, 20.0)
	if d.Value != 20.0 {
		t.Fatalf("double clamp = %v, want 20", d.Value)
	}
	if err := d.Set(math.NaN()); err == nil {
		t.Fatal("expected error on NaN")
	}

	ip := model.NewIntParm("I1", "C1", "Wing", "SectTess", 7, 1, 10)
	_ = ip.Set(6.7)
	if ip.IntValue() != 7 {
		t.Fatalf("int round = %d, want 7", ip.IntValue())
	}

	bp := model.NewBoolParm("B1", "C1", "Wing", "Sym", true)
	if !bp.BoolValue() {
		t.Fatal("expected true")
	}
	_ = bp.Set(0.2)
	if bp.BoolValue() {
		t.Fatal("expected false")
	}

	fp := model.NewFractionParm("F1", "C1", "Wing", "U", 1.5)
	if fp.Value != 1.0 {
		t.Fatalf("fraction clamp = %v, want 1.0", fp.Value)
	}
}

func TestLinearLinksModesPresetsAndSync(t *testing.T) {
	v := model.NewVehicle("V1", "Jet", model.UnitM)
	wing := &model.Component{ID: "W1", Name: "MainWing", TypeName: "Wing", SetFlags: []bool{true, true, false}}
	v.AddComponent(wing)

	span := model.NewDoubleParm("P_SPAN", "W1", "XSec", "Span", 10.0, 0.1, 100)
	span.Published = true
	span.HostName = "WingSpan"
	span.Owner = model.OwnerHostCAD

	chord := model.NewDoubleParm("P_CHORD", "W1", "XSec", "Root_Chord", 2.0, 0.1, 50)
	chord.Published = true
	chord.HostName = "RootChord"
	chord.Owner = model.OwnerOpenVSP

	wing.Parms.Add(span)
	wing.Parms.Add(chord)

	v.Links = append(v.Links, &model.LinearLink{
		ID: "L1", SourceID: "P_SPAN", TargetID: "P_CHORD",
		ScaleFlag: true, Scale: 0.25, OffsetFlag: true, Offset: 0.5,
	})
	if err := v.EvaluateLinks(); err != nil {
		t.Fatalf("EvaluateLinks: %v", err)
	}
	if math.Abs(chord.Value-3.0) > 1e-9 {
		t.Fatalf("linked chord = %v, want 3.0", chord.Value)
	}

	// Cycle detection
	v.Links = append(v.Links, &model.LinearLink{ID: "L2", SourceID: "P_CHORD", TargetID: "P_SPAN"})
	if err := v.EvaluateLinks(); err == nil {
		t.Fatal("expected cycle error")
	}
	v.Links = v.Links[:1]

	// Mode and Preset
	v.Modes = append(v.Modes, &model.VehicleMode{
		ID: "M_CRUISE", Name: "Cruise", NormalSet: 1,
		ParmSnapshot: map[string]float64{"P_SPAN": 12.0},
	})
	if err := v.ApplyMode("M_CRUISE"); err != nil {
		t.Fatalf("ApplyMode: %v", err)
	}
	if math.Abs(chord.Value-3.5) > 1e-9 {
		t.Fatalf("mode-driven chord = %v, want 3.5", chord.Value)
	}

	v.Presets = append(v.Presets, &model.VariablePreset{
		Group: "Config", Name: "Folded",
		Values: map[string]float64{"P_SPAN": 6.0},
	})
	if err := v.ApplyPreset("Config", "Folded"); err != nil {
		t.Fatalf("ApplyPreset: %v", err)
	}
	if math.Abs(chord.Value-2.0) > 1e-9 {
		t.Fatalf("preset-driven chord = %v, want 2.0", chord.Value)
	}

	// Published Parameter Sync
	plan, err := model.PlanPublishedSync(v, map[string]model.HostParmRecord{
		"WingSpan": {Name: "WingSpan", Value: 14.0},
	})
	if err != nil {
		t.Fatalf("PlanPublishedSync: %v", err)
	}
	if plan.PullFromHost["P_SPAN"] != 14.0 || len(plan.PushToHost) != 1 {
		t.Fatalf("unexpected sync plan: %+v", plan)
	}
	if len(v.ComponentsInSet(1)) != 1 {
		t.Fatalf("expected 1 component in Shown set")
	}
	if _, ok := v.ComponentByID("W1"); !ok {
		t.Fatal("ComponentByID failed")
	}
	if err := v.ApplyMode("MISSING"); err == nil {
		t.Fatal("expected error on missing mode")
	}
	if err := v.ApplyPreset("X", "Y"); err == nil {
		t.Fatal("expected error on missing preset")
	}
	if wing.Parms.Float("XSec", "Missing", 7.5) != 7.5 {
		t.Fatal("Float fallback mismatch")
	}
}
