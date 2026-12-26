// SPDX-License-Identifier: Apache-2.0

package vsp3_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oblikovati.org/openvsp/openvsp/model"
	"oblikovati.org/openvsp/openvsp/vsp3"
)

func TestFreshVSP3RoundTripAndEnvelope(t *testing.T) {
	veh := model.NewVehicle("V_TEST", "Trainer", model.UnitFT)
	wing := &model.Component{ID: "G_WING", Name: "Wing", TypeName: "Wing"}
	veh.AddComponent(wing)
	wing.Parms.Add(model.NewDoubleParm("P_SPAN", "G_WING", "XSec", "Span", 32.5, 0.1, 1000))

	var buf bytes.Buffer
	if err := vsp3.WriteVSP3(&buf, veh); err != nil {
		t.Fatalf("WriteVSP3: %v", err)
	}
	parsed, err := vsp3.ReadVSP3(&buf)
	if err != nil {
		t.Fatalf("ReadVSP3: %v", err)
	}
	if len(parsed.Components) != 1 || parsed.Components[0].TypeName != "Wing" {
		t.Fatalf("unexpected parsed components: %+v", parsed.Components)
	}
	p, ok := parsed.FindParm("P_SPAN")
	if !ok || p.Value != 32.5 {
		t.Fatalf("parsed P_SPAN = %v, %v; want 32.5", p, ok)
	}

	// Modify parameter and verify lossless XML patch on re-write.
	_ = p.Set(40.0)
	buf.Reset()
	if err := vsp3.WriteVSP3(&buf, parsed); err != nil {
		t.Fatalf("second WriteVSP3: %v", err)
	}
	parsed2, err := vsp3.ReadVSP3(&buf)
	if err != nil {
		t.Fatalf("second ReadVSP3: %v", err)
	}
	p2, _ := parsed2.FindParm("P_SPAN")
	if p2.Value != 40.0 {
		t.Fatalf("patched P_SPAN = %v, want 40.0", p2.Value)
	}

	// Envelope round-trip
	raw, err := vsp3.EncodeEnvelope(parsed2)
	if err != nil {
		t.Fatalf("EncodeEnvelope: %v", err)
	}
	envVeh, err := vsp3.DecodeEnvelope(raw)
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	if envVeh.Components[0].Parms.Float("XSec", "Span", 0) != 40.0 {
		t.Fatal("envelope lost XSec:Span index")
	}
}

func TestDESAndXDDMRoundTrip(t *testing.T) {
	entries := []vsp3.DesignVarEntry{
		{ParmID: "P1", Name: "Span", Value: 15.25},
		{ParmID: "P2", Name: "Sweep", Value: 22.0},
	}
	var desBuf bytes.Buffer
	if err := vsp3.WriteDES(&desBuf, entries); err != nil {
		t.Fatalf("WriteDES: %v", err)
	}
	gotDES, err := vsp3.ReadDES(&desBuf)
	if err != nil || len(gotDES) != 2 || gotDES[0].Value != 15.25 {
		t.Fatalf("ReadDES: %+v, %v", gotDES, err)
	}

	var xddmBuf bytes.Buffer
	if err := vsp3.WriteXDDM(&xddmBuf, "Jet", entries); err != nil {
		t.Fatalf("WriteXDDM: %v", err)
	}
	gotXDDM, err := vsp3.ReadXDDM(&xddmBuf)
	if err != nil || len(gotXDDM) != 2 || gotXDDM[1].Value != 22.0 {
		t.Fatalf("ReadXDDM: %+v, %v", gotXDDM, err)
	}
}

func TestGroundSchoolOracleModelsRoundTrip(t *testing.T) {
	oracleRoot := filepath.Join("..", "..", "reference", "ground-school", "assets", "tutorial-models")
	if _, err := os.Stat(oracleRoot); os.IsNotExist(err) {
		t.Skip("local Ground School oracle archive not present")
	}
	count := 0
	err := filepath.WalkDir(oracleRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".vsp3") {
			return walkErr
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		veh, parseErr := vsp3.ReadVSP3(f)
		_ = f.Close()
		if parseErr != nil {
			t.Errorf("ReadVSP3(%s): %v", path, parseErr)
			return nil
		}
		if len(veh.Components) == 0 && len(veh.Parms.ByID) == 0 {
			t.Errorf("%s parsed zero components and zero vehicle parms", path)
		}
		count++
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir: %v", err)
	}
	if count < 50 {
		t.Fatalf("expected >=50 .vsp3 oracle models, parsed %d", count)
	}
	t.Logf("successfully parsed %d OpenVSP Ground School .vsp3 oracle models", count)
}
