// SPDX-License-Identifier: Apache-2.0

package vsp3

import (
	"bufio"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"oblikovati.org/openvsp/openvsp/model"
)

// EnvelopeAttributeKey is the Oblikovati document attribute key storing the
// canonical Vehicle recipe inside .opd documents (ADR-0009).
const EnvelopeAttributeKey = "openvsp.vehicle.v1"

// DesignVarEntry represents a single parameter assignment in a .des or .xddm file.
type DesignVarEntry struct {
	ParmID string
	Name   string
	Value  float64
}

// ReadDES parses an OpenVSP .des design variable file.
//
//	entries, err := vsp3.ReadDES(reader)
func ReadDES(r io.Reader) ([]DesignVarEntry, error) {
	sc := bufio.NewScanner(r)
	var entries []DesignVarEntry
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || lineNo == 1 {
			continue
		}
		entry, err := parseDESLine(line, lineNo)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, sc.Err()
}

func parseDESLine(line string, lineNo int) (DesignVarEntry, error) {
	parts := strings.Split(line, ":")
	if len(parts) < 4 {
		return DesignVarEntry{}, fmt.Errorf("vsp3: .des line %d has %d fields, expected 4 (id:container:group:name:value)", lineNo, len(parts))
	}
	valStr := strings.TrimSpace(parts[len(parts)-1])
	val, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		return DesignVarEntry{}, fmt.Errorf("vsp3: .des line %d invalid float %q: %w", lineNo, valStr, err)
	}
	return DesignVarEntry{
		ParmID: strings.TrimSpace(parts[0]),
		Name:   strings.TrimSpace(parts[len(parts)-2]),
		Value:  val,
	}, nil
}

// WriteDES serializes design variable entries in OpenVSP .des format.
func WriteDES(w io.Writer, entries []DesignVarEntry) error {
	if _, err := fmt.Fprintf(w, "%d\n", len(entries)); err != nil {
		return err
	}
	for _, e := range entries {
		if _, err := fmt.Fprintf(w, "%s:Vehicle:Design:%s:%g\n", e.ParmID, e.Name, e.Value); err != nil {
			return err
		}
	}
	return nil
}

type xddmDoc struct {
	XMLName xml.Name       `xml:"Model"`
	ID      string         `xml:"ID,attr"`
	Vars    []xddmVariable `xml:"Variable"`
}

type xddmVariable struct {
	ID    string  `xml:"ID,attr"`
	Value float64 `xml:"Value,attr"`
}

// ReadXDDM parses a Cart3D/OpenVSP .xddm XML design variable file.
func ReadXDDM(r io.Reader) ([]DesignVarEntry, error) {
	var doc xddmDoc
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return nil, fmt.Errorf("vsp3: parse .xddm: %w", err)
	}
	out := make([]DesignVarEntry, 0, len(doc.Vars))
	for _, v := range doc.Vars {
		out = append(out, DesignVarEntry{ParmID: v.ID, Name: v.ID, Value: v.Value})
	}
	return out, nil
}

// WriteXDDM serializes design variable entries in .xddm XML format.
func WriteXDDM(w io.Writer, modelID string, entries []DesignVarEntry) error {
	doc := xddmDoc{ID: modelID}
	for _, e := range entries {
		doc.Vars = append(doc.Vars, xddmVariable{ID: e.ParmID, Value: e.Value})
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	return enc.Flush()
}

// EncodeEnvelope encodes a Vehicle into the canonical JSON payload stored
// under openvsp.vehicle.v1 in an Oblikovati .opd document (ADR-0009).
func EncodeEnvelope(v *model.Vehicle) ([]byte, error) {
	return json.Marshal(v)
}

// DecodeEnvelope restores a Vehicle from an openvsp.vehicle.v1 JSON payload
// and rebuilds fast lookup indices.
func DecodeEnvelope(raw []byte) (*model.Vehicle, error) {
	var v model.Vehicle
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("vsp3: decode openvsp.vehicle.v1: %w", err)
	}
	rebuildContainerIndex(v.Parms)
	for _, c := range v.Components {
		rebuildContainerIndex(c.Parms)
		for _, ss := range c.SubSurfaces {
			rebuildContainerIndex(ss.Parms)
		}
	}
	return &v, nil
}

func rebuildContainerIndex(pc *model.ParmContainer) {
	if pc == nil {
		return
	}
	pc.ByKey = make(map[string]*model.AerospaceParameter, len(pc.ByID))
	for _, p := range pc.ByID {
		pc.ByKey[p.Group+":"+p.Name] = p
	}
}
