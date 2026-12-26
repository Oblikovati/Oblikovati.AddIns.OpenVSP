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

func TestScriptOperatorsBuiltinsAndErrors(t *testing.T) {
	vm := script.NewVM(nil)
	vm.Funcs["custom"] = func(a []float64) (float64, error) { return a[0] * 3, nil }
	code := `
		double a = pow(2, 3) + min(4, 9) + max(1, 5) + atan2(1, 1);
		double b = custom(4) + rad2deg(PI) + abs(-3) + sqrt(9) + exp(0) + log(1);
		bool ok = (a > 0 && b >= 0) || (1 != 2 && !(false)) && (2 <= 2) && (3 == 3);
		double m = 10 % 3;
		if (false) { m = 99; } else { m = -m; }
	`
	if err := vm.Run(code); err != nil {
		t.Fatalf("Run operators/builtins: %v", err)
	}
	if vm.Vars["ok"] != 1 || vm.Vars["m"] != -1 {
		t.Fatalf("unexpected vars: ok=%v m=%v", vm.Vars["ok"], vm.Vars["m"])
	}
	for _, bad := range []string{"1 / 0;", "unknownVar;", "unknownFn(1);", `"unterminated`, "@"} {
		if err := vm.Run(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}
