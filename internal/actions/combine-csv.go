package actions

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/usace-cloud-compute/cc-go-sdk"
	"github.com/usace-cloud-compute/fragility-curves/internal/compute"
)

func init() { cc.ActionRegistry.RegisterAction("combine-csv", &CombineCSVAction{}) }

// CombineCSVAction combines separately supplied CSV data sources in input order.
type CombineCSVAction struct{ cc.ActionRunnerBase }

func (action *CombineCSVAction) Run() error {
	a := action.Action
	if len(a.Inputs) == 0 || len(a.Outputs) != 1 {
		return fmt.Errorf("combine-csv requires at least one input and exactly one output")
	}
	model := compute.Model{Name: "fragility-curves"}
	for _, input := range a.Inputs {
		reader, err := a.GetReader(cc.DataSourceOpInput{DataSourceName: input.Name, PathKey: "default"})
		if err != nil {
			return fmt.Errorf("read CSV input: %w", err)
		}
		part, parseErr := compute.ParseCSV(reader, model.Name)
		closeErr := reader.Close()
		if parseErr != nil {
			return fmt.Errorf("parse CSV input: %w", parseErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close CSV input: %w", closeErr)
		}
		model.Locations = append(model.Locations, part.Locations...)
	}
	data, err := json.Marshal(model)
	if err != nil {
		return fmt.Errorf("encode model: %w", err)
	}
	_, err = a.Put(cc.PutOpInput{SrcReader: bytes.NewReader(data), DataSourceOpInput: cc.DataSourceOpInput{DataSourceName: a.Outputs[0].Name, PathKey: "default"}})
	return err
}
