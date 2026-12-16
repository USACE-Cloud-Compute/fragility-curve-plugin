package actions

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/usace-cloud-compute/cc-go-sdk"
	"github.com/usace-cloud-compute/fragility-curves/internal/compute"
)

func init() { cc.ActionRegistry.RegisterAction("convert-csv", &ConvertCSVAction{}) }

type ConvertCSVAction struct{ cc.ActionRunnerBase }

func (action *ConvertCSVAction) Run() error {
	a := action.Action
	if len(a.Outputs) != 1 {
		return fmt.Errorf("convert-csv requires exactly one output")
	}
	reader, err := a.GetReader(cc.DataSourceOpInput{DataSourceName: "curves", PathKey: "default"})
	if err != nil {
		return fmt.Errorf("read curves: %w", err)
	}
	defer reader.Close()
	model, err := compute.ParseCSV(reader, "fragility-curves")
	if err != nil {
		return err
	}
	data, err := json.Marshal(model)
	if err != nil {
		return fmt.Errorf("encode model: %w", err)
	}
	_, err = a.Put(cc.PutOpInput{SrcReader: bytes.NewReader(data), DataSourceOpInput: cc.DataSourceOpInput{DataSourceName: a.Outputs[0].Name, PathKey: "default"}})
	return err
}
