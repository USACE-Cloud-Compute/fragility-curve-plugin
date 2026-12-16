package compute

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestModelSamplingIsRepeatable(t *testing.T) {
	data, err := os.ReadFile("../testdata/fragilitycurve.json")
	if err != nil {
		t.Fatal(err)
	}
	var model Model
	if err := json.Unmarshal(data, &model); err != nil {
		t.Fatal(err)
	}
	if model.Name != "synthetic-model" || len(model.Locations) != 1 || model.Locations[0].Name != "NLD_fakelevee" {
		t.Fatalf("unexpected model: %+v", model)
	}
	first, err := model.Compute(1234, 5678)
	if err != nil {
		t.Fatal(err)
	}
	second, err := model.Compute(1234, 5678)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) || len(first.Results) != 1 || first.Results[0].Name != "NLD_fakelevee" {
		t.Fatalf("unexpected results: %+v and %+v", first, second)
	}
}

func TestConvertedModelCanBeSampled(t *testing.T) {
	f, err := os.Open("../testdata/NLD_fakelevee_fragilitycurve.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	converted, err := ParseCSV(f, "example")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(converted)
	if err != nil {
		t.Fatal(err)
	}
	var model Model
	if err := json.Unmarshal(data, &model); err != nil {
		t.Fatal(err)
	}
	result, err := model.Compute(12, 34)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Results) != 1 || result.Results[0].Name != "NLD_fakelevee" {
		t.Fatalf("unexpected result: %+v", result)
	}
}
