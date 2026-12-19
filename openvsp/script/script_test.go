// SPDX-License-Identifier: Apache-2.0

package script_test

import (
	"math"
	"testing"

	"oblikovati.org/openvsp/openvsp/script"
)

func TestAdvLinkScriptEvaluation(t *testing.T) {
	vm := script.NewVM(map[string]float64{
		"span":  12.0,
		"chord": 2.0,
	})
	code := `
		// Wing area and aspect ratio AdvLink
		double area = span * chord;
		double ar = (span * span) / area;
		double taper = 0.4;
		if (ar > 5.0) {
			taper = clamp(0.35, 0.2, 0.8);
		} else {
			taper = 0.6;
		}
		double sweepRad = deg2rad(30.0);
		double sinSweep = sin(sweepRad);
	`
	if err := vm.Run(code); err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if math.Abs(vm.Vars["area"]-24.0) > 1e-9 {
		t.Fatalf("area = %v, want 24", vm.Vars["area"])
	}
	if math.Abs(vm.Vars["ar"]-6.0) > 1e-9 {
		t.Fatalf("ar = %v, want 6", vm.Vars["ar"])
	}
	if math.Abs(vm.Vars["taper"]-0.35) > 1e-9 {
		t.Fatalf("taper = %v, want 0.35", vm.Vars["taper"])
	}
	if math.Abs(vm.Vars["sinSweep"]-0.5) > 1e-9 {
		t.Fatalf("sinSweep = %v, want 0.5", vm.Vars["sinSweep"])
	}
}

func TestWhileLoopAndStepBudget(t *testing.T) {
	vm := script.NewVM(nil)
	if err := vm.Run("int i = 0; double sum = 0; while (i < 5) { sum = sum + i; i = i + 1; }"); err != nil {
		t.Fatalf("while loop failed: %v", err)
	}
	if vm.Vars["sum"] != 10 {
		t.Fatalf("sum = %v, want 10", vm.Vars["sum"])
	}

	vm.StepBudget = 50
	if err := vm.Run("while (1 == 1) { int x = 1; }"); err == nil {
		t.Fatal("expected step budget exceeded error")
	}
}
