// SPDX-License-Identifier: Apache-2.0

package script

import (
	"fmt"
	"math"
)

var unaryMathFuncs = map[string]func(float64) float64{
	"sin":     math.Sin,
	"cos":     math.Cos,
	"tan":     math.Tan,
	"asin":    math.Asin,
	"acos":    math.Acos,
	"atan":    math.Atan,
	"sqrt":    math.Sqrt,
	"abs":     math.Abs,
	"exp":     math.Exp,
	"log":     math.Log,
	"deg2rad": func(d float64) float64 { return d * math.Pi / 180.0 },
	"rad2deg": func(r float64) float64 { return r * 180.0 / math.Pi },
}

func evalBuiltin(name string, a []float64) (float64, error) {
	if v, ok := evalUnaryMath(name, a); ok {
		return v, nil
	}
	if v, ok := evalBinaryMath(name, a); ok {
		return v, nil
	}
	if name == "clamp" && len(a) == 3 {
		return math.Max(a[1], math.Min(a[2], a[0])), nil
	}
	return 0, fmt.Errorf("script: unknown function %q(%d args)", name, len(a))
}

func evalUnaryMath(name string, a []float64) (float64, bool) {
	if len(a) != 1 {
		return 0, false
	}
	fn, ok := unaryMathFuncs[name]
	if !ok {
		return 0, false
	}
	return fn(a[0]), true
}

func evalBinaryMath(name string, a []float64) (float64, bool) {
	if len(a) != 2 {
		return 0, false
	}
	switch name {
	case "pow":
		return math.Pow(a[0], a[1]), true
	case "atan2":
		return math.Atan2(a[0], a[1]), true
	case "min":
		return math.Min(a[0], a[1]), true
	case "max":
		return math.Max(a[0], a[1]), true
	default:
		return 0, false
	}
}

func isTypeKeyword(s string) bool {
	return s == "double" || s == "float" || s == "int" || s == "bool"
}

func isCmpOp(k tokenKind) bool {
	return k == tokEq || k == tokNeq || k == tokLt || k == tokLe || k == tokGt || k == tokGe
}

func applyCmp(k tokenKind, a, b float64) float64 {
	switch k {
	case tokEq:
		return boolToFloat(a == b)
	case tokNeq:
		return boolToFloat(a != b)
	case tokLt:
		return boolToFloat(a < b)
	case tokLe:
		return boolToFloat(a <= b)
	case tokGt:
		return boolToFloat(a > b)
	case tokGe:
		return boolToFloat(a >= b)
	default:
		return 0
	}
}

func applyMul(op tokenKind, a, b float64) (float64, error) {
	if op == tokStar {
		return a * b, nil
	}
	if b == 0 {
		return 0, fmt.Errorf("script: division by zero")
	}
	if op == tokSlash {
		return a / b, nil
	}
	return math.Mod(a, b), nil
}

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
