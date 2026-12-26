// SPDX-License-Identifier: Apache-2.0

// Package model defines the core domain types of the Oblikovati OpenVSP
// Aerospace Workbench: Vehicle, VehicleUnit, AerospaceParameter, ComponentSet,
// VehicleMode, LinearLink, AdvLink, Attribute, and PublishedParameter sync.
package model

import (
	"fmt"
	"strings"
)

// VehicleUnit is the physical length unit attached to a Vehicle (ADR-0007).
type VehicleUnit int

const (
	UnitMM VehicleUnit = iota
	UnitCM
	UnitM
	UnitIN
	UnitFT
	UnitYD
	Unitless
)

// String returns the canonical unit symbol for display and serialization.
func (u VehicleUnit) String() string {
	switch u {
	case UnitMM:
		return "mm"
	case UnitCM:
		return "cm"
	case UnitM:
		return "m"
	case UnitIN:
		return "in"
	case UnitFT:
		return "ft"
	case UnitYD:
		return "yd"
	case Unitless:
		return "unitless"
	default:
		return "unknown"
	}
}

// CentimetersPerUnit returns the scale factor converting one VehicleUnit to
// Oblikovati's internal centimeter database unit (ADR-0007).
func (u VehicleUnit) CentimetersPerUnit() float64 {
	switch u {
	case UnitMM:
		return 0.1
	case UnitCM:
		return 1.0
	case UnitM:
		return 100.0
	case UnitIN:
		return 2.54
	case UnitFT:
		return 30.48
	case UnitYD:
		return 91.44
	default:
		return 100.0
	}
}

// ToCentimeters converts a scalar length from VehicleUnit to centimeters.
func (u VehicleUnit) ToCentimeters(v float64) float64 {
	return v * u.CentimetersPerUnit()
}

// FromCentimeters converts a scalar length from centimeters to VehicleUnit.
func (u VehicleUnit) FromCentimeters(cm float64) float64 {
	return cm / u.CentimetersPerUnit()
}

// ScaleTo returns the multiplicative factor converting a value from u to dst.
func (u VehicleUnit) ScaleTo(dst VehicleUnit) float64 {
	return u.CentimetersPerUnit() / dst.CentimetersPerUnit()
}

// ParseVehicleUnit parses a unit name or OpenVSP LEN_* enum index.
//
//	u, err := model.ParseVehicleUnit("ft")
func ParseVehicleUnit(raw string) (VehicleUnit, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "mm", "millimeter", "millimeters", "0":
		return UnitMM, nil
	case "cm", "centimeter", "centimeters", "1":
		return UnitCM, nil
	case "m", "meter", "meters", "2":
		return UnitM, nil
	case "in", "inch", "inches", "3":
		return UnitIN, nil
	case "ft", "foot", "feet", "4":
		return UnitFT, nil
	case "yd", "yard", "yards", "5":
		return UnitYD, nil
	case "unitless", "none", "6":
		return Unitless, nil
	default:
		return UnitM, fmt.Errorf("model: unknown VehicleUnit %q, expected mm|cm|m|in|ft|yd|unitless", raw)
	}
}
