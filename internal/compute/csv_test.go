package compute

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HydrologicEngineeringCenter/go-statistics/statistics"
)

func TestParseCSV(t *testing.T) {
	input := "hydraulic model unit,Unit A,hydraulic model unit,Unit B\n2d connection name,one,2d connection name,two\nnld system name,\"A, B\",nld system name,Other\nstage,probability,stage,probability\n10,0,20,0.2\n11,1,21,1\n"
	model, err := ParseCSV(strings.NewReader(input), "sample")
	if err != nil {
		t.Fatal(err)
	}
	if len(model.Locations) != 2 || model.Locations[0].NLD_System_Name != "A, B" || model.Locations[1].FragilityCurve.Xvals[1] != 21 || model.Locations[0].FragilityCurve.Yvals[1].(statistics.DeterministicDistribution).Value != 1 {
		t.Fatalf("unexpected model: %+v", model)
	}
	data, err := json.Marshal(model)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"type":"DeterministicDistribution"`) {
		t.Fatalf("missing distribution: %s", data)
	}
}

func TestParseCSVRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "2d connection name,x\nstage,probability\n1,nope\n2,1\n", "2d connection name,x\nstage,probability\n2,0\n1,1\n", "2d connection name,x\nstage,probability\n1,0\n2,2\n"} {
		if _, err := ParseCSV(strings.NewReader(input), "x"); err == nil {
			t.Fatalf("accepted %q", input)
		}
	}
}

func TestProvidedSingleCurve(t *testing.T) {
	f, err := os.Open("../testdata/NLD_fakelevee_fragilitycurve.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := ParseCSV(f, "example")
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Locations) != 1 || m.Locations[0].Name != "NLD_fakelevee" || m.Locations[0].FragilityCurve.Xvals[0] != 10 {
		t.Fatalf("unexpected model: %+v", m)
	}
}

func TestProvidedMultiCurve(t *testing.T) {
	f, err := os.Open("../testdata/multi-curve.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := ParseCSV(f, "conformance")
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Locations) < 2 || m.Locations[0].Name != "NLD_fakelevee" || m.Locations[0].FragilityCurve.Xvals[0] != 10 {
		t.Fatalf("unexpected first curve: %+v", m.Locations[0])
	}
}

func TestSyntheticCurveFiles(t *testing.T) {
	files, err := filepath.Glob("../testdata/*_fragilitycurve.csv")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 8 {
		t.Fatalf("got %d curve files, want 8", len(files))
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			model, err := ParseCSV(f, "synthetic")
			if err != nil {
				t.Fatal(err)
			}
			want := strings.TrimSuffix(filepath.Base(path), "_fragilitycurve.csv")
			if len(model.Locations) != 1 || model.Locations[0].Name != want {
				t.Fatalf("unexpected location: %+v", model.Locations)
			}
		})
	}
}

func TestCompleteExample(t *testing.T) {
	f, err := os.Open("../testdata/NLD_fakelevee_fragilitycurve.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := ParseCSV(f, "example")
	if err != nil {
		t.Fatal(err)
	}
	loc := m.Locations[0]
	if loc.Name != "NLD_fakelevee" || loc.NLD_System_Name != "Fake, Levee" || loc.Breach_FID != "1" || len(loc.FragilityCurve.Xvals) != 3 || loc.FragilityCurve.Yvals[1].(statistics.DeterministicDistribution).Value != .5 {
		t.Fatalf("incorrect conversion: %+v", loc)
	}
	got, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"name":"example","locations":[{"hydraulic_model_unit":"synthetic-unit","location":"NLD_fakelevee","breach_fid":"1","nld_system_id":"SYNTHETIC","nld_system_name":"Fake, Levee","nld_segment_id":"FAKE","nidid":"","nid_dam_name":"","failure_mode":"synthetic","source":"synthetic","top_elev":"12","toe_elev":"10","probability-stage":{"xvalues":[10,11,12],"ydistributions":[{"type":"DeterministicDistribution","parameters":{"value":0}},{"type":"DeterministicDistribution","parameters":{"value":0.5}},{"type":"DeterministicDistribution","parameters":{"value":1}}]}}]}`
	if string(got) != want {
		t.Fatalf("JSON mismatch\ngot:  %s\nwant: %s", got, want)
	}
}
